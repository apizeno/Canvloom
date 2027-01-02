package templates

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

const (
	ProductLaunchAssetModeSingleImage     = "single_image"
	ProductLaunchAssetModeLayeredHardware = "layered_hardware"
	// ProductLaunchEngineJSSHA256 is the real LF-normalized SHA-256 of
	// frontend/public/motion/templates/product_launch_v1/engine.js (verified by unit test).
	ProductLaunchEngineJSSHA256 = "cbb9f0633ab0fff496d9389475f1e895d02523e51fc155cc62b2628c7fa6ea87"
)

// ProductLaunchShowcaseSpec returns the authoritative TemplateSpec for the T8-B flagship
// Product Launch & Feature Showcase candidate template (Stage 4 production integration).
// Remains strictly opt-in / experimental until Stage 5 formal curated admission.
func ProductLaunchShowcaseSpec() TemplateSpec {
	return TemplateSpec{
		SchemaVersion: TemplateSchemaVersion,
		TemplateID:    TemplateIDProductLaunchShowcase,
		Version:       "1.0.0-stage4",
		Title: BilingualText{
			ZH: "产品发布与核心功能亮点展示",
			EN: "Product Launch & Feature Showcase",
		},
		Category: "experimental_product_launch",
		License:  "MIT",
		Renderer: TemplateRendererSpec{
			Engine:                "hybrid-2.5d-svg-canvas-gsap",
			RequiresThreeJS:       false,
			OptionalThreeJS:       false,
			OptionalBlenderAssets: false,
			SupportedAspectRatios: []string{"16:9", "9:16"},
			DefaultFPS:            30,
			DurationRangeSec:      [2]int{10, 15},
			DefaultDurationSec:    13,
		},
		Slots: []TemplateSlot{
			{SlotID: "productName", Kind: "text", Required: true, MaxChars: 24, DefaultValue: "NEW PRODUCT", SceneIDs: []string{"s01", "s02", "s03", "s07"}, EditableProps: []string{"text"}},
			{SlotID: "launchHeadline", Kind: "text", Required: true, MaxChars: 28, DefaultValue: "新品发布", SceneIDs: []string{"s02", "s03", "s07"}, EditableProps: []string{"text"}},
			{SlotID: "subtitle", Kind: "text", Required: false, MaxChars: 48, DefaultValue: "", SceneIDs: []string{"s01", "s02", "s05"}, EditableProps: []string{"text"}},
			{SlotID: "assetMode", Kind: "text", Required: false, MaxChars: 24, DefaultValue: ProductLaunchAssetModeSingleImage, SceneIDs: []string{"s01", "s03", "s05"}, EditableProps: []string{"text"}},
			{SlotID: "ctaText", Kind: "text", Required: false, MaxChars: 32, DefaultValue: "DISCOVER MORE", SceneIDs: []string{"s07"}, EditableProps: []string{"text"}},
			{SlotID: "features", Kind: "list", Required: false, MaxChars: 28, DefaultValue: "", SceneIDs: []string{"s03", "s04", "s05", "s06"}, EditableProps: []string{"text"}},
			{SlotID: "productImageUrl", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s01", "s02", "s03", "s04", "s05", "s06", "s07"}, EditableProps: []string{"asset"}},
			{SlotID: "brandLogoUrl", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s07"}, EditableProps: []string{"asset"}},
			{SlotID: "palette", Kind: "palette", Required: false, DefaultValue: "daylight_studio", SceneIDs: []string{"s01", "s02", "s03", "s04", "s05", "s06", "s07"}, EditableProps: []string{"palette"}},
			{SlotID: "seed", Kind: "seed", Required: false, DefaultValue: "20270801", SceneIDs: []string{"s01", "s03", "s07"}},
		},
		StyleTokens: TemplateStyleTokens{
			PalettePresets:      []string{"daylight_studio"},
			SafeAreaMarginRatio: 0.06,
			MinContrastRatio:    4.5,
		},
		Scenes: []TemplateSceneDecl{
			{SceneID: "s01", StartSec: 0.0, EndSec: 1.8, Role: "opening_detail", CameraPreset: "cover_to_macro", LockedLayout: true},
			{SceneID: "s02", StartSec: 1.8, EndSec: 3.8, Role: "hero_reveal", CameraPreset: "pull_out_settle", LockedLayout: true},
			{SceneID: "s03", StartSec: 3.8, EndSec: 7.4, Role: "core_climax", CameraPreset: "sculptural_climax", LockedLayout: true},
			{SceneID: "s04", StartSec: 7.4, EndSec: 9.0, Role: "feature_highlight_1", CameraPreset: "asymmetric_right", LockedLayout: true},
			{SceneID: "s05", StartSec: 9.0, EndSec: 10.6, Role: "feature_highlight_2", CameraPreset: "asymmetric_left", LockedLayout: true},
			{SceneID: "s06", StartSec: 10.6, EndSec: 11.8, Role: "value_reinforcement", CameraPreset: "symmetrical_focus", LockedLayout: true},
			{SceneID: "s07", StartSec: 11.8, EndSec: 13.0, Role: "brand_lockup", CameraPreset: "poised_closing", LockedLayout: true},
		},
		Shots: []ShotSpec{
			{ShotID: "s01", StartSec: 0.0, EndSec: 1.8, CameraState: "cover_to_macro", ObjectIDs: []string{"obj-product-hero", "obj-s01-title", "obj-studio-optics"}, TransitionType: "pull_out_handoff", DeterministicSeed: 20270801, SeekSafe: true},
			{ShotID: "s02", StartSec: 1.8, EndSec: 3.8, CameraState: "pull_out_settle", ObjectIDs: []string{"obj-product-hero", "obj-bg-title", "obj-s02-title"}, TransitionType: "anticipation_press", DeterministicSeed: 20270802, SeekSafe: true},
			{ShotID: "s03", StartSec: 3.8, EndSec: 7.4, CameraState: "sculptural_climax", ObjectIDs: []string{"obj-product-hero", "obj-s03-climax", "obj-studio-optics"}, TransitionType: "pulse_push", DeterministicSeed: 20270803, SeekSafe: true},
			{ShotID: "s04", StartSec: 7.4, EndSec: 9.0, CameraState: "asymmetric_right", ObjectIDs: []string{"obj-product-hero", "obj-s04-feature"}, TransitionType: "match_pan", DeterministicSeed: 20270804, SeekSafe: true},
			{ShotID: "s05", StartSec: 9.0, EndSec: 10.6, CameraState: "asymmetric_left", ObjectIDs: []string{"obj-product-hero", "obj-s05-feature"}, TransitionType: "recenter_lift", DeterministicSeed: 20270805, SeekSafe: true},
			{ShotID: "s06", StartSec: 10.6, EndSec: 11.8, CameraState: "symmetrical_focus", ObjectIDs: []string{"obj-product-hero", "obj-s06-feature", "obj-studio-optics"}, TransitionType: "ring_settle", DeterministicSeed: 20270806, SeekSafe: true},
			{ShotID: "s07", StartSec: 11.8, EndSec: 13.0, CameraState: "poised_closing", ObjectIDs: []string{"obj-product-hero", "obj-s07-lockup", "obj-brand-logo"}, TransitionType: "living_glow_hold", DeterministicSeed: 20270807, SeekSafe: true},
		},
		ObjectGraph: []ObjectGraphNode{
			{ObjectID: "obj-product-hero", Kind: "hero", SourceShotID: "s01", TargetShotIDs: []string{"s02", "s03", "s04", "s05", "s06", "s07"}, EditableFields: []string{"productImageUrl", "assetMode"}},
			{ObjectID: "obj-studio-optics", Kind: "vfx", SourceShotID: "s01", TargetShotIDs: []string{"s03", "s06", "s07"}},
			{ObjectID: "obj-bg-title", Kind: "text", SourceShotID: "s02", TargetShotIDs: []string{"s03"}, EditableFields: []string{"productName"}},
			{ObjectID: "obj-s01-title", Kind: "text", SourceShotID: "s01", EditableFields: []string{"productName", "subtitle"}},
			{ObjectID: "obj-s02-title", Kind: "text", SourceShotID: "s02", EditableFields: []string{"launchHeadline", "subtitle"}},
			{ObjectID: "obj-s03-climax", Kind: "text", SourceShotID: "s03", EditableFields: []string{"launchHeadline", "features"}},
			{ObjectID: "obj-s04-feature", Kind: "text", SourceShotID: "s04", EditableFields: []string{"features"}},
			{ObjectID: "obj-s05-feature", Kind: "text", SourceShotID: "s05", EditableFields: []string{"features"}},
			{ObjectID: "obj-s06-feature", Kind: "text", SourceShotID: "s06", EditableFields: []string{"features"}},
			{ObjectID: "obj-s07-lockup", Kind: "text", SourceShotID: "s07", EditableFields: []string{"productName", "launchHeadline", "ctaText"}},
			{ObjectID: "obj-brand-logo", Kind: "logo", SourceShotID: "s07", EditableFields: []string{"brandLogoUrl"}},
		},
		TransitionGraph: []TransitionEdge{
			{FromShotID: "s01", ToShotID: "s02", TransitionType: "camera_pull_back", CarryOverObjectIDs: []string{"obj-product-hero"}, OverlapSec: 0.30},
			{FromShotID: "s02", ToShotID: "s03", TransitionType: "anticipation_compression", CarryOverObjectIDs: []string{"obj-product-hero"}, OverlapSec: 0.32},
			{FromShotID: "s03", ToShotID: "s04", TransitionType: "reassembly_pulse_push", CarryOverObjectIDs: []string{"obj-product-hero", "obj-studio-optics"}, OverlapSec: 0.25},
			{FromShotID: "s04", ToShotID: "s05", TransitionType: "horizontal_match_pan", CarryOverObjectIDs: []string{"obj-product-hero"}, OverlapSec: 0.24},
			{FromShotID: "s05", ToShotID: "s06", TransitionType: "center_reframe", CarryOverObjectIDs: []string{"obj-product-hero"}, OverlapSec: 0.22},
			{FromShotID: "s06", ToShotID: "s07", TransitionType: "ring_settle_lockup", CarryOverObjectIDs: []string{"obj-product-hero"}, OverlapSec: 0.24},
		},
		// Honest silent visual candidate: 4 deterministic event anchors marked PlaceholderKind="silence"
		// (zero synthetic music; preserves future audio cue alignment without weakening existing spec tests).
		AudioPlan: TemplateAudioPlan{
			BGMSlot: TemplateAudioAssetRef{
				AssetID:         "none_silent_visual_candidate",
				Kind:            "bgm",
				Event:           "silent_visual_candidate",
				TimeSec:         0,
				DurationSec:     13,
				VolumeDB:        -60,
				PlaceholderKind: "silence",
				License:         "MIT (silent placeholder)",
				SHA256:          sha256Hex("canvloom:product_launch_v1:silent_visual_placeholder"),
			},
			SFXCues: []TemplateAudioAssetRef{
				{AssetID: "silent_cue_s01_detail", Kind: "sfx", CueID: "s01_detail", Event: "opening_detail_handoff", TimeSec: 1.1, DurationSec: 0.4, VolumeDB: -60, PlaceholderKind: "silence", License: "MIT (silent placeholder)", SHA256: sha256Hex("canvloom:pl:cue:s01")},
				{AssetID: "silent_cue_s03_climax", Kind: "sfx", CueID: "s03_climax", Event: "climax_expand", TimeSec: 3.8, DurationSec: 0.8, VolumeDB: -60, PlaceholderKind: "silence", License: "MIT (silent placeholder)", SHA256: sha256Hex("canvloom:pl:cue:s03")},
				{AssetID: "silent_cue_s03_snap", Kind: "sfx", CueID: "s03_snap", Event: "magnetic_reassembly", TimeSec: 7.2, DurationSec: 0.4, VolumeDB: -60, PlaceholderKind: "silence", License: "MIT (silent placeholder)", SHA256: sha256Hex("canvloom:pl:cue:s03_snap")},
				{AssetID: "silent_cue_s07_lockup", Kind: "sfx", CueID: "s07_lockup", Event: "brand_lockup", TimeSec: 11.8, DurationSec: 0.8, VolumeDB: -60, PlaceholderKind: "silence", License: "MIT (silent placeholder)", SHA256: sha256Hex("canvloom:pl:cue:s07")},
			},
			IsTestFixture:  true,
			DegradedReason: "silent_visual_candidate_pending_licensed_audio",
		},
		AssetManifest: []TemplateAssetEntry{
			{
				AssetID: "product_launch_v1_engine",
				Kind:    "inline_svg_fallback",
				License: "MIT",
				SHA256:  ProductLaunchEngineJSSHA256,
				Note:    "Canvloom original modular product launch engine (SOLIS A1 layered fallback + universal single-image stage)",
			},
		},
		Security: TemplateSecuritySpec{
			StrictCSP:                 true,
			Sandbox:                   "allow-scripts",
			ExternalNetworkForbidden:  true,
			DeterministicSeedRequired: true,
		},
	}
}

func clampTextWithFlag(raw, fallback string, maxRunes int) (val string, truncated bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		s = fallback
	}
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s, false
	}
	runes := []rune(s)
	if maxRunes <= 1 {
		return string(runes[:maxRunes]), true
	}
	return strings.TrimSpace(string(runes[:maxRunes-1])) + "…", true
}

