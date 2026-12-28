package templates

import (
	"fmt"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

// SeasideBirthdayPostcardSpec returns the authoritative T5 productized TemplateSpec for
// `tpl-seaside-birthday-postcard` (海边生日明信片短片) covering all 13 narrative beats
// and 5 deterministic SFX anchors + lightweight birthday BGM slot.
func SeasideBirthdayPostcardSpec() TemplateSpec {
	return TemplateSpec{
		SchemaVersion: TemplateSchemaVersion,
		TemplateID:    TemplateIDSeasideBirthdayPostcard,
		Version:       "1.1.0-t5",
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
			{SlotID: "openingTitle", Kind: "text", Required: true, MaxChars: 24, DefaultValue: "今天的海，想寄给你", SceneIDs: []string{"s01_seaside_open"}, EditableProps: []string{"text", "color"}},
			{SlotID: "recipient", Kind: "text", Required: true, MaxChars: 18, DefaultValue: "Dear 林夏", SceneIDs: []string{"s02_greeting_card"}, EditableProps: []string{"text", "color"}},
			{SlotID: "postcardNote", Kind: "text", Required: false, MaxChars: 24, DefaultValue: "下一次看海，我们一起", SceneIDs: []string{"s03_postcard_flip_photo"}, EditableProps: []string{"text", "color"}},
			{SlotID: "message", Kind: "text", Required: true, MaxChars: 52, DefaultValue: "愿你新的一岁如海风自由，所行皆坦途，生日快乐！", SceneIDs: []string{"s04_postmark_closing"}, EditableProps: []string{"text"}},
			{SlotID: "closingTitle", Kind: "text", Required: false, MaxChars: 24, DefaultValue: "今天的海，寄给过生日的你", SceneIDs: []string{"s04_postmark_closing"}, EditableProps: []string{"text", "color"}},
			{SlotID: "photoUrl", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s02_greeting_card"}, EditableProps: []string{"visibility", "scale"}},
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
			{SceneID: "s01_seaside_open", StartSec: 0.0, EndSec: 2.2, Role: "seaside_note_heart_cloud", CameraPreset: "gentle_pan", LockedLayout: true},
			{SceneID: "s02_greeting_card", StartSec: 2.2, EndSec: 4.6, Role: "photo_heart_collage", CameraPreset: "steady_card", LockedLayout: true},
			{SceneID: "s03_postcard_flip_photo", StartSec: 4.6, EndSec: 7.4, Role: "postcard_cake_candle_smoke", CameraPreset: "parallax_tilt", LockedLayout: true},
			{SceneID: "s04_postmark_closing", StartSec: 7.4, EndSec: 10.0, Role: "handwritten_blessing_closing_note", CameraPreset: "steady_hold", LockedLayout: true},
		},
		AudioPlan: TemplateAudioPlan{
			BGMSlot: TemplateAudioAssetRef{
				AssetID:         "t5-audio-birthday-bgm-placeholder",
				Kind:            "bgm",
				Event:           "lightweight_birthday_seaside_bgm",
				TimeSec:         0.0,
				DurationSec:     10.0,
				FadeInSec:       0.8,
				FadeOutSec:      1.2,
				VolumeDB:        -15,
				PlaceholderKind: "synthetic_test_tone",
				FixtureTags:     append([]string(nil), SyntheticFixtureTags...),
				License:         "MIT-synthetic-placeholder",
				SHA256:          sha256Hex("t5-audio-birthday-bgm-placeholder:v1.1"),
			},
			SFXCues: []TemplateAudioAssetRef{
				{AssetID: "t5-sfx-seaside-waves", Kind: "sfx", CueID: "ocean_waves_bed", Event: "ocean_waves_ambience", TimeSec: 0.0, DurationSec: 10.0, VolumeDB: -18, PlaceholderKind: "synthetic_test_tone", FixtureTags: append([]string(nil), SyntheticFixtureTags...), License: "MIT-synthetic-placeholder", SHA256: sha256Hex("t5-sfx-seaside-waves:v1.1")},
				{AssetID: "t5-sfx-photo-drop", Kind: "sfx", CueID: "photo_card_drop", Event: "photo_polaroid_drop", TimeSec: 2.3, DurationSec: 0.45, VolumeDB: -7, PlaceholderKind: "synthetic_test_tone", FixtureTags: append([]string(nil), SyntheticFixtureTags...), License: "MIT-synthetic-placeholder", SHA256: sha256Hex("t5-sfx-photo-drop:v1.1")},
				{AssetID: "t5-sfx-paper-flip", Kind: "sfx", CueID: "paper_page_flip", Event: "paper_card_flip", TimeSec: 4.6, DurationSec: 0.45, VolumeDB: -8, PlaceholderKind: "synthetic_test_tone", FixtureTags: append([]string(nil), SyntheticFixtureTags...), License: "MIT-synthetic-placeholder", SHA256: sha256Hex("t5-sfx-paper-flip:v1.1")},
				{AssetID: "t5-sfx-candle-blow", Kind: "sfx", CueID: "candle_blow_out", Event: "sea_breeze_candle_blowout", TimeSec: 6.2, DurationSec: 0.5, VolumeDB: -6, PlaceholderKind: "synthetic_test_tone", FixtureTags: append([]string(nil), SyntheticFixtureTags...), License: "MIT-synthetic-placeholder", SHA256: sha256Hex("t5-sfx-candle-blow:v1.1")},
				{AssetID: "t5-sfx-postmark-stamp", Kind: "sfx", CueID: "postmark_stamp", Event: "ink_postmark_stamp", TimeSec: 8.5, DurationSec: 0.35, VolumeDB: -6, PlaceholderKind: "synthetic_test_tone", FixtureTags: append([]string(nil), SyntheticFixtureTags...), License: "MIT-synthetic-placeholder", SHA256: sha256Hex("t5-sfx-postmark-stamp:v1.1")},
			},
			IsTestFixture: true,
			FixtureTags:   append([]string(nil), SyntheticFixtureTags...),
		},
		AssetManifest: []TemplateAssetEntry{
			{AssetID: "t5-seaside-fallback-illustration", Kind: "inline_svg_fallback", License: "MIT", SHA256: sha256Hex("t5-seaside-fallback-illustration:v1.1"), Note: "Deterministic seaside lighthouse, sailboat & sunset fallback SVG cards rendered when optional photoUrl is omitted"},
			{AssetID: "t5-audio-birthday-bgm-placeholder", Kind: "synthetic_audio_placeholder", License: "MIT-synthetic-placeholder", SHA256: sha256Hex("t5-audio-birthday-bgm-placeholder:v1.1"), Note: "Synthetic test fixture placeholder; real licensed commercial audio must be bound via asset governance"},
		},
		Security: TemplateSecuritySpec{
			StrictCSP:                 true,
			Sandbox:                   "allow-scripts",
			ExternalNetworkForbidden:  true,
			DeterministicSeedRequired: true,
		},
	}
}

// RenderSeasideBirthdayPostcard produces a deterministic 13-beat MotionSpec 2.0 + Strict-CSP HTML5
// seaside birthday postcard film with 0 LLM calls.
func RenderSeasideBirthdayPostcard(p RenderParams) *RenderResult {
	tpl := SeasideBirthdayPostcardSpec()
	ratio, w, h := normalizeAspectRatio(p.AspectRatio)
	seed := p.Seed
	if seed <= 0 {
		seed = 20270618
	}

	openingTitle := clampText(p.TextSlots["openingTitle"], "今天的海，想寄给你", 24)
	recipient := clampText(p.TextSlots["recipient"], "Dear 林夏", 18)
	postcardNote := clampText(p.TextSlots["postcardNote"], "下一次看海，我们一起", 24)
	message := clampText(p.TextSlots["message"], "愿你新的一岁如海风自由，所行皆坦途，生日快乐！", 52)
	closingTitle := clampText(p.TextSlots["closingTitle"], "今天的海，寄给过生日的你", 24)
	dateText := clampText(p.TextSlots["dateText"], "2027.06.18", 20)
	locationText := clampText(p.TextSlots["locationText"], "SANYA BAY", 20)
	signoff := clampText(p.TextSlots["signoff"], "With Warmth · 挚友留", 24)

	paletteName := strings.TrimSpace(p.Palette)
	skyTop, skyBot, seaDeep, seaLight, paperBG, inkColor, accentColor := "#0284C7", "#BAE6FD", "#0369A1", "#38BDF8", "#FFFDF8", "#0F172A", "#E11D48"
	if paletteName == "warm_sunset" {
		skyTop, skyBot, seaDeep, seaLight, paperBG, inkColor, accentColor = "#EA580C", "#FDE68A", "#1E3A5F", "#FB923C", "#FFFBEB", "#1C1917", "#BE123C"
	} else {
		paletteName = "azure_breeze"
	}

	photoURL := sanitizeLocalAssetURL(p.AssetSlots["photoUrl"])
	fallbackUsed := photoURL == ""

	// Build 6 polaroid cards arranged in a clean, non-overlapping symmetrical heart formation.
	type polaroidPos struct {
		leftPct float64
		topPct  float64
		rotDeg  int
		fromX   int
		fromY   int
		hue     string
		caption string
	}
	positions := []polaroidPos{
		{24, 18, -8, -140, -60, "#38BDF8", "海风"},
		{60, 18, 8, 140, -60, "#F472B6", "晴空"},
		{15, 42, -10, -160, 30, "#FBBF24", "浪花"},
		{69, 42, 10, 160, 30, "#34D399", "微光"},
		{29, 64, -5, -100, 110, "#A78BFA", "海岸"},
		{55, 64, 5, 100, 110, "#FB7185", "星愿"},
	}
	if ratio == "9:16" {
		positions = []polaroidPos{
			{16, 20, -6, -120, -50, "#38BDF8", "海风"},
			{58, 20, 6, 120, -50, "#F472B6", "晴空"},
			{8, 42, -8, -140, 20, "#FBBF24", "浪花"},
			{66, 42, 8, 140, 20, "#34D399", "微光"},
			{22, 64, -4, -90, 90, "#A78BFA", "海岸"},
			{52, 64, 4, 90, 90, "#FB7185", "星愿"},
		}
	}

	var polaroidHTML strings.Builder
	for i, pos := range positions {
		var inner string
		if !fallbackUsed {
			inner = fmt.Sprintf(`<img src="%s" alt="Birthday Memory %d" style="width:100%%;height:100%%;object-fit:cover;display:block;" />`, escHTML(photoURL), i+1)
		} else {
			inner = fmt.Sprintf(`<svg viewBox="0 0 120 82" width="100%%" height="100%%" xmlns="http://www.w3.org/2000/svg" aria-label="Fallback Seaside Illustration %d">
        <rect width="120" height="82" fill="%s" opacity="0.28"/>
        <circle cx="92" cy="22" r="10" fill="#FEF08A"/>
        <path d="M0 54 Q30 46 60 54 T120 54 L120 82 L0 82 Z" fill="%s"/>
        <polygon points="52,52 68,52 64,58 56,58" fill="#FFFFFF"/>
        <polygon points="60,26 60,50 74,50" fill="#FFFDF8"/>
      </svg>`, i+1, pos.hue, seaDeep)
		}
		fbTag := ""
		if fallbackUsed {
			fbTag = `<span class="fb-tag">缺省插画</span>`
		}
		polaroidHTML.WriteString(fmt.Sprintf(
			`<div class="polaroid" id="pol-%d" data-from-x="%d" data-from-y="%d" data-rot="%d" style="left:%.1f%%;top:%.1f%%;">
        <div class="polaroid-pic">%s%s</div>
        <div class="polaroid-cap">%s</div>
      </div>`,
			i, pos.fromX, pos.fromY, pos.rotDeg, pos.leftPct, pos.topPct, inner, fbTag, pos.caption,
		))
	}

	isPortrait := ratio == "9:16"
	noteW, noteH := "72%", "70%"
	titleSize, recSize, noteSize, msgSize, closeSize, smokeSize := "30px", "22px", "26px", "20px", "28px", "36px"
	polW, polH := "132px", "104px"
	if isPortrait {
		noteW, noteH = "86%", "66%"
		titleSize, recSize, noteSize, msgSize, closeSize, smokeSize = "24px", "19px", "22px", "17px", "22px", "28px"
		polW, polH = "108px", "88px"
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
    background: linear-gradient(180deg, %s 0%%, %s 54%%, %s 100%%);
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
  /* Beat 4: Heart-shaped cloud floating coherently above the ocean horizon */
  #obj-heart-cloud {
    position: absolute; top: 8%%; left: 50%%; transform: translateX(-50%%);
    width: 170px; height: 112px; pointer-events: none; z-index: 2;
  }
  /* Beat 1 & 12: Tactile Seaside Social Note Card */
  #obj-postcard {
    position: relative; z-index: 4; width: %s; height: %s;
    background: %s; color: %s; border-radius: 18px;
    border: 2px solid rgba(15,23,42,0.12);
    box-shadow: 0 24px 54px rgba(15,23,42,0.28);
    overflow: hidden;
  }
  .paper-grain {
    position: absolute; inset: 10px; border: 1.5px dashed rgba(15,23,42,0.16);
    border-radius: 12px; pointer-events: none; z-index: 1;
  }
  .note-topbar {
    position: absolute; top: 16px; left: 22px; right: 22px; z-index: 3;
    display: flex; align-items: center; justify-content: space-between;
    font-size: 12px; color: rgba(15,23,42,0.62);
    border-bottom: 1px solid rgba(15,23,42,0.08); padding-bottom: 8px;
  }
  .note-author { display: flex; align-items: center; gap: 8px; font-weight: 600; }
  .note-avatar {
    width: 24px; height: 24px; border-radius: 50%%;
    background: linear-gradient(135deg, %s, %s);
    display: inline-block;
  }
  .scene {
    position: absolute; inset: 48px 24px 20px 24px; z-index: 2;
    display: flex; flex-direction: column; align-items: center; justify-content: center;
    text-align: center;
  }
  #obj-opening-title {
    font-size: %s; font-weight: 700; margin: 0 0 14px 0;
    max-width: 94%%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
  }
  /* Beat 3: Interactive Heart Button */
  #obj-like-heart {
    display: inline-flex; align-items: center; gap: 8px;
    padding: 8px 18px; border-radius: 999px;
    background: rgba(225,29,72,0.08); border: 1.5px solid rgba(225,29,72,0.28);
    font-size: 14px; font-weight: 700; color: %s;
  }
  /* Beats 5 & 6: 6-Polaroid Heart Collage */
  #obj-photo-slot {
    position: relative; width: 100%%; height: 100%%;
  }
  .polaroid {
    position: absolute; width: %s; height: %s;
    background: #FFFFFF; padding: 6px 6px 18px 6px; border-radius: 6px;
    box-shadow: 0 10px 22px rgba(15,23,42,0.2);
    display: flex; flex-direction: column;
  }
  .polaroid-pic {
    position: relative; flex: 1; overflow: hidden; border-radius: 3px; background: #E0F2FE;
  }
  .polaroid-cap {
    font-size: 10px; color: #475569; margin-top: 3px; font-weight: 600; letter-spacing: 0.06em;
  }
  .fb-tag {
    position: absolute; right: 3px; bottom: 3px; font-size: 8px;
    background: rgba(15,23,42,0.72); color: #FFF; padding: 1px 4px; border-radius: 3px;
  }
  #obj-recipient {
    position: absolute; left: 50%%; top: 44%%; transform: translate(-50%%, -50%%);
    background: rgba(255,253,248,0.95); padding: 6px 16px; border-radius: 999px;
    border: 1.5px solid %s; font-size: %s; font-weight: 700; color: %s;
    max-width: 72%%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
    box-shadow: 0 8px 18px rgba(15,23,42,0.14); z-index: 5;
  }
  /* Beats 7-10: Postcard Note, Strawberry Cake, Breeze, Candle Smoke "Happy Birthday" */
  #obj-smoke-text {
    font-family: "Georgia", "Brush Script MT", cursive, serif;
    font-style: italic; font-weight: 700; font-size: %s;
    color: %s; letter-spacing: 0.04em; margin: 0 0 6px 0;
    text-shadow: 0 2px 10px rgba(255,255,255,0.9);
  }
  #obj-postcard-note {
    font-size: %s; font-weight: 700; color: %s; margin: 0 0 10px 0;
    padding: 6px 16px; border-radius: 8px; background: rgba(254,243,199,0.55);
    border: 1px solid rgba(15,23,42,0.1); max-width: 92%%;
    overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
  }
  #obj-birthday-cake {
    width: 196px; height: 144px; position: relative;
  }
  /* Beats 11-13: Handwritten Blessing + Closing Seaside Note + Closing Title */
  #obj-message-wrap {
    max-width: 90%%; margin: 0 0 12px 0; overflow: hidden;
  }
  #obj-message {
    font-size: %s; line-height: 1.55; margin: 0; color: %s;
    font-style: italic; word-break: break-word;
  }
  #obj-closing-title {
    font-size: %s; font-weight: 700; color: %s; margin: 0 0 10px 0;
    max-width: 94%%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
  }
  .closing-meta {
    display: flex; align-items: center; justify-content: center; gap: 14px; margin-top: 4px;
  }
  #obj-postmark {
    width: 82px; height: 82px; border-radius: 50%%;
    border: 2.5px double %s; color: %s;
    display: flex; flex-direction: column; align-items: center; justify-content: center;
    font-family: ui-monospace, monospace; font-weight: 700; flex-shrink: 0;
  }
  #obj-postmark-loc { font-size: 10px; max-width: 72px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  #obj-postmark-date { font-size: 9px; margin-top: 2px; max-width: 72px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  #obj-signoff {
    font-size: 18px; font-weight: 700; max-width: 240px;
    overflow: hidden; text-overflow: ellipsis; white-space: nowrap;
  }
