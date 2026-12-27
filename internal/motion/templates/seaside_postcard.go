package templates

import (
	"fmt"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

// SeasideBirthdayPostcardSpec returns the authoritative T1 TemplateSpec for
// `tpl-seaside-birthday-postcard` (海边生日明信片短片).
func SeasideBirthdayPostcardSpec() TemplateSpec {
	return TemplateSpec{
		SchemaVersion: TemplateSchemaVersion,
		TemplateID:    TemplateIDSeasideBirthdayPostcard,
		Version:       "1.0.0-t1",
		Title: BilingualText{
			ZH: "海边生日明信片短片",
			EN: "Seaside Birthday Postcard Short",
		},
		Category: "personal_celebration",
		License:  "MIT",
		Renderer: TemplateRendererSpec{
			Engine:                "gsap-svg-html",
			RequiresThreeJS:       false,
			OptionalThreeJS:       true,
			OptionalBlenderAssets: false,
			SupportedAspectRatios: []string{"16:9", "9:16"},
			DefaultFPS:            24,
			DurationRangeSec:      [2]int{8, 15},
			DefaultDurationSec:    10,
		},
		Slots: []TemplateSlot{
			{SlotID: "openingTitle", Kind: "text", Required: true, MaxChars: 24, DefaultValue: "来自海边的生日明信片", SceneIDs: []string{"s01_seaside_open"}, EditableProps: []string{"text", "color"}},
			{SlotID: "recipient", Kind: "text", Required: true, MaxChars: 18, DefaultValue: "Dear 林夏", SceneIDs: []string{"s02_greeting_card"}, EditableProps: []string{"text", "color"}},
			{SlotID: "message", Kind: "text", Required: true, MaxChars: 52, DefaultValue: "愿你新的一岁如海风自由，所行皆坦途，生日快乐！", SceneIDs: []string{"s02_greeting_card"}, EditableProps: []string{"text"}},
			{SlotID: "photoUrl", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s03_postcard_flip_photo"}, EditableProps: []string{"visibility", "scale"}},
			{SlotID: "dateText", Kind: "text", Required: false, MaxChars: 20, DefaultValue: "2027.06.18", SceneIDs: []string{"s04_postmark_closing"}, EditableProps: []string{"text"}},
			{SlotID: "locationText", Kind: "text", Required: false, MaxChars: 20, DefaultValue: "SANYA BAY", SceneIDs: []string{"s04_postmark_closing"}, EditableProps: []string{"text"}},
			{SlotID: "signoff", Kind: "text", Required: true, MaxChars: 24, DefaultValue: "With Warmth · 挚友留", SceneIDs: []string{"s04_postmark_closing"}, EditableProps: []string{"text", "color"}},
			{SlotID: "palette", Kind: "palette", Required: false, DefaultValue: "azure_breeze", EditableProps: []string{"color"}},
			{SlotID: "seed", Kind: "seed", Required: false, DefaultValue: "20270618"},
		},
		StyleTokens: TemplateStyleTokens{
			PalettePresets:      []string{"azure_breeze", "warm_sunset"},
			SafeAreaMarginRatio: 0.06,
			MinContrastRatio:    4.5,
		},
		Scenes: []TemplateSceneDecl{
			{SceneID: "s01_seaside_open", StartSec: 0.0, EndSec: 2.4, Role: "seaside_postcard_opening", CameraPreset: "gentle_pan", LockedLayout: true},
			{SceneID: "s02_greeting_card", StartSec: 2.4, EndSec: 5.2, Role: "birthday_greeting_reveal", CameraPreset: "steady_card", LockedLayout: true},
			{SceneID: "s03_postcard_flip_photo", StartSec: 5.2, EndSec: 7.8, Role: "postcard_flip_photo_slot", CameraPreset: "parallax_tilt", LockedLayout: true},
			{SceneID: "s04_postmark_closing", StartSec: 7.8, EndSec: 10.0, Role: "postmark_stamp_signoff", CameraPreset: "steady_hold", LockedLayout: true},
		},
		AudioPlan: TemplateAudioPlan{
			BGMSlot: TemplateAudioAssetRef{
				AssetID:         "t1-audio-seaside-bgm-placeholder",
				Kind:            "bgm",
				Event:           "warm_acoustic_seaside_bed",
				TimeSec:         0.0,
				DurationSec:     10.0,
				FadeInSec:       0.8,
				FadeOutSec:      1.2,
				VolumeDB:        -15,
				PlaceholderKind: "synthetic_test_tone",
				License:         "MIT-synthetic-placeholder",
				SHA256:          sha256Hex("t1-audio-seaside-bgm-placeholder:v1"),
			},
			SFXCues: []TemplateAudioAssetRef{
				{AssetID: "t1-sfx-seaside-waves", Kind: "sfx", CueID: "ocean_waves_bed", Event: "ocean_waves_ambience", TimeSec: 0.0, DurationSec: 10.0, VolumeDB: -18, PlaceholderKind: "synthetic_test_tone", License: "MIT-synthetic-placeholder", SHA256: sha256Hex("t1-sfx-seaside-waves:v1")},
				{AssetID: "t1-sfx-seaside-flip", Kind: "sfx", CueID: "postcard_flip", Event: "paper_card_flip", TimeSec: 2.4, DurationSec: 0.45, VolumeDB: -8, PlaceholderKind: "synthetic_test_tone", License: "MIT-synthetic-placeholder", SHA256: sha256Hex("t1-sfx-seaside-flip:v1")},
				{AssetID: "t1-sfx-seaside-drop", Kind: "sfx", CueID: "photo_card_drop", Event: "photo_polaroid_drop", TimeSec: 5.3, DurationSec: 0.4, VolumeDB: -7, PlaceholderKind: "synthetic_test_tone", License: "MIT-synthetic-placeholder", SHA256: sha256Hex("t1-sfx-seaside-drop:v1")},
				{AssetID: "t1-sfx-seaside-stamp", Kind: "sfx", CueID: "postmark_stamp", Event: "ink_postmark_stamp", TimeSec: 8.0, DurationSec: 0.35, VolumeDB: -6, PlaceholderKind: "synthetic_test_tone", License: "MIT-synthetic-placeholder", SHA256: sha256Hex("t1-sfx-seaside-stamp:v1")},
			},
		},
		AssetManifest: []TemplateAssetEntry{
			{AssetID: "t1-seaside-fallback-illustration", Kind: "inline_svg_fallback", License: "MIT", SHA256: sha256Hex("t1-seaside-fallback-illustration:v1"), Note: "Deterministic seaside lighthouse & sailboat SVG illustration rendered when optional photoUrl is omitted"},
			{AssetID: "t1-audio-seaside-bgm-placeholder", Kind: "synthetic_audio_placeholder", License: "MIT-synthetic-placeholder", SHA256: sha256Hex("t1-audio-seaside-bgm-placeholder:v1"), Note: "T1 placeholder audio metadata; real licensed audio integrated in T2"},
		},
		Security: TemplateSecuritySpec{
			StrictCSP:                 true,
			Sandbox:                   "allow-scripts",
			ExternalNetworkForbidden:  true,
			DeterministicSeedRequired: true,
		},
	}
}

// RenderSeasideBirthdayPostcard produces a deterministic MotionSpec 2.0 + Strict-CSP HTML5 document
// for `tpl-seaside-birthday-postcard` with 0 LLM calls.
func RenderSeasideBirthdayPostcard(p RenderParams) *RenderResult {
	tpl := SeasideBirthdayPostcardSpec()
	ratio, w, h := normalizeAspectRatio(p.AspectRatio)
	seed := p.Seed
	if seed <= 0 {
		seed = 20270618
	}

	openingTitle := clampText(p.TextSlots["openingTitle"], "来自海边的生日明信片", 24)
	recipient := clampText(p.TextSlots["recipient"], "Dear 林夏", 18)
	message := clampText(p.TextSlots["message"], "愿你新的一岁如海风自由，所行皆坦途，生日快乐！", 52)
	dateText := clampText(p.TextSlots["dateText"], "2027.06.18", 20)
	locationText := clampText(p.TextSlots["locationText"], "SANYA BAY", 20)
	signoff := clampText(p.TextSlots["signoff"], "With Warmth · 挚友留", 24)

	paletteName := strings.TrimSpace(p.Palette)
	skyTop, skyBot, seaDeep, seaLight, paperBG, inkColor, stampColor := "#0EA5E9", "#BAE6FD", "#0369A1", "#38BDF8", "#FFFDF7", "#0F172A", "#E11D48"
	if paletteName == "warm_sunset" {
		skyTop, skyBot, seaDeep, seaLight, paperBG, inkColor, stampColor = "#EA580C", "#FDE68A", "#1E3A5F", "#FB923C", "#FFFBEB", "#1C1917", "#BE123C"
	} else {
		paletteName = "azure_breeze"
	}

	photoURL := sanitizeLocalAssetURL(p.AssetSlots["photoUrl"])
	fallbackUsed := photoURL == ""

	photoMarkup := fmt.Sprintf(`<svg viewBox="0 0 360 220" width="100%%" height="100%%" xmlns="http://www.w3.org/2000/svg" aria-label="Seaside Fallback Illustration">
      <defs>
        <linearGradient id="fbSky" x1="0" y1="0" x2="0" y2="1"><stop offset="0%%" stop-color="%s"/><stop offset="100%%" stop-color="%s"/></linearGradient>
      </defs>
      <rect width="360" height="220" fill="url(#fbSky)"/>
      <circle cx="282" cy="58" r="26" fill="#FEF08A"/>
      <path d="M0 148 Q90 132 180 148 T360 148 L360 220 L0 220 Z" fill="%s"/>
      <path d="M0 172 Q90 158 180 172 T360 172 L360 220 L0 220 Z" fill="%s" opacity="0.8"/>
      <polygon points="145,142 185,142 175,156 155,156" fill="#F8FAFC"/>
      <polygon points="165,78 165,138 198,138" fill="#FFFFFF"/>
      <polygon points="162,92 162,138 140,138" fill="#FFE4E6"/>
      <rect x="64" y="96" width="16" height="52" fill="#F8FAFC"/>
      <polygon points="60,96 84,96 72,78" fill="%s"/>
    </svg>`, skyTop, skyBot, seaDeep, seaLight, stampColor)
	if !fallbackUsed {
		photoMarkup = fmt.Sprintf(`<img src="%s" alt="Birthday Photo" style="width:100%%;height:100%%;object-fit:cover;display:block;" />`, escHTML(photoURL))
	}

	isPortrait := ratio == "9:16"
	cardW, cardH := "76%", "72%"
	titleSize, recSize, msgSize := "34px", "30px", "22px"
	photoBoxW, photoBoxH := "360px", "210px"
	if isPortrait {
		cardW, cardH = "84%", "64%"
		titleSize, recSize, msgSize = "26px", "24px", "18px"
		photoBoxW, photoBoxH = "320px", "200px"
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
    background: linear-gradient(180deg, %s 0%%, %s 58%%, %s 100%%);
    color: %s;
    font-family: "Georgia", "Songti SC", "PingFang SC", "Microsoft YaHei", serif;
  }
  #stage {
    position: relative; width: 100vw; height: 100vh; overflow: hidden;
    display: flex; align-items: center; justify-content: center;
  }
  #seaside-bg {
    position: absolute; inset: 0; width: 100%%; height: 100%%;
  }
  #obj-postcard {
    position: relative; width: %s; height: %s;
    background: %s; color: %s; border-radius: 14px;
    border: 2px solid rgba(15,23,42,0.14);
    box-shadow: 0 22px 48px rgba(15,23,42,0.28);
    padding: 28px 32px; overflow: hidden;
    display: flex; flex-direction: column; align-items: center; justify-content: center;
  }
  .paper-grain {
    position: absolute; inset: 10px; border: 1.5px dashed rgba(15,23,42,0.18);
    border-radius: 10px; pointer-events: none;
  }
  .scene {
    position: absolute; inset: 24px 28px; display: flex; flex-direction: column;
    align-items: center; justify-content: center; text-align: center;
  }
  #obj-opening-title {
    font-size: %s; font-weight: 700; margin: 0 0 10px 0;
    max-width: 100%%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
  }
  #obj-recipient {
    font-size: %s; font-weight: 700; color: %s; margin: 0 0 14px 0;
    max-width: 100%%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
  }
  #obj-message {
    font-size: %s; line-height: 1.55; margin: 0; max-width: 92%%;
    word-break: break-word;
  }
  #obj-photo-slot {
    width: %s; height: %s; max-width: 92%%; max-height: 76%%;
    background: #FFFFFF; padding: 10px 10px 26px 10px; border-radius: 8px;
    box-shadow: 0 12px 26px rgba(15,23,42,0.22); overflow: hidden;
  }
  #obj-postmark {
    width: 112px; height: 112px; border-radius: 50%%;
    border: 3px double %s; color: %s;
    display: flex; flex-direction: column; align-items: center; justify-content: center;
    margin-bottom: 14px; font-family: ui-monospace, monospace; font-weight: 700;
  }
  #obj-postmark-loc { font-size: 13px; letter-spacing: 0.08em; max-width: 96px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  #obj-postmark-date { font-size: 12px; margin-top: 4px; max-width: 96px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  #obj-signoff {
    font-size: 24px; font-weight: 700; max-width: 100%%;
    overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
  }
