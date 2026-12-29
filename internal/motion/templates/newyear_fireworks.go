package templates

import (
	"fmt"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

// NewYearCodeRainFireworksSpec returns the authoritative T5 v2.0.0-t5 TemplateSpec for
// `tpl-newyear-code-rain-fireworks` (代码雨与烟花跨年短片, 20.0s, 24fps, 3-Act cyber code rain,
// 7 dot-matrix keywords, 4 animated New Year commands, 3-2-1 countdown, physics fireworks,
// particle-coalesced 2027 & greeting, layered GPT-Image-2 night sky & original MIT electronic audio).
func NewYearCodeRainFireworksSpec() TemplateSpec {
	return TemplateSpec{
		SchemaVersion: TemplateSchemaVersion,
		TemplateID:    TemplateIDNewYearCodeRainFireworks,
		Version:       "2.0.0-t5",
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
			DurationRangeSec:      [2]int{10, 24},
			DefaultDurationSec:    20,
		},
		Slots: []TemplateSlot{
			{SlotID: "title", Kind: "text", Required: true, MaxChars: 24, DefaultValue: "2026 年度数字记忆", SceneIDs: []string{"s01_code_rain", "s04_closing_lockup"}, EditableProps: []string{"text", "color"}},
			{SlotID: "reviewYear", Kind: "text", Required: false, MaxChars: 8, DefaultValue: "2026", SceneIDs: []string{"s01_code_rain"}, EditableProps: []string{"text"}},
			{SlotID: "year", Kind: "text", Required: true, MaxChars: 8, DefaultValue: "2027", SceneIDs: []string{"s03_launch_fireworks", "s04_closing_lockup"}, EditableProps: []string{"text", "color", "scale"}},
			{SlotID: "keywords", Kind: "list", Required: true, MaxChars: 14, DefaultValue: "米兰冬奥会|春晚机器人|AI 智能体|美加墨世界杯|名古屋亚运会|你我在线|记忆打包", SceneIDs: []string{"s01_code_rain"}, EditableProps: []string{"text", "color"}},
			{SlotID: "commands", Kind: "text", Required: false, MaxChars: 48, DefaultValue: "旧年存档|烦恼清零|热爱常驻|好运载入", SceneIDs: []string{"s02_keywords_countdown"}, EditableProps: []string{"text"}},
			{SlotID: "greeting", Kind: "text", Required: true, MaxChars: 34, DefaultValue: "新年快乐", SceneIDs: []string{"s04_closing_lockup"}, EditableProps: []string{"text", "color"}},
			{SlotID: "dateText", Kind: "text", Required: false, MaxChars: 24, DefaultValue: "2027.01.01", SceneIDs: []string{"s04_closing_lockup"}, EditableProps: []string{"text"}},
			{SlotID: "palette", Kind: "palette", Required: false, DefaultValue: "midnight_cyber", EditableProps: []string{"color"}},
			{SlotID: "logoUrl", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s04_closing_lockup"}, EditableProps: []string{"visibility", "scale"}},
			{SlotID: "skylineUrl", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s01_code_rain", "s03_launch_fireworks"}, EditableProps: []string{"visibility"}},
			{SlotID: "mistUrl", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s01_code_rain", "s03_launch_fireworks"}, EditableProps: []string{"visibility"}},
			{SlotID: "hudFrameUrl", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s01_code_rain", "s02_keywords_countdown"}, EditableProps: []string{"visibility"}},
			{SlotID: "seed", Kind: "seed", Required: false, DefaultValue: "20270101"},
		},
		StyleTokens: TemplateStyleTokens{
			PalettePresets:      []string{"midnight_cyber", "warm_gold_gala"},
			SafeAreaMarginRatio: 0.06,
			MinContrastRatio:    4.5,
		},
		Scenes: []TemplateSceneDecl{
			{SceneID: "s01_code_rain", StartSec: 0.0, EndSec: 6.5, Role: "code_rain_and_dotmatrix_keywords", CameraPreset: "slow_push_in", LockedLayout: true},
			{SceneID: "s02_keywords_countdown", StartSec: 6.5, EndSec: 12.6, Role: "commands_and_countdown", CameraPreset: "pulse_step", LockedLayout: true},
			{SceneID: "s03_launch_fireworks", StartSec: 12.6, EndSec: 17.2, Role: "code_launch_fireworks_year_reveal", CameraPreset: "climax_zoom", LockedLayout: true},
			{SceneID: "s04_closing_lockup", StartSec: 17.2, EndSec: 20.0, Role: "greeting_date_logo_lockup", CameraPreset: "steady_hold", LockedLayout: true},
		},
		AudioPlan: TemplateAudioPlan{
			TargetLUFS: -14.0,
			BGMSlot: TemplateAudioAssetRef{
				AssetID:         "builtin:t5/t5_newyear_electronic_bgm.mp3",
				Kind:            "bgm",
				Event:           "progressive_electronic_newyear_score",
				TimeSec:         0.0,
				DurationSec:     20.0,
				FadeInSec:       0.4,
				FadeOutSec:      1.4,
				VolumeDB:        -9,
				LoudnessLUFS:    -14.0,
				PlaceholderKind: "licensed_asset",
				License:         "MIT",
				SHA256:          "a179b9aa29cf3a72d2039a81de55bf037358d812a417f1e60f48f8e617e890c2",
			},
			SFXCues: []TemplateAudioAssetRef{
				{AssetID: "builtin:t5/t5_ny_sfx_code_flow.mp3", Kind: "sfx", CueID: "code_rain_in", Event: "code_rain_shimmer", TimeSec: 0.2, DurationSec: 2.2, VolumeDB: -10, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "e303cd1d3b878108e2c48192faf0f46b38a07769d2398c0357a50ab66ab71b72"},
				{AssetID: "builtin:t5/t5_ny_sfx_dotmatrix_tick.mp3", Kind: "sfx", CueID: "dotmatrix_tick", Event: "dotmatrix_keyword_switch", TimeSec: 2.2, DurationSec: 0.45, VolumeDB: -8, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "5a13bda77b2a1333c7268e34da63934c2e7bf787e52d9551a0373b2a5901092e"},
				{AssetID: "builtin:t5/t5_ny_sfx_cmd_exec.mp3", Kind: "sfx", CueID: "cmd_exec", Event: "command_execute_confirm", TimeSec: 6.6, DurationSec: 0.65, VolumeDB: -7, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "bd70575904775b38650dea6783af338559ca39c6086f8cb659ed50abb932355c"},
				{AssetID: "builtin:t5/t5_ny_sfx_countdown_hit.mp3", Kind: "sfx", CueID: "countdown_hit", Event: "countdown_tick_climax", TimeSec: 9.8, DurationSec: 0.75, VolumeDB: -5, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "537d2a8f224612f3763fdae18c60585dccd089c0a91f5f330c53b805010554a8"},
				{AssetID: "builtin:t5/t5_ny_sfx_launch_rise.mp3", Kind: "sfx", CueID: "code_launch", Event: "firework_whistle_launch", TimeSec: 12.6, DurationSec: 1.1, VolumeDB: -6, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "0acbe75113ad47e37bfe702031029b44e7b98edfb22d1eb4a6e410d9c6079431"},
				{AssetID: "builtin:t5/t5_ny_sfx_firework_burst.mp3", Kind: "sfx", CueID: "firework_burst_1", Event: "firework_burst_primary", TimeSec: 13.6, DurationSec: 1.8, VolumeDB: -3, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "1a12d0e18e368f8cf4073b2661044a29607f9cabc0274df16bb56425c6e27704"},
				{AssetID: "builtin:t5/t5_ny_sfx_greeting_bloom.mp3", Kind: "sfx", CueID: "closing_chime", Event: "newyear_lockup_chime", TimeSec: 17.2, DurationSec: 2.2, VolumeDB: -5, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "22c0d563c4ecd1fbe2714e12d3d98c85b7a18a4c2769da3ea9a4f5907b61a087"},
			},
		},
		AssetManifest: []TemplateAssetEntry{
			{AssetID: "t5-ny-fallback-emblem", Kind: "inline_svg_fallback", License: "MIT", SHA256: sha256Hex("t5-ny-fallback-emblem:v2"), Note: "Deterministic cyber star-spark emblem rendered when optional logoUrl is omitted"},
			{AssetID: "builtin:t5/t5_newyear_electronic_bgm.mp3", Kind: "licensed_audio", License: "MIT", SHA256: "a179b9aa29cf3a72d2039a81de55bf037358d812a417f1e60f48f8e617e890c2", Note: "Original Canvloom progressive electronic New Year score (20.0s, 120 BPM)"},
		},
		Security: TemplateSecuritySpec{
			StrictCSP:                 true,
			Sandbox:                   "allow-scripts",
			ExternalNetworkForbidden:  true,
			DeterministicSeedRequired: true,
		},
	}
}

// RenderNewYearCodeRainFireworks produces the 20.0s 3-Act deterministic HTML5 + Canvas physics + GSAP
// New Year short (`tpl-newyear-code-rain-fireworks`, v2.0.0-t5) with 0 LLM calls.
func RenderNewYearCodeRainFireworks(p RenderParams) *RenderResult {
	tpl := NewYearCodeRainFireworksSpec()
	ratio, w, h := normalizeAspectRatio(p.AspectRatio)
	seed := p.Seed
	if seed <= 0 {
		seed = 20270101
	}

	title := clampText(p.TextSlots["title"], "2026 年度数字记忆", 24)
	reviewYear := clampText(p.TextSlots["reviewYear"], "2026", 8)
	year := clampText(p.TextSlots["year"], "2027", 8)
	greeting := clampText(p.TextSlots["greeting"], "新年快乐", 34)
	dateText := clampText(p.TextSlots["dateText"], "2027.01.01", 24)

	defaultKws := []string{"米兰冬奥会", "春晚机器人", "AI 智能体", "美加墨世界杯", "名古屋亚运会", "你我在线", "记忆打包"}
	keywords := make([]string, 0, 7)
	for _, kw := range p.Keywords {
		if k := clampText(kw, "", 14); k != "" {
			keywords = append(keywords, k)
		}
	}
	if len(keywords) == 0 {
		if raw := strings.TrimSpace(p.TextSlots["keywords"]); raw != "" {
			for _, part := range strings.Split(raw, "|") {
				if k := clampText(part, "", 14); k != "" {
					keywords = append(keywords, k)
				}
			}
		}
	}
	if len(keywords) == 0 {
		keywords = defaultKws
	}

	defaultCmds := []string{"旧年存档", "烦恼清零", "热爱常驻", "好运载入"}
	commands := make([]string, 0, 4)
	if rawCmd := strings.TrimSpace(p.TextSlots["commands"]); rawCmd != "" {
		for _, part := range strings.Split(rawCmd, "|") {
			if c := clampText(part, "", 12); c != "" {
				commands = append(commands, c)
			}
		}
	}
	for len(commands) < 4 {
		commands = append(commands, defaultCmds[len(commands)])
	}
	commands = commands[:4]

	paletteName := strings.TrimSpace(p.Palette)
	bgColor, mintCyan, shellPink, lavender, silverWhite := "#040A1C", "#5EEAD4", "#FBCFE8", "#C4B5FD", "#EEF4FF"
	if paletteName == "warm_gold_gala" {
		bgColor, mintCyan, shellPink, lavender, silverWhite = "#0D0916", "#FDE047", "#FB7185", "#FDBA74", "#FFFBEB"
	} else {
		paletteName = "midnight_cyber"
	}

	logoURL := sanitizeLocalAssetURL(p.AssetSlots["logoUrl"])
	skylineURL := sanitizeLocalAssetURL(p.AssetSlots["skylineUrl"])
	mistURL := sanitizeLocalAssetURL(p.AssetSlots["mistUrl"])
	hudFrameURL := sanitizeLocalAssetURL(p.AssetSlots["hudFrameUrl"])

	skylineHTML := ""
	if skylineURL != "" {
		skylineHTML = fmt.Sprintf(`<img id="ny-skyline-img" src="%s" alt="Midnight Skyline" class="ny-bg-img" />`, escHTML(skylineURL))
	}
	mistHTML := ""
	if mistURL != "" {
		mistHTML = fmt.Sprintf(`<img id="ny-mist-img" src="%s" alt="Nebula Mist" class="ny-mist-img" />`, escHTML(mistURL))
	}
	hudFrameHTML := ""
	if hudFrameURL != "" {
		hudFrameHTML = fmt.Sprintf(`<img id="ny-hud-img" src="%s" alt="HUD Frame" class="ny-hud-img" />`, escHTML(hudFrameURL))
	}
	logoHTML := `<svg viewBox="0 0 64 64" width="44" height="44" xmlns="http://www.w3.org/2000/svg"><path d="M32 6 L37 25 L56 32 L37 39 L32 58 L27 39 L8 32 L27 25 Z" fill="#5EEAD4" opacity="0.92"/><circle cx="32" cy="32" r="6" fill="#FFFFFF"/></svg>`
	if logoURL != "" {
		logoHTML = fmt.Sprintf(`<img src="%s" alt="Logo" style="height:44px;max-width:140px;object-fit:contain;display:block;" />`, escHTML(logoURL))
	}

	portrait := ratio == "9:16"
	stageW, stageH := 1920, 1080
	if portrait {
		stageW, stageH = 1080, 1920
	}

	// Build JS arrays safely
	var kwJS strings.Builder
	kwJS.WriteString("[")
	for i, k := range keywords {
		if i > 0 {
			kwJS.WriteString(",")
		}
		kwJS.WriteString(fmt.Sprintf("%q", k))
	}
	kwJS.WriteString("]")

	var cmdJS strings.Builder
	cmdJS.WriteString("[")
	for i, c := range commands {
		if i > 0 {
			cmdJS.WriteString(",")
		}
		cmdJS.WriteString(fmt.Sprintf("%q", c))
	}
	cmdJS.WriteString("]")

	ms := &spec.MotionSpec{
		SchemaVersion: spec.CurrentSchemaVersion,
		Title:         fmt.Sprintf("%s · %s", year, greeting),
		Intent: spec.Intent{
			Type:        "festival_celebration",
			Objective:   fmt.Sprintf("代码雨与烟花跨年短片：%s -> %s %s", reviewYear, year, greeting),
			Audience:    "general",
			Constraints: []string{"no_external_network", "strict_csp", "deterministic_seek"},
		},
		Canvas: spec.CanvasSpec{Width: w, Height: h, FPS: 24, Duration: 20},
		Seed:   seed,
		ArtDirection: spec.ArtDirection{
			Concept:        "Deep midnight cyber code-rain into pearlescent dot-matrix memory keywords, 4 animated commands, 3-2-1 countdown & layered ballistic fireworks",
			Palette:        []string{bgColor, silverWhite, mintCyan, shellPink, lavender},
			Typography:     "High-contrast CJK display & crisp monospace code",
			Composition:    "Cinematic night skyline horizon with 78% open sky for layered code rain and fireworks",
			MotionLanguage: "Parallax code waterfall, pearl light sweep, shockwave countdown, ballistic gravity/drag fireworks",
		},
		Scenes: []spec.Scene{
			{
				ID: "s01_code_rain", Start: 0.0, End: 6.5,
				Purpose: "code_rain_and_dotmatrix_keywords", Visual: "多层景深代码雨空间、镜头推进点阵屏、珠光扫过展示七大年度关键词",
				Camera: "slow_push_in", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "obj-code-rain", Label: "Code Rain & Fireworks", Role: "background", RenderKind: "canvas-custom", Lifecycle: [2]float64{0.0, 6.5}, PersistsAcrossScenes: true},
					{ID: "obj-opening-title", Label: "Opening Header", Role: "subtitle", RenderKind: "html", Lifecycle: [2]float64{0.2, 6.4}, CopyText: title, EditableProps: []string{"text", "color"}},
					{ID: "obj-keywords-board", Label: "Dot-Matrix Keywords", Role: "hero_subject", RenderKind: "html", Lifecycle: [2]float64{1.5, 6.5}, EditableProps: []string{"position", "scale"}},
				},
			},
			{
				ID: "s02_keywords_countdown", Start: 6.5, End: 12.6,
				Purpose: "commands_and_countdown", Visual: "四项跨年指令专属视觉反馈与3-2-1全息倒计时及光线收缩蓄力",
				Camera: "pulse_step", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "obj-commands-panel", Label: "New Year Commands", Role: "callout", RenderKind: "html", Lifecycle: [2]float64{6.5, 9.9}},
					{ID: "obj-countdown", Label: "Countdown 3-2-1", Role: "hero_subject", RenderKind: "html", Lifecycle: [2]float64{9.7, 12.6}},
				},
			},
			{
				ID: "s03_launch_fireworks", Start: 12.6, End: 17.2,
				Purpose: "code_launch_fireworks_year_reveal", Visual: "代码升空化作发光粒子、分层物理烟花绽放与粒子聚合揭晓2027",
				Camera: "climax_zoom", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "obj-year-hero", Label: "New Year Hero", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{14.6, 17.2}, CopyText: year, PersistsAcrossScenes: true, EditableProps: []string{"text", "color", "scale"}},
				},
			},
			{
				ID: "s04_closing_lockup", Start: 17.2, End: 20.0,
				Purpose: "greeting_date_logo_lockup", Visual: "烟花余烬聚合新年快乐与落款日期2027.01.01",
				Camera: "steady_hold", Engine: "gsap-html",
				Objects: []spec.SceneObject{
					{ID: "obj-closing-greeting", Label: "Closing Greeting", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{17.2, 20.0}, CopyText: greeting, EditableProps: []string{"text", "color"}},
					{ID: "obj-brand-logo", Label: "Brand Logo", Role: "decoration", RenderKind: "hybrid", Lifecycle: [2]float64{17.3, 20.0}, EditableProps: []string{"visibility", "scale"}},
				},
			},
		},
	}

	kwFontSize := 84
	cmdFontSize := 58
	cntFontSize := 240
	yearFontSize := 210
	greetFontSize := 92
	if portrait {
		kwFontSize = 68
		cmdFontSize = 48
		cntFontSize = 210
		yearFontSize = 168
		greetFontSize = 78
	}

	htmlDoc := fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8" />