</style>
</head>
<body>
<div id="stage">
  <!-- Seaside horizon & swaying ocean waves -->
  <svg id="seaside-bg" viewBox="0 0 960 540" preserveAspectRatio="xMidYMid slice" xmlns="http://www.w3.org/2000/svg" data-cv-obj="obj-seaside-waves" data-cv-role="background">
    <circle cx="810" cy="96" r="42" fill="#FEF08A" opacity="0.92"/>
    <path id="wave-1" d="M-80 390 Q80 362 240 390 T560 390 T880 390 T1120 390 L1120 560 L-80 560 Z" fill="%s" opacity="0.9"/>
    <path id="wave-2" d="M-80 436 Q80 410 240 436 T560 436 T880 436 T1120 436 L1120 560 L-80 560 Z" fill="%s" opacity="0.75"/>
  </svg>

  <!-- Beat 4: Heart-shaped cloud rising above the sea horizon -->
  <svg id="obj-heart-cloud" viewBox="0 0 180 120" xmlns="http://www.w3.org/2000/svg" data-cv-obj="obj-heart-cloud" data-cv-role="callout">
    <path d="M90 104 C62 84 26 64 26 38 C26 20 40 10 56 10 C70 10 82 18 90 30 C98 18 110 10 124 10 C140 10 154 20 154 38 C154 64 118 84 90 104 Z" fill="#FFFFFF" opacity="0.94"/>
    <circle cx="52" cy="36" r="20" fill="#FFF1F2" opacity="0.75"/>
    <circle cx="128" cy="36" r="20" fill="#FFF1F2" opacity="0.75"/>
  </svg>

  <!-- Main Seaside Social Note & Postcard Container -->
  <div id="obj-postcard" data-cv-obj="obj-postcard" data-cv-role="hero_subject">
    <div class="paper-grain"></div>
    <div class="note-topbar">
      <div class="note-author"><span class="note-avatar"></span><span>海边笔记 · %s</span></div>
      <span>%s</span>
    </div>

    <!-- Scene 1 (0.0-2.2s): Beats 1-4 Seaside Note Open + Opening Title + Like Heart + Heart Cloud -->
    <div class="scene" id="sc-s01" data-cv-scene="s01_seaside_open">
      <h1 id="obj-opening-title" data-cv-obj="obj-opening-title" data-cv-role="headline" data-cv-text="obj-opening-title">%s</h1>
      <div id="obj-like-heart" data-cv-obj="obj-like-heart" data-cv-role="callout">
        <svg id="heart-icon" width="20" height="20" viewBox="0 0 24 24" xmlns="http://www.w3.org/2000/svg">
          <path id="heart-path" d="M12 21.35l-1.45-1.32C5.4 15.36 2 12.28 2 8.5 2 5.42 4.42 3 7.5 3c1.74 0 3.41.81 4.5 2.09C13.09 3.81 14.76 3 16.5 3 19.58 3 22 5.42 22 8.5c0 3.78-3.4 6.86-8.55 11.54L12 21.35z" fill="none" stroke="%s" stroke-width="2"/>
        </svg>
        <span id="heart-label">点亮海边心意</span>
      </div>
    </div>

    <!-- Scene 2 (2.2-4.6s): Beats 5-6 Photos Fly In & Form Symmetrical Heart -->
    <div class="scene" id="sc-s02" data-cv-scene="s02_greeting_card">
      <div id="obj-photo-slot" data-cv-obj="obj-photo-slot" data-cv-role="hero_subject">
        %s
        <div id="obj-recipient" data-cv-obj="obj-recipient" data-cv-role="headline" data-cv-text="obj-recipient">%s</div>
      </div>
    </div>

    <!-- Scene 3 (4.6-7.4s): Beats 7-10 Postcard Note + Strawberry Cake + Sea Breeze + Candle Smoke "Happy Birthday" -->
    <div class="scene" id="sc-s03" data-cv-scene="s03_postcard_flip_photo">
      <div id="obj-smoke-text" data-cv-obj="obj-smoke-text" data-cv-role="headline" data-cv-text="obj-smoke-text">Happy Birthday</div>
      <div id="obj-postcard-note" data-cv-obj="obj-postcard-note" data-cv-role="callout" data-cv-text="obj-postcard-note">%s</div>
      <svg id="obj-birthday-cake" viewBox="0 0 220 160" xmlns="http://www.w3.org/2000/svg" data-cv-obj="obj-birthday-cake" data-cv-role="hero_subject">
        <!-- Sea breeze ribbons (Beat 9) -->
        <g id="obj-sea-breeze" opacity="0">
          <path d="M10 46 Q52 34 94 46" stroke="#38BDF8" stroke-width="3" fill="none" stroke-linecap="round"/>
          <path d="M22 60 Q68 50 112 58" stroke="#7DD3FC" stroke-width="2.5" fill="none" stroke-linecap="round"/>
        </g>
        <!-- Candle smoke plume (Beat 10) -->
        <path id="obj-candle-smoke" d="M110 42 C102 28 118 18 110 4" stroke="#94A3B8" stroke-width="3" fill="none" stroke-linecap="round" opacity="0"/>
        <!-- Candle & animated flame (Beats 8-9) -->
        <rect x="104" y="46" width="12" height="32" rx="3" fill="#FDA4AF"/>
        <line x1="104" y1="54" x2="116" y2="58" stroke="#FFFFFF" stroke-width="2"/>
        <line x1="104" y1="64" x2="116" y2="68" stroke="#FFFFFF" stroke-width="2"/>
        <g id="obj-candle-flame">
          <path d="M110 22 C117 32 117 42 110 46 C103 42 103 32 110 22 Z" fill="#F59E0B"/>
          <path d="M110 30 C113 35 113 41 110 44 C107 41 107 35 110 30 Z" fill="#FEF08A"/>
        </g>
        <!-- Strawberry Birthday Cake Body -->
        <ellipse cx="110" cy="144" rx="82" ry="12" fill="#CBD5E1"/>
        <rect x="46" y="88" width="128" height="52" rx="12" fill="#FFF1F2" stroke="#FDA4AF" stroke-width="2"/>
        <path d="M46 96 Q62 110 78 96 T110 96 T142 96 T174 96 L174 88 Q174 78 164 78 L56 78 Q46 78 46 88 Z" fill="#FB7185"/>
        <!-- Fresh Strawberries -->
        <circle cx="72" cy="78" r="9" fill="#E11D48"/><circle cx="110" cy="76" r="9" fill="#E11D48"/><circle cx="148" cy="78" r="9" fill="#E11D48"/>
        <path d="M68 70 L72 65 L76 70 Z M106 68 L110 63 L114 68 Z M144 70 L148 65 L152 70 Z" fill="#16A34A"/>
      </svg>
    </div>

    <!-- Scene 4 (7.4-10.0s): Beats 11-13 Handwritten Blessing + Return to Seaside Note + Closing Title -->
    <div class="scene" id="sc-s04" data-cv-scene="s04_postmark_closing">
      <div id="obj-message-wrap"><p id="obj-message" data-cv-obj="obj-message" data-cv-role="callout" data-cv-text="obj-message">%s</p></div>
      <h2 id="obj-closing-title" data-cv-obj="obj-closing-title" data-cv-role="headline" data-cv-text="obj-closing-title">%s</h2>
      <div class="closing-meta">
        <div id="obj-postmark" data-cv-obj="obj-postmark" data-cv-role="callout">
          <span id="obj-postmark-loc" data-cv-text="obj-postmark-loc">%s</span>
          <span id="obj-postmark-date" data-cv-text="obj-postmark-date">%s</span>
        </div>
        <div id="obj-signoff" data-cv-obj="obj-signoff" data-cv-role="headline" data-cv-text="obj-signoff">%s</div>
      </div>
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
  tl.set(['#sc-s02', '#sc-s03', '#sc-s04'], { autoAlpha: 0 });
  tl.set('#sc-s01', { autoAlpha: 1 });
  tl.set('#obj-heart-cloud', { autoAlpha: 0, y: 24, scale: 0.72 });
  tl.set('#obj-smoke-text', { autoAlpha: 0, y: 12 });

  // Continuous gentle ocean waves & subtle paper motion
  tl.to('#wave-1', { x: 46, duration: 5, ease: 'sine.inOut', yoyo: true, repeat: 1 }, 0);
  tl.to('#wave-2', { x: -40, duration: 5, ease: 'sine.inOut', yoyo: true, repeat: 1 }, 0);

  // Scene 1 (0.0-2.2s): Beats 1-4
  tl.fromTo('#obj-postcard', { y: 18, scale: 0.96 }, { y: 0, scale: 1, duration: 0.65, ease: 'power2.out' }, 0);
  tl.fromTo('#obj-opening-title', { y: 8, opacity: 0.85 }, { y: 0, opacity: 1, duration: 0.5 }, 0);
  // Beat 3: Light up heart
  tl.to('#heart-path', { attr: { fill: '%s' }, duration: 0.25 }, 0.95);
  tl.fromTo('#obj-like-heart', { scale: 1 }, { scale: 1.12, duration: 0.22, yoyo: true, repeat: 1 }, 0.95);
  // Beat 4: Heart cloud rises over ocean horizon
  tl.to('#obj-heart-cloud', { autoAlpha: 1, y: 0, scale: 1, duration: 0.65, ease: 'power2.out' }, 1.2);
  tl.to('#sc-s01', { autoAlpha: 0, y: -10, duration: 0.28 }, 2.02);

  // Scene 2 (2.2-4.6s): Beats 5-6 Photos fly in sequentially & lock into a heart
  tl.set('#sc-s02', { autoAlpha: 1 }, 2.2);
  for (let i = 0; i < 6; i++) {
    const el = document.getElementById('pol-' + i);
    if (!el) continue;
    const fx = parseFloat(el.dataset.fromX || '0');
    const fy = parseFloat(el.dataset.fromY || '0');
    const rot = parseFloat(el.dataset.rot || '0');
    tl.fromTo(el, { x: fx, y: fy, scale: 0.6, opacity: 0, rotation: rot * 2 }, { x: 0, y: 0, scale: 1, opacity: 1, rotation: rot, duration: 0.55, ease: 'back.out(1.3)' }, 2.25 + i * 0.2);
  }
  tl.fromTo('#obj-recipient', { scale: 0.8, opacity: 0 }, { scale: 1, opacity: 1, duration: 0.45, ease: 'back.out(1.4)' }, 3.35);
  tl.to('#sc-s02', { autoAlpha: 0, scale: 0.96, duration: 0.28 }, 4.35);

  // Scene 3 (4.6-7.4s): Beats 7-10 Postcard flip + Cake + Sea Breeze blows candle + Smoke "Happy Birthday"
  tl.to('#obj-postcard', { scaleX: 0.96, duration: 0.16, yoyo: true, repeat: 1 }, 4.55);
  tl.fromTo('#sc-s03', { autoAlpha: 0, y: 10 }, { autoAlpha: 1, y: 0, duration: 0.4 }, 4.6);
  tl.fromTo('#obj-postcard-note', { opacity: 0, y: -8 }, { opacity: 1, y: 0, duration: 0.45 }, 4.65);
  tl.fromTo('#obj-birthday-cake', { opacity: 0, y: 20, scale: 0.9 }, { opacity: 1, y: 0, scale: 1, duration: 0.55, ease: 'power2.out' }, 5.15);
  // Candle flame gentle flicker before breeze
  tl.to('#obj-candle-flame', { scaleY: 1.12, transformOrigin: '110px 44px', duration: 0.2, yoyo: true, repeat: 3 }, 5.4);
  // Beat 9: Sea breeze sweeps & blows out candle flame
  tl.fromTo('#obj-sea-breeze', { opacity: 0, x: -30 }, { opacity: 0.95, x: 32, duration: 0.45, ease: 'power1.inOut' }, 6.15);
  tl.to('#obj-sea-breeze', { opacity: 0, duration: 0.25 }, 6.65);
  tl.to('#obj-candle-flame', { opacity: 0, scale: 0.2, duration: 0.22 }, 6.35);
  // Beat 10: Candle smoke rises & writes readable "Happy Birthday"
  tl.fromTo('#obj-candle-smoke', { opacity: 0, y: 6 }, { opacity: 0.9, y: -12, duration: 0.5 }, 6.45);
  tl.to('#obj-smoke-text', { autoAlpha: 1, y: 0, duration: 0.55, ease: 'power2.out' }, 6.55);
  tl.to('#sc-s03', { autoAlpha: 0, duration: 0.28 }, 7.22);

  // Scene 4 (7.4-10.0s): Beats 11-13 Handwritten blessing + Return to seaside note + Closing Title
  tl.fromTo('#sc-s04', { autoAlpha: 0 }, { autoAlpha: 1, duration: 0.3 }, 7.4);
  tl.fromTo('#obj-message-wrap', { clipPath: 'inset(0 100%% 0 0)' }, { clipPath: 'inset(0 0%% 0 0)', duration: 0.85, ease: 'none' }, 7.45);
  tl.fromTo('#obj-closing-title', { opacity: 0, y: 10 }, { opacity: 1, y: 0, duration: 0.5, ease: 'power2.out' }, 7.9);
  tl.fromTo('#obj-postmark', { scale: 1.4, opacity: 0, rotation: -18 }, { scale: 1, opacity: 1, rotation: -8, duration: 0.4, ease: 'back.out(1.5)' }, 8.45);
  tl.fromTo('#obj-signoff', { opacity: 0, x: 10 }, { opacity: 1, x: 0, duration: 0.4 }, 8.55);

  if (window.CanvloomMotion && window.CanvloomMotion.registerTimeline) {
    window.CanvloomMotion.registerTimeline(tl, DURATION);
  }
})();
</script>
</body>
</html>`,
		escHTML(openingTitle), skyTop, skyBot, seaDeep, inkColor,
		noteW, noteH, paperBG, inkColor, skyTop, accentColor,
		titleSize, accentColor,
		polW, polH, accentColor, recSize, accentColor,
		smokeSize, accentColor, noteSize, inkColor,
		msgSize, inkColor, closeSize, accentColor, accentColor, accentColor,
		seaDeep, seaLight,
		escHTML(locationText), escHTML(dateText),
		escHTML(openingTitle), accentColor,
		polaroidHTML.String(), escHTML(recipient),
		escHTML(postcardNote),
		escHTML(message), escHTML(closingTitle),
		escHTML(locationText), escHTML(dateText), escHTML(signoff),
		seed, accentColor,
	)

	motionSpec := &spec.MotionSpec{
		SchemaVersion: spec.SchemaVersionV2,
		Title:         openingTitle,
		Intent: spec.Intent{
			Type:      "personal_celebration",
			Objective: fmt.Sprintf("13-beat deterministic seaside birthday postcard for %s", recipient),
		},
		Canvas: spec.CanvasSpec{Width: w, Height: h, FPS: 24, Duration: 10},
		Seed:   seed,
		ArtDirection: spec.ArtDirection{
			Concept:        "Warm seaside social note with heart cloud, polaroid heart collage, strawberry cake candle smoke, and handwritten closing",
			Palette:        []string{paperBG, inkColor, skyTop, accentColor},
			Typography:     "Warm editorial serif hierarchy with cursive sky smoke script and monospace postmark",
			Composition:    "Centered seaside note frame with strict non-overlapping safe-area text, heart collage, and cake slots",
			MotionLanguage: "Swaying waves, heart pulse, rising heart cloud, staggered polaroid heart, postcard flip, candle blowout, and handwritten reveal",
		},
		Scenes: []spec.Scene{
			{
				ID: "s01_seaside_open", Start: 0, End: 2.2, Purpose: "seaside_note_heart_cloud", Visual: "Seaside social note opening with title, lit heart, and rising heart cloud", Engine: "gsap-svg",
				Objects: []spec.SceneObject{
					{ID: "obj-seaside-waves", Label: "Seaside Waves", Role: "background", RenderKind: "svg", Lifecycle: [2]float64{0, 10}, PersistsAcrossScenes: true},
					{ID: "obj-postcard", Label: "Seaside Note Card", Role: "hero_subject", RenderKind: "html", Lifecycle: [2]float64{0, 10}, PersistsAcrossScenes: true},
					{ID: "obj-opening-title", Label: "Opening Title", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{0, 2.2}, CopyText: openingTitle, EditableProps: []string{"text", "color"}},
					{ID: "obj-like-heart", Label: "Like Heart Button", Role: "callout", RenderKind: "html", Lifecycle: [2]float64{0, 2.2}},
					{ID: "obj-heart-cloud", Label: "Heart Cloud", Role: "callout", RenderKind: "svg", Lifecycle: [2]float64{1.2, 10}, PersistsAcrossScenes: true},
				},
			},
			{
				ID: "s02_greeting_card", Start: 2.2, End: 4.6, Purpose: "photo_heart_collage", Visual: "Six polaroid photos flying in to form a heart around the recipient", Engine: "gsap-html",
				Objects: []spec.SceneObject{
					{ID: "obj-photo-slot", Label: "Photo Heart Collage", Role: "hero_subject", RenderKind: "html", Lifecycle: [2]float64{2.2, 4.6}, EditableProps: []string{"visibility", "scale"}},
					{ID: "obj-recipient", Label: "Recipient", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{3.3, 4.6}, CopyText: recipient, EditableProps: []string{"text", "color"}},
				},
			},
			{
				ID: "s03_postcard_flip_photo", Start: 4.6, End: 7.4, Purpose: "postcard_cake_candle_smoke", Visual: "Postcard note, strawberry birthday cake, sea breeze candle blowout, and smoke Happy Birthday", Engine: "gsap-svg",
				Objects: []spec.SceneObject{
					{ID: "obj-postcard-note", Label: "Postcard Note", Role: "callout", RenderKind: "html", Lifecycle: [2]float64{4.6, 7.4}, CopyText: postcardNote, EditableProps: []string{"text", "color"}},
					{ID: "obj-birthday-cake", Label: "Strawberry Birthday Cake", Role: "hero_subject", RenderKind: "svg", Lifecycle: [2]float64{5.1, 7.4}},
					{ID: "obj-smoke-text", Label: "Smoke Happy Birthday", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{6.5, 7.4}, CopyText: "Happy Birthday"},
				},
			},
			{
				ID: "s04_postmark_closing", Start: 7.4, End: 10.0, Purpose: "handwritten_blessing_closing_note", Visual: "Handwritten birthday blessing, closing title, postmark stamp, and sender signoff", Engine: "gsap-html",
				Objects: []spec.SceneObject{
					{ID: "obj-message", Label: "Handwritten Birthday Blessing", Role: "callout", RenderKind: "html", Lifecycle: [2]float64{7.4, 10.0}, CopyText: message, EditableProps: []string{"text"}},
					{ID: "obj-closing-title", Label: "Closing Title", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{7.9, 10.0}, CopyText: closingTitle, EditableProps: []string{"text", "color"}},
					{ID: "obj-postmark", Label: "Postmark Stamp", Role: "callout", RenderKind: "html", Lifecycle: [2]float64{8.4, 10.0}, CopyText: locationText + " " + dateText, EditableProps: []string{"text"}},
					{ID: "obj-signoff", Label: "Sender Signoff", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{8.5, 10.0}, CopyText: signoff, EditableProps: []string{"text", "color"}},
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
			"postcardNote": postcardNote,
			"message":      message,
			"closingTitle": closingTitle,
			"dateText":     dateText,
			"locationText": locationText,
			"signoff":      signoff,
			"palette":      paletteName,
		},
		FallbackUsed: fallbackUsed,
	}
}