</style>
</head>
<body>
<div id="stage">
  <svg id="seaside-bg" viewBox="0 0 960 540" preserveAspectRatio="xMidYMid slice" xmlns="http://www.w3.org/2000/svg" data-cv-obj="obj-seaside-waves" data-cv-role="background">
    <circle cx="780" cy="110" r="46" fill="#FEF08A" opacity="0.92"/>
    <path id="wave-1" d="M-80 390 Q80 360 240 390 T560 390 T880 390 T1120 390 L1120 560 L-80 560 Z" fill="%s" opacity="0.88"/>
    <path id="wave-2" d="M-80 435 Q80 408 240 435 T560 435 T880 435 T1120 435 L1120 560 L-80 560 Z" fill="%s" opacity="0.72"/>
  </svg>
  <div id="obj-postcard" data-cv-obj="obj-postcard" data-cv-role="hero_subject">
    <div class="paper-grain"></div>
    <div class="scene" id="sc-s01" data-cv-scene="s01_seaside_open">
      <h1 id="obj-opening-title" data-cv-obj="obj-opening-title" data-cv-role="headline" data-cv-text="obj-opening-title">%s</h1>
    </div>
    <div class="scene" id="sc-s02" data-cv-scene="s02_greeting_card">
      <h2 id="obj-recipient" data-cv-obj="obj-recipient" data-cv-role="headline" data-cv-text="obj-recipient">%s</h2>
      <p id="obj-message" data-cv-obj="obj-message" data-cv-role="callout" data-cv-text="obj-message">%s</p>
    </div>
    <div class="scene" id="sc-s03" data-cv-scene="s03_postcard_flip_photo">
      <div id="obj-photo-slot" data-cv-obj="obj-photo-slot" data-cv-role="hero_subject">%s</div>
    </div>
    <div class="scene" id="sc-s04" data-cv-scene="s04_postmark_closing">
      <div id="obj-postmark" data-cv-obj="obj-postmark" data-cv-role="callout">
        <span id="obj-postmark-loc" data-cv-text="obj-postmark-loc">%s</span>
        <span id="obj-postmark-date" data-cv-text="obj-postmark-date">%s</span>
      </div>
      <div id="obj-signoff" data-cv-obj="obj-signoff" data-cv-role="headline" data-cv-text="obj-signoff">%s</div>
    </div>
  </div>
