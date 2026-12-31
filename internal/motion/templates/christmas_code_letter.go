package templates

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

// ChristmasCodeLetterSpec returns the authoritative TemplateSpec for the maintainer's
// finished user template `Christmas.html` (`tpl-christmas-code-letter`).
// NOTE on license hygiene: embedded Base64 OTF (`URW++ Z003-MediumItalic`) and embedded Base64 MP3
// (`Lavf61.7.103`) are marked `license_unknown` and strictly excluded from public Git.
func ChristmasCodeLetterSpec() TemplateSpec {
	return TemplateSpec{
		SchemaVersion: TemplateSchemaVersion,
		TemplateID:    TemplateIDChristmasCodeLetter,
		Version:       "1.0.0-adapter",
		Title: BilingualText{
			ZH: "圣诞代码信笺（原始成品模板适配版）",
			EN: "Christmas Code Letter (Faithful Adapter)",
		},
		Category: "holiday_greeting_card",
		License:  "MIT",
		Renderer: TemplateRendererSpec{
			Engine:                "legacy-html-canvas-adapter-v1",
			RequiresThreeJS:       false,
			OptionalThreeJS:       false,
			OptionalBlenderAssets: false,
			SupportedAspectRatios: []string{"16:9", "9:16"},
			DefaultFPS:            24,
			DurationRangeSec:      [2]int{15, 30},
			DefaultDurationSec:    22,
		},
		Slots: []TemplateSlot{
			{SlotID: "recipient", Kind: "text", Required: true, MaxChars: 24, DefaultValue: "my dear", SceneIDs: []string{"xmas_envelope", "xmas_tree_letter"}, EditableProps: []string{"text", "color"}},
			{SlotID: "codeLines", Kind: "text", Required: false, MaxChars: 600, DefaultValue: `const to = "my dear";|let star = sky.drop();|water.ripple(star);|// No tree bought this year.|let tree = grow(star,|  ["pink", "white"]);|tree.lightUp("♡");|wish("Happy holidays!");|meet("old friends", more);|reply(|  "work emails", less);|gift.open();`, SceneIDs: []string{"xmas_star_ripple", "xmas_tree_letter"}, EditableProps: []string{"text"}},
			{SlotID: "greetingLines", Kind: "text", Required: false, MaxChars: 240, DefaultValue: "今年没买圣诞树，|给你写了一棵。|祝你假期愉快，|多见几个老朋友，|少回几封|工作邮件。", SceneIDs: []string{"xmas_tree_letter", "xmas_gift_finale"}, EditableProps: []string{"text"}},
			{SlotID: "particleColor", Kind: "text", Required: false, MaxChars: 16, DefaultValue: "#ff93bf", SceneIDs: []string{"xmas_star_ripple", "xmas_tree_letter", "xmas_gift_finale"}, EditableProps: []string{"color"}},
			{SlotID: "backgroundColor", Kind: "text", Required: false, MaxChars: 16, DefaultValue: "#100d20", SceneIDs: []string{"xmas_envelope", "xmas_star_ripple", "xmas_tree_letter", "xmas_gift_finale"}, EditableProps: []string{"color"}},
			{SlotID: "heartColor", Kind: "text", Required: false, MaxChars: 16, DefaultValue: "#ff488f", SceneIDs: []string{"xmas_tree_letter", "xmas_gift_finale"}, EditableProps: []string{"color"}},
			{SlotID: "audioAsset", Kind: "text", Required: false, MaxChars: 128, DefaultValue: "", SceneIDs: []string{"xmas_envelope"}, EditableProps: []string{"audio"}},
			{SlotID: "replayEnabled", Kind: "text", Required: false, MaxChars: 8, DefaultValue: "true", SceneIDs: []string{"xmas_gift_finale"}, EditableProps: []string{"visibility"}},
			{SlotID: "seed", Kind: "seed", Required: false, DefaultValue: "777"},
		},
		StyleTokens: TemplateStyleTokens{
			PalettePresets:      []string{"christmas_pink_night"},
			SafeAreaMarginRatio: 0.05,
			MinContrastRatio:    4.5,
		},
		Scenes: []TemplateSceneDecl{
			{SceneID: "xmas_envelope", StartSec: 0.0, EndSec: 0.5, Role: "interactive_envelope_cover", CameraPreset: "static_stage", LockedLayout: true},
			{SceneID: "xmas_star_ripple", StartSec: 0.5, EndSec: 3.55, Role: "star_drop_and_water_ripples", CameraPreset: "static_stage", LockedLayout: true},
			{SceneID: "xmas_tree_letter", StartSec: 3.55, EndSec: 15.3, Role: "spiral_tree_heart_code_and_letter", CameraPreset: "static_stage", LockedLayout: true},
			{SceneID: "xmas_gift_finale", StartSec: 15.3, EndSec: 22.0, Role: "gift_open_and_merry_christmas_particles", CameraPreset: "static_stage", LockedLayout: true},
		},
		AudioPlan: TemplateAudioPlan{
			TargetLUFS: -14.0,
			BGMSlot: TemplateAudioAssetRef{
				AssetID:         "builtin:user_templates/christmas_code_letter/bgm.wav",
				Kind:            "bgm",
				Event:           "gentle_piano_intro",
				TimeSec:         0.0,
				DurationSec:     22.0,
				FadeInSec:       0.15,
				FadeOutSec:      1.0,
				VolumeDB:        -4,
				LoudnessLUFS:    -14.0,
				PlaceholderKind: "licensed_asset",
				License:         "MIT",
				SHA256:          "3184dbbec2bf94deb1e4a319780de0a86b022486dfc1f0af03c5b9390bc0d363",
			},
			SFXCues: []TemplateAudioAssetRef{
				{AssetID: "builtin:user_templates/christmas_code_letter/star_drop.wav", Kind: "sfx", CueID: "xm_star_drop", Event: "star_drop_impact", TimeSec: 2.0, DurationSec: 1.4, VolumeDB: -6, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "5bcd2fae5b5e65f94e2d196a4ca69896655f15e3831ef15e07ece8f7c2cb5aac"},
				{AssetID: "builtin:user_templates/christmas_code_letter/ripple.wav", Kind: "sfx", CueID: "xm_water_ripple", Event: "water_ripple", TimeSec: 2.05, DurationSec: 1.6, VolumeDB: -6, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "f428ee94de273e1b5282cda8c2d982fff3e986ba40b0ff586b69938272c30b4f"},
				{AssetID: "builtin:user_templates/christmas_code_letter/gift_open.wav", Kind: "sfx", CueID: "xm_gift_appear", Event: "gift_appear", TimeSec: 15.3, DurationSec: 1.8, VolumeDB: -8, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "eb63fe12b5580641c2cdc7ec110fef67723e79406d8de5390861dc0bfb003c10"},
				{AssetID: "builtin:user_templates/christmas_code_letter/gift_open.wav", Kind: "sfx", CueID: "xm_gift_open", Event: "gift_open", TimeSec: 17.0, DurationSec: 1.8, VolumeDB: -5, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "eb63fe12b5580641c2cdc7ec110fef67723e79406d8de5390861dc0bfb003c10"},
				{AssetID: "builtin:user_templates/christmas_code_letter/gift_open.wav", Kind: "sfx", CueID: "xm_merry_christmas", Event: "merry_christmas_particles", TimeSec: 19.1, DurationSec: 1.8, VolumeDB: -6, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "eb63fe12b5580641c2cdc7ec110fef67723e79406d8de5390861dc0bfb003c10"},
			},
			IsTestFixture: false,
		},
		AssetManifest: []TemplateAssetEntry{
			{
				AssetID: "tpl-christmas-code-letter-adapter-js",
				Kind:    "legacy_html_adapter",
				License: "MIT",
				SHA256:  sha256Hex("tpl-christmas-code-letter:adapter:v1.0.0"),
				Note:    "Faithful adapter of Christmas.html; embedded Base64 OTF (URW++ Z003-MediumItalic) remains license_unknown and excluded; original license_unknown MP3 replaced by Canvloom MIT audio",
			},
			{
				AssetID: "builtin:user_templates/christmas_code_letter/bgm.wav",
				Kind:    "licensed_audio",
				License: "MIT",
				SHA256:  "3184dbbec2bf94deb1e4a319780de0a86b022486dfc1f0af03c5b9390bc0d363",
				Note:    "Canvloom original MIT gentle piano, sleigh bells & warm strings score (22.0s, 48kHz stereo WAV; scripts/generate_user_template_audio.py)",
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

// RenderChristmasCodeLetter deterministically renders `tpl-christmas-code-letter` preserving the
// original interactive card open, code typing, starlight drop, water ripples, 7200-particle tree,
// glowing heart, letter, gift box, and Merry Christmas particle finale (with license_unknown assets excluded).
func RenderChristmasCodeLetter(p RenderParams) *RenderResult {
	tpl := ChristmasCodeLetterSpec()
	ratio, w, h := normalizeAspectRatio(p.AspectRatio)
	seed := p.Seed
	if seed <= 0 {
		seed = 777
	}

	recipient := clampText(p.TextSlots["recipient"], "my dear", 24)
	particleColor := clampText(p.TextSlots["particleColor"], "#ff93bf", 16)
	backgroundColor := clampText(p.TextSlots["backgroundColor"], "#100d20", 16)
	heartColor := clampText(p.TextSlots["heartColor"], "#ff488f", 16)
	audioAsset := sanitizeLocalAudioPath(p.TextSlots["audioAsset"])
	if audioAsset == "" {
		audioAsset = "/motion/audio/user_templates/christmas_code_letter/bgm.wav"
	}
	replayEnabled := parseBoolDefault(p.TextSlots["replayEnabled"], true)

	defaultCodeLines := []string{
		`const to = "my dear";`,
		`let star = sky.drop();`,
		`water.ripple(star);`,
		`// No tree bought this year.`,
		`let tree = grow(star,`,
		`  ["pink", "white"]);`,
		`tree.lightUp("♡");`,
		`wish("Happy holidays!");`,
		`meet("old friends", more);`,
		`reply(`,
		`  "work emails", less);`,
		`gift.open();`,
	}
	codeLines := splitPipeLines(p.TextSlots["codeLines"], defaultCodeLines, 14)

	defaultGreetingLines := []string{
		"今年没买圣诞树，",
		"给你写了一棵。",
		"祝你假期愉快，",
		"多见几个老朋友，",
		"少回几封",
		"工作邮件。",
	}
	greetingLines := splitPipeLines(p.TextSlots["greetingLines"], defaultGreetingLines, 8)

	cfgObj := map[string]any{
		"width":           w,
		"height":          h,
		"seed":            seed,
		"recipient":       recipient,
		"codeLines":       codeLines,
		"greetingLines":   greetingLines,
		"particleColor":   particleColor,
		"backgroundColor": backgroundColor,
		"heartColor":      heartColor,
		"audioAsset":      audioAsset,
		"replayEnabled":   replayEnabled,
		"autoOpenOnSeek":  true,
	}
	cfgJSON, _ := json.Marshal(cfgObj)

	htmlDoc := fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN" data-cv-design-width="%d" data-cv-design-height="%d" data-cv-template-id="%s" data-cv-template-version="%s">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0" />
%s
<title>%s · Merry Christmas</title>
<style>
  * { box-sizing: border-box; margin: 0; padding: 0; }
  html, body { width: %dpx; height: %dpx; overflow: hidden; background: %s; color: #ffe2ee; font-family: sans-serif; }
  #stage { position: relative; width: %dpx; height: %dpx; overflow: hidden; background: %s; }
  #cv-canvas { position: absolute; inset: 0; width: 100%%; height: 100%%; display: block; }
  .cv-btn { position: absolute; background: #391f38bc; border: 1px solid #ffb4cd66; color: #ffe2ee; border-radius: 40px; cursor: pointer; padding: 10px 18px; font: 14px sans-serif; letter-spacing: 2px; z-index: 5; }
  .cv-btn:hover { background: #773857; }
  #start { top: 62%%; left: 50%%; transform: translateX(-50%%); padding: 13px 27px; white-space: nowrap; }
  #sound { right: 18px; bottom: 18px; }
  #again { left: 18px; bottom: 18px; }
  .cv-probe-layer { position: absolute; inset: 0; pointer-events: none; }
  .cv-probe-obj { position: absolute; }
</style>
</head>
<body>
<div id="stage" data-cv-stage="true" data-cv-scene="xmas_envelope">
  <canvas id="cv-canvas" width="%d" height="%d"></canvas>
  <button id="start" class="cv-btn">拆开贺卡 ♡</button>
  <button id="sound" class="cv-btn">♫ 开</button>
  <button id="again" class="cv-btn" hidden>↻ 重播</button>
  <audio id="cv-christmas-audio" preload="metadata"></audio>
  <div class="cv-probe-layer">
    <div id="christmas_stage" class="cv-probe-obj" data-cv-obj="christmas_stage" style="left:0;top:0;width:%dpx;height:%dpx;"></div>
    <div id="obj-opening-title" class="cv-probe-obj" data-cv-obj="obj-opening-title" style="left:48px;top:24px;width:480px;height:48px;opacity:0.01;">%s · Merry Christmas</div>
    <div id="obj-envelope" class="cv-probe-obj" data-cv-obj="obj-envelope" style="left:30%%;top:20%%;width:40%%;height:40%%;"></div>
    <div id="obj-code-lines" class="cv-probe-obj" data-cv-obj="obj-code-lines" style="left:4%%;top:20%%;width:36%%;height:60%%;"></div>
    <div id="obj-star-drop" class="cv-probe-obj" data-cv-obj="obj-star-drop" style="left:40%%;top:0;width:20%%;height:75%%;"></div>
    <div id="obj-water-ripple" class="cv-probe-obj" data-cv-obj="obj-water-ripple" style="left:25%%;top:65%%;width:50%%;height:20%%;"></div>
    <div id="obj-tree-particles" class="cv-probe-obj" data-cv-obj="obj-tree-particles" style="left:30%%;top:15%%;width:40%%;height:65%%;"></div>
    <div id="obj-heart" class="cv-probe-obj" data-cv-obj="obj-heart" style="left:44%%;top:10%%;width:12%%;height:14%%;"></div>
    <div id="obj-letter" class="cv-probe-obj" data-cv-obj="obj-letter" style="left:64%%;top:22%%;width:32%%;height:56%%;"></div>
    <div id="obj-gift" class="cv-probe-obj" data-cv-obj="obj-gift" style="left:44%%;top:62%%;width:12%%;height:18%%;"></div>
    <div id="obj-merry-christmas" class="cv-probe-obj" data-cv-obj="obj-merry-christmas" style="left:20%%;top:78%%;width:60%%;height:18%%;"></div>
  </div>
</div>
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script src="/motion/templates/christmas_code_letter/adapter.js"></script>
<script>
(function () {
  var cfg = %s;
  var inst = (window.CanvloomChristmasAdapter && typeof window.CanvloomChristmasAdapter.createInstance === 'function')
    ? window.CanvloomChristmasAdapter.createInstance(document.getElementById('cv-canvas'), cfg)
    : null;
  if (window.gsap && inst) {
    var playhead = { t: 0 };
    var tl = window.gsap.timeline({ paused: true });
    tl.to(playhead, {
      t: 22.0,
      duration: 22.0,
      ease: 'none',
      onUpdate: function () { inst.seek(playhead.t); }
    }, 0);
    window.__canvloomTimeline = tl;
    if (window.CanvloomMotion && typeof window.CanvloomMotion.registerTimeline === 'function') {
      window.CanvloomMotion.registerTimeline(tl, 22.0);
    }
  }
})();
</script>
</body>
</html>`,
		w, h, tpl.TemplateID, tpl.Version,
		StrictCSPMetaTag,
		escHTML(recipient),
		w, h, escHTML(backgroundColor),
		w, h, escHTML(backgroundColor),
		w, h,
		w, h,
		escHTML(recipient),
		string(cfgJSON),
	)

	ms := &spec.MotionSpec{
		SchemaVersion: spec.CurrentSchemaVersion,
		Title:         recipient + " · Merry Christmas",
		Intent: spec.Intent{
			Type:        "holiday_greeting_card",
			Objective:   fmt.Sprintf("圣诞代码信笺原始成品模板：致 %s", recipient),
			Audience:    "personal",
			Constraints: []string{"no_external_network", "strict_csp", "deterministic_seek"},
		},
		Canvas: spec.CanvasSpec{Width: w, Height: h, FPS: 24, Duration: 22},
		Seed:   seed,
		ArtDirection: spec.ArtDirection{
			Concept:        "Faithful Canvloom adapter of Christmas.html preserving interactive envelope open, line-by-line code typing, starlight drop, water ripples, reflection, 7200-particle tree, glowing heart, gift box, and Merry Christmas particle finale",
			Palette:        []string{backgroundColor, "#632647", particleColor, heartColor, "#fff7fa"},
			Typography:     "Monospace code + Songti SC letter + script serif fallback (license_unknown Base64 OTF excluded)",
			Composition:    "Centered spiral tree with water reflection, left code block, right greeting letter",
			MotionLanguage: "Original 22s interactive & seekable card timeline",
		},
		Scenes: []spec.Scene{
			{
				ID: "xmas_envelope", Start: 0.0, End: 0.5, Purpose: "Interactive envelope cover", Visual: "漂浮粉色信封与拆开贺卡按钮", Camera: "static_stage", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "christmas_stage", Label: "Christmas Stage", Role: "hero_subject", RenderKind: "hybrid", Lifecycle: [2]float64{0.0, 22.0}, PersistsAcrossScenes: true, EditableProps: []string{"text", "color"}},
					{ID: "obj-opening-title", Label: "Opening Title", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{0.0, 0.5}, CopyText: recipient + " · Merry Christmas", EditableProps: []string{"text"}},
					{ID: "obj-envelope", Label: "Interactive Envelope", Role: "hero_subject", RenderKind: "hybrid", Lifecycle: [2]float64{0.0, 0.5}, CopyText: recipient, EditableProps: []string{"text", "color"}},
				},
			},
			{
				ID: "xmas_star_ripple", Start: 0.5, End: 3.55, Purpose: "Starlight drop and water ripples", Visual: "星光落水与五层透视涟漪", Camera: "static_stage", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "obj-code-lines", Label: "Syntax Highlighted Code", Role: "subtitle", RenderKind: "hybrid", Lifecycle: [2]float64{0.5, 3.55}, PersistsAcrossScenes: true, CopyText: strings.Join(codeLines, "\n"), EditableProps: []string{"text"}},
					{ID: "obj-star-drop", Label: "Falling Starlight", Role: "hero_subject", RenderKind: "hybrid", Lifecycle: [2]float64{0.5, 2.6}, EditableProps: []string{"color"}},
					{ID: "obj-water-ripple", Label: "Water Ripples", Role: "decoration", RenderKind: "hybrid", Lifecycle: [2]float64{2.0, 3.55}, PersistsAcrossScenes: true, EditableProps: []string{"color"}},
				},
			},
			{
				ID: "xmas_tree_letter", Start: 3.55, End: 15.3, Purpose: "Spiral particle Christmas tree, heart, code & letter", Visual: "7200粒子圣诞树、树顶爱心、逐行代码与中文信笺", Camera: "static_stage", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "obj-tree-particles", Label: "Spiral Particle Tree", Role: "hero_subject", RenderKind: "hybrid", Lifecycle: [2]float64{3.55, 15.3}, PersistsAcrossScenes: true, EditableProps: []string{"color"}},
					{ID: "obj-heart", Label: "Treetop Glowing Heart", Role: "hero_subject", RenderKind: "hybrid", Lifecycle: [2]float64{9.25, 15.3}, PersistsAcrossScenes: true, CopyText: "♥", EditableProps: []string{"color"}},
					{ID: "obj-letter", Label: "Recipient & Chinese Letter", Role: "subtitle", RenderKind: "hybrid", Lifecycle: [2]float64{3.55, 15.3}, PersistsAcrossScenes: true, CopyText: strings.Join(greetingLines, "\n"), EditableProps: []string{"text"}},
				},
			},
			{
				ID: "xmas_gift_finale", Start: 15.3, End: 22.0, Purpose: "Gift open and Merry Christmas particle morph", Visual: "礼物出现打开并飞散为 Merry Christmas 粒子文字", Camera: "static_stage", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "obj-gift", Label: "Opening Gift Box", Role: "hero_subject", RenderKind: "hybrid", Lifecycle: [2]float64{15.3, 20.6}, EditableProps: []string{"color"}},
					{ID: "obj-merry-christmas", Label: "Merry Christmas Particles", Role: "headline", RenderKind: "hybrid", Lifecycle: [2]float64{17.0, 22.0}, CopyText: "Merry Christmas", EditableProps: []string{"color"}},
				},
			},
		},
	}

	resolved := map[string]string{
		"recipient":       recipient,
		"codeLines":       strings.Join(codeLines, "|"),
		"greetingLines":   strings.Join(greetingLines, "|"),
		"particleColor":   particleColor,
		"backgroundColor": backgroundColor,
		"heartColor":      heartColor,
		"audioAsset":      audioAsset,
		"replayEnabled":   strconv.FormatBool(replayEnabled),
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
		FallbackUsed:     true, // license_unknown embedded Base64 OTF & MP3 intentionally excluded from public repo
		AudioPlan:        tpl.AudioPlan,
		AssetManifest:    tpl.AssetManifest,
		ResolvedParams:   resolved,
	}
}

func splitPipeLines(raw string, fallback []string, maxLines int) []string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return append([]string(nil), fallback...)
	}
	parts := strings.Split(s, "|")
	out := make([]string, 0, len(parts))
	for _, pt := range parts {
		if len(out) >= maxLines {
			break
		}
		out = append(out, pt)
	}
	if len(out) == 0 {
		return append([]string(nil), fallback...)
	}
	return out
}