%s
<title>%s · %s</title>
<style>
  * { box-sizing: border-box; margin: 0; padding: 0; }
  html, body { width: 100%%; height: 100%%; overflow: hidden; background: %s; font-family: "PingFang SC", "Noto Sans SC", "Microsoft YaHei", "JetBrains Mono", sans-serif; }
  #stage {
    position: relative; width: %dpx; height: %dpx; overflow: hidden;
    transform-origin: top left;
    background: radial-gradient(ellipse at 50%% 30%%, #0E1F47 0%%, %s 72%%, #020510 100%%);
    color: %s;
  }
  .ny-bg-img { position: absolute; inset: -3%%; width: 106%%; height: 106%%; object-fit: cover; opacity: 0.88; }
  .ny-mist-img { position: absolute; inset: -4%%; width: 108%%; height: 108%%; object-fit: cover; mix-blend-mode: screen; opacity: 0.45; }
  .ny-hud-img { position: absolute; inset: 0; width: 100%%; height: 100%%; object-fit: contain; pointer-events: none; opacity: 0; }
  #obj-code-rain { position: absolute; inset: 0; width: 100%%; height: 100%%; }
  #obj-opening-title {
    position: absolute; left: 50%%; top: 9%%; transform: translateX(-50%%);
    font-size: 28px; font-weight: 700; letter-spacing: 0.24em; color: %s;
    text-shadow: 0 0 22px rgba(94,234,212,0.55); opacity: 0; white-space: nowrap;
  }
  /* Act 1: Dot-Matrix Keyword Screen */
  #obj-keywords-board {
    position: absolute; left: 50%%; top: 48%%; transform: translate(-50%%, -50%%);
    width: %dpx; padding: 48px 56px; border-radius: 24px; text-align: center;
    background: rgba(6, 15, 36, 0.72);
    border: 1.5px solid rgba(94, 234, 212, 0.38);
    box-shadow: 0 0 60px rgba(94, 234, 212, 0.16), inset 0 0 36px rgba(196, 181, 253, 0.10);
    opacity: 0;
  }
  .dot-tag { font-family: monospace; font-size: 18px; letter-spacing: 0.22em; color: %s; margin-bottom: 18px; }
  .dot-word {
    font-size: %dpx; font-weight: 900; letter-spacing: 0.12em; line-height: 1.25;
    background: linear-gradient(105deg, %s 0%%, %s 42%%, #FFFFFF 50%%, %s 58%%, %s 100%%);
    background-size: 240%% 100%%; -webkit-background-clip: text; background-clip: text; color: transparent;
    filter: drop-shadow(0 0 24px rgba(94, 234, 212, 0.48));
  }
  .dot-dots { margin-top: 22px; display: flex; justify-content: center; gap: 10px; }
  .dot-pip { width: 10px; height: 10px; border-radius: 50%%; background: rgba(238,244,255,0.22); }
  .dot-pip.active { background: %s; box-shadow: 0 0 12px %s; transform: scale(1.25); }
  /* Act 2: Commands & Countdown */
  #obj-commands-panel {
    position: absolute; left: 50%%; top: 48%%; transform: translate(-50%%, -50%%);
    width: %dpx; padding: 44px 52px; border-radius: 24px; text-align: center;
    background: rgba(7, 16, 38, 0.78); border: 1.5px solid rgba(196, 181, 253, 0.42);
    box-shadow: 0 0 64px rgba(196, 181, 253, 0.22); opacity: 0;
  }
  .cmd-prefix { font-family: monospace; font-size: 20px; color: %s; letter-spacing: 0.16em; margin-bottom: 14px; }
  .cmd-label { font-size: %dpx; font-weight: 900; letter-spacing: 0.16em; color: %s; text-shadow: 0 0 28px rgba(251,207,232,0.55); }
  .cmd-bar-track { margin: 26px auto 0; width: 76%%; height: 10px; border-radius: 999px; background: rgba(255,255,255,0.12); overflow: hidden; }
  .cmd-bar-fill { height: 100%%; width: 0%%; border-radius: 999px; background: linear-gradient(90deg, %s, %s, %s); box-shadow: 0 0 18px %s; }
  #obj-countdown {
    position: absolute; left: 50%%; top: 47%%; transform: translate(-50%%, -50%%);
    font-size: %dpx; font-weight: 900; font-family: "JetBrains Mono", "Segoe UI", sans-serif;
    color: #FFFFFF; text-shadow: 0 0 42px %s, 0 0 90px %s; opacity: 0;
  }
  /* Act 3 & 4: Particle-Coalesced 2027 + Greeting Lockup */
  #obj-year-hero {
    position: absolute; left: 50%%; top: 38%%; transform: translate(-50%%, -50%%);
    font-size: %dpx; font-weight: 900; letter-spacing: 0.14em;
    background: linear-gradient(180deg, #FFFFFF 0%%, %s 52%%, %s 100%%);
    -webkit-background-clip: text; background-clip: text; color: transparent;
    filter: drop-shadow(0 0 36px rgba(94,234,212,0.55)) drop-shadow(0 0 70px rgba(251,207,232,0.35));
    opacity: 0;
  }
  #obj-closing-greeting {
    position: absolute; left: 50%%; top: 64%%; transform: translate(-50%%, -50%%);
    text-align: center; opacity: 0; width: 84%%;
  }
  .greeting-main {
    font-size: %dpx; font-weight: 900; letter-spacing: 0.22em; color: #FFFFFF;
    text-shadow: 0 0 28px rgba(251,207,232,0.75), 0 0 60px rgba(196,181,253,0.45);
  }
  .greeting-date {
    margin-top: 18px; font-family: monospace; font-size: 30px; font-weight: 700;
    letter-spacing: 0.28em; color: %s;
  }
  #obj-brand-logo {
    position: absolute; left: 50%%; bottom: 6%%; transform: translateX(-50%%);
    display: flex; align-items: center; gap: 12px; opacity: 0;
  }
