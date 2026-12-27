package templates

import (
	"fmt"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

// NewYearCodeRainFireworksSpec returns the authoritative T1 TemplateSpec for
// `tpl-newyear-code-rain-fireworks` (代码雨与烟花跨年短片).
func NewYearCodeRainFireworksSpec() TemplateSpec {
	return TemplateSpec{
		SchemaVersion: TemplateSchemaVersion,
		TemplateID:    TemplateIDNewYearCodeRainFireworks,
		Version:       "1.0.0-t1",
		Title: BilingualText{
			ZH: "代码雨与烟花跨年短片",
			EN: "Code Rain & Fireworks New Year Short",
		},
		Category: "festival_celebration",
		License:  "MIT",
		Renderer: TemplateRendererSpec{
			Engine:                "hybrid-canvas-svg",
			RequiresThreeJS:       false,
			OptionalThreeJS:       true,
			OptionalBlenderAssets: false,
			SupportedAspectRatios: []string{"16:9", "9:16"},
			DefaultFPS:            24,
			DurationRangeSec:      [2]int{8, 15},
			DefaultDurationSec:    10,
		},
		Slots: []TemplateSlot{
			{SlotID: "title", Kind: "text", Required: true, MaxChars: 24, DefaultValue: "BUILD THE FUTURE", SceneIDs: []string{"s01_code_rain", "s04_closing_lockup"}, EditableProps: []string{"text", "color"}},
			{SlotID: "year", Kind: "text", Required: true, MaxChars: 8, DefaultValue: "2027", SceneIDs: []string{"s03_launch_fireworks", "s04_closing_lockup"}, EditableProps: []string{"text", "color", "scale"}},
			{SlotID: "keywords", Kind: "list", Required: true, MaxChars: 14, DefaultValue: "CREATE|SHIP|INSPIRE", SceneIDs: []string{"s02_keywords_countdown"}, EditableProps: []string{"text", "color"}},
			{SlotID: "greeting", Kind: "text", Required: true, MaxChars: 34, DefaultValue: "新年快乐 · 万事胜意", SceneIDs: []string{"s04_closing_lockup"}, EditableProps: []string{"text", "color"}},
			{SlotID: "dateText", Kind: "text", Required: false, MaxChars: 24, DefaultValue: "2027.01.01 · 00:00", SceneIDs: []string{"s04_closing_lockup"}, EditableProps: []string{"text"}},
			{SlotID: "palette", Kind: "palette", Required: false, DefaultValue: "midnight_cyber", EditableProps: []string{"color"}},
			{SlotID: "logoUrl", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s04_closing_lockup"}, EditableProps: []string{"visibility", "scale"}},
			{SlotID: "seed", Kind: "seed", Required: false, DefaultValue: "20270101"},
		},
		StyleTokens: TemplateStyleTokens{
			PalettePresets:      []string{"midnight_cyber", "warm_gold_gala"},
			SafeAreaMarginRatio: 0.06,
			MinContrastRatio:    4.5,
		},
		Scenes: []TemplateSceneDecl{
			{SceneID: "s01_code_rain", StartSec: 0.0, EndSec: 2.2, Role: "code_rain_opening", CameraPreset: "slow_push_in", LockedLayout: true},
			{SceneID: "s02_keywords_countdown", StartSec: 2.2, EndSec: 5.2, Role: "keywords_and_countdown", CameraPreset: "pulse_step", LockedLayout: true},
			{SceneID: "s03_launch_fireworks", StartSec: 5.2, EndSec: 7.8, Role: "code_launch_fireworks_year_reveal", CameraPreset: "climax_zoom", LockedLayout: true},
			{SceneID: "s04_closing_lockup", StartSec: 7.8, EndSec: 10.0, Role: "greeting_date_logo_lockup", CameraPreset: "steady_hold", LockedLayout: true},
		},
		AudioPlan: TemplateAudioPlan{
			BGMSlot: TemplateAudioAssetRef{
				AssetID:         "t1-audio-ny-bgm-placeholder",
				Kind:            "bgm",
				Event:           "ambient_electronic_newyear_bed",
				TimeSec:         0.0,
				DurationSec:     10.0,
				FadeInSec:       0.6,
				FadeOutSec:      1.2,
				VolumeDB:        -14,
				PlaceholderKind: "synthetic_test_tone",
				License:         "MIT-synthetic-placeholder",
				SHA256:          sha256Hex("t1-audio-ny-bgm-placeholder:v1"),
			},
			SFXCues: []TemplateAudioAssetRef{
				{AssetID: "t1-sfx-ny-rain", Kind: "sfx", CueID: "code_rain_in", Event: "code_rain_shimmer", TimeSec: 0.2, DurationSec: 1.8, VolumeDB: -12, PlaceholderKind: "synthetic_test_tone", License: "MIT-synthetic-placeholder", SHA256: sha256Hex("t1-sfx-ny-rain:v1")},
				{AssetID: "t1-sfx-ny-cnt3", Kind: "sfx", CueID: "countdown_3", Event: "countdown_tick_3", TimeSec: 2.5, DurationSec: 0.25, VolumeDB: -6, PlaceholderKind: "synthetic_test_tone", License: "MIT-synthetic-placeholder", SHA256: sha256Hex("t1-sfx-ny-cnt3:v1")},
				{AssetID: "t1-sfx-ny-cnt2", Kind: "sfx", CueID: "countdown_2", Event: "countdown_tick_2", TimeSec: 3.4, DurationSec: 0.25, VolumeDB: -6, PlaceholderKind: "synthetic_test_tone", License: "MIT-synthetic-placeholder", SHA256: sha256Hex("t1-sfx-ny-cnt2:v1")},
				{AssetID: "t1-sfx-ny-cnt1", Kind: "sfx", CueID: "countdown_1", Event: "countdown_tick_1", TimeSec: 4.3, DurationSec: 0.25, VolumeDB: -5, PlaceholderKind: "synthetic_test_tone", License: "MIT-synthetic-placeholder", SHA256: sha256Hex("t1-sfx-ny-cnt1:v1")},
				{AssetID: "t1-sfx-ny-launch", Kind: "sfx", CueID: "code_launch", Event: "firework_whistle_launch", TimeSec: 5.2, DurationSec: 0.6, VolumeDB: -7, PlaceholderKind: "synthetic_test_tone", License: "MIT-synthetic-placeholder", SHA256: sha256Hex("t1-sfx-ny-launch:v1")},
				{AssetID: "t1-sfx-ny-burst1", Kind: "sfx", CueID: "firework_burst_1", Event: "firework_burst_primary", TimeSec: 5.8, DurationSec: 1.1, VolumeDB: -4, PlaceholderKind: "synthetic_test_tone", License: "MIT-synthetic-placeholder", SHA256: sha256Hex("t1-sfx-ny-burst1:v1")},
				{AssetID: "t1-sfx-ny-burst2", Kind: "sfx", CueID: "firework_burst_2", Event: "firework_burst_secondary", TimeSec: 6.6, DurationSec: 1.1, VolumeDB: -5, PlaceholderKind: "synthetic_test_tone", License: "MIT-synthetic-placeholder", SHA256: sha256Hex("t1-sfx-ny-burst2:v1")},
				{AssetID: "t1-sfx-ny-chime", Kind: "sfx", CueID: "closing_chime", Event: "newyear_lockup_chime", TimeSec: 8.0, DurationSec: 1.5, VolumeDB: -8, PlaceholderKind: "synthetic_test_tone", License: "MIT-synthetic-placeholder", SHA256: sha256Hex("t1-sfx-ny-chime:v1")},
			},
		},
		AssetManifest: []TemplateAssetEntry{
			{AssetID: "t1-ny-fallback-emblem", Kind: "inline_svg_fallback", License: "MIT", SHA256: sha256Hex("t1-ny-fallback-emblem:v1"), Note: "Deterministic geometric star-spark emblem rendered when optional logoUrl is omitted"},
			{AssetID: "t1-audio-ny-bgm-placeholder", Kind: "synthetic_audio_placeholder", License: "MIT-synthetic-placeholder", SHA256: sha256Hex("t1-audio-ny-bgm-placeholder:v1"), Note: "T1 placeholder audio metadata; real licensed audio integrated in T2"},
		},
		Security: TemplateSecuritySpec{
			StrictCSP:                 true,
			Sandbox:                   "allow-scripts",
			ExternalNetworkForbidden:  true,
			DeterministicSeedRequired: true,
		},
	}
}

// RenderNewYearCodeRainFireworks produces a deterministic MotionSpec 2.0 + Strict-CSP HTML5 document
// for `tpl-newyear-code-rain-fireworks` with 0 LLM calls.
func RenderNewYearCodeRainFireworks(p RenderParams) *RenderResult {
	tpl := NewYearCodeRainFireworksSpec()
	ratio, w, h := normalizeAspectRatio(p.AspectRatio)
	seed := p.Seed
	if seed <= 0 {
		seed = 20270101
	}

	title := clampText(p.TextSlots["title"], "BUILD THE FUTURE", 24)
	year := clampText(p.TextSlots["year"], "2027", 8)
	greeting := clampText(p.TextSlots["greeting"], "新年快乐 · 万事胜意", 34)
	dateText := clampText(p.TextSlots["dateText"], "2027.01.01 · 00:00", 24)

	kwDefaults := []string{"CREATE", "SHIP", "INSPIRE"}
	keywords := make([]string, 3)
	for i := 0; i < 3; i++ {
		raw := ""
		if i < len(p.Keywords) {
			raw = p.Keywords[i]
		}
		keywords[i] = clampText(raw, kwDefaults[i], 14)
	}

	paletteName := strings.TrimSpace(p.Palette)
	bgColor, primaryColor, accentColor, textColor := "#060B19", "#38BDF8", "#F59E0B", "#F8FAFC"
	if paletteName == "warm_gold_gala" {
		bgColor, primaryColor, accentColor, textColor = "#120B08", "#F59E0B", "#F43F5E", "#FEF3C7"
	} else {
		paletteName = "midnight_cyber"
	}

	logoURL := sanitizeLocalAssetURL(p.AssetSlots["logoUrl"])
	fallbackUsed := logoURL == ""

	logoMarkup := fmt.Sprintf(`<svg viewBox="0 0 64 64" width="56" height="56" xmlns="http://www.w3.org/2000/svg" aria-label="Fallback Emblem">
      <circle cx="32" cy="32" r="28" fill="none" stroke="%s" stroke-width="2.5" opacity="0.85"/>
      <polygon points="32,10 38,26 54,32 38,38 32,54 26,38 10,32 26,26" fill="%s"/>
      <circle cx="32" cy="32" r="5" fill="%s"/>
    </svg>`, primaryColor, accentColor, textColor)
	if !fallbackUsed {
		logoMarkup = fmt.Sprintf(`<img src="%s" alt="Brand Logo" style="width:56px;height:56px;object-fit:contain;border-radius:10px;" />`, escHTML(logoURL))
	}

	isPortrait := ratio == "9:16"
	titleSize := "42px"
	yearSize := "124px"
	countdownSize := "136px"
	greetingSize := "36px"
	kwLayout := "row"
	if isPortrait {
		titleSize = "32px"
		yearSize = "92px"
		countdownSize = "112px"
		greetingSize = "28px"
		kwLayout = "column"
	}

	htmlDoc := fmt.Sprintf(`<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width,initial-scale=1" />
<title>%s</title>
<style>
  * { box-sizing: border-box; }
  html, body {
    margin: 0; padding: 0; width: 100vw; height: 100vh; overflow: hidden;
    background: %s; color: %s;
    font-family: ui-monospace, "SFMono-Regular", Menlo, Consolas, "PingFang SC", "Microsoft YaHei", sans-serif;
  }
  #stage {
    position: relative; width: 100vw; height: 100vh; overflow: hidden;
    background: radial-gradient(circle at 50%% 40%%, rgba(56,189,248,0.14), %s 72%%);
  }
  #fx-canvas {
    position: absolute; inset: 0; width: 100%%; height: 100%%; display: block;
  }
  .scene {
    position: absolute; inset: 7%% 8%%; display: flex; flex-direction: column;
    align-items: center; justify-content: center; text-align: center;
    pointer-events: none;
  }
  #obj-opening-title {
    font-size: %s; font-weight: 800; letter-spacing: 0.08em;
    max-width: 100%%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
    text-shadow: 0 0 24px rgba(56,189,248,0.45);
  }
  .kw-row {
    display: flex; flex-direction: %s; gap: 14px; align-items: center; justify-content: center;
    margin-bottom: 18px; max-width: 100%%;
  }
  .kw-pill {
    padding: 8px 18px; border-radius: 999px; border: 1.5px solid %s;
    background: rgba(15,23,42,0.72); font-size: 20px; font-weight: 700; letter-spacing: 0.06em;
    max-width: 100%%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
  }
  #obj-countdown {
    font-size: %s; font-weight: 900; color: %s; line-height: 1.05;
    text-shadow: 0 0 32px rgba(245,158,11,0.55);
  }
  #obj-year-hero {
    font-size: %s; font-weight: 900; letter-spacing: 0.08em; line-height: 1.05;
    color: %s; text-shadow: 0 0 40px rgba(245,158,11,0.65);
  }
  #obj-logo-slot {
    margin-bottom: 14px; display: flex; align-items: center; justify-content: center;
  }
  #obj-greeting {
    font-size: %s; font-weight: 800; letter-spacing: 0.04em; max-width: 100%%;
    overflow: hidden; text-overflow: ellipsis; white-space: nowrap; margin: 0 0 10px 0;
  }
  #obj-date-lockup {
    font-size: 18px; opacity: 0.88; color: %s; letter-spacing: 0.14em;
    max-width: 100%%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
  }
</style>
</head>
<body>
<div id="stage">
  <canvas id="fx-canvas" width="%d" height="%d" data-cv-obj="obj-fx-canvas" data-cv-role="hero_subject"></canvas>
  <div class="scene" id="sc-s01" data-cv-scene="s01_code_rain">
    <div id="obj-opening-title" data-cv-obj="obj-opening-title" data-cv-role="headline" data-cv-text="obj-opening-title">%s</div>
  </div>
  <div class="scene" id="sc-s02" data-cv-scene="s02_keywords_countdown">
    <div class="kw-row" id="obj-keywords" data-cv-obj="obj-keywords" data-cv-role="callout">
      <span class="kw-pill" data-cv-obj="obj-kw-1" data-cv-text="obj-kw-1">%s</span>
      <span class="kw-pill" data-cv-obj="obj-kw-2" data-cv-text="obj-kw-2">%s</span>
      <span class="kw-pill" data-cv-obj="obj-kw-3" data-cv-text="obj-kw-3">%s</span>
    </div>
    <div id="obj-countdown" data-cv-obj="obj-countdown" data-cv-role="hero_subject" data-cv-text="obj-countdown">3</div>
  </div>
  <div class="scene" id="sc-s03" data-cv-scene="s03_launch_fireworks">
    <div id="obj-year-hero" data-cv-obj="obj-year-hero" data-cv-role="hero_subject" data-cv-text="obj-year-hero">%s</div>
  </div>
  <div class="scene" id="sc-s04" data-cv-scene="s04_closing_lockup">
    <div id="obj-logo-slot" data-cv-obj="obj-logo-slot" data-cv-role="hero_subject">%s</div>
    <h1 id="obj-greeting" data-cv-obj="obj-greeting" data-cv-role="headline" data-cv-text="obj-greeting">%s</h1>
    <div id="obj-date-lockup" data-cv-obj="obj-date-lockup" data-cv-role="callout" data-cv-text="obj-date-lockup">%s</div>
  </div>
</div>
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script>
(function () {
  const DURATION = 10;
  const SEED = %d;
  const PRIMARY = %q;
  const ACCENT = %q;
  const BG = %q;
  const canvas = document.getElementById('fx-canvas');
  const ctx = canvas.getContext('2d');
  const W = canvas.width;
  const H = canvas.height;
  const rng = (window.CanvloomMotion && window.CanvloomMotion.createRng)
    ? window.CanvloomMotion.createRng(SEED)
    : (function(){ let s = SEED; return function(){ s = (s * 1664525 + 1013904223) >>> 0; return s / 4294967296; }; })();

  // Pre-generate deterministic code-rain columns and firework bursts (100%% seek-stable).
  const COLS = 36;
  const glyphs = '01<>/{}[]+*#CANVLOOM2027';
  const drops = [];
  for (let i = 0; i < COLS; i++) {
    drops.push({
      x: (i + 0.5) * (W / COLS),
      speed: 0.35 + rng() * 0.65,
      offset: rng(),
      len: 8 + Math.floor(rng() * 10),
      charSeed: Math.floor(rng() * glyphs.length),
    });
  }
  const bursts = [
    { t0: 5.2, peak: 5.8, cx: W * 0.30, cy: H * 0.34, color: PRIMARY, n: 42 },
    { t0: 5.5, peak: 6.2, cx: W * 0.70, cy: H * 0.32, color: ACCENT, n: 46 },
    { t0: 6.0, peak: 6.7, cx: W * 0.50, cy: H * 0.28, color: '#F8FAFC', n: 54 },
  ].map(b => {
    const pts = [];
    for (let k = 0; k < b.n; k++) {
      const ang = (Math.PI * 2 * k) / b.n + (rng() - 0.5) * 0.14;
      const spd = 70 + rng() * 130;
      pts.push({ ang, spd, size: 2 + rng() * 2.8 });
    }
    return Object.assign({}, b, { pts });
  });

  function drawFrame(t) {
    ctx.fillStyle = BG;
    ctx.fillRect(0, 0, W, H);
    // Code rain (strong in s01-s02, fades smoothly during fireworks)
    const rainAlpha = t < 5.0 ? 0.85 : Math.max(0.18, 0.85 - (t - 5.0) * 0.22);
    ctx.font = 'bold 14px monospace';
    for (let i = 0; i < drops.length; i++) {
      const d = drops[i];
      const headY = ((d.offset + t * d.speed * 0.42) %% 1.25) * H;
      for (let j = 0; j < d.len; j++) {
        const y = headY - j * 16;
        if (y < -20 || y > H + 20) continue;
        const a = rainAlpha * (1 - j / d.len);
        ctx.fillStyle = j === 0 ? '#FFFFFF' : PRIMARY;
        ctx.globalAlpha = a;
        const ch = glyphs[(d.charSeed + j + Math.floor(t * 4)) %% glyphs.length];
        ctx.fillText(ch, d.x, y);
      }
    }
    ctx.globalAlpha = 1;
    // Code stream launch + fireworks bursts (s03-s04)
    for (const b of bursts) {
      if (t >= b.t0 && t < b.peak) {
        const p = (t - b.t0) / (b.peak - b.t0);
        const ly = H * 0.92 - (H * 0.92 - b.cy) * p;
        ctx.strokeStyle = b.color;
        ctx.lineWidth = 3;
        ctx.beginPath();
        ctx.moveTo(b.cx, ly + 36);
        ctx.lineTo(b.cx, ly);
        ctx.stroke();
      } else if (t >= b.peak && t <= b.peak + 3.2) {
        const dt = t - b.peak;
        const fade = Math.max(0, 1 - dt / 3.2);
        for (const pt of b.pts) {
          const r = pt.spd * Math.pow(dt, 0.72);
          const px = b.cx + Math.cos(pt.ang) * r;
          const py = b.cy + Math.sin(pt.ang) * r + 28 * dt * dt;
          ctx.globalAlpha = fade;
          ctx.fillStyle = b.color;
          ctx.beginPath();
          ctx.arc(px, py, pt.size * (0.4 + 0.6 * fade), 0, Math.PI * 2);
          ctx.fill();
        }
        ctx.globalAlpha = 1;
      }
    }
  }

  const cdEl = document.getElementById('obj-countdown');
  const state = { t: 0 };
  const tl = gsap.timeline({ paused: true });
  tl.set(['#sc-s01', '#sc-s02', '#sc-s03', '#sc-s04'], { autoAlpha: 0 });
  tl.to(state, {
    t: DURATION,
    duration: DURATION,
    ease: 'none',
    onUpdate: function () {
      const t = state.t;
      drawFrame(t);
      if (cdEl) {
        cdEl.textContent = t < 3.4 ? '3' : (t < 4.3 ? '2' : '1');
      }
    },
  }, 0);

  // s01: 0.0 - 2.2
  tl.fromTo('#sc-s01', { autoAlpha: 0, scale: 0.92 }, { autoAlpha: 1, scale: 1, duration: 0.6 }, 0.1);
  tl.to('#sc-s01', { autoAlpha: 0, scale: 1.06, duration: 0.35 }, 1.85);
  // s02: 2.2 - 5.2
  tl.fromTo('#sc-s02', { autoAlpha: 0, y: 18 }, { autoAlpha: 1, y: 0, duration: 0.45 }, 2.2);
  tl.to('#sc-s02', { autoAlpha: 0, scale: 1.08, duration: 0.3 }, 4.9);
  // s03: 5.2 - 7.8
  tl.fromTo('#sc-s03', { autoAlpha: 0, scale: 0.72 }, { autoAlpha: 1, scale: 1.02, duration: 0.55, ease: 'back.out(1.4)' }, 5.55);
  tl.to('#sc-s03', { autoAlpha: 0, y: -16, duration: 0.35 }, 7.45);
  // s04: 7.8 - 10.0
  tl.fromTo('#sc-s04', { autoAlpha: 0, y: 20 }, { autoAlpha: 1, y: 0, duration: 0.55 }, 7.8);

  drawFrame(0);
  if (window.CanvloomMotion && window.CanvloomMotion.registerTimeline) {
    window.CanvloomMotion.registerTimeline(tl, DURATION);
  }
})();
</script>
</body>
</html>`,
		escHTML(title), bgColor, textColor, bgColor,
		titleSize, kwLayout, primaryColor, countdownSize, accentColor, yearSize, accentColor, greetingSize, primaryColor,
		w, h,
		escHTML(title), escHTML(keywords[0]), escHTML(keywords[1]), escHTML(keywords[2]),
		escHTML(year), logoMarkup, escHTML(greeting), escHTML(dateText),
		seed, primaryColor, accentColor, bgColor,
	)

	motionSpec := &spec.MotionSpec{
		SchemaVersion: spec.SchemaVersionV2,
		Title:         title,
		Intent: spec.Intent{
			Type:      "festival_celebration",
			Objective: fmt.Sprintf("Deterministic New Year code rain & fireworks celebration for %s", year),
		},
		Canvas: spec.CanvasSpec{Width: w, Height: h, FPS: 24, Duration: 10},
		Seed:   seed,
		ArtDirection: spec.ArtDirection{
			Concept:        "Deterministic code rain launching into multi-layer New Year fireworks",
			Palette:        []string{bgColor, textColor, primaryColor, accentColor},
			Typography:     "Monospace geometric display hierarchy",
			Composition:    "Centered safe-area locked lockups over full-bleed deterministic particle stage",
			MotionLanguage: "Crisp step countdown into radial firework burst and steady closing lockup",
		},
		Scenes: []spec.Scene{
			{
				ID: "s01_code_rain", Start: 0, End: 2.2, Purpose: "code_rain_opening", Visual: "Deterministic code rain opening with headline", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "obj-fx-canvas", Label: "Code Rain & Fireworks Stage", Role: "hero_subject", RenderKind: "canvas-custom", Lifecycle: [2]float64{0, 10}, PersistsAcrossScenes: true},
					{ID: "obj-opening-title", Label: "Opening Title", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{0.1, 2.2}, CopyText: title, EditableProps: []string{"text", "color"}},
				},
			},
			{
				ID: "s02_keywords_countdown", Start: 2.2, End: 5.2, Purpose: "keywords_and_countdown", Visual: "Three annual keyword pills and 3-2-1 countdown", Engine: "gsap-html",
				Objects: []spec.SceneObject{
					{ID: "obj-keywords", Label: "Annual Keywords", Role: "callout", RenderKind: "html", Lifecycle: [2]float64{2.2, 5.2}, CopyText: strings.Join(keywords, " · "), EditableProps: []string{"text"}},
					{ID: "obj-countdown", Label: "Countdown", Role: "hero_subject", RenderKind: "html", Lifecycle: [2]float64{2.2, 5.2}, CopyText: "3", EditableProps: []string{"text", "color"}},
				},
			},
			{
				ID: "s03_launch_fireworks", Start: 5.2, End: 7.8, Purpose: "fireworks_year_reveal", Visual: "Code streams launch into fireworks revealing target year", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "obj-year-hero", Label: "Year Reveal", Role: "hero_subject", RenderKind: "html", Lifecycle: [2]float64{5.2, 7.8}, CopyText: year, EditableProps: []string{"text", "color", "scale"}},
				},
			},
			{
				ID: "s04_closing_lockup", Start: 7.8, End: 10.0, Purpose: "greeting_date_logo_lockup", Visual: "Greeting headline, date lockup, and logo/fallback emblem", Engine: "gsap-html",
				Objects: []spec.SceneObject{
					{ID: "obj-logo-slot", Label: "Logo Slot", Role: "hero_subject", RenderKind: "svg", Lifecycle: [2]float64{7.8, 10.0}, EditableProps: []string{"visibility", "scale"}},
					{ID: "obj-greeting", Label: "New Year Greeting", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{7.8, 10.0}, CopyText: greeting, EditableProps: []string{"text", "color"}},
					{ID: "obj-date-lockup", Label: "Date Lockup", Role: "callout", RenderKind: "html", Lifecycle: [2]float64{7.8, 10.0}, CopyText: dateText, EditableProps: []string{"text"}},
				},
			},
		},
	}

	return &RenderResult{
		TemplateID:    tpl.TemplateID,
		TemplateVer:   tpl.Version,
		AspectRatio:   ratio,
		Width:         w,
		Height:        h,
		Seed:          seed,
		Spec:          motionSpec,
		HTML:          htmlDoc,
		HTMLSHA256:    sha256Hex(htmlDoc),
		AudioPlan:     tpl.AudioPlan,
		AssetManifest: tpl.AssetManifest,
		ResolvedParams: map[string]string{
			"title":    title,
			"year":     year,
			"keywords": strings.Join(keywords, "|"),
			"greeting": greeting,
			"dateText": dateText,
			"palette":  paletteName,
		},
		FallbackUsed: fallbackUsed,
	}
}