</div>
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script>
(function () {
  const DURATION = 10;
  const SEED = %d;
  if (window.CanvloomMotion && window.CanvloomMotion.createRng) {
    window.CanvloomMotion.createRng(SEED);
  }
  const tl = gsap.timeline({ paused: true });
  tl.set(['#sc-s01', '#sc-s02', '#sc-s03', '#sc-s04'], { autoAlpha: 0 });

  // Continuous deterministic seaside wave motion across full 10s
  tl.to('#wave-1', { x: 48, duration: 5, ease: 'sine.inOut', yoyo: true, repeat: 1 }, 0);
  tl.to('#wave-2', { x: -42, duration: 5, ease: 'sine.inOut', yoyo: true, repeat: 1 }, 0);

  // s01: 0.0 - 2.4 postcard entrance & opening title
  tl.fromTo('#obj-postcard', { y: 40, scale: 0.94, opacity: 0.85 }, { y: 0, scale: 1, opacity: 1, duration: 0.7, ease: 'power2.out' }, 0);
  tl.fromTo('#sc-s01', { autoAlpha: 0, y: 12 }, { autoAlpha: 1, y: 0, duration: 0.55 }, 0.15);
  tl.to('#sc-s01', { autoAlpha: 0, y: -10, duration: 0.35 }, 2.05);

  // s02: 2.4 - 5.2 postcard flip pulse & birthday greeting
  tl.to('#obj-postcard', { scaleX: 0.96, duration: 0.18, yoyo: true, repeat: 1 }, 2.35);
  tl.fromTo('#sc-s02', { autoAlpha: 0, y: 14 }, { autoAlpha: 1, y: 0, duration: 0.55 }, 2.45);
  tl.to('#sc-s02', { autoAlpha: 0, y: -10, duration: 0.35 }, 4.85);

  // s03: 5.2 - 7.8 photo card parallax drop
  tl.fromTo('#sc-s03', { autoAlpha: 0, scale: 0.92, rotation: -3 }, { autoAlpha: 1, scale: 1, rotation: 0, duration: 0.6, ease: 'power2.out' }, 5.2);
  tl.to('#sc-s03', { autoAlpha: 0, scale: 0.96, duration: 0.35 }, 7.45);

  // s04: 7.8 - 10.0 postmark stamp & signoff
  tl.fromTo('#sc-s04', { autoAlpha: 0 }, { autoAlpha: 1, duration: 0.35 }, 7.8);
  tl.fromTo('#obj-postmark', { scale: 1.5, opacity: 0, rotation: -18 }, { scale: 1, opacity: 1, rotation: -8, duration: 0.45, ease: 'back.out(1.6)' }, 8.0);

  if (window.CanvloomMotion && window.CanvloomMotion.registerTimeline) {
    window.CanvloomMotion.registerTimeline(tl, DURATION);
  }
})();
</script>
</body>
</html>`,
		escHTML(openingTitle), skyTop, skyBot, seaDeep, inkColor,
		cardW, cardH, paperBG, inkColor,
		titleSize, recSize, stampColor, msgSize, photoBoxW, photoBoxH, stampColor, stampColor,
		seaDeep, seaLight,
		escHTML(openingTitle), escHTML(recipient), escHTML(message),
		photoMarkup, escHTML(locationText), escHTML(dateText), escHTML(signoff),
		seed,
	)

	motionSpec := &spec.MotionSpec{
		SchemaVersion: spec.SchemaVersionV2,
		Title:         openingTitle,
		Intent: spec.Intent{
			Type:      "personal_celebration",
			Objective: fmt.Sprintf("Deterministic seaside birthday postcard for %s", recipient),
		},
		Canvas: spec.CanvasSpec{Width: w, Height: h, FPS: 24, Duration: 10},
		Seed:   seed,
		ArtDirection: spec.ArtDirection{
			Concept:        "Warm seaside horizon with tactile paper postcard and postmark lockup",
			Palette:        []string{paperBG, inkColor, skyTop, stampColor},
			Typography:     "Warm editorial serif hierarchy with monospace postmark stamp",
			Composition:    "Centered postcard frame with strict non-overlapping safe-area text & photo slots",
			MotionLanguage: "Gentle ocean wave sway, crisp postcard flip, polaroid drop, and ink stamp lockup",
		},
		Scenes: []spec.Scene{
			{
				ID: "s01_seaside_open", Start: 0, End: 2.4, Purpose: "seaside_postcard_opening", Visual: "Ocean waves and postcard entrance with opening title", Engine: "gsap-svg",
				Objects: []spec.SceneObject{
					{ID: "obj-seaside-waves", Label: "Seaside Waves", Role: "background", RenderKind: "svg", Lifecycle: [2]float64{0, 10}, PersistsAcrossScenes: true},
					{ID: "obj-postcard", Label: "Postcard Frame", Role: "hero_subject", RenderKind: "html", Lifecycle: [2]float64{0, 10}, PersistsAcrossScenes: true},
					{ID: "obj-opening-title", Label: "Opening Title", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{0.15, 2.4}, CopyText: openingTitle, EditableProps: []string{"text", "color"}},
				},
			},
			{
				ID: "s02_greeting_card", Start: 2.4, End: 5.2, Purpose: "birthday_greeting_reveal", Visual: "Recipient headline and warm birthday message", Engine: "gsap-html",
				Objects: []spec.SceneObject{
					{ID: "obj-recipient", Label: "Recipient", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{2.4, 5.2}, CopyText: recipient, EditableProps: []string{"text", "color"}},
					{ID: "obj-message", Label: "Birthday Message", Role: "callout", RenderKind: "html", Lifecycle: [2]float64{2.4, 5.2}, CopyText: message, EditableProps: []string{"text"}},
				},
			},
			{
				ID: "s03_postcard_flip_photo", Start: 5.2, End: 7.8, Purpose: "postcard_flip_photo_slot", Visual: "Polaroid photo slot or bespoke seaside fallback illustration", Engine: "gsap-svg",
				Objects: []spec.SceneObject{
					{ID: "obj-photo-slot", Label: "Photo Slot", Role: "hero_subject", RenderKind: "svg", Lifecycle: [2]float64{5.2, 7.8}, EditableProps: []string{"visibility", "scale"}},
				},
			},
			{
				ID: "s04_postmark_closing", Start: 7.8, End: 10.0, Purpose: "postmark_stamp_signoff", Visual: "Postmark stamp with location/date and sender signoff", Engine: "gsap-html",
				Objects: []spec.SceneObject{
					{ID: "obj-postmark", Label: "Postmark Stamp", Role: "callout", RenderKind: "html", Lifecycle: [2]float64{7.8, 10.0}, CopyText: locationText + " " + dateText, EditableProps: []string{"text"}},
					{ID: "obj-signoff", Label: "Sender Signoff", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{7.8, 10.0}, CopyText: signoff, EditableProps: []string{"text", "color"}},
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
			"openingTitle": openingTitle,
			"recipient":    recipient,
			"message":      message,
			"dateText":     dateText,
			"locationText": locationText,
			"signoff":      signoff,
			"palette":      paletteName,
		},
		FallbackUsed: fallbackUsed,
	}
}