</style>
</head>
<body>
<div id="stage">
  %s
  %s
  <canvas id="obj-code-rain" data-cv-obj="obj-code-rain" width="%d" height="%d"></canvas>
  %s

  <div id="obj-opening-title" data-cv-obj="obj-opening-title" data-cv-text="obj-opening-title">%s · %s</div>

  <div id="obj-keywords-board" data-cv-obj="obj-keywords-board">
    <div class="dot-tag" id="dot-tag">MEMORY MATRIX // %s</div>
    <div class="dot-word" id="dot-word"></div>
    <div class="dot-dots" id="dot-dots"></div>
  </div>

  <div id="obj-commands-panel" data-cv-obj="obj-commands-panel">
    <div class="cmd-prefix" id="cmd-prefix">&gt; EXEC // NEW_YEAR_PROTOCOL</div>
    <div class="cmd-label" id="cmd-label"></div>
    <div class="cmd-bar-track"><div class="cmd-bar-fill" id="cmd-bar-fill"></div></div>
  </div>

  <div id="obj-countdown" data-cv-obj="obj-countdown">3</div>
  <div id="obj-year-hero" data-cv-obj="obj-year-hero" data-cv-text="obj-year-hero">%s</div>

  <div id="obj-closing-greeting" data-cv-obj="obj-closing-greeting">
    <div class="greeting-main">%s</div>
    <div class="greeting-date">%s</div>
  </div>

  <div id="obj-brand-logo" data-cv-obj="obj-brand-logo">%s</div>