// RenderProductLaunchShowcase deterministically generates Strict-CSP HTML + MotionSpec for
// tpl-product-launch-showcase (0 LLM calls).
func RenderProductLaunchShowcase(params RenderParams) *RenderResult {
	ratio, w, h := normalizeAspectRatio(params.AspectRatio)
	seed := params.Seed
	if seed <= 0 {
		seed = 20270801
	}

	var degraded []string
	fallbackUsed := false

	palette := strings.TrimSpace(params.Palette)
	if palette == "" {
		palette = "daylight_studio"
	} else if palette != "daylight_studio" {
		degraded = append(degraded, fmt.Sprintf("palette %q unsupported; reverted to daylight_studio", palette))
		palette = "daylight_studio"
		fallbackUsed = true
	}

	assetMode := strings.TrimSpace(params.TextSlots["assetMode"])
	if assetMode == "" {
		assetMode = ProductLaunchAssetModeSingleImage
	} else if assetMode != ProductLaunchAssetModeSingleImage && assetMode != ProductLaunchAssetModeLayeredHardware {
		degraded = append(degraded, fmt.Sprintf("assetMode %q invalid; reverted to single_image", assetMode))
		assetMode = ProductLaunchAssetModeSingleImage
		fallbackUsed = true
	}

	// P1-03: Strictly distinguish built-in SOLIS A1 layered demo from real user single_image products.
	// Real user products MUST NEVER silently inherit SOLIS A1 fictional commercial specs (118 dB, 48h, 12ms).
	isLayeredDemo := assetMode == ProductLaunchAssetModeLayeredHardware
	defaultProductName := "NEW PRODUCT"
	defaultHeadline := "新品发布"
	defaultSubtitle := ""
	if isLayeredDemo {
		defaultProductName = "SOLIS A1"
		defaultHeadline = "四层精密声学解构"
		defaultSubtitle = "STUDIO ACOUSTIC EDITION"
	}

	productName, truncName := clampTextWithFlag(params.TextSlots["productName"], defaultProductName, 24)
	if truncName {
		degraded = append(degraded, "productName_truncated_to_24_chars")
		fallbackUsed = true
	}
	launchHeadline, truncHead := clampTextWithFlag(params.TextSlots["launchHeadline"], defaultHeadline, 28)
	if truncHead {
		degraded = append(degraded, "launchHeadline_truncated_to_28_chars")
		fallbackUsed = true
	}
	subtitleRaw, hasSubtitleKey := params.TextSlots["subtitle"]
	subtitleFallback := defaultSubtitle
	if hasSubtitleKey && strings.TrimSpace(subtitleRaw) == "" {
		subtitleFallback = ""
	}
	subtitle, truncSub := clampTextWithFlag(subtitleRaw, subtitleFallback, 48)
	if truncSub {
		degraded = append(degraded, "subtitle_truncated_to_48_chars")
		fallbackUsed = true
	}
	ctaRaw, hasCTAKey := params.TextSlots["ctaText"]
	ctaFallback := "DISCOVER " + productName
	if hasCTAKey && strings.TrimSpace(ctaRaw) == "" {
		ctaFallback = ""
	}
	ctaText, truncCTA := clampTextWithFlag(ctaRaw, ctaFallback, 32)
	if truncCTA {
		degraded = append(degraded, "ctaText_truncated_to_32_chars")
		fallbackUsed = true
	}

	// Structured features (0..3 items). Explicit empty list or omitted features on single_image
	// hides highlights cleanly without empty cards or fictional demo specs.
	features := make([]string, 0, 3)
	if params.Keywords != nil {
		for _, kw := range params.Keywords {
			t := strings.TrimSpace(kw)
			if t == "" {
				continue
			}
			clamped, wasTrunc := clampTextWithFlag(t, "", 28)
			if wasTrunc {
				degraded = append(degraded, "feature_item_truncated_to_28_chars")
				fallbackUsed = true
			}
			features = append(features, clamped)
			if len(features) >= 3 {
				if len(params.Keywords) > 3 {
					degraded = append(degraded, "features_clamped_to_max_3")
					fallbackUsed = true
				}
				break
			}
		}
	} else if rawFeat, ok := params.TextSlots["features"]; ok {
		if strings.TrimSpace(rawFeat) != "" {
			for _, part := range strings.Split(rawFeat, ",") {
				t := strings.TrimSpace(part)
				if t == "" {
					continue
				}
				clamped, wasTrunc := clampTextWithFlag(t, "", 28)
				if wasTrunc {
					degraded = append(degraded, "feature_item_truncated_to_28_chars")
					fallbackUsed = true
				}
				features = append(features, clamped)
				if len(features) >= 3 {
					break
				}
			}
		}
	} else if isLayeredDemo {
		features = []string{"118 dB · 无损母带声场", "48 HRS · 9.4mm 超薄续航", "超低延迟直连 · 全场景声学协同"}
	}

	productImageURL := sanitizeLocalAssetURL(params.AssetSlots["productImageUrl"])
	if strings.TrimSpace(params.AssetSlots["productImageUrl"]) != "" && productImageURL == "" {
		degraded = append(degraded, "productImageUrl_rejected_fallback_used")
		fallbackUsed = true
	}
	if assetMode == ProductLaunchAssetModeSingleImage && productImageURL == "" {
		fallbackUsed = true
	}

	brandLogoURL := sanitizeLocalAssetURL(params.AssetSlots["brandLogoUrl"])
	if brandLogoURL == "" {
		brandLogoURL = sanitizeLocalAssetURL(params.AssetSlots["logoUrl"])
	}

	// Keep local /api/v1/assets/<id>/content URLs strictly inside <img> tags (never inside inline JSON)
	// so AssetManifest static audit and Local Patch replace_asset have a single authoritative binding.
	cfgObj := map[string]any{
		"templateId":      TemplateIDProductLaunchShowcase,
		"aspectRatio":     ratio,
		"seed":            seed,
		"palette":         palette,
		"assetMode":       assetMode,
		"productName":     productName,
		"launchHeadline":  launchHeadline,
		"subtitle":        subtitle,
		"ctaText":         ctaText,
		"features":        features,
		"productImageUrl": "",
		"brandLogoUrl":    "",
	}
	cfgBytes, _ := json.Marshal(cfgObj)
	// Prevent any </script> break-out in inline JSON payload
	safeCfgJSON := strings.ReplaceAll(string(cfgBytes), "</", `<\/`)

	governedImgs := ""
	if productImageURL != "" {
		governedImgs += fmt.Sprintf(`<img id="cv-governed-product" data-cv-obj="obj-product-hero" data-cv-role="hero_subject" src="%s" alt="%s" style="display:none;" />`, escHTML(productImageURL), escHTML(productName))
	} else {
		governedImgs += `<div id="cv-governed-product-fallback" data-cv-obj="obj-product-hero" data-cv-role="hero_subject" style="display:none;"></div>`
	}
	if brandLogoURL != "" {
		governedImgs += fmt.Sprintf(`<img id="cv-governed-logo" data-cv-obj="obj-brand-logo" data-cv-role="logo" src="%s" alt="Brand Logo" style="display:none;" />`, escHTML(brandLogoURL))
	} else {
		governedImgs += `<div id="cv-governed-logo-fallback" data-cv-obj="obj-brand-logo" data-cv-role="logo" style="display:none;"></div>`
	}

	f1Text, f2Text, f3Text := "", "", ""
	if len(features) > 0 {
		f1Text = features[0]
	}
	if len(features) > 1 {
		f2Text = features[1]
	}
	if len(features) > 2 {
		f3Text = features[2]
	}
	climaxInit := launchHeadline
	if isLayeredDemo {
		climaxInit = "四层精密声学解构"
	}

	htmlDoc := fmt.Sprintf(`<!doctype html>
<html lang="zh-CN">
<head>
%s
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0" />
<title>%s</title>
<style>html,body{margin:0;padding:0;width:100vw;height:100vh;overflow:hidden;background:#F2F0EB;color:#141518;}</style>
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script src="/motion/templates/product_launch_v1/engine.js"></script>
</head>
<body>
<div id="cv-governed-assets" aria-hidden="true" style="display:none;">
  %s
  <span data-cv-obj="obj-s01-title" data-cv-role="headline">%s</span>
  <span data-cv-obj="obj-bg-title" data-cv-role="headline">%s</span>
  <span data-cv-obj="obj-s02-title" data-cv-role="headline">%s</span>
  <span data-cv-obj="obj-s03-climax" data-cv-role="headline">%s</span>
  <span data-cv-obj="obj-s04-feature" data-cv-role="body">%s</span>
  <span data-cv-obj="obj-s05-feature" data-cv-role="body">%s</span>
  <span data-cv-obj="obj-s06-feature" data-cv-role="headline">%s</span>
  <span data-cv-obj="obj-s07-lockup" data-cv-role="headline">%s</span>
</div>
<div id="cv-root"></div>
<script>
(function () {
  'use strict';
  var cfg = %s;
  function readSpan(objId) {
    var el = document.querySelector('#cv-governed-assets [data-cv-obj="' + objId + '"]');
    return el && typeof el.textContent === 'string' ? el.textContent.trim() : '';
  }
  var prodEl = document.getElementById('cv-governed-product');
  if (prodEl && prodEl.getAttribute('src')) cfg.productImageUrl = prodEl.getAttribute('src');
  var logoEl = document.getElementById('cv-governed-logo');
  if (logoEl && logoEl.getAttribute('src')) cfg.brandLogoUrl = logoEl.getAttribute('src');
  var s01 = readSpan('obj-s01-title');
  if (s01) cfg.productName = s01;
  var bgT = readSpan('obj-bg-title');
  if (bgT && bgT !== cfg.productName) cfg.bgTitle = bgT;
  var s02 = readSpan('obj-s02-title');
  if (s02) cfg.launchHeadline = s02;
  var s03 = readSpan('obj-s03-climax');
  if (s03) cfg.climaxHeadline = s03;
  // Stage 5-A1: Preserve strict 1:1 positional slot binding (s04->0, s05->1, s06->2).
  // Clearing one slot hides that shot without shifting subsequent features; clearing all 3 hides all 3.
  var f0El = document.querySelector('#cv-governed-assets [data-cv-obj="obj-s04-feature"]');
  var f1El = document.querySelector('#cv-governed-assets [data-cv-obj="obj-s05-feature"]');
  var f2El = document.querySelector('#cv-governed-assets [data-cv-obj="obj-s06-feature"]');
  if (f0El || f1El || f2El) {
    cfg.features = [
      f0El && typeof f0El.textContent === 'string' ? f0El.textContent.trim() : '',
      f1El && typeof f1El.textContent === 'string' ? f1El.textContent.trim() : '',
      f2El && typeof f2El.textContent === 'string' ? f2El.textContent.trim() : ''
    ];
  }
  var s07 = readSpan('obj-s07-lockup');
  if (s07 && s07 !== cfg.productName) cfg.lockupBrand = s07;
  if (window.CanvloomProductLaunchV1 && typeof window.CanvloomProductLaunchV1.mount === 'function') {
    // Delegates deterministic gsap.timeline & CanvloomMotion.registerTimeline(tl, 13) to product_launch_v1/engine.js
    window.CanvloomProductLaunchV1.mount(cfg);
  } else {
    document.documentElement.setAttribute('data-cv-engine-error', 'product_launch_v1_engine_missing');
    window.__canvloomProductLaunchMeta = { engineLoaded: false, engineError: 'product_launch_v1_engine_missing' };
    window.__t8bRuntimeMeta = window.__canvloomProductLaunchMeta;
    throw new Error('CanvloomProductLaunchV1 engine failed to load');
  }
})();
</script>
</body>
</html>`, StrictCSPMetaTag, escHTML(productName), governedImgs, escHTML(productName), escHTML(productName), escHTML(launchHeadline), escHTML(climaxInit), escHTML(f1Text), escHTML(f2Text), escHTML(f3Text), escHTML(productName), safeCfgJSON)

	ts := ProductLaunchShowcaseSpec()
	ms := &spec.MotionSpec{
		SchemaVersion: spec.CurrentSchemaVersion,
		Title:         productName + " · " + launchHeadline,
		Intent: spec.Intent{
			Type:        "product_launch",
			Objective:   "Product launch & feature showcase for " + productName,
			Audience:    "general",
			Constraints: []string{"no_external_network", "strict_csp", "deterministic_seek"},
		},
		Canvas: spec.CanvasSpec{
			Width:    w,
			Height:   h,
			FPS:      30,
			Duration: 13,
		},
		Seed: seed,
		ArtDirection: spec.ArtDirection{
			Concept:        "Sculptural Daylight Industrial Studio product launch showcase supporting layered hardware and universal governed single-image modes",
			Palette:        []string{"#F2F0EB", "#141518", "#D94625", "#D89A54"},
			Typography:     "Clean editorial sans-serif + calibrated monospace telemetry",
			Composition:    "Native 16:9 asymmetric studio / 9:16 three-band poster layout with foreground-over-text depth",
			MotionLanguage: "13.0s 7-shot causal camera and light-sweep narrative",
		},
		Scenes: []spec.Scene{
			{
				ID: "s01", Start: 0.0, End: 1.8, Purpose: "Opening product detail", Visual: "首帧完整产品构图平滑推入材质微距", Camera: "cover_to_macro", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "obj-product-hero", Label: productName, Role: "hero_subject", RenderKind: "hybrid", Lifecycle: [2]float64{0.0, 13.0}, PersistsAcrossScenes: true, EditableProps: []string{"asset", "text"}},
					{ID: "obj-studio-optics", Label: "Studio Optics", Role: "background", RenderKind: "hybrid", Lifecycle: [2]float64{0.0, 13.0}, PersistsAcrossScenes: true},
					{ID: "obj-s01-title", Label: "Opening Title", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{0.0, 1.8}, CopyText: productName, EditableProps: []string{"text"}},
				},
			},
			{
				ID: "s02", Start: 1.8, End: 3.8, Purpose: "Full hero reveal", Visual: "前实后字完整产品揭幕", Camera: "pull_out_settle", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "obj-bg-title", Label: "Background Monument Title", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{1.8, 7.4}, PersistsAcrossScenes: true, CopyText: productName, EditableProps: []string{"text"}},
					{ID: "obj-s02-title", Label: "Launch Headline", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{1.8, 3.8}, CopyText: launchHeadline, EditableProps: []string{"text"}},
				},
			},
			{
				ID: "s03", Start: 3.8, End: 7.4, Purpose: "Core visual climax", Visual: "核心视觉高潮与光影材质展示", Camera: "sculptural_climax", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "obj-s03-climax", Label: "Climax Header", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{3.8, 7.4}, CopyText: launchHeadline, EditableProps: []string{"text"}},
				},
			},
			{
				ID: "s04", Start: 7.4, End: 9.0, Purpose: "Feature highlight 1", Visual: "核心卖点 01", Camera: "asymmetric_right", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "obj-s04-feature", Label: "Feature 01", Role: "body", RenderKind: "html", Lifecycle: [2]float64{7.4, 9.0}, EditableProps: []string{"text"}},
				},
			},
			{
				ID: "s05", Start: 9.0, End: 10.6, Purpose: "Feature highlight 2", Visual: "核心卖点 02", Camera: "asymmetric_left", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "obj-s05-feature", Label: "Feature 02", Role: "body", RenderKind: "html", Lifecycle: [2]float64{9.0, 10.6}, EditableProps: []string{"text"}},
				},
			},
			{
				ID: "s06", Start: 10.6, End: 11.8, Purpose: "Value reinforcement", Visual: "价值强化", Camera: "symmetrical_focus", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "obj-s06-feature", Label: "Value Reinforcement", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{10.6, 11.8}, EditableProps: []string{"text"}},
				},
			},
			{
				ID: "s07", Start: 11.8, End: 13.0, Purpose: "Brand lockup", Visual: "品牌落版与行动引导", Camera: "poised_closing", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "obj-s07-lockup", Label: "Brand Lockup", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{11.8, 13.0}, CopyText: productName, EditableProps: []string{"text"}},
					{ID: "obj-brand-logo", Label: "Brand Logo", Role: "logo", RenderKind: "html", Lifecycle: [2]float64{11.8, 13.0}, EditableProps: []string{"asset"}},
				},
			},
		},
	}

	resolved := map[string]string{
		"productName":     productName,
		"launchHeadline":  launchHeadline,
		"subtitle":        subtitle,
		"ctaText":         ctaText,
		"assetMode":       assetMode,
		"palette":         palette,
		"features":        strings.Join(features, ","),
		"productImageUrl": productImageURL,
		"brandLogoUrl":    brandLogoURL,
	}

	return &RenderResult{
		TemplateID:       TemplateIDProductLaunchShowcase,
		TemplateVer:      ts.Version,
		AspectRatio:      ratio,
		Width:            w,
		Height:           h,
		Seed:             seed,
		StrictCSPEnabled: true,
		Spec:             ms,
		HTML:             htmlDoc,
		HTMLSHA256:       sha256Hex(htmlDoc),
		AudioPlan:        ts.AudioPlan,
		AssetManifest:    ts.AssetManifest,
		ResolvedParams:   resolved,
		DegradedReasons:  degraded,
		FallbackUsed:     fallbackUsed,
	}
}
