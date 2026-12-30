package templates

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

// NewYearCodeRainFireworksSpec returns the authoritative v3.1.0-reference-rebuild modular TemplateSpec
// for `tpl-newyear-code-rain-fireworks` (代码雨与烟花跨年短片, 20.0s, 24fps, 8 modular shots
// S01_code_rain_intro .. S08_greeting_lockup, 7 reusable effect modules, causal ObjectGraph & TransitionGraph,
// optical glow sprite engine, 16:9 & 9:16 native responsive layouts, 14-point MIT audio sync plan,
// and 15+ editable fields with Local Patch + Undo support).
func NewYearCodeRainFireworksSpec() TemplateSpec {
	return TemplateSpec{
		SchemaVersion: TemplateSchemaVersion,
		TemplateID:    TemplateIDNewYearCodeRainFireworks,
		Version:       "3.1.0-reference-rebuild",
		Title: BilingualText{
			ZH: "代码雨与烟花跨年短片（参考重构 8 镜头模块版）",
			EN: "Code Rain & Fireworks New Year Short (v3.1 Reference Rebuild)",
		},
		Category: "festival_celebration",
		License:  "MIT",
		Renderer: TemplateRendererSpec{
			Engine:                "modular-optical-canvas-v3.1",
			RequiresThreeJS:       false,
			OptionalThreeJS:       true,
			OptionalBlenderAssets: false,
			SupportedAspectRatios: []string{"16:9", "9:16"},
			DefaultFPS:            24,
			DurationRangeSec:      [2]int{10, 24},
			DefaultDurationSec:    20,
		},
		Slots: []TemplateSlot{
			{SlotID: "title", Kind: "text", Required: true, MaxChars: 24, DefaultValue: "2026 年度数字记忆", SceneIDs: []string{"s01_code_rain_intro", "s08_greeting_lockup"}, EditableProps: []string{"text", "color"}},
			{SlotID: "reviewYear", Kind: "text", Required: false, MaxChars: 8, DefaultValue: "2026", SceneIDs: []string{"s01_code_rain_intro"}, EditableProps: []string{"text"}},
			{SlotID: "year", Kind: "text", Required: true, MaxChars: 8, DefaultValue: "2027", SceneIDs: []string{"s07_year_particle_formation", "s08_greeting_lockup"}, EditableProps: []string{"text", "color", "scale"}},
			{SlotID: "keywords", Kind: "list", Required: true, MaxChars: 14, DefaultValue: "米兰冬奥会|春晚机器人|AI 智能体|美加墨世界杯|名古屋亚运会|你我在线|记忆打包", SceneIDs: []string{"s03_keyword_reveal"}, EditableProps: []string{"text", "color"}},
			{SlotID: "greeting", Kind: "text", Required: true, MaxChars: 34, DefaultValue: "新年快乐", SceneIDs: []string{"s08_greeting_lockup"}, EditableProps: []string{"text", "color"}},
			{SlotID: "greetings", Kind: "text", Required: false, MaxChars: 64, DefaultValue: "新年快乐|岁岁安康|事事顺意", SceneIDs: []string{"s08_greeting_lockup"}, EditableProps: []string{"text", "color"}},
			{SlotID: "subtitle", Kind: "text", Required: false, MaxChars: 36, DefaultValue: "", SceneIDs: []string{"s08_greeting_lockup"}, EditableProps: []string{"text"}},
			{SlotID: "dateText", Kind: "text", Required: false, MaxChars: 24, DefaultValue: "2027.01.01", SceneIDs: []string{"s08_greeting_lockup"}, EditableProps: []string{"text"}},
			{SlotID: "rainColor", Kind: "text", Required: false, MaxChars: 16, DefaultValue: "#d83d91", SceneIDs: []string{"s01_code_rain_intro", "s02_star_or_particle_drop"}, EditableProps: []string{"color"}},
			{SlotID: "textColor", Kind: "text", Required: false, MaxChars: 16, DefaultValue: "#f8d8a5", SceneIDs: []string{"s07_year_particle_formation", "s08_greeting_lockup"}, EditableProps: []string{"color"}},
			{SlotID: "codeCharset", Kind: "text", Required: false, MaxChars: 32, DefaultValue: "01λ∑✦2027>{}[]#*", SceneIDs: []string{"s01_code_rain_intro"}, EditableProps: []string{"text"}},
			{SlotID: "fireworkColors", Kind: "text", Required: false, MaxChars: 48, DefaultValue: "gold,cyan,rose,violet,amber", SceneIDs: []string{"s06_fireworks_burst"}, EditableProps: []string{"color"}},
			{SlotID: "countdownBeat", Kind: "text", Required: false, MaxChars: 8, DefaultValue: "0.8", SceneIDs: []string{"s04_countdown"}, EditableProps: []string{"timing"}},
			{SlotID: "countdownEnabled", Kind: "text", Required: false, MaxChars: 8, DefaultValue: "true", SceneIDs: []string{"s04_countdown"}, EditableProps: []string{"visibility"}},
			{SlotID: "particleTextEnabled", Kind: "text", Required: false, MaxChars: 8, DefaultValue: "true", SceneIDs: []string{"s07_year_particle_formation", "s08_greeting_lockup"}, EditableProps: []string{"visibility"}},
			{SlotID: "particleDensity", Kind: "text", Required: false, MaxChars: 8, DefaultValue: "1.0", SceneIDs: []string{"s01_code_rain_intro", "s06_fireworks_burst"}, EditableProps: []string{"scale"}},
			{SlotID: "particleSpeed", Kind: "text", Required: false, MaxChars: 8, DefaultValue: "1.0", SceneIDs: []string{"s01_code_rain_intro"}, EditableProps: []string{"timing"}},
			{SlotID: "visualIntensity", Kind: "text", Required: false, MaxChars: 8, DefaultValue: "1.0", SceneIDs: []string{"s02_star_or_particle_drop", "s06_fireworks_burst"}, EditableProps: []string{"color"}},
			{SlotID: "themeMode", Kind: "text", Required: false, MaxChars: 12, DefaultValue: "dark", SceneIDs: []string{"s01_code_rain_intro"}, EditableProps: []string{"color"}},
			{SlotID: "palette", Kind: "palette", Required: false, DefaultValue: "midnight_cyber", EditableProps: []string{"color"}},
			{SlotID: "logoUrl", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s08_greeting_lockup"}, EditableProps: []string{"visibility", "scale"}},
			{SlotID: "seed", Kind: "seed", Required: false, DefaultValue: "20270101"},
		},
		StyleTokens: TemplateStyleTokens{
			PalettePresets:      []string{"midnight_cyber", "warm_gold_gala"},
			SafeAreaMarginRatio: 0.06,
			MinContrastRatio:    4.5,
		},
		Scenes: []TemplateSceneDecl{
			{SceneID: "s01_code_rain_intro", StartSec: 0.0, EndSec: 2.4, Role: "code_rain_and_syntax_typing_intro", CameraPreset: "slow_push_in", LockedLayout: true},
			{SceneID: "s02_star_or_particle_drop", StartSec: 2.0, EndSec: 4.2, Role: "curved_starlight_drop_and_water_ripples", CameraPreset: "impact_shudder", LockedLayout: true},
			{SceneID: "s03_keyword_reveal", StartSec: 3.8, EndSec: 6.6, Role: "annual_keywords_filament_graph", CameraPreset: "depth_drift", LockedLayout: true},
			{SceneID: "s04_countdown", StartSec: 6.4, EndSec: 9.4, Role: "compression_pause_countdown_and_clock", CameraPreset: "core_tighten_pulse", LockedLayout: true},
			{SceneID: "s05_particle_launch", StartSec: 9.0, EndSec: 12.0, Role: "code_to_particle_skyward_launch", CameraPreset: "vertical_tilt_up", LockedLayout: true},
			{SceneID: "s06_fireworks_burst", StartSec: 11.8, EndSec: 15.6, Role: "three_wave_optical_fireworks_climax", CameraPreset: "wide_climax_recoil", LockedLayout: true},
			{SceneID: "s07_year_particle_formation", StartSec: 15.2, EndSec: 17.8, Role: "ember_to_year_parabolic_coalesce", CameraPreset: "calm_lock", LockedLayout: true},
			{SceneID: "s08_greeting_lockup", StartSec: 17.4, EndSec: 20.0, Role: "sequential_multi_greeting_and_coda", CameraPreset: "steady_afterglow", LockedLayout: true},
		},
		Shots: []ShotSpec{
			{ShotID: "S01_code_rain_intro", StartSec: 0.0, EndSec: 2.4, CameraState: "push_in_0.95_to_1.00", ObjectIDs: []string{"background", "code_rain_particles", "camera_rig"}, EnterState: "deep_space_boot", ExitState: "full_three_depth_rain_and_code_lines", TransitionType: "continuous_depth_layer", EditableFields: []string{"codeCharset", "rainColor", "particleDensity", "particleSpeed", "palette", "themeMode"}, AudioCues: []string{"ambient_bed_start"}, SeekSafe: true, DeterministicSeed: 20270101},
			{ShotID: "S02_star_or_particle_drop", StartSec: 2.0, EndSec: 4.2, CameraState: "push_in_with_impact_shudder", ObjectIDs: []string{"code_rain_particles", "star_drop_ripple", "camera_rig"}, EnterState: "starlight_enters_from_offscreen", ExitState: "expanding_perspective_ripples_disturb_field", TransitionType: "impact_ripple_disturbance", EditableFields: []string{"rainColor", "textColor", "visualIntensity"}, AudioCues: []string{"star_drop_whoosh", "ripple_impact_chime"}, SeekSafe: true, DeterministicSeed: 20270102},
			{ShotID: "S03_keyword_reveal", StartSec: 3.8, EndSec: 6.6, CameraState: "push_in_1.03_to_1.07", ObjectIDs: []string{"code_rain_particles", "annual_keywords", "camera_rig"}, EnterState: "keywords_emerge_from_disturbed_field", ExitState: "seven_node_filament_web", TransitionType: "bezier_filament_handover", EditableFields: []string{"keywords", "textColor", "palette"}, AudioCues: []string{"keywords_chime_in"}, SeekSafe: true, DeterministicSeed: 20270103},
			{ShotID: "S04_countdown", StartSec: 6.4, EndSec: 9.4, CameraState: "tighten_1.07_to_1.20_with_beat_pulse", ObjectIDs: []string{"code_rain_particles", "annual_keywords", "countdown_core", "camera_rig"}, EnterState: "gravitational_compression", ExitState: "charged_launch_singularity", TransitionType: "breathless_pause_to_launch", EditableFields: []string{"countdownEnabled", "countdownBeat", "textColor"}, AudioCues: []string{"countdown_prep", "countdown_3", "countdown_2", "countdown_1"}, SeekSafe: true, DeterministicSeed: 20270104},
			{ShotID: "S05_particle_launch", StartSec: 9.0, EndSec: 12.0, CameraState: "vertical_tilt_up_panY_40_to_-24", ObjectIDs: []string{"code_rain_particles", "launch_particles", "camera_rig"}, EnterState: "code_shatters_to_rockets", ExitState: "apex_ignition_ready", TransitionType: "causal_particle_ascent", EditableFields: []string{"fireworkColors", "seed"}, AudioCues: []string{"launch_riser_start"}, SeekSafe: true, DeterministicSeed: 20270105},
			{ShotID: "S06_fireworks_burst", StartSec: 11.8, EndSec: 15.6, CameraState: "wide_0.96_with_wave_recoil", ObjectIDs: []string{"launch_particles", "firework_emitter", "camera_rig"}, EnterState: "wave_1_far_burst", ExitState: "grand_climax_embers_floating", TransitionType: "ember_cloud_carryover", EditableFields: []string{"fireworkColors", "particleDensity", "visualIntensity"}, AudioCues: []string{"firework_wave_1", "firework_wave_2", "firework_grand_climax"}, SeekSafe: true, DeterministicSeed: 20270106},
			{ShotID: "S07_year_particle_formation", StartSec: 15.2, EndSec: 17.8, CameraState: "settle_0.96_to_1.00", ObjectIDs: []string{"firework_emitter", "year_particles", "camera_rig"}, EnterState: "uncertain_ember_swirl", ExitState: "breathing_locked_year_glyph", TransitionType: "parabolic_particle_coalesce", EditableFields: []string{"year", "textColor", "particleTextEnabled"}, AudioCues: []string{"year_coalesce_bloom"}, SeekSafe: true, DeterministicSeed: 20270107},
			{ShotID: "S08_greeting_lockup", StartSec: 17.4, EndSec: 20.0, CameraState: "calm_hold_1.00_to_1.02", ObjectIDs: []string{"year_particles", "blessing_lockup", "camera_rig"}, EnterState: "sequential_multi_greeting_morph", ExitState: "living_afterglow_coda", TransitionType: "continuous_living_coda", EditableFields: []string{"greetings", "greeting", "subtitle", "dateText", "textColor", "logoUrl"}, AudioCues: []string{"blessing_coda_chime"}, SeekSafe: true, DeterministicSeed: 20270108},
		},
		ObjectGraph: []ObjectGraphNode{
			{ObjectID: "code_rain_particles", Kind: "three_depth_code_columns_and_typing", SourceShotID: "S01_code_rain_intro", TargetShotIDs: []string{"S02_star_or_particle_drop", "S03_keyword_reveal", "S04_countdown", "S05_particle_launch"}, EditableFields: []string{"codeCharset", "rainColor", "particleDensity", "particleSpeed"}},
			{ObjectID: "star_drop_ripple", Kind: "starlight_arc_and_water_ripples", SourceShotID: "S02_star_or_particle_drop", TargetShotIDs: []string{"S03_keyword_reveal"}, EditableFields: []string{"rainColor", "textColor", "visualIntensity"}},
			{ObjectID: "annual_keywords", Kind: "spatial_keyword_nodes", SourceShotID: "S03_keyword_reveal", TargetShotIDs: []string{"S04_countdown"}, EditableFields: []string{"keywords"}},
			{ObjectID: "countdown_core", Kind: "optical_singularity_countdown", SourceShotID: "S04_countdown", TargetShotIDs: []string{"S05_particle_launch"}, EditableFields: []string{"countdownEnabled", "countdownBeat"}},
			{ObjectID: "launch_particles", Kind: "ascending_rocket_trails", SourceShotID: "S05_particle_launch", TargetShotIDs: []string{"S06_fireworks_burst"}, EditableFields: []string{"fireworkColors"}},
			{ObjectID: "firework_emitter", Kind: "three_wave_optical_fireworks", SourceShotID: "S06_fireworks_burst", TargetShotIDs: []string{"S07_year_particle_formation"}, EditableFields: []string{"fireworkColors", "visualIntensity"}},
			{ObjectID: "year_particles", Kind: "ember_coalesced_year_glyph", SourceShotID: "S07_year_particle_formation", TargetShotIDs: []string{"S08_greeting_lockup"}, EditableFields: []string{"year", "textColor", "particleTextEnabled"}},
			{ObjectID: "blessing_lockup", Kind: "sequential_multi_greeting_and_logo", SourceShotID: "S08_greeting_lockup", TargetShotIDs: []string{}, EditableFields: []string{"greetings", "greeting", "subtitle", "dateText", "logoUrl"}},
		},
		TransitionGraph: []TransitionEdge{
			{FromShotID: "S01_code_rain_intro", ToShotID: "S02_star_or_particle_drop", CarryOverObjectIDs: []string{"code_rain_particles", "camera_rig"}, TransitionType: "starlight_entry", OverlapSec: 0.4},
			{FromShotID: "S02_star_or_particle_drop", ToShotID: "S03_keyword_reveal", CarryOverObjectIDs: []string{"code_rain_particles", "star_drop_ripple"}, TransitionType: "ripple_awakens_keywords", OverlapSec: 0.4},
			{FromShotID: "S03_keyword_reveal", ToShotID: "S04_countdown", CarryOverObjectIDs: []string{"code_rain_particles", "annual_keywords"}, TransitionType: "gravitational_pull", OverlapSec: 0.2},
			{FromShotID: "S04_countdown", ToShotID: "S05_particle_launch", CarryOverObjectIDs: []string{"code_rain_particles", "countdown_core"}, TransitionType: "shatter_to_launch", OverlapSec: 0.4},
			{FromShotID: "S05_particle_launch", ToShotID: "S06_fireworks_burst", CarryOverObjectIDs: []string{"launch_particles", "camera_rig"}, TransitionType: "apex_ignition", OverlapSec: 0.2},
			{FromShotID: "S06_fireworks_burst", ToShotID: "S07_year_particle_formation", CarryOverObjectIDs: []string{"firework_emitter"}, TransitionType: "ember_coalesce", OverlapSec: 0.4},
			{FromShotID: "S07_year_particle_formation", ToShotID: "S08_greeting_lockup", CarryOverObjectIDs: []string{"year_particles"}, TransitionType: "multi_greeting_reveal", OverlapSec: 0.4},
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
				{AssetID: "builtin:t5/t5_ny_sfx_code_flow.mp3", Kind: "sfx", CueID: "code_rain_shimmer", Event: "ambient_bed_start", TimeSec: 0.0, DurationSec: 2.0, VolumeDB: -10, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "e303cd1d3b878108e2c48192faf0f46b38a07769d2398c0357a50ab66ab71b72"},
				{AssetID: "builtin:t5/t5_ny_sfx_launch_rise.mp3", Kind: "sfx", CueID: "star_drop_whoosh", Event: "star_drop_whoosh", TimeSec: 2.0, DurationSec: 1.1, VolumeDB: -9, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "0acbe75113ad47e37bfe702031029b44e7b98edfb22d1eb4a6e410d9c6079431"},
				{AssetID: "builtin:t5/t5_ny_sfx_greeting_bloom.mp3", Kind: "sfx", CueID: "ripple_impact_chime", Event: "ripple_impact_chime", TimeSec: 3.15, DurationSec: 1.0, VolumeDB: -7, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "22c0d563c4ecd1fbe2714e12d3d98c85b7a18a4c2769da3ea9a4f5907b61a087"},
				{AssetID: "builtin:t5/t5_ny_sfx_dotmatrix_tick.mp3", Kind: "sfx", CueID: "keywords_chime_in", Event: "keywords_chime_in", TimeSec: 3.8, DurationSec: 0.45, VolumeDB: -8, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "5a13bda77b2a1333c7268e34da63934c2e7bf787e52d9551a0373b2a5901092e"},
				{AssetID: "builtin:t5/t5_ny_sfx_cmd_exec.mp3", Kind: "sfx", CueID: "countdown_prep", Event: "countdown_prep", TimeSec: 6.4, DurationSec: 0.5, VolumeDB: -8, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "bd70575904775b38650dea6783af338559ca39c6086f8cb659ed50abb932355c"},
				{AssetID: "builtin:t5/t5_ny_sfx_countdown_hit.mp3", Kind: "sfx", CueID: "countdown_3", Event: "countdown_3", TimeSec: 7.0, DurationSec: 0.65, VolumeDB: -5, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "537d2a8f224612f3763fdae18c60585dccd089c0a91f5f330c53b805010554a8"},
				{AssetID: "builtin:t5/t5_ny_sfx_countdown_hit.mp3", Kind: "sfx", CueID: "countdown_2", Event: "countdown_2", TimeSec: 7.8, DurationSec: 0.65, VolumeDB: -4, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "537d2a8f224612f3763fdae18c60585dccd089c0a91f5f330c53b805010554a8"},
				{AssetID: "builtin:t5/t5_ny_sfx_countdown_hit.mp3", Kind: "sfx", CueID: "countdown_1", Event: "countdown_1", TimeSec: 8.6, DurationSec: 0.65, VolumeDB: -3, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "537d2a8f224612f3763fdae18c60585dccd089c0a91f5f330c53b805010554a8"},
				{AssetID: "builtin:t5/t5_ny_sfx_launch_rise.mp3", Kind: "sfx", CueID: "launch_riser_start", Event: "launch_riser_start", TimeSec: 9.0, DurationSec: 1.4, VolumeDB: -6, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "0acbe75113ad47e37bfe702031029b44e7b98edfb22d1eb4a6e410d9c6079431"},
				{AssetID: "builtin:t5/t5_ny_sfx_firework_burst.mp3", Kind: "sfx", CueID: "firework_wave_1", Event: "firework_wave_1", TimeSec: 11.8, DurationSec: 1.6, VolumeDB: -4, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "1a12d0e18e368f8cf4073b2661044a29607f9cabc0274df16bb56425c6e27704"},
				{AssetID: "builtin:t5/t5_ny_sfx_firework_burst.mp3", Kind: "sfx", CueID: "firework_wave_2", Event: "firework_wave_2", TimeSec: 13.05, DurationSec: 1.6, VolumeDB: -3, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "1a12d0e18e368f8cf4073b2661044a29607f9cabc0274df16bb56425c6e27704"},
				{AssetID: "builtin:t5/t5_ny_sfx_firework_burst.mp3", Kind: "sfx", CueID: "firework_grand_climax", Event: "firework_grand_climax", TimeSec: 14.35, DurationSec: 1.8, VolumeDB: -2, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "1a12d0e18e368f8cf4073b2661044a29607f9cabc0274df16bb56425c6e27704"},
				{AssetID: "builtin:t5/t5_ny_sfx_greeting_bloom.mp3", Kind: "sfx", CueID: "year_coalesce_bloom", Event: "year_coalesce_bloom", TimeSec: 15.2, DurationSec: 1.8, VolumeDB: -6, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "22c0d563c4ecd1fbe2714e12d3d98c85b7a18a4c2769da3ea9a4f5907b61a087"},
				{AssetID: "builtin:t5/t5_ny_sfx_greeting_bloom.mp3", Kind: "sfx", CueID: "blessing_coda_chime", Event: "blessing_coda_chime", TimeSec: 17.4, DurationSec: 1.7, VolumeDB: -5, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "22c0d563c4ecd1fbe2714e12d3d98c85b7a18a4c2769da3ea9a4f5907b61a087"},
			},
		},
		AssetManifest: []TemplateAssetEntry{
			{AssetID: "t7-ny-fallback-emblem", Kind: "inline_svg_fallback", License: "MIT", SHA256: sha256Hex("t7-ny-fallback-emblem:v3.1"), Note: "Optical 8-point star emblem rendered when optional logoUrl is omitted"},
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

func parseBoundedFloat(raw string, def, lo, hi float64) float64 {
	if v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64); err == nil {
		if v < lo {
			return lo
		}
		if v > hi {
			return hi
		}
		return v
	}
	return def
}

func parseBoolDefault(raw string, def bool) bool {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "false" || s == "0" || s == "no" {
		return false
	}
	if s == "true" || s == "1" || s == "yes" {
		return true
	}
	return def
}

// RenderNewYearCodeRainFireworks produces the 20.0s v3.1.0-reference-rebuild modular 8-shot
// deterministic HTML5 New Year template (`tpl-newyear-code-rain-fireworks`) with 0 LLM calls.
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
	rainColor := clampText(p.TextSlots["rainColor"], "#d83d91", 16)
	textColor := clampText(p.TextSlots["textColor"], "#f8d8a5", 16)
	codeCharset := clampText(p.TextSlots["codeCharset"], "01λ∑✦2027>{}[]#*", 32)
	fireworkColorsRaw := clampText(p.TextSlots["fireworkColors"], "gold,cyan,rose,violet,amber", 48)
	countdownBeat := parseBoundedFloat(p.TextSlots["countdownBeat"], 0.8, 0.4, 1.2)
	countdownEnabled := parseBoolDefault(p.TextSlots["countdownEnabled"], true)
	particleTextEnabled := parseBoolDefault(p.TextSlots["particleTextEnabled"], true)
	particleDensity := parseBoundedFloat(p.TextSlots["particleDensity"], 1.0, 0.4, 2.0)
	particleSpeed := parseBoundedFloat(p.TextSlots["particleSpeed"], 1.0, 0.4, 2.0)
	visualIntensity := parseBoundedFloat(p.TextSlots["visualIntensity"], 1.0, 0.4, 1.8)
	themeMode := strings.TrimSpace(p.TextSlots["themeMode"])
	if themeMode != "light" {
		themeMode = "dark"
	}

	greetingsRaw := strings.TrimSpace(p.TextSlots["greetings"])
	greetings := make([]string, 0, 4)
	if greetingsRaw != "" {
		for _, part := range strings.Split(greetingsRaw, "|") {
			if g := clampText(part, "", 18); g != "" {
				greetings = append(greetings, g)
			}
		}
	}
	if len(greetings) == 0 {
		if greeting != "新年快乐" {
			greetings = []string{greeting, "岁岁安康", "事事顺意"}
		} else {
			greetings = []string{"新年快乐", "岁岁安康", "事事顺意"}
		}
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
		"width":               w,
		"height":              h,
		"seed":                seed,
		"palette":             palette,
		"themeMode":           themeMode,
		"title":               title,
		"reviewYear":          reviewYear,
		"year":                year,
		"greeting":            greeting,
		"greetings":           greetings,
		"subtitle":            subtitle,
		"dateText":            dateText,
		"rainColor":           rainColor,
		"textColor":           textColor,
		"codeCharset":         codeCharset,
		"fireworkColors":      fwCols,
		"countdownBeatSec":    countdownBeat,
		"countdownEnabled":    countdownEnabled,
		"particleTextEnabled": particleTextEnabled,
		"particleDensity":     particleDensity,
		"particleSpeed":       particleSpeed,
		"visualIntensity":     visualIntensity,
		"keywords":            keywords,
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
  html, body { width: %dpx; height: %dpx; overflow: hidden; background: #03020a; font-family: "PingFang SC", "Microsoft YaHei", -apple-system, sans-serif; }
  #stage { position: relative; width: %dpx; height: %dpx; overflow: hidden; background: #03020a; }
  #cv-canvas { position: absolute; inset: 0; width: 100%%; height: 100%%; display: block; }
  .cv-probe-layer { position: absolute; inset: 0; pointer-events: none; }
  .cv-probe-obj { position: absolute; }
</style>
</head>
<body>
<div id="stage" data-cv-stage="true" data-cv-scene="s01_code_rain_intro">
  <canvas id="cv-canvas" width="%d" height="%d"></canvas>
  %s
  <div class="cv-probe-layer">
    <div id="background" class="cv-probe-obj" data-cv-obj="background" data-cv-role="background" style="left:0;top:0;width:%dpx;height:%dpx;"></div>
    <div id="obj-opening-title" class="cv-probe-obj" data-cv-obj="obj-opening-title" style="left:48px;top:24px;width:480px;height:48px;opacity:0.01;">%s</div>
    <div id="camera_rig" class="cv-probe-obj" data-cv-obj="camera_rig" style="left:16px;top:16px;width:%dpx;height:%dpx;"></div>
    <div id="code_rain_particles" class="cv-probe-obj" data-cv-obj="code_rain_particles" style="left:32px;top:24px;width:%dpx;height:%dpx;"></div>
    <div id="star_drop_ripple" class="cv-probe-obj" data-cv-obj="star_drop_ripple" style="left:48px;top:48px;width:%dpx;height:%dpx;"></div>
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
<script src="/motion/templates/newyear_v3/effects/CodeTextAnimator.js"></script>
<script src="/motion/templates/newyear_v3/effects/StarDropEffect.js"></script>
<script src="/motion/templates/newyear_v3/effects/RippleEffect.js"></script>
<script src="/motion/templates/newyear_v3/effects/ParticleFormation.js"></script>
<script src="/motion/templates/newyear_v3/effects/GreetingReveal.js"></script>
<script src="/motion/templates/newyear_v3/effects/ClimaxBurst.js"></script>
<script src="/motion/templates/newyear_v3/effects/ClosingLockup.js"></script>
<script src="/motion/templates/newyear_v3/engine.js"></script>
<script src="/motion/templates/newyear_v3/shots/s01_code_rain_intro.js"></script>
<script src="/motion/templates/newyear_v3/shots/s02_star_drop.js"></script>
<script src="/motion/templates/newyear_v3/shots/s03_keyword_reveal.js"></script>
<script src="/motion/templates/newyear_v3/shots/s04_countdown.js"></script>
<script src="/motion/templates/newyear_v3/shots/s05_particle_launch.js"></script>
<script src="/motion/templates/newyear_v3/shots/s06_fireworks_burst.js"></script>
<script src="/motion/templates/newyear_v3/shots/s07_year_formation.js"></script>
<script src="/motion/templates/newyear_v3/shots/s08_greeting_lockup.js"></script>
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
			Objective:   fmt.Sprintf("跨年代码雨与烟花专业模板 v3.1：%s / %s", year, strings.Join(greetings, " · ")),
			Audience:    "general",
			Constraints: []string{"no_external_network", "strict_csp", "deterministic_seek"},
		},
		Canvas: spec.CanvasSpec{Width: w, Height: h, FPS: 24, Duration: 20},
		Seed:   seed,
		ArtDirection: spec.ArtDirection{
			Concept:        "Modular 8-shot + 7-effect optical code rain, line-by-line code typing, curved starlight drop & water ripples, 7 spatial keywords, countdown & clock, causal skyward launch, 3-wave fireworks, ember-coalesced year & sequential multi-greeting coda",
			Palette:        []string{"#03020a", rainColor, textColor, "#38bdf8", "#fbbf24"},
			Typography:     "Monospace code glyphs + modern CJK sans-serif",
			Composition:    "Responsive 16:9 / 9:16 safe-area framing with 3-depth optical parallax & horizon reflection",
			MotionLanguage: "Causal particle lifecycle S01->S02->S03->S04->S05->S06->S07->S08",
		},
		Scenes: []spec.Scene{
			{
				ID: "s01_code_rain_intro", Start: 0.0, End: 2.4, Purpose: "3-depth code rain & syntax typing intro", Visual: "深空三层景深代码雨与逐行代码打字开场", Camera: "slow_push_in", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "background", Label: "Deep Space Sky", Role: "background", RenderKind: "canvas-custom", Lifecycle: [2]float64{0.0, 20.0}, PersistsAcrossScenes: true},
					{ID: "obj-opening-title", Label: "Opening Title", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{0.0, 2.4}, CopyText: title, EditableProps: []string{"text", "color"}},
					{ID: "code_rain_particles", Label: "Code Rain Particles", Role: "hero_subject", RenderKind: "hybrid", Lifecycle: [2]float64{0.0, 2.4}, PersistsAcrossScenes: true, EditableProps: []string{"color", "text"}},
					{ID: "camera_rig", Label: "Camera Rig", Role: "decoration", RenderKind: "hybrid", Lifecycle: [2]float64{0.0, 20.0}, PersistsAcrossScenes: true, EditableProps: []string{"scale"}},
				},
			},
			{
				ID: "s02_star_or_particle_drop", Start: 2.0, End: 4.2, Purpose: "Curved 8-point starlight drop & concentric water ripples", Visual: "星光从画面外弧线坠落并击出透视水波涟漪扰动代码场", Camera: "impact_shudder", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "star_drop_ripple", Label: "Star Drop & Ripples", Role: "hero_subject", RenderKind: "hybrid", Lifecycle: [2]float64{2.0, 4.2}, EditableProps: []string{"color"}},
				},
			},
			{
				ID: "s03_keyword_reveal", Start: 3.8, End: 6.6, Purpose: "7 annual keywords emerge from disturbed field", Visual: "七个年度关键词由涟漪扰动中浮现并由粒子流连接", Camera: "depth_drift", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "annual_keywords", Label: "Annual Keywords", Role: "headline", RenderKind: "hybrid", Lifecycle: [2]float64{3.8, 6.6}, CopyText: strings.Join(keywords, " "), EditableProps: []string{"text", "color"}},
				},
			},
			{
				ID: "s04_countdown", Start: 6.4, End: 9.4, Purpose: "Gravitational compression, pause & 3-2-1 countdown", Visual: "粒子向中心压缩，停顿后3-2-1及午夜时钟同步冲击", Camera: "core_tighten_pulse", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "countdown_core", Label: "Countdown Core", Role: "hero_subject", RenderKind: "hybrid", Lifecycle: [2]float64{6.4, 9.4}, EditableProps: []string{"color", "scale"}},
				},
			},
			{
				ID: "s05_particle_launch", Start: 9.0, End: 12.0, Purpose: "Code-to-particle skyward ascent with tilt-up camera", Visual: "代码化为升空粒子拖尾，镜头仰拍跟随升空", Camera: "vertical_tilt_up", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "launch_particles", Label: "Launch Particles", Role: "hero_subject", RenderKind: "hybrid", Lifecycle: [2]float64{9.0, 12.0}, EditableProps: []string{"color"}},
				},
			},
			{
				ID: "s06_fireworks_burst", Start: 11.8, End: 15.6, Purpose: "3-wave far/mid/near optical fireworks climax", Visual: "远中近三波次光学烟花与底部水面反光高潮", Camera: "wide_climax_recoil", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "firework_emitter", Label: "Firework Emitter", Role: "hero_subject", RenderKind: "hybrid", Lifecycle: [2]float64{11.8, 15.6}, EditableProps: []string{"color"}},
				},
			},
			{
				ID: "s07_year_particle_formation", Start: 15.2, End: 17.8, Purpose: "Firework embers coalescing via parabolic arc into year", Visual: "烟花余烬沿抛物线重组为呼吸发光年份", Camera: "calm_lock", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "year_particles", Label: "Year Particles", Role: "headline", RenderKind: "hybrid", Lifecycle: [2]float64{15.2, 17.8}, CopyText: year, EditableProps: []string{"text", "color", "scale"}},
				},
			},
			{
				ID: "s08_greeting_lockup", Start: 17.4, End: 20.0, Purpose: "Sequential multi-greeting particle morph & living coda", Visual: "多条新年祝福依次粒子重组并带暖金余光、日期与Logo落版", Camera: "steady_afterglow", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "blessing_lockup", Label: "Blessing Lockup", Role: "subtitle", RenderKind: "hybrid", Lifecycle: [2]float64{17.4, 20.0}, CopyText: strings.Join(greetings, " "), EditableProps: []string{"text", "color"}},
					{ID: "audio_cue", Label: "Audio Cue Track", Role: "decoration", RenderKind: "canvas-custom", Lifecycle: [2]float64{17.4, 20.0}},
				},
			},
		},
	}

	resolved := map[string]string{
		"title":               title,
		"reviewYear":          reviewYear,
		"year":                year,
		"greeting":            greeting,
		"greetings":           strings.Join(greetings, "|"),
		"subtitle":            subtitle,
		"dateText":            dateText,
		"rainColor":           rainColor,
		"textColor":           textColor,
		"codeCharset":         codeCharset,
		"fireworkColors":      fireworkColorsRaw,
		"countdownBeat":       fmt.Sprintf("%.2f", countdownBeat),
		"countdownEnabled":    strconv.FormatBool(countdownEnabled),
		"particleTextEnabled": strconv.FormatBool(particleTextEnabled),
		"particleDensity":     fmt.Sprintf("%.2f", particleDensity),
		"particleSpeed":       fmt.Sprintf("%.2f", particleSpeed),
		"visualIntensity":     fmt.Sprintf("%.2f", visualIntensity),
		"themeMode":           themeMode,
		"palette":             palette,
		"keywords":            strings.Join(keywords, "|"),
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