</div>

<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script>
(function() {
  const STAGE_W = %d, STAGE_H = %d, DURATION = 20.0, SEED = %d;
  const KEYWORDS = %s;
  const COMMANDS = %s;
  const COLORS = { mint: %q, pink: %q, lav: %q, silver: %q };
  const stage = document.getElementById('stage');

  function fitStage() {
    const s = Math.min(window.innerWidth / STAGE_W, window.innerHeight / STAGE_H);
    stage.style.transform = 'scale(' + s + ')';
    stage.style.marginLeft = ((window.innerWidth - STAGE_W * s) / 2) + 'px';
    stage.style.marginTop = ((window.innerHeight - STAGE_H * s) / 2) + 'px';
  }
  fitStage();
  window.addEventListener('resize', fitStage);

  function prng(n) {
    let x = Math.sin(n * 127.1 + SEED * 0.017) * 43758.5453;
    return x - Math.floor(x);
  }
  function clamp(v, a, b) { return Math.max(a, Math.min(b, v)); }
  function smoothstep(a, b, x) { const t = clamp((x - a) / (b - a), 0, 1); return t * t * (3 - 2 * t); }
  function easeOutCubic(t) { return 1 - Math.pow(1 - clamp(t, 0, 1), 3); }

  const canvas = document.getElementById('obj-code-rain');
  const ctx = canvas.getContext('2d');
  const openTitle = document.getElementById('obj-opening-title');
  const kwBoard = document.getElementById('obj-keywords-board');
  const dotWord = document.getElementById('dot-word');
  const dotTag = document.getElementById('dot-tag');
  const dotDots = document.getElementById('dot-dots');
  const cmdPanel = document.getElementById('obj-commands-panel');
  const cmdLabel = document.getElementById('cmd-label');
  const cmdPrefix = document.getElementById('cmd-prefix');
  const cmdBarFill = document.getElementById('cmd-bar-fill');
  const countdownEl = document.getElementById('obj-countdown');
  const yearHero = document.getElementById('obj-year-hero');
  const closingEl = document.getElementById('obj-closing-greeting');
  const logoEl = document.getElementById('obj-brand-logo');
  const hudImg = document.getElementById('ny-hud-img');
  const skyImg = document.getElementById('ny-skyline-img');

  dotDots.innerHTML = KEYWORDS.map((_, i) => '<span class="dot-pip" id="pip-' + i + '"></span>').join('');

  // Multi-depth 3D parallax code rain columns (far / mid / near)
  const GLYPHS = '0120262027<>/{}[]*+=#AI';
  const RAIN_COLS = Array.from({length: 64}, (_, i) => {
    const depth = i %% 3; // 0=far, 1=mid, 2=near
    return {
      x: (i / 64) * STAGE_W + prng(i + 1) * 22,
      speed: (depth === 0 ? 140 : depth === 1 ? 260 : 410) * (0.8 + prng(i + 71) * 0.45),
      offset: prng(i + 141) * STAGE_H,
      len: depth === 0 ? 10 : depth === 1 ? 14 : 18,
      size: depth === 0 ? 13 : depth === 1 ? 18 : 24,
      alpha: depth === 0 ? 0.22 : depth === 1 ? 0.48 : 0.78,
      depth,
    };
  });

  // 9 Deterministic Layered Ballistic Fireworks (far/mid/near, varied morphologies)
  const FW_PALETTES = [
    [COLORS.mint, COLORS.silver, '#A7F3D0'],
    [COLORS.pink, '#FFFFFF', COLORS.lav],
    [COLORS.lav, COLORS.mint, '#FFFFFF'],
    ['#FDE047', COLORS.pink, '#FFFFFF'],
    [COLORS.mint, COLORS.pink, COLORS.lav],
  ];
  const FIREWORKS = [
    { tLaunch: 12.60, tBurst: 13.55, x: 0.50, y: 0.28, scale: 1.25, pal: 0, style: 'chrysanthemum', count: 96 },
    { tLaunch: 13.05, tBurst: 14.05, x: 0.24, y: 0.34, scale: 0.95, pal: 1, style: 'willow', count: 78 },
    { tLaunch: 13.25, tBurst: 14.25, x: 0.76, y: 0.31, scale: 1.00, pal: 2, style: 'double_ring', count: 84 },
    { tLaunch: 14.20, tBurst: 15.15, x: 0.36, y: 0.24, scale: 1.15, pal: 3, style: 'chrysanthemum', count: 92 },
    { tLaunch: 14.45, tBurst: 15.40, x: 0.66, y: 0.26, scale: 1.18, pal: 4, style: 'willow', count: 88 },
    { tLaunch: 15.30, tBurst: 16.25, x: 0.20, y: 0.38, scale: 0.85, pal: 0, style: 'double_ring', count: 70 },
    { tLaunch: 15.55, tBurst: 16.50, x: 0.82, y: 0.35, scale: 0.90, pal: 1, style: 'chrysanthemum', count: 76 },
    { tLaunch: 16.40, tBurst: 17.35, x: 0.50, y: 0.22, scale: 1.32, pal: 4, style: 'chrysanthemum', count: 108 },
    { tLaunch: 17.10, tBurst: 18.00, x: 0.32, y: 0.30, scale: 0.92, pal: 2, style: 'willow', count: 72 },
  ].map((fw, fi) => {
    const particles = [];
    for (let k = 0; k < fw.count; k++) {
      const ang = (k / fw.count) * Math.PI * 2 + (prng(fi * 300 + k) - 0.5) * 0.14;
      let spd = (170 + prng(fi * 300 + k + 500) * 190) * fw.scale;
      if (fw.style === 'double_ring') spd = (k %% 2 === 0 ? 275 : 155) * fw.scale;
      particles.push({
        vx: Math.cos(ang) * spd,
        vy: Math.sin(ang) * spd - 35 * fw.scale,
        color: FW_PALETTES[fw.pal][k %% 3],
        size: (1.8 + prng(fi * 300 + k + 900) * 2.6) * fw.scale,
        drag: fw.style === 'willow' ? 0.85 : 1.35,
        grav: fw.style === 'willow' ? 145 : 92,
      });
    }
    return { ...fw, particles };
  });

  // Rising luminous code-to-particle streams (12.6s -> 14.0s)
  const LAUNCH_GLYPHS = Array.from({length: 56}, (_, i) => ({
    x0: STAGE_W * (0.14 + prng(i + 400) * 0.72),
    y0: STAGE_H * (0.72 + prng(i + 460) * 0.24),
    vy: 560 + prng(i + 520) * 380,
    drift: (prng(i + 580) - 0.5) * 90,
    delay: prng(i + 640) * 0.65,
    ch: GLYPHS[i %% GLYPHS.length],
    col: i %% 3 === 0 ? COLORS.mint : i %% 3 === 1 ? COLORS.pink : COLORS.lav,
  }));

  function drawCodeRain(t, rainAlpha) {
    if (rainAlpha <= 0.01) return;
    ctx.save();
    for (let c = 0; c < RAIN_COLS.length; c++) {
      const col = RAIN_COLS[c];
      ctx.font = '700 ' + col.size + 'px monospace';
      const headY = (col.offset + t * col.speed) %% (STAGE_H + col.len * col.size) - col.len * col.size * 0.5;
      for (let j = 0; j < col.len; j++) {
        const y = headY - j * (col.size * 1.15);
        if (y < -30 || y > STAGE_H + 30) continue;
        const fade = (1 - j / col.len) * col.alpha * rainAlpha;
        const ch = GLYPHS[(c * 7 + j + Math.floor(t * 6)) %% GLYPHS.length];
        ctx.fillStyle = j === 0
          ? 'rgba(255,255,255,' + Math.min(1, fade * 1.5).toFixed(3) + ')'
          : (col.depth === 2 ? 'rgba(94,234,212,' : 'rgba(196,181,253,') + fade.toFixed(3) + ')';
        ctx.fillText(ch, col.x, y);
      }
    }
    ctx.restore();
  }

  function drawCommandFX(t) {
    if (t < 6.5 || t > 9.9) return;
    const cx = STAGE_W * 0.5, cy = STAGE_H * 0.48;
    ctx.save();
    if (t < 7.35) {
      // 旧年存档: converging memory streams
      const p = smoothstep(6.5, 7.3, t);
      for (let i = 0; i < 36; i++) {
        const ang = (i / 36) * Math.PI * 2;
        const r = (1 - p) * 460 + 40;
        ctx.fillStyle = 'rgba(94,234,212,' + (0.75 * (1 - p * 0.4)).toFixed(3) + ')';
        ctx.beginPath();
        ctx.arc(cx + Math.cos(ang) * r, cy + Math.sin(ang) * r, 4, 0, Math.PI * 2);
        ctx.fill();
      }
    } else if (t < 8.2) {
      // 烦恼清零: outward dissolving stardust
      const p = smoothstep(7.35, 8.18, t);
      for (let i = 0; i < 48; i++) {
        const ang = prng(i + 800) * Math.PI * 2;
        const r = 60 + p * (220 + prng(i + 850) * 280);
        ctx.fillStyle = 'rgba(196,181,253,' + ((1 - p) * 0.8).toFixed(3) + ')';
        ctx.fillRect(cx + Math.cos(ang) * r, cy + Math.sin(ang) * r - p * 90, 5, 5);
      }
    } else if (t < 9.05) {
      // 热爱常驻: glowing shell-pink energy rings
      const p = smoothstep(8.2, 9.0, t);
      for (let k = 0; k < 3; k++) {
        const rp = clamp(p * 1.4 - k * 0.22, 0, 1);
        ctx.strokeStyle = 'rgba(251,207,232,' + ((1 - rp) * 0.72).toFixed(3) + ')';
        ctx.lineWidth = 4;
        ctx.beginPath();
        ctx.arc(cx, cy, 80 + rp * 380, 0, Math.PI * 2);
        ctx.stroke();
      }
    } else {
      // 好运载入: shimmering golden-mint sparkle halo
      const p = smoothstep(9.05, 9.85, t);
      for (let i = 0; i < 28; i++) {
        const ang = (i / 28) * Math.PI * 2 + t * 2;
        const r = 240 + Math.sin(t * 8 + i) * 32;
        ctx.fillStyle = 'rgba(94,234,212,' + (0.65 * p).toFixed(3) + ')';
        ctx.beginPath();
        ctx.arc(cx + Math.cos(ang) * r, cy + Math.sin(ang) * r, 3.5, 0, Math.PI * 2);
        ctx.fill();
      }
    }
    ctx.restore();
  }

  function drawFireworksAndLaunch(t) {
    // 1. Pre-launch inward light contraction (12.20s -> 12.62s)
    if (t >= 12.15 && t <= 12.65) {
      const p = smoothstep(12.15, 12.62, t);
      const cx = STAGE_W * 0.5, cy = STAGE_H * 0.48;
      ctx.save();
      const rg = ctx.createRadialGradient(cx, cy, 4, cx, cy, 340 * (1 - p * 0.85));
      rg.addColorStop(0, 'rgba(255,255,255,' + (0.85 * p).toFixed(3) + ')');
      rg.addColorStop(0.5, 'rgba(94,234,212,' + (0.35 * p).toFixed(3) + ')');
      rg.addColorStop(1, 'rgba(94,234,212,0)');
      ctx.fillStyle = rg;
      ctx.beginPath();
      ctx.arc(cx, cy, 360, 0, Math.PI * 2);
      ctx.fill();
      ctx.restore();
    }

    // 2. Code characters ascending & morphing into luminous sparks (12.6s -> 14.3s)
    if (t >= 12.6 && t <= 14.4) {
      ctx.save();
      for (let i = 0; i < LAUNCH_GLYPHS.length; i++) {
        const g = LAUNCH_GLYPHS[i];
        const age = t - 12.6 - g.delay;
        if (age <= 0 || age > 1.35) continue;
        const px = g.x0 + g.drift * age;
        const py = g.y0 - g.vy * age + 110 * age * age;
        const a = Math.max(0, 1 - age / 1.35);
        if (age < 0.45) {
          ctx.font = '700 20px monospace';
          ctx.fillStyle = g.col;
          ctx.globalAlpha = a;
          ctx.fillText(g.ch, px, py);
        } else {
          ctx.globalAlpha = a;
          ctx.strokeStyle = g.col;
          ctx.lineWidth = 2.6;
          ctx.beginPath();
          ctx.moveTo(px, py);
          ctx.lineTo(px - g.drift * 0.08, py + 44);
          ctx.stroke();
          ctx.fillStyle = '#FFFFFF';
          ctx.beginPath();
          ctx.arc(px, py, 3.2, 0, Math.PI * 2);
          ctx.fill();
        }
      }
      ctx.restore();
    }

    // 3. Ballistic Multi-Layer Fireworks (12.6s -> 20.0s)
    ctx.save();
    for (let f = 0; f < FIREWORKS.length; f++) {
      const fw = FIREWORKS[f];
      const bx = fw.x * STAGE_W, by = fw.y * STAGE_H;

      // Rocket ascent trail
      if (t >= fw.tLaunch && t < fw.tBurst) {
        const lp = (t - fw.tLaunch) / (fw.tBurst - fw.tLaunch);
        const ry = STAGE_H * 0.94 - (STAGE_H * 0.94 - by) * easeOutCubic(lp);
        ctx.strokeStyle = 'rgba(255,255,255,0.85)';
        ctx.lineWidth = 3;
        ctx.beginPath();
        ctx.moveTo(bx, ry);
        ctx.lineTo(bx, ry + 52);
        ctx.stroke();
        ctx.fillStyle = '#FFFFFF';
        ctx.beginPath();
        ctx.arc(bx, ry, 4.5, 0, Math.PI * 2);
        ctx.fill();
      }

      // Burst explosion with gravity, air drag, trails & ambient sky flash
      if (t >= fw.tBurst && t <= fw.tBurst + 2.8) {
        const age = t - fw.tBurst;
        // Ambient sky illumination flash on burst
        if (age < 0.45) {
          const fl = (1 - age / 0.45) * 0.34;
          const fg = ctx.createRadialGradient(bx, by, 10, bx, by, 380 * fw.scale);
          fg.addColorStop(0, 'rgba(255,255,255,' + fl.toFixed(3) + ')');
          fg.addColorStop(0.4, 'rgba(196,181,253,' + (fl * 0.6).toFixed(3) + ')');
          fg.addColorStop(1, 'rgba(4,10,28,0)');
          ctx.fillStyle = fg;
          ctx.beginPath();
          ctx.arc(bx, by, 380 * fw.scale, 0, Math.PI * 2);
          ctx.fill();
        }
        const life = clamp(1 - age / 2.6, 0, 1);
        for (let k = 0; k < fw.particles.length; k++) {
          const pt = fw.particles[k];
          const kDrag = pt.drag;
          const damp = (1 - Math.exp(-kDrag * age)) / kDrag;
          const px = bx + pt.vx * damp;
          const py = by + pt.vy * damp + 0.5 * pt.grav * age * age;
          const prevAge = Math.max(0, age - 0.085);
          const prevDamp = (1 - Math.exp(-kDrag * prevAge)) / kDrag;
          const ppx = bx + pt.vx * prevDamp;
          const ppy = by + pt.vy * prevDamp + 0.5 * pt.grav * prevAge * prevAge;

          const twinkle = 0.65 + 0.35 * Math.sin(age * 24 + k * 3.1);
          ctx.globalAlpha = life * life * twinkle;
          ctx.strokeStyle = pt.color;
          ctx.lineWidth = pt.size * (0.55 + 0.45 * life);
          ctx.lineCap = 'round';
          ctx.beginPath();
          ctx.moveTo(ppx, ppy);
          ctx.lineTo(px, py);
          ctx.stroke();

          ctx.fillStyle = '#FFFFFF';
          ctx.beginPath();
          ctx.arc(px, py, pt.size * 0.55, 0, Math.PI * 2);
          ctx.fill();
        }
      }
    }
    ctx.restore();
  }

  function renderFrame(t) {
    t = clamp(t, 0, DURATION);
    ctx.clearRect(0, 0, STAGE_W, STAGE_H);

    // Subtle skyline camera scale
    if (skyImg) {
      const sc = 1.02 + 0.05 * smoothstep(0, 12.6, t) - 0.04 * smoothstep(12.6, 15.0, t);
      skyImg.style.transform = 'scale(' + sc.toFixed(4) + ')';
    }
    if (hudImg) {
      hudImg.style.opacity = (smoothstep(0.6, 1.4, t) * (1 - smoothstep(12.2, 12.8, t)) * 0.68).toFixed(3);
    }

    // 1. Multi-depth Code Rain (full strength in Act 1-2, fades into starry sky in Act 3)
    const rainAlpha = 1 - 0.86 * smoothstep(12.2, 13.4, t);
    drawCodeRain(t, rainAlpha);

    // Opening header
    openTitle.style.opacity = (smoothstep(0.2, 0.8, t) * (1 - smoothstep(6.0, 6.6, t))).toFixed(3);

    // 2. Act 1 (1.3s - 6.5s): 7 Annual Keywords on Dot-Matrix Screen with Pearl Sweep
    const kwVis = smoothstep(1.3, 1.8, t) * (1 - smoothstep(6.1, 6.6, t));
    kwBoard.style.opacity = kwVis.toFixed(3);
    if (kwVis > 0.01) {
      const seg = (6.3 - 1.4) / KEYWORDS.length;
      const idx = clamp(Math.floor((t - 1.4) / seg), 0, KEYWORDS.length - 1);
      const localP = clamp(((t - 1.4) - idx * seg) / seg, 0, 1);
      dotWord.textContent = KEYWORDS[idx];
      dotWord.style.backgroundPosition = ((1 - localP) * 140).toFixed(1) + '%% 0%%';
      dotTag.textContent = 'MEMORY MATRIX // 0' + (idx + 1) + ' OF 0' + KEYWORDS.length;
      for (let i = 0; i < KEYWORDS.length; i++) {
        const pip = document.getElementById('pip-' + i);
        if (pip) pip.className = 'dot-pip' + (i === idx ? ' active' : '');
      }
      kwBoard.style.transform = 'translate(-50%%,-50%%) scale(' + (0.96 + 0.04 * easeOutCubic(Math.min(1, localP * 3))).toFixed(4) + ')';
    }

    // 3. Act 2A (6.5s - 9.85s): 4 New Year Commands + Procedural FX
    const cmdVis = smoothstep(6.5, 6.75, t) * (1 - smoothstep(9.6, 9.9, t));
    cmdPanel.style.opacity = cmdVis.toFixed(3);
    if (cmdVis > 0.01) {
      const cSeg = (9.8 - 6.5) / 4;
      const cIdx = clamp(Math.floor((t - 6.5) / cSeg), 0, 3);
      const cP = clamp(((t - 6.5) - cIdx * cSeg) / cSeg, 0, 1);
      cmdLabel.textContent = COMMANDS[cIdx];
      cmdPrefix.textContent = '> EXEC [0' + (cIdx + 1) + '/04] // ' + (cIdx === 3 ? 'LOADING ' + Math.round(cP * 100) + '%%' : 'CONFIRMED');
      cmdBarFill.style.width = (cIdx === 3 ? Math.round(cP * 100) : Math.round(Math.min(1, cP * 1.4) * 100)) + '%%';
      drawCommandFX(t);
    }

    // 4. Act 2B (9.8s - 12.6s): 3-2-1 Holographic Countdown
    if (t >= 9.75 && t <= 12.55) {
      let num = '3', local = t - 9.8;
      if (t >= 11.8) { num = '1'; local = t - 11.8; }
      else if (t >= 10.8) { num = '2'; local = t - 10.8; }
      const pop = easeOutCubic(clamp(local / 0.25, 0, 1));
      const fade = 1 - smoothstep(0.62, 0.92, local);
      countdownEl.textContent = num;
      countdownEl.style.opacity = (pop * fade).toFixed(3);
      countdownEl.style.transform = 'translate(-50%%,-50%%) scale(' + (1.35 - 0.35 * pop).toFixed(3) + ')';
      // Shockwave ring on canvas
      if (local >= 0 && local < 0.7) {
        const rp = local / 0.7;
        ctx.save();
        ctx.strokeStyle = 'rgba(94,234,212,' + ((1 - rp) * 0.75).toFixed(3) + ')';
        ctx.lineWidth = 5 * (1 - rp);
        ctx.beginPath();
        ctx.arc(STAGE_W * 0.5, STAGE_H * 0.47, 70 + rp * 340, 0, Math.PI * 2);
        ctx.stroke();
        ctx.restore();
      }
    } else {
      countdownEl.style.opacity = '0';
    }

    // 5. Act 3 & 4 (12.6s - 20.0s): Code Launch, Physics Fireworks, 2027 & Greeting Lockup
    drawFireworksAndLaunch(t);

    const yIn = easeOutCubic(smoothstep(14.7, 15.6, t));
    yearHero.style.opacity = yIn.toFixed(3);
    yearHero.style.transform = 'translate(-50%%,-50%%) scale(' + (0.76 + 0.24 * yIn).toFixed(4) + ')';

    const gIn = easeOutCubic(smoothstep(17.2, 18.0, t));
    closingEl.style.opacity = gIn.toFixed(3);
    closingEl.style.transform = 'translate(-50%%,calc(-50%% + ' + ((1 - gIn) * 28).toFixed(1) + 'px))';
    logoEl.style.opacity = gIn.toFixed(3);
  }

  const proxy = { t: 0 };
  const tl = gsap.timeline({ paused: true });
  tl.to(proxy, {
    t: DURATION,
    duration: DURATION,
    ease: 'none',
    onUpdate: () => renderFrame(proxy.t),
  });
  renderFrame(0);

  if (window.CanvloomMotion && typeof window.CanvloomMotion.register === 'function') {
    window.CanvloomMotion.register(tl, { duration: DURATION, fps: 24 });
  }
  window.addEventListener('message', (ev) => {
    if (ev.data && ev.data.type === 'canvloom-seek' && typeof ev.data.timeSec === 'number') {
      tl.time(clamp(ev.data.timeSec, 0, DURATION));
      renderFrame(clamp(ev.data.timeSec, 0, DURATION));
    }
  });
})();
</script>
</body>
</html>`,
		StrictCSPMetaTag,
		escHTML(year), escHTML(greeting),
		bgColor, stageW, stageH, bgColor, silverWhite, mintCyan,
		func() int {
			if portrait {
				return 860
			}
			return 1120
		}(),
		mintCyan, kwFontSize, mintCyan, silverWhite, shellPink, lavender, mintCyan, mintCyan,
		func() int {
			if portrait {
				return 860
			}
			return 1020
		}(),
		mintCyan, cmdFontSize, silverWhite, mintCyan, shellPink, lavender, mintCyan,
		cntFontSize, mintCyan, lavender,
		yearFontSize, mintCyan, shellPink,
		greetFontSize, mintCyan,
		skylineHTML, mistHTML, stageW, stageH, hudFrameHTML,
		escHTML(reviewYear), escHTML(title), escHTML(reviewYear),
		escHTML(year), escHTML(greeting), escHTML(dateText), logoHTML,
		stageW, stageH, seed, kwJS.String(), cmdJS.String(), mintCyan, shellPink, lavender, silverWhite,
	)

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
		AudioPlan:        tpl.AudioPlan,
		AssetManifest:    tpl.AssetManifest,
		ResolvedParams: map[string]string{
			"title":      title,
			"reviewYear": reviewYear,
			"year":       year,
			"greeting":   greeting,
			"dateText":   dateText,
			"palette":    paletteName,
		},
		FallbackUsed: logoURL == "",
	}
}
