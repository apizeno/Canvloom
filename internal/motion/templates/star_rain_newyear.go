package templates

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

// StarRainNewYearSpec returns the authoritative TemplateSpec for the maintainer's
// finished user template `星雨迎新_2027_可编辑模板.html` (`tpl-star-rain-newyear`).
func StarRainNewYearSpec() TemplateSpec {
	return TemplateSpec{
		SchemaVersion: TemplateSchemaVersion,
		TemplateID:    TemplateIDStarRainNewYear,
		Version:       "1.0.0-adapter",
		Title: BilingualText{
			ZH: "星雨迎新 2027（原始成品模板适配版）",
			EN: "Star Rain New Year 2027 (Faithful Adapter)",
		},
		Category: "festival_celebration",
		License:  "MIT",
		Renderer: TemplateRendererSpec{
			Engine:                "legacy-html-canvas-adapter-v1",
			RequiresThreeJS:       false,
			OptionalThreeJS:       false,
			OptionalBlenderAssets: false,
			SupportedAspectRatios: []string{"16:9", "9:16"},
			DefaultFPS:            60,
			DurationRangeSec:      [2]int{4, 60},
			DefaultDurationSec:    16,
		},
		Slots: []TemplateSlot{
			{SlotID: "year", Kind: "text", Required: true, MaxChars: 12, DefaultValue: "2027", SceneIDs: []string{"sr_year"}, EditableProps: []string{"text", "color"}},
			{SlotID: "greeting1", Kind: "text", Required: true, MaxChars: 24, DefaultValue: "新年快乐", SceneIDs: []string{"sr_greeting1"}, EditableProps: []string{"text", "color"}},
			{SlotID: "greeting2", Kind: "text", Required: true, MaxChars: 24, DefaultValue: "岁岁安康", SceneIDs: []string{"sr_greeting2"}, EditableProps: []string{"text", "color"}},
			{SlotID: "greeting3", Kind: "text", Required: true, MaxChars: 24, DefaultValue: "事事顺意", SceneIDs: []string{"sr_greeting3"}, EditableProps: []string{"text", "color"}},
			{SlotID: "rainColor", Kind: "text", Required: false, MaxChars: 16, DefaultValue: "#d83d91", SceneIDs: []string{"sr_countdown", "sr_year", "sr_greeting1", "sr_greeting2", "sr_greeting3"}, EditableProps: []string{"color"}},
			{SlotID: "textColor", Kind: "text", Required: false, MaxChars: 16, DefaultValue: "#f8d8a5", SceneIDs: []string{"sr_countdown", "sr_year", "sr_greeting1", "sr_greeting2", "sr_greeting3"}, EditableProps: []string{"color"}},
			{SlotID: "duration", Kind: "text", Required: false, MaxChars: 8, DefaultValue: "16.05", SceneIDs: []string{"sr_greeting3"}, EditableProps: []string{"timing"}},
			{SlotID: "fps", Kind: "text", Required: false, MaxChars: 6, DefaultValue: "60", SceneIDs: []string{"sr_countdown"}, EditableProps: []string{"timing"}},
			{SlotID: "audioAsset", Kind: "text", Required: false, MaxChars: 128, DefaultValue: "", SceneIDs: []string{"sr_countdown"}, EditableProps: []string{"audio"}},
			{SlotID: "seed", Kind: "seed", Required: false, DefaultValue: "20270101"},
		},
		StyleTokens: TemplateStyleTokens{
			PalettePresets:      []string{"star_rain_pink_gold"},
			SafeAreaMarginRatio: 0.05,
			MinContrastRatio:    4.5,
		},
		Scenes: []TemplateSceneDecl{
			{SceneID: "sr_countdown", StartSec: 0.0, EndSec: 3.0, Role: "midnight_digital_countdown", CameraPreset: "static_stage", LockedLayout: true},
			{SceneID: "sr_year", StartSec: 3.0, EndSec: 5.2, Role: "particle_year_2027", CameraPreset: "static_stage", LockedLayout: true},
			{SceneID: "sr_greeting1", StartSec: 5.2, EndSec: 8.0, Role: "particle_greeting_1", CameraPreset: "static_stage", LockedLayout: true},
			{SceneID: "sr_greeting2", StartSec: 8.0, EndSec: 10.7, Role: "particle_greeting_2", CameraPreset: "static_stage", LockedLayout: true},
			{SceneID: "sr_greeting3", StartSec: 10.7, EndSec: 16.05, Role: "particle_greeting_3", CameraPreset: "static_stage", LockedLayout: true},
		},
		AudioPlan: TemplateAudioPlan{
			TargetLUFS: -14.0,
			BGMSlot: TemplateAudioAssetRef{
				AssetID:         "builtin:user_templates/star_rain_newyear/bgm.wav",
				Kind:            "bgm",
				Event:           "piano_chord_start",
				TimeSec:         0.0,
				DurationSec:     16.05,
				FadeInSec:       0.12,
				FadeOutSec:      1.05,
				VolumeDB:        -4,
				LoudnessLUFS:    -14.0,
				PlaceholderKind: "licensed_asset",
				License:         "MIT",
				SHA256:          "308de20455af1f4c5d9b3005df66c33de3af3b84a4b429213b860b6d8c26a579",
			},
			SFXCues: []TemplateAudioAssetRef{
				{AssetID: "builtin:user_templates/star_rain_newyear/countdown.wav", Kind: "sfx", CueID: "sr_countdown_ticks", Event: "countdown_ticks", TimeSec: 0.0, DurationSec: 3.0, VolumeDB: -6, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "eb374c8dc44a2802220fdaf6f437d0ba6012105baeb768a7e33c07d841683c79"},
				{AssetID: "builtin:user_templates/star_rain_newyear/particle_air.wav", Kind: "sfx", CueID: "sr_year_particles_form", Event: "year_particles_form", TimeSec: 3.0, DurationSec: 1.4, VolumeDB: -8, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "d0f89403eacc9b22b55b8b842298d76c5412d7ce7a86a16de8ca49f6f53be7fc"},
				{AssetID: "builtin:user_templates/star_rain_newyear/particle_air.wav", Kind: "sfx", CueID: "sr_greeting1_form", Event: "greeting1_form", TimeSec: 5.2, DurationSec: 1.4, VolumeDB: -8, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "d0f89403eacc9b22b55b8b842298d76c5412d7ce7a86a16de8ca49f6f53be7fc"},
				{AssetID: "builtin:user_templates/star_rain_newyear/particle_air.wav", Kind: "sfx", CueID: "sr_greeting2_form", Event: "greeting2_form", TimeSec: 8.0, DurationSec: 1.4, VolumeDB: -8, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "d0f89403eacc9b22b55b8b842298d76c5412d7ce7a86a16de8ca49f6f53be7fc"},
				{AssetID: "builtin:user_templates/star_rain_newyear/particle_air.wav", Kind: "sfx", CueID: "sr_greeting3_form", Event: "greeting3_form", TimeSec: 10.7, DurationSec: 1.4, VolumeDB: -8, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "d0f89403eacc9b22b55b8b842298d76c5412d7ce7a86a16de8ca49f6f53be7fc"},
				{AssetID: "builtin:user_templates/star_rain_newyear/midnight_chime.wav", Kind: "sfx", CueID: "sr_midnight_chime", Event: "midnight_chime", TimeSec: 12.8, DurationSec: 2.4, VolumeDB: -5, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "5adc1c38b83278a8cb46a9531376fa178e6a296672518325a3e68f49b5ba37a4"},
			},
			IsTestFixture: false,
		},
		AssetManifest: []TemplateAssetEntry{
			{
				AssetID: "tpl-star-rain-newyear-adapter-js",
				Kind:    "legacy_html_adapter",
				License: "MIT",
				SHA256:  sha256Hex("tpl-star-rain-newyear:adapter:v1.0.0"),
				Note:    "Faithful adapter of 星雨迎新_2027_可编辑模板.html; uses system Noto Serif CJK SC / monospace",
			},
			{
				AssetID: "builtin:user_templates/star_rain_newyear/bgm.wav",
				Kind:    "licensed_audio",
				License: "MIT",
				SHA256:  "308de20455af1f4c5d9b3005df66c33de3af3b84a4b429213b860b6d8c26a579",
				Note:    "Canvloom original MIT acoustic piano & strings score (16.05s, 48kHz stereo WAV; scripts/generate_user_template_audio.py)",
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

// RenderStarRainNewYear deterministically renders `tpl-star-rain-newyear` preserving the
// original 16.05s rhythm, pink code rain, light-gold particle text, and interactive controls.
func RenderStarRainNewYear(p RenderParams) *RenderResult {
	tpl := StarRainNewYearSpec()
	ratio, w, h := normalizeAspectRatio(p.AspectRatio)
	seed := p.Seed
	if seed <= 0 {
		seed = 20270101
	}

	year := clampText(p.TextSlots["year"], "2027", 12)
	g1 := clampText(p.TextSlots["greeting1"], "新年快乐", 24)
	g2 := clampText(p.TextSlots["greeting2"], "岁岁安康", 24)
	g3 := clampText(p.TextSlots["greeting3"], "事事顺意", 24)
	rainColor := clampText(p.TextSlots["rainColor"], "#d83d91", 16)
	textColor := clampText(p.TextSlots["textColor"], "#f8d8a5", 16)
	duration := parseBoundedFloat(p.TextSlots["duration"], 16.05, 4.0, 60.0)
	fps := int(parseBoundedFloat(p.TextSlots["fps"], 60, 24, 120))
	audioAsset := sanitizeLocalAudioPath(p.TextSlots["audioAsset"])
	if audioAsset == "" {
		audioAsset = "/motion/audio/user_templates/star_rain_newyear/bgm.wav"
	}

	cfgObj := map[string]any{
		"width":      w,
		"height":     h,
		"seed":       seed,
		"year":       year,
		"greeting1":  g1,
		"greeting2":  g2,
		"greeting3":  g3,
		"rainColor":  rainColor,
		"textColor":  textColor,
		"duration":   duration,
		"fps":        fps,
		"audioAsset": audioAsset,
	}
	cfgJSON, _ := json.Marshal(cfgObj)

	htmlDoc := fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN" data-cv-design-width="%d" data-cv-design-height="%d" data-cv-template-id="%s" data-cv-template-version="%s">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0" />
%s
<title>星雨迎新 %s</title>
<style>
  * { box-sizing: border-box; margin: 0; padding: 0; }
  html, body { width: %dpx; height: %dpx; overflow: hidden; background: #05020a; font-family: system-ui, sans-serif; }
  #stage { position: relative; width: %dpx; height: %dpx; overflow: hidden; background: #05020a; }
  #cv-canvas { position: absolute; inset: 0; width: 100%%; height: 100%%; display: block; }
  .cv-probe-layer { position: absolute; inset: 0; pointer-events: none; }
  .cv-probe-obj { position: absolute; }
</style>
</head>
<body>
<div id="stage" data-cv-stage="true" data-cv-scene="sr_countdown">
  <canvas id="cv-canvas" width="%d" height="%d"></canvas>
  <audio id="cv-star-rain-audio" preload="metadata"></audio>
  <div class="cv-probe-layer">
    <div id="star_rain_stage" class="cv-probe-obj" data-cv-obj="star_rain_stage" style="left:0;top:0;width:%dpx;height:%dpx;"></div>
    <div id="obj-opening-title" class="cv-probe-obj" data-cv-obj="obj-opening-title" style="left:48px;top:24px;width:480px;height:48px;opacity:0.01;">星雨迎新 %s</div>
    <div id="obj-code-rain" class="cv-probe-obj" data-cv-obj="obj-code-rain" style="left:0;top:0;width:%dpx;height:%dpx;"></div>
    <div id="obj-countdown" class="cv-probe-obj" data-cv-obj="obj-countdown" style="left:20%%;top:40%%;width:60%%;height:20%%;"></div>
    <div id="obj-year-particles" class="cv-probe-obj" data-cv-obj="obj-year-particles" style="left:20%%;top:35%%;width:60%%;height:30%%;"></div>
    <div id="obj-greeting-1" class="cv-probe-obj" data-cv-obj="obj-greeting-1" style="left:15%%;top:35%%;width:70%%;height:30%%;"></div>
    <div id="obj-greeting-2" class="cv-probe-obj" data-cv-obj="obj-greeting-2" style="left:15%%;top:35%%;width:70%%;height:30%%;"></div>
    <div id="obj-greeting-3" class="cv-probe-obj" data-cv-obj="obj-greeting-3" style="left:15%%;top:35%%;width:70%%;height:30%%;"></div>
    <div id="obj-starlight-horizon" class="cv-probe-obj" data-cv-obj="obj-starlight-horizon" style="left:0;top:75%%;width:100%%;height:25%%;"></div>
  </div>
</div>
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script src="/motion/templates/star_rain_newyear/adapter.js"></script>
<script>
(function () {
  var cfg = %s;
  var inst = (window.CanvloomStarRainAdapter && typeof window.CanvloomStarRainAdapter.createInstance === 'function')
    ? window.CanvloomStarRainAdapter.createInstance(document.getElementById('cv-canvas'), cfg)
    : null;
  if (window.gsap && inst) {
    var playhead = { t: 0 };
    var dur = Number(cfg.duration) || 16.05;
    var tl = window.gsap.timeline({ paused: true });
    tl.to(playhead, {
      t: dur,
      duration: dur,
      ease: 'none',
      onUpdate: function () { inst.seek(playhead.t); }
    }, 0);
    window.__canvloomTimeline = tl;
    if (window.CanvloomMotion && typeof window.CanvloomMotion.registerTimeline === 'function') {
      window.CanvloomMotion.registerTimeline(tl, dur);
    }
  }
})();
</script>
</body>
</html>`,
		w, h, tpl.TemplateID, tpl.Version,
		StrictCSPMetaTag,
		escHTML(year),
		w, h, w, h, w, h,
		w, h,
		escHTML(year),
		w, h,
		string(cfgJSON),
	)

	ms := &spec.MotionSpec{
		SchemaVersion: spec.CurrentSchemaVersion,
		Title:         "星雨迎新 " + year,
		Intent: spec.Intent{
			Type:        "festival_celebration",
			Objective:   fmt.Sprintf("星雨迎新 %s 原始成品模板：%s / %s / %s", year, g1, g2, g3),
			Audience:    "general",
			Constraints: []string{"no_external_network", "strict_csp", "deterministic_seek"},
		},
		Canvas: spec.CanvasSpec{Width: w, Height: h, FPS: fps, Duration: int(math.Ceil(duration))},
		Seed:   seed,
		ArtDirection: spec.ArtDirection{
			Concept:        "Faithful Canvloom adapter of 星雨迎新_2027_可编辑模板.html preserving original pink code rain, midnight countdown, light-gold particle text & starlight horizon",
			Palette:        []string{"#240d2d", "#05020a", rainColor, textColor},
			Typography:     "Monospace countdown + Noto Serif CJK SC particle text",
			Composition:    "Centered stage with radial plum backdrop and bottom starlight horizon",
			MotionLanguage: "Original 16.05s 5-stage particle morph timeline",
		},
		Scenes: []spec.Scene{
			{
				ID: "sr_countdown", Start: 0.0, End: EndSecOrFallback(3.0, duration), Purpose: "Midnight digital countdown 23:59:57 to 00:00:00", Visual: "粉色代码雨与浅金色午夜倒计时", Camera: "static_stage", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "star_rain_stage", Label: "Star Rain Stage", Role: "hero_subject", RenderKind: "hybrid", Lifecycle: [2]float64{0.0, duration}, PersistsAcrossScenes: true, EditableProps: []string{"text", "color"}},
					{ID: "obj-opening-title", Label: "Opening Title", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{0.0, EndSecOrFallback(3.0, duration)}, CopyText: "星雨迎新 " + year, EditableProps: []string{"text"}},
					{ID: "obj-code-rain", Label: "Pink Code Rain", Role: "background", RenderKind: "hybrid", Lifecycle: [2]float64{0.0, duration}, PersistsAcrossScenes: true, EditableProps: []string{"color"}},
					{ID: "obj-countdown", Label: "Midnight Countdown", Role: "headline", RenderKind: "hybrid", Lifecycle: [2]float64{0.0, EndSecOrFallback(3.0, duration)}, CopyText: "23:59:57", EditableProps: []string{"color"}},
					{ID: "obj-starlight-horizon", Label: "Starlight Horizon", Role: "decoration", RenderKind: "hybrid", Lifecycle: [2]float64{0.0, duration}, PersistsAcrossScenes: true, EditableProps: []string{"color"}},
				},
			},
		},
	}
	if duration > 3.0 {
		ms.Scenes = append(ms.Scenes,
			spec.Scene{
				ID: "sr_year", Start: 3.0, End: EndSecOrFallback(5.2, duration), Purpose: "Particle year", Visual: "粒子汇聚年份", Camera: "static_stage", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "obj-year-particles", Label: "Year Particles", Role: "headline", RenderKind: "hybrid", Lifecycle: [2]float64{3.0, EndSecOrFallback(5.2, duration)}, CopyText: year, EditableProps: []string{"text", "color"}},
				},
			},
		)
	}
	if duration > 5.2 {
		ms.Scenes = append(ms.Scenes,
			spec.Scene{
				ID: "sr_greeting1", Start: 5.2, End: EndSecOrFallback(8.0, duration), Purpose: "Particle greeting 1", Visual: "粒子祝福语 1", Camera: "static_stage", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "obj-greeting-1", Label: "Greeting 1", Role: "headline", RenderKind: "hybrid", Lifecycle: [2]float64{5.2, EndSecOrFallback(8.0, duration)}, CopyText: g1, EditableProps: []string{"text", "color"}},
				},
			},
		)
	}
	if duration > 8.0 {
		ms.Scenes = append(ms.Scenes,
			spec.Scene{
				ID: "sr_greeting2", Start: 8.0, End: EndSecOrFallback(10.7, duration), Purpose: "Particle greeting 2", Visual: "粒子祝福语 2", Camera: "static_stage", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "obj-greeting-2", Label: "Greeting 2", Role: "headline", RenderKind: "hybrid", Lifecycle: [2]float64{8.0, EndSecOrFallback(10.7, duration)}, CopyText: g2, EditableProps: []string{"text", "color"}},
				},
			},
		)
	}
	if duration > 10.7 {
		ms.Scenes = append(ms.Scenes,
			spec.Scene{
				ID: "sr_greeting3", Start: 10.7, End: duration, Purpose: "Particle greeting 3", Visual: "粒子祝福语 3", Camera: "static_stage", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "obj-greeting-3", Label: "Greeting 3", Role: "headline", RenderKind: "hybrid", Lifecycle: [2]float64{10.7, duration}, CopyText: g3, EditableProps: []string{"text", "color"}},
				},
			},
		)
	}

	resolved := map[string]string{
		"year":       year,
		"greeting1":  g1,
		"greeting2":  g2,
		"greeting3":  g3,
		"rainColor":  rainColor,
		"textColor":  textColor,
		"duration":   fmt.Sprintf("%.2f", duration),
		"fps":        strconv.Itoa(fps),
		"audioAsset": audioAsset,
	}

	return &RenderResult{
		TemplateID:       tpl.TemplateID,
		TemplateVer:      tpl.Version,
		AspectRatio:      ratio,
		Width:            w,
		Height:           h,
		Seed:             seed,
		StrictCSPEnabled: true,
		HTML:             htmlDoc,
		HTMLSHA256:       sha256Hex(htmlDoc),
		Spec:             ms,
		FallbackUsed:     false,
		AudioPlan:        tpl.AudioPlan,
		AssetManifest:    tpl.AssetManifest,
		ResolvedParams:   resolved,
	}
}

func EndSecOrFallback(target, total float64) float64 {
	if target > total {
		return total
	}
	return target
}

func sanitizeLocalAudioPath(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	low := strings.ToLower(s)
	if strings.HasPrefix(low, "/api/v1/assets/") || strings.HasPrefix(low, "/motion/audio/") {
		return s
	}
	return ""
}
