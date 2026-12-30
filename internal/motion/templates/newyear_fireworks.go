package templates

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

// NewYearCodeRainFireworksSpec returns the authoritative T7 v3.0.0-t7 modular TemplateSpec for
// `tpl-newyear-code-rain-fireworks` (代码雨与烟花跨年短片, 20.0s, 24fps, 7 modular shots S01-S07,
// causal ObjectGraph & TransitionGraph, optical bloom sprite engine, 16:9 & 9:16 native responsive layouts,
// 12-point MIT audio sync plan, and 10-field Local Patch + Undo support).
func NewYearCodeRainFireworksSpec() TemplateSpec {
	return TemplateSpec{
		SchemaVersion: TemplateSchemaVersion,
		TemplateID:    TemplateIDNewYearCodeRainFireworks,
		Version:       "3.0.0-t7",
		Title: BilingualText{
			ZH: "代码雨与烟花跨年短片（T7 专业镜头模块版）",
			EN: "Code Rain & Fireworks New Year Short (T7 Modular)",
		},
		Category: "festival_celebration",
		License:  "MIT",
		Renderer: TemplateRendererSpec{
			Engine:                "modular-optical-canvas-v3",
			RequiresThreeJS:       false,
			OptionalThreeJS:       true,
			OptionalBlenderAssets: false,
			SupportedAspectRatios: []string{"16:9", "9:16"},
			DefaultFPS:            24,
			DurationRangeSec:      [2]int{10, 24},
			DefaultDurationSec:    20,
		},
		Slots: []TemplateSlot{
			{SlotID: "title", Kind: "text", Required: true, MaxChars: 24, DefaultValue: "2026 年度数字记忆", SceneIDs: []string{"s01_code_rain", "s07_blessing_coda"}, EditableProps: []string{"text", "color"}},
			{SlotID: "reviewYear", Kind: "text", Required: false, MaxChars: 8, DefaultValue: "2026", SceneIDs: []string{"s01_code_rain"}, EditableProps: []string{"text"}},
			{SlotID: "year", Kind: "text", Required: true, MaxChars: 8, DefaultValue: "2027", SceneIDs: []string{"s06_year_coalesce", "s07_blessing_coda"}, EditableProps: []string{"text", "color", "scale"}},
			{SlotID: "keywords", Kind: "list", Required: true, MaxChars: 14, DefaultValue: "米兰冬奥会|春晚机器人|AI 智能体|美加墨世界杯|名古屋亚运会|你我在线|记忆打包", SceneIDs: []string{"s02_keywords"}, EditableProps: []string{"text", "color"}},
			{SlotID: "commands", Kind: "text", Required: false, MaxChars: 48, DefaultValue: "旧年存档|烦恼清零|热爱常驻|好运载入", SceneIDs: []string{"s03_countdown"}, EditableProps: []string{"text"}},
			{SlotID: "greeting", Kind: "text", Required: true, MaxChars: 34, DefaultValue: "新年快乐", SceneIDs: []string{"s07_blessing_coda"}, EditableProps: []string{"text", "color"}},
			{SlotID: "subtitle", Kind: "text", Required: false, MaxChars: 36, DefaultValue: "", SceneIDs: []string{"s07_blessing_coda"}, EditableProps: []string{"text"}},
			{SlotID: "dateText", Kind: "text", Required: false, MaxChars: 24, DefaultValue: "2027.01.01", SceneIDs: []string{"s07_blessing_coda"}, EditableProps: []string{"text"}},
			{SlotID: "codeCharset", Kind: "text", Required: false, MaxChars: 32, DefaultValue: "01λ∑✦2027>{}[]#*", SceneIDs: []string{"s01_code_rain"}, EditableProps: []string{"text"}},
			{SlotID: "fireworkColors", Kind: "text", Required: false, MaxChars: 48, DefaultValue: "gold,cyan,rose,violet,amber", SceneIDs: []string{"s05_fireworks"}, EditableProps: []string{"color"}},
			{SlotID: "countdownBeat", Kind: "text", Required: false, MaxChars: 8, DefaultValue: "0.8", SceneIDs: []string{"s03_countdown"}, EditableProps: []string{"timing"}},
			{SlotID: "themeMode", Kind: "text", Required: false, MaxChars: 12, DefaultValue: "dark", SceneIDs: []string{"s01_code_rain"}, EditableProps: []string{"color"}},
			{SlotID: "palette", Kind: "palette", Required: false, DefaultValue: "midnight_cyber", EditableProps: []string{"color"}},
			{SlotID: "logoUrl", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s07_blessing_coda"}, EditableProps: []string{"visibility", "scale"}},
			{SlotID: "skylineUrl", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s01_code_rain", "s05_fireworks"}, EditableProps: []string{"visibility"}},
			{SlotID: "mistUrl", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s01_code_rain", "s05_fireworks"}, EditableProps: []string{"visibility"}},
			{SlotID: "hudFrameUrl", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s01_code_rain", "s03_countdown"}, EditableProps: []string{"visibility"}},
			{SlotID: "seed", Kind: "seed", Required: false, DefaultValue: "20270101"},
		},
		StyleTokens: TemplateStyleTokens{
			PalettePresets:      []string{"midnight_cyber", "warm_gold_gala"},
			SafeAreaMarginRatio: 0.06,
			MinContrastRatio:    4.5,
		},
		Scenes: []TemplateSceneDecl{
			{SceneID: "s01_code_rain", StartSec: 0.0, EndSec: 2.8, Role: "code_rain_spatial_establishment", CameraPreset: "slow_push_in", LockedLayout: true},
			{SceneID: "s02_keywords", StartSec: 2.4, EndSec: 6.2, Role: "annual_keywords_filament_graph", CameraPreset: "depth_drift", LockedLayout: true},
			{SceneID: "s03_countdown", StartSec: 6.0, EndSec: 9.4, Role: "compression_pause_countdown", CameraPreset: "core_tighten_pulse", LockedLayout: true},
			{SceneID: "s04_launch", StartSec: 9.0, EndSec: 12.5, Role: "code_to_particle_skyward_launch", CameraPreset: "vertical_tilt_up", LockedLayout: true},
			{SceneID: "s05_fireworks", StartSec: 12.0, EndSec: 16.2, Role: "three_depth_four_type_fireworks", CameraPreset: "wide_climax_recoil", LockedLayout: true},
			{SceneID: "s06_year_coalesce", StartSec: 15.5, EndSec: 18.5, Role: "ember_to_year_particle_coalesce", CameraPreset: "calm_lock", LockedLayout: true},
			{SceneID: "s07_blessing_coda", StartSec: 18.0, EndSec: 20.0, Role: "light_sweep_blessing_and_coda", CameraPreset: "steady_afterglow", LockedLayout: true},
		},
		Shots: []ShotSpec{
			{ShotID: "S01", StartSec: 0.0, EndSec: 2.8, CameraState: "push_in_0.95_to_1.03", ObjectIDs: []string{"background", "code_rain_particles", "camera_rig"}, EnterState: "deep_space_boot", ExitState: "full_three_depth_rain", TransitionType: "continuous_depth_layer", EditableFields: []string{"codeCharset", "palette", "themeMode"}, AudioCues: []string{"ambient_bed_start"}, SeekSafe: true, DeterministicSeed: 20270101},
			{ShotID: "S02", StartSec: 2.4, EndSec: 6.2, CameraState: "push_in_1.03_to_1.08", ObjectIDs: []string{"code_rain_particles", "annual_keywords", "camera_rig"}, EnterState: "keywords_emerge_from_rain", ExitState: "seven_node_filament_web", TransitionType: "bezier_filament_handover", EditableFields: []string{"keywords", "palette"}, AudioCues: []string{"keywords_chime_in"}, SeekSafe: true, DeterministicSeed: 20270102},
			{ShotID: "S03", StartSec: 6.0, EndSec: 9.4, CameraState: "tighten_1.08_to_1.22_with_beat_pulse", ObjectIDs: []string{"code_rain_particles", "annual_keywords", "countdown_core", "camera_rig"}, EnterState: "gravitational_compression", ExitState: "charged_launch_singularity", TransitionType: "breathless_pause_to_launch", EditableFields: []string{"countdownBeat", "palette"}, AudioCues: []string{"countdown_prep", "countdown_3", "countdown_2", "countdown_1"}, SeekSafe: true, DeterministicSeed: 20270103},
			{ShotID: "S04", StartSec: 9.0, EndSec: 12.5, CameraState: "vertical_tilt_up_panY_42_to_-26", ObjectIDs: []string{"code_rain_particles", "launch_particles", "camera_rig"}, EnterState: "code_shatters_to_rockets", ExitState: "apex_ignition_ready", TransitionType: "causal_particle_ascent", EditableFields: []string{"fireworkColors", "seed"}, AudioCues: []string{"launch_riser_start"}, SeekSafe: true, DeterministicSeed: 20270104},
			{ShotID: "S05", StartSec: 12.0, EndSec: 16.2, CameraState: "wide_0.96_with_wave_recoil", ObjectIDs: []string{"launch_particles", "firework_emitter", "camera_rig"}, EnterState: "wave_1_crown_ring", ExitState: "grand_climax_embers_floating", TransitionType: "ember_cloud_carryover", EditableFields: []string{"fireworkColors", "palette"}, AudioCues: []string{"firework_wave_1", "firework_wave_2", "firework_grand_climax"}, SeekSafe: true, DeterministicSeed: 20270105},
			{ShotID: "S06", StartSec: 15.5, EndSec: 18.5, CameraState: "settle_0.96_to_1.00", ObjectIDs: []string{"firework_emitter", "year_particles", "camera_rig"}, EnterState: "uncertain_ember_swirl", ExitState: "breathing_locked_year_glyph", TransitionType: "magnetic_particle_coalesce", EditableFields: []string{"year", "palette"}, AudioCues: []string{"year_coalesce_bloom"}, SeekSafe: true, DeterministicSeed: 20270106},
			{ShotID: "S07", StartSec: 18.0, EndSec: 20.0, CameraState: "calm_hold_1.00_to_1.02", ObjectIDs: []string{"year_particles", "blessing_lockup", "camera_rig"}, EnterState: "ember_light_sweep_reveal", ExitState: "living_afterglow_coda", TransitionType: "continuous_living_coda", EditableFields: []string{"greeting", "subtitle", "dateText", "logoUrl"}, AudioCues: []string{"blessing_coda_chime"}, SeekSafe: true, DeterministicSeed: 20270107},
		},
		ObjectGraph: []ObjectGraphNode{
			{ObjectID: "code_rain_particles", Kind: "three_depth_code_columns", SourceShotID: "S01", TargetShotIDs: []string{"S02", "S03", "S04"}, EditableFields: []string{"codeCharset", "palette"}},
			{ObjectID: "annual_keywords", Kind: "spatial_keyword_nodes", SourceShotID: "S02", TargetShotIDs: []string{"S03"}, EditableFields: []string{"keywords"}},
			{ObjectID: "countdown_core", Kind: "optical_singularity_countdown", SourceShotID: "S03", TargetShotIDs: []string{"S04"}, EditableFields: []string{"countdownBeat"}},
			{ObjectID: "launch_particles", Kind: "ascending_rocket_trails", SourceShotID: "S04", TargetShotIDs: []string{"S05"}, EditableFields: []string{"fireworkColors"}},
			{ObjectID: "firework_emitter", Kind: "four_geometry_optical_fireworks", SourceShotID: "S05", TargetShotIDs: []string{"S06"}, EditableFields: []string{"fireworkColors"}},
			{ObjectID: "year_particles", Kind: "ember_coalesced_year_glyph", SourceShotID: "S06", TargetShotIDs: []string{"S07"}, EditableFields: []string{"year"}},
			{ObjectID: "blessing_lockup", Kind: "light_sweep_greeting_and_logo", SourceShotID: "S07", TargetShotIDs: []string{}, EditableFields: []string{"greeting", "subtitle", "dateText", "logoUrl"}},
		},
		TransitionGraph: []TransitionEdge{
			{FromShotID: "S01", ToShotID: "S02", CarryOverObjectIDs: []string{"code_rain_particles", "camera_rig"}, TransitionType: "depth_emergence", OverlapSec: 0.4},
			{FromShotID: "S02", ToShotID: "S03", CarryOverObjectIDs: []string{"code_rain_particles", "annual_keywords"}, TransitionType: "gravitational_pull", OverlapSec: 0.2},
			{FromShotID: "S03", ToShotID: "S04", CarryOverObjectIDs: []string{"code_rain_particles", "countdown_core"}, TransitionType: "shatter_to_launch", OverlapSec: 0.4},
			{FromShotID: "S04", ToShotID: "S05", CarryOverObjectIDs: []string{"launch_particles", "camera_rig"}, TransitionType: "apex_ignition", OverlapSec: 0.5},
			{FromShotID: "S05", ToShotID: "S06", CarryOverObjectIDs: []string{"firework_emitter"}, TransitionType: "ember_coalesce", OverlapSec: 0.7},
			{FromShotID: "S06", ToShotID: "S07", CarryOverObjectIDs: []string{"year_particles"}, TransitionType: "light_sweep_reveal", OverlapSec: 0.5},
		},
		AudioPlan: TemplateAudioPlan{
			TargetLUFS: -14.0,
			BGMSlot: TemplateAudioAssetRef{
				AssetID:         "builtin:t5/t5_newyear_electronic_bgm.mp3",
				Kind:            "bgm",
				Event:           "ambient_bed_start",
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
				{AssetID: "builtin:t5/t5_ny_sfx_code_flow.mp3", Kind: "sfx", CueID: "code_rain_shimmer", Event: "ambient_bed_start", TimeSec: 0.0, DurationSec: 2.2, VolumeDB: -10, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "e303cd1d3b878108e2c48192faf0f46b38a07769d2398c0357a50ab66ab71b72"},
				{AssetID: "builtin:t5/t5_ny_sfx_dotmatrix_tick.mp3", Kind: "sfx", CueID: "keywords_chime_in", Event: "keywords_chime_in", TimeSec: 2.4, DurationSec: 0.45, VolumeDB: -8, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "5a13bda77b2a1333c7268e34da63934c2e7bf787e52d9551a0373b2a5901092e"},
				{AssetID: "builtin:t5/t5_ny_sfx_cmd_exec.mp3", Kind: "sfx", CueID: "countdown_prep", Event: "countdown_prep", TimeSec: 6.5, DurationSec: 0.5, VolumeDB: -8, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "bd70575904775b38650dea6783af338559ca39c6086f8cb659ed50abb932355c"},
				{AssetID: "builtin:t5/t5_ny_sfx_countdown_hit.mp3", Kind: "sfx", CueID: "countdown_3", Event: "countdown_3", TimeSec: 7.0, DurationSec: 0.65, VolumeDB: -5, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "537d2a8f224612f3763fdae18c60585dccd089c0a91f5f330c53b805010554a8"},
				{AssetID: "builtin:t5/t5_ny_sfx_countdown_hit.mp3", Kind: "sfx", CueID: "countdown_2", Event: "countdown_2", TimeSec: 7.8, DurationSec: 0.65, VolumeDB: -4, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "537d2a8f224612f3763fdae18c60585dccd089c0a91f5f330c53b805010554a8"},
				{AssetID: "builtin:t5/t5_ny_sfx_countdown_hit.mp3", Kind: "sfx", CueID: "countdown_1", Event: "countdown_1", TimeSec: 8.6, DurationSec: 0.65, VolumeDB: -3, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "537d2a8f224612f3763fdae18c60585dccd089c0a91f5f330c53b805010554a8"},
				{AssetID: "builtin:t5/t5_ny_sfx_launch_rise.mp3", Kind: "sfx", CueID: "launch_riser_start", Event: "launch_riser_start", TimeSec: 9.2, DurationSec: 1.4, VolumeDB: -6, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "0acbe75113ad47e37bfe702031029b44e7b98edfb22d1eb4a6e410d9c6079431"},
				{AssetID: "builtin:t5/t5_ny_sfx_firework_burst.mp3", Kind: "sfx", CueID: "firework_wave_1", Event: "firework_wave_1", TimeSec: 12.2, DurationSec: 1.6, VolumeDB: -4, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "1a12d0e18e368f8cf4073b2661044a29607f9cabc0274df16bb56425c6e27704"},
				{AssetID: "builtin:t5/t5_ny_sfx_firework_burst.mp3", Kind: "sfx", CueID: "firework_wave_2", Event: "firework_wave_2", TimeSec: 13.4, DurationSec: 1.6, VolumeDB: -3, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "1a12d0e18e368f8cf4073b2661044a29607f9cabc0274df16bb56425c6e27704"},
				{AssetID: "builtin:t5/t5_ny_sfx_firework_burst.mp3", Kind: "sfx", CueID: "firework_grand_climax", Event: "firework_grand_climax", TimeSec: 14.8, DurationSec: 1.8, VolumeDB: -2, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "1a12d0e18e368f8cf4073b2661044a29607f9cabc0274df16bb56425c6e27704"},
				{AssetID: "builtin:t5/t5_ny_sfx_greeting_bloom.mp3", Kind: "sfx", CueID: "year_coalesce_bloom", Event: "year_coalesce_bloom", TimeSec: 16.2, DurationSec: 1.8, VolumeDB: -6, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "22c0d563c4ecd1fbe2714e12d3d98c85b7a18a4c2769da3ea9a4f5907b61a087"},
				{AssetID: "builtin:t5/t5_ny_sfx_greeting_bloom.mp3", Kind: "sfx", CueID: "blessing_coda_chime", Event: "blessing_coda_chime", TimeSec: 18.2, DurationSec: 1.7, VolumeDB: -5, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "22c0d563c4ecd1fbe2714e12d3d98c85b7a18a4c2769da3ea9a4f5907b61a087"},
			},
		},
		AssetManifest: []TemplateAssetEntry{
			{AssetID: "t7-ny-fallback-emblem", Kind: "inline_svg_fallback", License: "MIT", SHA256: sha256Hex("t7-ny-fallback-emblem:v3"), Note: "Optical 4-point star-spark emblem rendered when optional logoUrl is omitted"},
			{AssetID: "builtin:t5/t5_newyear_electronic_bgm.mp3", Kind: "licensed_audio", License: "MIT", SHA256: "a179b9aa29cf3a72d2039a81de55bf037358d812a417f1e60f48f8e617e890c2", Note: "Original Canvloom MIT electronic New Year prototype score (20.0s; NOT commercial licensed music)"},
		},
		Security: TemplateSecuritySpec{
			StrictCSP:                 true,
			Sandbox:                   "allow-scripts",
			ExternalNetworkForbidden:  true,
			DeterministicSeedRequired: true,
		},
	}
}

// RenderNewYearCodeRainFireworks produces the 20.0s T7 v3.0.0-t7 modular 7-shot deterministic HTML5
// New Year template (`tpl-newyear-code-rain-fireworks`) with 0 LLM calls.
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
	subtitle := clampText(p.TextSlots["subtitle"], "", 36)
	dateText := clampText(p.TextSlots["dateText"], "2027.01.01", 24)
	codeCharset := clampText(p.TextSlots["codeCharset"], "01λ∑✦2027>{}[]#*", 32)
	fireworkColorsRaw := clampText(p.TextSlots["fireworkColors"], "gold,cyan,rose,violet,amber", 48)
	countdownBeatRaw := clampText(p.TextSlots["countdownBeat"], "0.8", 8)
	themeMode := strings.TrimSpace(p.TextSlots["themeMode"])
	if themeMode != "light" {
		themeMode = "dark"
	}
	countdownBeat := 0.8
	if parsed, err := strconv.ParseFloat(countdownBeatRaw, 64); err == nil && parsed >= 0.4 && parsed <= 1.2 {
		countdownBeat = parsed
	}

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

	palette := strings.TrimSpace(p.Palette)
	if palette != "warm_gold_gala" {
		palette = "midnight_cyber"
	}

	fwCols := make([]string, 0, 5)
	for _, c := range strings.Split(fireworkColorsRaw, ",") {
		if cc := strings.TrimSpace(c); cc != "" {
			fwCols = append(fwCols, cc)
		}
	}
	if len(fwCols) < 3 {
		fwCols = []string{"gold", "cyan", "rose", "violet", "amber"}
	}

	logoURL := sanitizeLocalAssetURL(p.AssetSlots["logoUrl"])
	fallbackUsed := logoURL == ""

	cfgObj := map[string]any{
		"width":            w,
		"height":           h,
		"seed":             seed,
		"palette":          palette,
		"themeMode":        themeMode,
		"title":            title,
		"reviewYear":       reviewYear,
		"year":             year,
		"greeting":         greeting,
		"subtitle":         subtitle,
		"dateText":         dateText,
		"codeCharset":      codeCharset,
		"fireworkColors":   fwCols,
		"countdownBeatSec": countdownBeat,
		"keywords":         keywords,
	}
	cfgJSON, _ := json.Marshal(cfgObj)

	logoImgHTML := ""
	if logoURL != "" {
		logoImgHTML = fmt.Sprintf(`<img id="cv-governed-logo" src="%s" alt="Brand Logo" style="display:none;" />`, escHTML(logoURL))
	}

	htmlDoc := fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN" data-cv-design-width="%d" data-cv-design-height="%d" data-cv-template-id="%s" data-cv-template-version="%s">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0" />
%s
<title>%s</title>
<style>
  * { box-sizing: border-box; margin: 0; padding: 0; }
  html, body { width: %dpx; height: %dpx; overflow: hidden; background: #02040a; font-family: "PingFang SC", "Microsoft YaHei", -apple-system, sans-serif; }
  #stage { position: relative; width: %dpx; height: %dpx; overflow: hidden; background: #02040a; }
  #cv-canvas { position: absolute; inset: 0; width: 100%%; height: 100%%; display: block; }
  .cv-probe-layer { position: absolute; inset: 0; pointer-events: none; }
  .cv-probe-obj { position: absolute; }
</style>
</head>
<body>
<div id="stage" data-cv-stage="true" data-cv-scene="s01_code_rain">
  <canvas id="cv-canvas" width="%d" height="%d"></canvas>
  %s
  <div class="cv-probe-layer">
    <div id="background" class="cv-probe-obj" data-cv-obj="background" data-cv-role="background" style="left:0;top:0;width:%dpx;height:%dpx;"></div>
    <div id="obj-opening-title" class="cv-probe-obj" data-cv-obj="obj-opening-title" style="left:48px;top:24px;width:480px;height:48px;opacity:0.01;">%s</div>
    <div id="camera_rig" class="cv-probe-obj" data-cv-obj="camera_rig" style="left:16px;top:16px;width:%dpx;height:%dpx;"></div>
    <div id="code_rain_particles" class="cv-probe-obj" data-cv-obj="code_rain_particles" style="left:32px;top:24px;width:%dpx;height:%dpx;"></div>
    <div id="annual_keywords" class="cv-probe-obj" data-cv-obj="annual_keywords" style="left:48px;top:48px;width:%dpx;height:%dpx;"></div>
    <div id="countdown_core" class="cv-probe-obj" data-cv-obj="countdown_core" style="left:%dpx;top:%dpx;width:180px;height:180px;"></div>
    <div id="launch_particles" class="cv-probe-obj" data-cv-obj="launch_particles" style="left:40px;top:30px;width:%dpx;height:%dpx;"></div>
    <div id="firework_emitter" class="cv-probe-obj" data-cv-obj="firework_emitter" style="left:32px;top:24px;width:%dpx;height:%dpx;"></div>
    <div id="year_particles" class="cv-probe-obj" data-cv-obj="year_particles" style="left:%dpx;top:%dpx;width:%dpx;height:%dpx;"></div>
    <div id="blessing_lockup" class="cv-probe-obj" data-cv-obj="blessing_lockup" style="left:%dpx;top:%dpx;width:%dpx;height:%dpx;"></div>
    <div id="audio_cue" class="cv-probe-obj" data-cv-obj="audio_cue" style="left:16px;top:%dpx;width:240px;height:16px;"></div>
  </div>
</div>
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script src="/motion/templates/newyear_v3/engine.js"></script>
<script src="/motion/templates/newyear_v3/shots/s01_code_rain.js"></script>
<script src="/motion/templates/newyear_v3/shots/s02_keywords.js"></script>
<script src="/motion/templates/newyear_v3/shots/s03_countdown.js"></script>
<script src="/motion/templates/newyear_v3/shots/s04_launch.js"></script>
<script src="/motion/templates/newyear_v3/shots/s05_fireworks.js"></script>
<script src="/motion/templates/newyear_v3/shots/s06_year_coalesce.js"></script>
<script src="/motion/templates/newyear_v3/shots/s07_blessing_coda.js"></script>
<script>
(function () {
  var cfg = %s;
  var inst = (window.CanvloomNewYearT7 && typeof window.CanvloomNewYearT7.createInstance === 'function')
    ? window.CanvloomNewYearT7.createInstance(document.getElementById('cv-canvas'), cfg)
    : null;
  if (window.gsap && inst) {
    var playhead = { t: 0 };
    var tl = window.gsap.timeline({ paused: true });
    tl.to(playhead, {
      t: 20.0,
      duration: 20.0,
      ease: 'none',
      onUpdate: function () { inst.seek(playhead.t); }
    }, 0);
    window.__canvloomTimeline = tl;
    if (window.CanvloomMotion && typeof window.CanvloomMotion.registerTimeline === 'function') {
      window.CanvloomMotion.registerTimeline(tl, 20.0);
    }
  }
})();
</script>
</body>
</html>`,
		w, h, tpl.TemplateID, tpl.Version,
		StrictCSPMetaTag,
		escHTML(title),
		w, h, w, h, w, h,
		logoImgHTML,
		w, h,
		escHTML(title),
		w-32, h-32,
		w-64, h-48,
		w-96, h-96,
		w/2-90, h/2-90,
		w-80, h-60,
		w-64, h-48,
		w/10, h/4, (w*8)/10, h/3,
		w/10, (h*6)/10, (w*8)/10, h/4,
		h-28,
		string(cfgJSON),
	)

	ms := &spec.MotionSpec{
		SchemaVersion: spec.CurrentSchemaVersion,
		Title:         title,
		Intent: spec.Intent{
			Type:        "festival_celebration",
			Objective:   fmt.Sprintf("跨年代码雨与烟花专业模板：%s / %s", year, greeting),
			Audience:    "general",
			Constraints: []string{"no_external_network", "strict_csp", "deterministic_seek"},
		},
		Canvas: spec.CanvasSpec{Width: w, Height: h, FPS: 24, Duration: 20},
		Seed:   seed,
		ArtDirection: spec.ArtDirection{
			Concept:        "Modular 7-shot optical code rain, 7 spatial keywords, synchronized countdown, causal skyward launch, 3-depth 4-type fireworks, ember-coalesced year & light-sweep blessing",
			Palette:        []string{"#02040a", "#38bdf8", "#fbbf24", "#f43f5e", "#fef9c3"},
			Typography:     "Monospace code glyphs + modern CJK sans-serif",
			Composition:    "Responsive 16:9 / 9:16 safe-area framing with 3-depth optical parallax",
			MotionLanguage: "Causal particle lifecycle S01->S04->S05->S06->S07 with real camera push, tilt-up & recoil",
		},
		Scenes: []spec.Scene{
			{
				ID: "s01_code_rain", Start: 0.0, End: 2.8, Purpose: "3-depth volumetric code rain", Visual: "深空三层景深代码雨缓慢推进", Camera: "slow_push_in", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "background", Label: "Deep Space Sky", Role: "background", RenderKind: "canvas-custom", Lifecycle: [2]float64{0.0, 20.0}, PersistsAcrossScenes: true},
					{ID: "obj-opening-title", Label: "Opening Title", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{0.0, 2.8}, CopyText: title, EditableProps: []string{"text", "color"}},
					{ID: "code_rain_particles", Label: "Code Rain Particles", Role: "hero_subject", RenderKind: "hybrid", Lifecycle: [2]float64{0.0, 2.8}, PersistsAcrossScenes: true, EditableProps: []string{"color", "text"}},
					{ID: "camera_rig", Label: "Camera Rig", Role: "decoration", RenderKind: "hybrid", Lifecycle: [2]float64{0.0, 20.0}, PersistsAcrossScenes: true, EditableProps: []string{"scale"}},
				},
			},
			{
				ID: "s02_keywords", Start: 2.4, End: 6.2, Purpose: "7 annual keywords connected by particle filaments", Visual: "七个年度关键词多深度入场并由贝塞尔粒子流连接", Camera: "depth_drift", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "annual_keywords", Label: "Annual Keywords", Role: "headline", RenderKind: "hybrid", Lifecycle: [2]float64{2.4, 6.2}, CopyText: strings.Join(keywords, " "), EditableProps: []string{"text", "color"}},
				},
			},
			{
				ID: "s03_countdown", Start: 6.0, End: 9.4, Purpose: "Old-year compression, pause & 3-2-1 countdown", Visual: "关键词与代码向中心压缩，停顿后3-2-1同步冲击", Camera: "core_tighten_pulse", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "countdown_core", Label: "Countdown Core", Role: "hero_subject", RenderKind: "hybrid", Lifecycle: [2]float64{6.0, 9.4}, EditableProps: []string{"color", "scale"}},
				},
			},
			{
				ID: "s04_launch", Start: 9.0, End: 12.5, Purpose: "Code-to-particle skyward ascent with tilt-up camera", Visual: "代码化为升空粒子拖尾，镜头仰拍跟随升空", Camera: "vertical_tilt_up", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "launch_particles", Label: "Launch Particles", Role: "hero_subject", RenderKind: "hybrid", Lifecycle: [2]float64{9.0, 12.5}, EditableProps: []string{"color"}},
				},
			},
			{
				ID: "s05_fireworks", Start: 12.0, End: 16.2, Purpose: "3-depth 4-type optical fireworks climax", Visual: "三层景深三波次四种形态光学烟花高潮", Camera: "wide_climax_recoil", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "firework_emitter", Label: "Firework Emitter", Role: "hero_subject", RenderKind: "hybrid", Lifecycle: [2]float64{12.0, 16.2}, EditableProps: []string{"color"}},
				},
			},
			{
				ID: "s06_year_coalesce", Start: 15.5, End: 18.5, Purpose: "Firework embers coalescing into dynamic year", Visual: "烟花余烬短暂不确定旋涡后重组为呼吸发光年份", Camera: "calm_lock", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "year_particles", Label: "Year Particles", Role: "headline", RenderKind: "hybrid", Lifecycle: [2]float64{15.5, 18.5}, CopyText: year, EditableProps: []string{"text", "color", "scale"}},
				},
			},
			{
				ID: "s07_blessing_coda", Start: 18.0, End: 20.0, Purpose: "Light-sweep blessing reveal & living coda", Visual: "余烬光扫显现新年祝福、日期与轻量Logo落版", Camera: "steady_afterglow", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "blessing_lockup", Label: "Blessing Lockup", Role: "subtitle", RenderKind: "hybrid", Lifecycle: [2]float64{18.0, 20.0}, CopyText: greeting, EditableProps: []string{"text", "color"}},
					{ID: "audio_cue", Label: "Audio Cue Track", Role: "decoration", RenderKind: "canvas-custom", Lifecycle: [2]float64{18.0, 20.0}},
				},
			},
		},
	}

	resolved := map[string]string{
		"title":          title,
		"reviewYear":     reviewYear,
		"year":           year,
		"greeting":       greeting,
		"subtitle":       subtitle,
		"dateText":       dateText,
		"codeCharset":    codeCharset,
		"fireworkColors": fireworkColorsRaw,
		"countdownBeat":  fmt.Sprintf("%.2f", countdownBeat),
		"themeMode":      themeMode,
		"palette":        palette,
		"keywords":       strings.Join(keywords, "|"),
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
		FallbackUsed:     fallbackUsed,
		AudioPlan:        tpl.AudioPlan,
		AssetManifest:    tpl.AssetManifest,
		ResolvedParams:   resolved,
	}
}
