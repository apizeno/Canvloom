package templates

import (
	"fmt"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

// SeasideBirthdayPostcardSpec returns the authoritative T5 v2.0.0-t5 TemplateSpec for
// `tpl-seaside-birthday-postcard` (海边生日明信片短片, 20.0s, 24fps, 4-Act 13-beat narrative,
// layered GPT-Image-2 visual asset slots + 1-6 independent photo slots + original MIT audio).
func SeasideBirthdayPostcardSpec() TemplateSpec {
	return TemplateSpec{
		SchemaVersion: TemplateSchemaVersion,
		TemplateID:    TemplateIDSeasideBirthdayPostcard,
		Version:       "2.0.0-t5",
		Title: BilingualText{
			ZH: "海边生日明信片短片",
			EN: "Seaside Birthday Postcard Short",
		},
		Category: "personal_greeting",
		License:  "MIT",
		Renderer: TemplateRendererSpec{
			Engine:                "hybrid-canvas-svg",
			RequiresThreeJS:       false,
			OptionalThreeJS:       false,
			OptionalBlenderAssets: false,
			SupportedAspectRatios: []string{"16:9", "9:16"},
			DefaultFPS:            24,
			DurationRangeSec:      [2]int{10, 24},
			DefaultDurationSec:    20,
		},
		Slots: []TemplateSlot{
			{SlotID: "openingTitle", Kind: "text", Required: true, MaxChars: 24, DefaultValue: "今天的海，想寄给你", SceneIDs: []string{"s01_seaside_note_heart_cloud"}, EditableProps: []string{"text", "color"}},
			{SlotID: "recipient", Kind: "text", Required: true, MaxChars: 22, DefaultValue: "Dear 小满", SceneIDs: []string{"s02_photo_heart_postcard", "s04_blessing_return_closing"}, EditableProps: []string{"text", "color"}},
			{SlotID: "postcardNote", Kind: "text", Required: true, MaxChars: 24, DefaultValue: "下一次看海，我们一起。", SceneIDs: []string{"s02_photo_heart_postcard"}, EditableProps: []string{"text", "color"}},
			{SlotID: "closingTitle", Kind: "text", Required: true, MaxChars: 24, DefaultValue: "今天的海，寄给过生日的你", SceneIDs: []string{"s04_blessing_return_closing"}, EditableProps: []string{"text", "color"}},
			{SlotID: "message", Kind: "text", Required: true, MaxChars: 52, DefaultValue: "愿你新的一岁如海风自由，所行皆坦途，生日快乐！", SceneIDs: []string{"s04_blessing_return_closing"}, EditableProps: []string{"text", "color"}},
			{SlotID: "dateText", Kind: "text", Required: false, MaxChars: 20, DefaultValue: "2027.06.18", SceneIDs: []string{"s01_seaside_note_heart_cloud", "s04_blessing_return_closing"}, EditableProps: []string{"text"}},
			{SlotID: "locationText", Kind: "text", Required: false, MaxChars: 24, DefaultValue: "SANYA BAY", SceneIDs: []string{"s01_seaside_note_heart_cloud", "s04_blessing_return_closing"}, EditableProps: []string{"text"}},
			{SlotID: "signoff", Kind: "text", Required: false, MaxChars: 24, DefaultValue: "With Warmth · 拾光笺", SceneIDs: []string{"s04_blessing_return_closing"}, EditableProps: []string{"text"}},
			{SlotID: "palette", Kind: "palette", Required: false, DefaultValue: "azure_breeze", EditableProps: []string{"color"}},
			{SlotID: "photoUrl", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s02_photo_heart_postcard"}, EditableProps: []string{"visibility", "scale"}},
			{SlotID: "photoUrl2", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s02_photo_heart_postcard"}, EditableProps: []string{"visibility", "scale"}},
			{SlotID: "photoUrl3", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s02_photo_heart_postcard"}, EditableProps: []string{"visibility", "scale"}},
			{SlotID: "photoUrl4", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s02_photo_heart_postcard"}, EditableProps: []string{"visibility", "scale"}},
			{SlotID: "photoUrl5", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s02_photo_heart_postcard"}, EditableProps: []string{"visibility", "scale"}},
			{SlotID: "photoUrl6", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s02_photo_heart_postcard"}, EditableProps: []string{"visibility", "scale"}},
			{SlotID: "backdropUrl", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s01_seaside_note_heart_cloud", "s04_blessing_return_closing"}, EditableProps: []string{"visibility"}},
			{SlotID: "heartCloudUrl", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s01_seaside_note_heart_cloud"}, EditableProps: []string{"visibility", "scale"}},
			{SlotID: "cakeUrl", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s03_cake_candle_smoke"}, EditableProps: []string{"visibility", "scale"}},
			{SlotID: "shellDecorUrl", Kind: "image_asset", Required: false, RequiredUsageClass: "production_asset", RequireVerifiedGovernance: true, SceneIDs: []string{"s02_photo_heart_postcard", "s04_blessing_return_closing"}, EditableProps: []string{"visibility"}},
			{SlotID: "seed", Kind: "seed", Required: false, DefaultValue: "20270618"},
		},
		StyleTokens: TemplateStyleTokens{
			PalettePresets:      []string{"azure_breeze", "warm_sunset"},
			SafeAreaMarginRatio: 0.06,
			MinContrastRatio:    4.5,
		},
		Scenes: []TemplateSceneDecl{
			{SceneID: "s01_seaside_note_heart_cloud", StartSec: 0.0, EndSec: 5.0, Role: "seaside_note_opening_heart_and_cloud", CameraPreset: "gentle_drift", LockedLayout: true},
			{SceneID: "s02_photo_heart_postcard", StartSec: 5.0, EndSec: 10.5, Role: "photo_heart_collage_and_postcard_flip", CameraPreset: "collage_orbit", LockedLayout: true},
			{SceneID: "s03_cake_candle_smoke", StartSec: 10.5, EndSec: 15.8, Role: "strawberry_cake_breeze_blowout_smoke_text", CameraPreset: "warm_focus", LockedLayout: true},
			{SceneID: "s04_blessing_return_closing", StartSec: 15.8, EndSec: 20.0, Role: "handwritten_blessing_return_and_closing", CameraPreset: "steady_hold", LockedLayout: true},
		},
		AudioPlan: TemplateAudioPlan{
			TargetLUFS: -16.0,
			BGMSlot: TemplateAudioAssetRef{
				AssetID:         "builtin:t5/t5_birthday_seaside_bgm.mp3",
				Kind:            "bgm",
				Event:           "seaside_birthday_piano_guitar_score",
				TimeSec:         0.0,
				DurationSec:     20.0,
				FadeInSec:       0.7,
				FadeOutSec:      1.5,
				VolumeDB:        -10,
				LoudnessLUFS:    -16.0,
				PlaceholderKind: "licensed_asset",
				License:         "MIT",
				SHA256:          "342bbbb7044006dbb2d2bf0b718125635983588c16bce2c4eafc2a112d11dd77",
			},
			SFXCues: []TemplateAudioAssetRef{
				{AssetID: "builtin:t5/t5_bday_sfx_waves.mp3", Kind: "sfx", CueID: "ocean_waves_bed", Event: "ocean_waves_breeze", TimeSec: 0.0, DurationSec: 20.0, FadeInSec: 0.8, FadeOutSec: 1.4, VolumeDB: -15, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "7020aabab7342c085728d17236ad3763b27dfbca417b4806d683d9ee6bac109c"},
				{AssetID: "builtin:t5/t5_bday_sfx_heart_like.mp3", Kind: "sfx", CueID: "heart_like_chime", Event: "heart_like_sparkle", TimeSec: 2.6, DurationSec: 0.9, VolumeDB: -7, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "0f74b4b38f834abff29993385218c15270c6b97b4aff8cedbba1bd662b1e4a55"},
				{AssetID: "builtin:t5/t5_bday_sfx_photo_drop.mp3", Kind: "sfx", CueID: "photo_card_drop", Event: "polaroid_photo_drop", TimeSec: 5.2, DurationSec: 0.6, VolumeDB: -7, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "aa8d6e735e41979589a132d435eb86c2828efa915811dc18629fe4d40e0b2bf2"},
				{AssetID: "builtin:t5/t5_bday_sfx_paper_flip.mp3", Kind: "sfx", CueID: "paper_page_flip", Event: "postcard_paper_flip", TimeSec: 9.4, DurationSec: 0.85, VolumeDB: -6, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "228a5d8dcd57d01a9408003b25d2799d4de0debf250d888f7527ec945a07e3da"},
				{AssetID: "builtin:t5/t5_bday_sfx_candle_blow.mp3", Kind: "sfx", CueID: "candle_blow_out", Event: "sea_breeze_candle_blowout", TimeSec: 13.4, DurationSec: 1.4, VolumeDB: -5, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "2db12d3c2bec79acbca0f750b97a6e27e6ccd45e7cd5189b0dcd57aaee155e2c"},
				{AssetID: "builtin:t5/t5_bday_sfx_smoke_sparkle.mp3", Kind: "sfx", CueID: "smoke_write_sparkle", Event: "smoke_happy_birthday_sparkle", TimeSec: 14.3, DurationSec: 2.0, VolumeDB: -7, PlaceholderKind: "licensed_asset", License: "MIT", SHA256: "c82d31b736891ce0157a0dba48c944dc42b6bcab17373789be4cbd4d2018c52d"},
			},
		},
		AssetManifest: []TemplateAssetEntry{
			{AssetID: "t5-bday-seaside-diary-fallback", Kind: "inline_svg_fallback", License: "MIT", SHA256: sha256Hex("t5-bday-seaside-diary-fallback:v2"), Note: "Original watercolor seaside & travel diary artwork rendered when optional photo/scene assets are omitted"},
			{AssetID: "builtin:t5/t5_birthday_seaside_bgm.mp3", Kind: "licensed_audio", License: "MIT", SHA256: "342bbbb7044006dbb2d2bf0b718125635983588c16bce2c4eafc2a112d11dd77", Note: "Original Canvloom procedural felt-piano & nylon-guitar seaside birthday score (20.0s, 96 BPM)"},
		},
		Security: TemplateSecuritySpec{
			StrictCSP:                 true,
			Sandbox:                   "allow-scripts",
			ExternalNetworkForbidden:  true,
			DeterministicSeedRequired: true,
		},
	}
}

// RenderSeasideBirthdayPostcard renders the 20.0s 4-Act 13-beat Seaside Birthday Postcard
// combining layered visual assets, independent 1-6 photo collage (never duplicating 1 photo 6x),
// real-time Canvas ocean shimmer, organic candle flame + breeze blowout + curling smoke ribbon,
// SVG stroke-drawn "Happy Birthday" and calligraphy blessing reveal, and deterministic seek(t).
func RenderSeasideBirthdayPostcard(p RenderParams) *RenderResult {
	tpl := SeasideBirthdayPostcardSpec()
	ratio, w, h := normalizeAspectRatio(p.AspectRatio)
	seed := p.Seed
	if seed <= 0 {
		seed = 20270618
	}

	openingTitle := clampText(p.TextSlots["openingTitle"], "今天的海，想寄给你", 24)
	recipient := clampText(p.TextSlots["recipient"], "Dear 小满", 22)
	postcardNote := clampText(p.TextSlots["postcardNote"], "下一次看海，我们一起。", 24)
	closingTitle := clampText(p.TextSlots["closingTitle"], "今天的海，寄给过生日的你", 24)
	message := clampText(p.TextSlots["message"], "愿你新的一岁如海风自由，所行皆坦途，生日快乐！", 52)
	dateText := clampText(p.TextSlots["dateText"], "2027.06.18", 20)
	locationText := clampText(p.TextSlots["locationText"], "SANYA BAY", 24)
	signoff := clampText(p.TextSlots["signoff"], "With Warmth · 拾光笺", 24)

	paletteName := strings.TrimSpace(p.Palette)
	skyTop, skyMid, seaColor, accentColor, inkColor, paperBg := "#2B8EC9", "#9EDDF6", "#0A73A8", "#E65272", "#16324F", "#FFFBF4"
	if paletteName == "warm_sunset" {
		skyTop, skyMid, seaColor, accentColor, inkColor, paperBg = "#D97757", "#FDE0C6", "#2B5B84", "#D93860", "#2A1F2D", "#FFF9F2"
	} else {
		paletteName = "azure_breeze"
	}

	// Collect 1..6 independent photo slots (NEVER duplicate 1 photo 6 times!)
	photoSlotKeys := []string{"photoUrl", "photoUrl2", "photoUrl3", "photoUrl4", "photoUrl5", "photoUrl6"}
	userPhotos := make([]string, 0, 6)
	for _, k := range photoSlotKeys {
		if u := sanitizeLocalAssetURL(p.AssetSlots[k]); u != "" {
			userPhotos = append(userPhotos, u)
		}
	}
	backdropURL := sanitizeLocalAssetURL(p.AssetSlots["backdropUrl"])
	heartCloudURL := sanitizeLocalAssetURL(p.AssetSlots["heartCloudUrl"])
	cakeURL := sanitizeLocalAssetURL(p.AssetSlots["cakeUrl"])
	shellDecorURL := sanitizeLocalAssetURL(p.AssetSlots["shellDecorUrl"])

	portrait := ratio == "9:16"
	stageW, stageH := 1920, 1080
	if portrait {
		stageW, stageH = 1080, 1920
	}
	var cardW, cardH int
	if portrait {
		cardW, cardH = 195, 228
	} else {
		cardW, cardH = 216, 246
	}

	// 6 heart-shaped collage positions (cx, cy, rotDeg, entryDx, entryDy)
	type heartSlot struct {
		cx, cy, rot, edx, edy float64
		caption               string
		diaryKind             string
	}
	var heartSlots []heartSlot
	if portrait {
		heartSlots = []heartSlot{
			{340, 650, -11, -360, -280, "01 · 蔚蓝海岸", "wave_sketch"},
			{740, 650, 11, 360, -280, "02 · 午后栈道", "boarding_pass"},
			{235, 910, -7, -420, 140, "03 · 夏日汽水", "shell_watercolor"},
			{845, 910, 7, 420, 140, "04 · 拾光贝壳", "vintage_stamp"},
			{380, 1180, -5, -300, 360, "05 · 温柔海风", "handwritten_memo"},
			{700, 1180, 5, 300, 360, "06 · 生日晴空", "sunset_horizon"},
		}
	} else {
		heartSlots = []heartSlot{
			{760, 295, -10, -520, -300, "01 · 蔚蓝海岸", "wave_sketch"},
			{1160, 295, 10, 520, -300, "02 · 午后栈道", "boarding_pass"},
			{595, 515, -7, -580, 120, "03 · 夏日汽水", "shell_watercolor"},
			{1325, 515, 7, 580, 120, "04 · 拾光贝壳", "vintage_stamp"},
			{785, 735, -5, -380, 360, "05 · 温柔海风", "handwritten_memo"},
			{1135, 735, 5, 380, 360, "06 · 生日晴空", "sunset_horizon"},
		}
	}

	// Render 6 polaroid cards: bind each real photo strictly to its own slot; remaining slots get unique travel-diary illustrations!
	var polaroidsHTML strings.Builder
	for i, hs := range heartSlots {
		var mediaContent string
		if i < len(userPhotos) {
			imgObjAttr := ""
			if i == 0 {
				imgObjAttr = ` data-cv-obj="obj-photo-slot-img"`
			}
			mediaContent = fmt.Sprintf(
				`<img%s src="%s" alt="Memory %d" style="width:100%%;height:100%%;object-fit:cover;display:block;border-radius:4px;" />`,
				imgObjAttr, escHTML(userPhotos[i]), i+1,
			)
		} else {
			mediaContent = renderDiaryFallbackCardSVG(hs.diaryKind, i, locationText, dateText, accentColor, seaColor)
		}
		capText := hs.caption
		if len(userPhotos) == 0 {
			capText += " · 缺省插画"
		} else if i >= len(userPhotos) {
			capText += " · 手账便签"
		}
		slotIDAttr := ""
		if i == 0 {
			slotIDAttr = ` id="obj-photo-slot"`
		}
		polaroidsHTML.WriteString(fmt.Sprintf(`
      <div class="polaroid-card" id="pcard-%d" data-cx="%.0f" data-cy="%.0f" data-rot="%.1f" data-edx="%.0f" data-edy="%.0f"
        style="width:%dpx;height:%dpx;left:%.0fpx;top:%.0fpx;">
        <div class="polaroid-media"%s>%s</div>
        <div class="polaroid-cap">%s</div>
      </div>`,
			i+1, hs.cx, hs.cy, hs.rot, hs.edx, hs.edy,
			cardW, cardH, hs.cx-float64(cardW)/2, hs.cy-float64(cardH)/2,
			slotIDAttr, mediaContent, escHTML(capText),
		))
	}

	// Backdrop layer (GPT-Image-2 seaside panorama OR rich watercolor seaside fallback)
	backdropHTML := fmt.Sprintf(`<div class="seaside-bg-fallback" style="background:linear-gradient(180deg,%s 0%%,%s 52%%,%s 52.5%%,#1697C7 78%%,#F6DFC2 94%%,#EED2B0 100%%);"></div>`, skyTop, skyMid, seaColor)
	if backdropURL != "" {
		backdropHTML = fmt.Sprintf(`<img id="seaside-backdrop-img" src="%s" alt="Seaside Panorama" class="seaside-bg-img" />`, escHTML(backdropURL))
	}

	// Heart cloud layer (GPT-Image-2 transparent cloud OR layered watercolor cloud SVG)
	heartCloudHTML := `<svg viewBox="0 0 360 280" width="100%" height="100%" xmlns="http://www.w3.org/2000/svg">
      <defs>
        <radialGradient id="hcGrad" cx="42%" cy="35%" r="65%">
          <stop offset="0%" stop-color="#FFFFFF"/>
          <stop offset="65%" stop-color="#FFF2EC"/>
          <stop offset="100%" stop-color="#F7CFC4" stop-opacity="0.88"/>
        </radialGradient>
      </defs>
      <path d="M180 250 C125 208 42 156 42 96 C42 52 78 24 118 24 C146 24 168 42 180 66 C192 42 214 24 242 24 C282 24 318 52 318 96 C318 156 235 208 180 250 Z" fill="url(#hcGrad)" opacity="0.95"/>
    </svg>`
	if heartCloudURL != "" {
		heartCloudHTML = fmt.Sprintf(`<img src="%s" alt="Heart Cloud" style="width:100%%;height:100%%;object-fit:contain;display:block;filter:drop-shadow(0 18px 28px rgba(14,72,112,0.18));" />`, escHTML(heartCloudURL))
	}

	// Strawberry cake layer (GPT-Image-2 transparent hero cake OR detailed layered SVG cake)
	cakeHTML := `<svg viewBox="0 0 380 350" width="100%" height="100%" xmlns="http://www.w3.org/2000/svg">
      <ellipse cx="190" cy="312" rx="135" ry="22" fill="#E8DCCB"/>
      <ellipse cx="190" cy="306" rx="126" ry="18" fill="#FFFDF8" stroke="#DECBB4" stroke-width="2"/>
      <rect x="86" y="160" width="208" height="136" rx="22" fill="#FDE6B8" stroke="#EAB875" stroke-width="2"/>
      <rect x="86" y="196" width="208" height="24" fill="#FFF9F0"/>
      <rect x="86" y="246" width="208" height="24" fill="#FFF9F0"/>
      <path d="M86 164 Q112 192 138 166 Q164 196 190 166 Q216 196 242 166 Q268 192 294 164 L294 134 Q190 116 86 134 Z" fill="#FFFDF9"/>
      <circle cx="136" cy="128" r="22" fill="#E11D48"/><circle cx="190" cy="118" r="24" fill="#DC2626"/><circle cx="244" cy="128" r="22" fill="#E11D48"/>
      <rect x="183" y="14" width="14" height="96" rx="6" fill="#F9A8D4" stroke="#F472B6" stroke-width="1.5"/>
      <line x1="190" y1="6" x2="190" y2="16" stroke="#334155" stroke-width="2.5"/>
    </svg>`
	if cakeURL != "" {
		cakeHTML = fmt.Sprintf(`<img src="%s" alt="Strawberry Birthday Cake" style="width:100%%;height:100%%;object-fit:contain;display:block;filter:drop-shadow(0 28px 44px rgba(15,23,42,0.34));" />`, escHTML(cakeURL))
	}

	shellDecorHTML := ""
	if shellDecorURL != "" {
		shellDecorHTML = fmt.Sprintf(`<img src="%s" alt="Seashell Decor" class="shell-decor-img" />`, escHTML(shellDecorURL))
	}

	// Build MotionSpec (20.0s, 24fps, 4 scenes, all semantic objects bound)
	ms := &spec.MotionSpec{
		SchemaVersion: spec.CurrentSchemaVersion,
		Title:         fmt.Sprintf("%s · %s", openingTitle, recipient),
		Intent: spec.Intent{
			Type:        "personal_greeting",
			Objective:   fmt.Sprintf("海边生日祝福短片：%s / %s", openingTitle, closingTitle),
			Audience:    recipient,
			Constraints: []string{"no_external_network", "strict_csp", "deterministic_seek"},
		},
		Canvas: spec.CanvasSpec{Width: w, Height: h, FPS: 24, Duration: 20},
		Seed:   seed,
		ArtDirection: spec.ArtDirection{
			Concept:        "Sun-drenched coastal travel diary with layered seaside panorama, independent photo heart collage, photorealistic strawberry birthday cake, real-time breeze blowout & calligraphy smoke",
			Palette:        []string{skyTop, seaColor, accentColor, paperBg, inkColor},
			Typography:     "Warm editorial sans-serif & cursive calligraphy",
			Composition:    "Centered safe-area editorial framing with parallax depth",
			MotionLanguage: "Gentle coastal drift, organic polaroid trajectories, 3D postcard flip, fluid smoke & ink reveal",
		},
		Scenes: []spec.Scene{
			{
				ID: "s01_seaside_note_heart_cloud", Start: 0.0, End: 5.0,
				Purpose: "seaside_note_opening_heart_and_cloud", Visual: "海边社交笔记开场、标题显现、点亮爱心、镜头推向海面浮起心形云",
				Camera: "gentle_drift", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "obj-ocean-waves", Label: "Ocean Shimmer", Role: "background", RenderKind: "canvas-custom", Lifecycle: [2]float64{0.0, 5.0}, PersistsAcrossScenes: true},
					{ID: "obj-seaside-note-card", Label: "Seaside Note", Role: "hero_subject", RenderKind: "html", Lifecycle: [2]float64{0.0, 4.9}, EditableProps: []string{"position", "scale"}},
					{ID: "obj-opening-title", Label: "Opening Title", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{0.3, 4.7}, CopyText: openingTitle, EditableProps: []string{"text", "color", "position"}},
					{ID: "obj-like-heart", Label: "Heart Like", Role: "decoration", RenderKind: "svg", Lifecycle: [2]float64{1.8, 4.8}, EditableProps: []string{"color", "scale"}},
					{ID: "obj-heart-cloud", Label: "Heart Cloud", Role: "hero_subject", RenderKind: "hybrid", Lifecycle: [2]float64{2.7, 5.0}, EditableProps: []string{"position", "scale"}},
				},
			},
			{
				ID: "s02_photo_heart_postcard", Start: 5.0, End: 10.5,
				Purpose: "photo_heart_collage_and_postcard_flip", Visual: "独立照片与海边手账依次飞入围成爱心、3D翻出明信片寄语",
				Camera: "collage_orbit", Engine: "gsap-html",
				Objects: func() []spec.SceneObject {
					objs := []spec.SceneObject{
						{ID: "obj-photo-collage", Label: "Photo Heart Collage", Role: "hero_subject", RenderKind: "hybrid", Lifecycle: [2]float64{5.0, 9.6}},
						{ID: "obj-postcard-flip", Label: "Flipped Postcard", Role: "callout", RenderKind: "html", Lifecycle: [2]float64{9.2, 10.5}, CopyText: postcardNote},
					}
					if len(userPhotos) > 0 {
						objs = append(objs, spec.SceneObject{
							ID: "obj-photo-slot-img", Label: "Primary Birthday Photo", Role: "hero_subject",
							RenderKind: "html", Lifecycle: [2]float64{5.0, 9.6}, EditableProps: []string{"asset", "scale"},
						})
					}
					return objs
				}(),
			},
			{
				ID: "s03_cake_candle_smoke", Start: 10.5, End: 15.8,
				Purpose: "strawberry_cake_breeze_blowout_smoke_text", Visual: "草莓生日蛋糕、摇曳烛火、海风吹熄蜡烛、真实烛烟升起书写Happy Birthday",
				Camera: "warm_focus", Engine: "gsap-canvas",
				Objects: []spec.SceneObject{
					{ID: "obj-strawberry-cake", Label: "Strawberry Cake", Role: "hero_subject", RenderKind: "hybrid", Lifecycle: [2]float64{10.5, 15.8}},
					{ID: "obj-candle-flame", Label: "Candle Flame & Smoke", Role: "decoration", RenderKind: "canvas-custom", Lifecycle: [2]float64{10.7, 15.8}},
					{ID: "obj-smoke-happy-birthday", Label: "Smoke Happy Birthday", Role: "headline", RenderKind: "svg", Lifecycle: [2]float64{14.1, 15.8}, CopyText: "Happy Birthday"},
				},
			},
			{
				ID: "s04_blessing_return_closing", Start: 15.8, End: 20.0,
				Purpose: "handwritten_blessing_return_and_closing", Visual: "真实笔画手写生日祝福、海风收束回到海边笔记与安全区结尾标题",
				Camera: "steady_hold", Engine: "gsap-html",
				Objects: []spec.SceneObject{
					{ID: "obj-handwritten-blessing", Label: "Handwritten Blessing", Role: "subtitle", RenderKind: "html", Lifecycle: [2]float64{15.8, 18.0}, CopyText: message, EditableProps: []string{"text", "color"}},
					{ID: "obj-return-note-frame", Label: "Return Seaside Note", Role: "hero_subject", RenderKind: "html", Lifecycle: [2]float64{17.5, 20.0}, EditableProps: []string{"position", "scale"}},
					{ID: "obj-closing-title", Label: "Closing Title", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{17.8, 20.0}, CopyText: closingTitle, EditableProps: []string{"text", "color", "position"}},
				},
			},
		},
	}

	// Layout sizing tokens for 16:9 (1920x1080) vs 9:16 (1080x1920)
	noteCardW, noteCardH := 880, 560
	cakeBoxW, cakeBoxH, cakeBottom := 540, 500, 72
	smokeTop := 110
	if portrait {
		noteCardW, noteCardH = 860, 780
		cakeBoxW, cakeBoxH, cakeBottom = 640, 600, 310
		smokeTop = 300
	}

	htmlDoc := fmt.Sprintf(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8" />
%s
<title>%s</title>
<style>
  * { box-sizing: border-box; margin: 0; padding: 0; }
  html, body { width: 100%%; height: 100%%; overflow: hidden; background: #0B192C; font-family: "PingFang SC", "Noto Sans SC", "Hiragino Sans GB", "Microsoft YaHei", sans-serif; }
  #stage {
    position: relative; width: %dpx; height: %dpx; overflow: hidden;
    transform-origin: top left; background: #0A4F7A;
  }
  .layer { position: absolute; inset: 0; pointer-events: none; }
  .seaside-bg-img, .seaside-bg-fallback {
    position: absolute; inset: -4%%; width: 108%%; height: 108%%; object-fit: cover;
    transform-origin: center center;
  }
  #obj-ocean-waves { position: absolute; inset: 0; width: 100%%; height: 100%%; }
  .warm-vignette {
    position: absolute; inset: 0;
    background: radial-gradient(ellipse at 50%% 46%%, rgba(255,250,240,0.06) 35%%, rgba(10,36,64,0.36) 100%%);
  }
  /* Act 1: Social Travel Note */
  #obj-seaside-note-card {
    position: absolute; left: 50%%; top: 50%%; width: %dpx; height: %dpx;
    margin-left: -%dpx; margin-top: -%dpx;
    background: rgba(255, 251, 244, 0.94);
    border-radius: 26px; padding: 34px 40px;
    box-shadow: 0 32px 72px rgba(10, 42, 74, 0.34), 0 0 0 1px rgba(255,255,255,0.75) inset;
    display: flex; flex-direction: column; justify-content: space-between;
    color: %s;
  }
  .note-top-bar { display: flex; align-items: center; justify-content: space-between; font-size: 20px; color: #54728C; letter-spacing: 0.08em; }
  .note-pill { background: rgba(230,82,114,0.12); color: %s; padding: 6px 16px; border-radius: 999px; font-weight: 700; font-size: 18px; }
  .note-hero-window {
    position: relative; flex: 1; margin: 20px 0; border-radius: 18px; overflow: hidden;
    border: 4px solid #FFFFFF; box-shadow: 0 12px 30px rgba(12,56,92,0.18);
    background: linear-gradient(180deg, %s 0%%, %s 60%%, %s 100%%);
  }
  #obj-opening-title {
    position: absolute; left: 50%%; top: 44%%; transform: translate(-50%%, -50%%);
    width: 88%%; text-align: center; font-size: %dpx; font-weight: 800; letter-spacing: 0.06em;
    color: #FFFFFF; text-shadow: 0 6px 26px rgba(10,45,80,0.52), 0 2px 6px rgba(10,45,80,0.4);
  }
  .note-footer { display: flex; align-items: center; justify-content: space-between; }
  .note-meta { font-size: 20px; color: #54728C; font-weight: 600; }
  #obj-like-heart { display: inline-flex; align-items: center; gap: 10px; font-size: 22px; font-weight: 700; color: %s; }
  /* Heart Cloud */
  #obj-heart-cloud {
    position: absolute; left: 50%%; top: %dpx; width: %dpx; height: %dpx;
    margin-left: -%dpx; opacity: 0;
  }
  /* Act 2: Photo Heart Collage */
  #obj-photo-collage { position: absolute; inset: 0; opacity: 0; }
  .polaroid-card {
    position: absolute; background: #FFFDF9; padding: 12px 12px 36px 12px; border-radius: 10px;
    box-shadow: 0 20px 44px rgba(10, 38, 66, 0.30), 0 2px 6px rgba(0,0,0,0.08);
    display: flex; flex-direction: column;
  }
  .polaroid-media { flex: 1; overflow: hidden; border-radius: 4px; background: #E0F2FE; }
  .polaroid-cap { margin-top: 8px; text-align: center; font-size: 14px; font-weight: 600; color: #475569; letter-spacing: 0.04em; }
  /* 3D Postcard Flip */
  #obj-postcard-flip {
    position: absolute; left: 50%%; top: 50%%; width: %dpx; height: %dpx;
    margin-left: -%dpx; margin-top: -%dpx; perspective: 1400px; opacity: 0;
  }
  .postcard-3d-inner {
    position: relative; width: 100%%; height: 100%%; transform-style: preserve-3d;
    border-radius: 22px; background: %s;
    box-shadow: 0 36px 80px rgba(10,36,64,0.38), 0 0 0 2px rgba(255,255,255,0.85) inset;
    padding: 46px 56px; display: flex; flex-direction: column; justify-content: space-between;
  }
  .postcard-stamp {
    position: absolute; right: 38px; top: 34px; width: 92px; height: 106px;
    border: 2px dashed rgba(230,82,114,0.55); border-radius: 8px;
    display: flex; flex-direction: column; align-items: center; justify-content: center;
    font-size: 14px; font-weight: 700; color: %s; background: rgba(255,241,245,0.7);
  }
  .shell-decor-img {
    position: absolute; right: 34px; bottom: 26px; width: 130px; height: 130px;
    object-fit: contain; opacity: 0.92; pointer-events: none;
  }
  /* Act 3: Strawberry Cake + Real-time Flame & Smoke */
  #obj-strawberry-cake {
    position: absolute; left: 50%%; bottom: %dpx; width: %dpx; height: %dpx;
    margin-left: -%dpx; opacity: 0;
  }
  #obj-candle-flame { position: absolute; inset: 0; width: 100%%; height: 100%%; }
  #obj-smoke-happy-birthday {
    position: absolute; left: 50%%; top: %dpx; width: %dpx; height: 220px;
    margin-left: -%dpx; opacity: 0;
  }
  /* Act 4: Handwritten Blessing & Safe-Area Closing */
  #obj-handwritten-blessing {
    position: absolute; left: 50%%; top: 50%%; width: %dpx;
    margin-left: -%dpx; transform: translateY(-50%%);
    background: rgba(255, 251, 244, 0.93); border-radius: 24px; padding: 48px 56px;
    box-shadow: 0 32px 72px rgba(10,36,64,0.34); color: %s; opacity: 0;
  }
  .blessing-recipient { font-size: 32px; font-weight: 800; color: %s; margin-bottom: 18px; letter-spacing: 0.04em; }
  .blessing-body { font-size: %dpx; line-height: 1.7; font-weight: 600; color: %s; min-height: 110px; }
  .blessing-pen-dot {
    display: inline-block; width: 10px; height: 10px; border-radius: 50%%;
    background: %s; box-shadow: 0 0 14px %s; vertical-align: middle; margin-left: 4px;
  }
  .blessing-signoff { margin-top: 24px; text-align: right; font-size: 22px; font-weight: 700; color: #54728C; }
  #obj-return-note-frame {
    position: absolute; left: 50%%; top: 50%%; width: %dpx; padding: 52px 58px;
    margin-left: -%dpx; transform: translateY(-50%%);
    background: rgba(255, 251, 244, 0.92); border-radius: 28px;
    box-shadow: 0 34px 80px rgba(10,36,64,0.38); text-align: center; opacity: 0;
  }
  #obj-closing-title {
    font-size: %dpx; font-weight: 800; color: %s; letter-spacing: 0.06em; line-height: 1.35;
  }
  .closing-sub { margin-top: 16px; font-size: 22px; color: #54728C; font-weight: 600; letter-spacing: 0.10em; }
</style>
</head>
<body>
<div id="stage">
  <!-- Background Panorama & Real-time Ocean Shimmer / Bokeh Canvas -->
  <div class="layer" id="bg-parallax">%s</div>
  <canvas id="obj-ocean-waves" width="%d" height="%d"></canvas>
  <div class="warm-vignette"></div>

  <!-- Act 1: Seaside Social Note + Heart Like + Heart Cloud -->
  <div id="obj-seaside-note-card" data-cv-obj="obj-seaside-note-card">
    <div class="note-top-bar">
      <span>%s · %s</span>
      <span class="note-pill">海边明信片 · 生日快乐</span>
    </div>
    <div class="note-hero-window">
      %s
      <div id="obj-opening-title" data-cv-obj="obj-opening-title" data-cv-text="obj-opening-title">%s</div>
    </div>
    <div class="note-footer">
      <div class="note-meta">%s</div>
      <div id="obj-like-heart" data-cv-obj="obj-like-heart">
        <svg id="heart-svg" viewBox="0 0 36 36" width="38" height="38" xmlns="http://www.w3.org/2000/svg">
          <path id="heart-path" d="M18 31 C13 26 4 20 4 12 C4 7.5 7.6 4 12 4 C14.8 4 16.9 5.5 18 7.6 C19.1 5.5 21.2 4 24 4 C28.4 4 32 7.5 32 12 C32 20 23 26 18 31 Z" fill="none" stroke="%s" stroke-width="2.6"/>
        </svg>
        <span id="heart-count">520</span>
      </div>
    </div>
  </div>

  <div id="obj-heart-cloud" data-cv-obj="obj-heart-cloud">%s</div>

  <!-- Act 2: Independent 1-6 Photo Heart Collage + 3D Flipped Postcard -->
  <div id="obj-photo-collage" data-cv-obj="obj-photo-collage">%s</div>

  <div id="obj-postcard-flip" data-cv-obj="obj-postcard-flip">
    <div class="postcard-3d-inner" id="postcard-inner">
      <div class="postcard-stamp"><span>AIR MAIL</span><span style="font-size:11px;margin-top:4px;">%s</span></div>
      <div style="font-size:22px;font-weight:700;color:%s;letter-spacing:0.06em;">%s</div>
      <div id="obj-postcard-note" style="font-size:%dpx;font-weight:800;color:%s;line-height:1.45;margin:18px 0;">%s</div>
      <div style="font-size:18px;color:#64748B;letter-spacing:0.08em;">%s · %s</div>
      %s
    </div>
  </div>

  <!-- Act 3: Hero Strawberry Cake + Real-time Flame/Wind/Smoke Canvas + Stroke-Drawn Happy Birthday -->
  <div id="obj-strawberry-cake" data-cv-obj="obj-strawberry-cake">%s</div>
  <canvas id="obj-candle-flame" data-cv-obj="obj-candle-flame" width="%d" height="%d"></canvas>
  <svg id="obj-smoke-happy-birthday" data-cv-obj="obj-smoke-happy-birthday" viewBox="0 0 920 210" xmlns="http://www.w3.org/2000/svg">
    <defs>
      <filter id="smokeGlow" x="-15%%" y="-15%%" width="130%%" height="130%%">
        <feGaussianBlur stdDeviation="3.2" result="blur"/>
        <feMerge><feMergeNode in="blur"/><feMergeNode in="SourceGraphic"/></feMerge>
      </filter>
    </defs>
    <!-- Delicate cursive smoke flourish underline -->
    <path id="smoke-flourish" d="M 110 170 C 260 192, 460 144, 650 174 C 740 186, 800 164, 835 150" fill="none" stroke="rgba(255,250,244,0.88)" stroke-width="5" stroke-linecap="round" filter="url(#smokeGlow)"/>
    <!-- True SVG stroke-drawn calligraphy text (animated via stroke-dashoffset, NOT flat fade) -->
    <text id="smoke-hb-stroke" x="460" y="128" text-anchor="middle" font-family="'Segoe Script','Brush Script MT','Snell Roundhand','Georgia',cursive" font-size="96" font-weight="700" fill="rgba(255,252,248,0)" stroke="#FFFDF9" stroke-width="3.2" stroke-linecap="round" stroke-linejoin="round" filter="url(#smokeGlow)">Happy Birthday</text>
  </svg>

  <!-- Act 4: Real-time Calligraphy Blessing + Return to Seaside Note Closing -->
  <div id="obj-handwritten-blessing" data-cv-obj="obj-handwritten-blessing">
    <div id="obj-recipient" class="blessing-recipient">%s</div>
    <div class="blessing-body"><span id="blessing-typed"></span><span id="blessing-nib" class="blessing-pen-dot"></span></div>
    <div class="blessing-signoff">%s</div>
  </div>

  <div id="obj-return-note-frame" data-cv-obj="obj-return-note-frame">
    <div style="font-size:18px;font-weight:700;color:%s;letter-spacing:0.16em;margin-bottom:14px;">POSTMARK · %s · %s</div>
    <div id="obj-closing-title" data-cv-obj="obj-closing-title" data-cv-text="obj-closing-title">%s</div>
    <div class="closing-sub">%s · %s</div>
    %s
  </div>
</div>

<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script>
(function() {
  const STAGE_W = %d, STAGE_H = %d, DURATION = 20.0, SEED = %d;
  const FULL_BLESSING = %q;
  const stage = document.getElementById('stage');

  function fitStage() {
    const sx = window.innerWidth / STAGE_W, sy = window.innerHeight / STAGE_H;
    const s = Math.min(sx, sy);
    stage.style.transform = 'scale(' + s + ')';
    stage.style.marginLeft = ((window.innerWidth - STAGE_W * s) / 2) + 'px';
    stage.style.marginTop = ((window.innerHeight - STAGE_H * s) / 2) + 'px';
  }
  fitStage();
  window.addEventListener('resize', fitStage);

  function prng(n) {
    let x = Math.sin(n * 127.1 + SEED * 0.013) * 43758.5453;
    return x - Math.floor(x);
  }
  function clamp(v, a, b) { return Math.max(a, Math.min(b, v)); }
  function smoothstep(a, b, x) { const t = clamp((x - a) / (b - a), 0, 1); return t * t * (3 - 2 * t); }
  function easeOutCubic(t) { return 1 - Math.pow(1 - clamp(t, 0, 1), 3); }

  const bgLayer = document.getElementById('bg-parallax');
  const oceanCanvas = document.getElementById('obj-ocean-waves');
  const octx = oceanCanvas.getContext('2d');
  const flameCanvas = document.getElementById('obj-candle-flame');
  const fctx = flameCanvas.getContext('2d');

  const noteCard = document.getElementById('obj-seaside-note-card');
  const heartPath = document.getElementById('heart-path');
  const heartCount = document.getElementById('heart-count');
  const heartCloud = document.getElementById('obj-heart-cloud');
  const photoCollage = document.getElementById('obj-photo-collage');
  const polaroids = Array.from(document.querySelectorAll('.polaroid-card'));
  const postcardFlip = document.getElementById('obj-postcard-flip');
  const postcardInner = document.getElementById('postcard-inner');
  const cakeEl = document.getElementById('obj-strawberry-cake');
  const smokeSvg = document.getElementById('obj-smoke-happy-birthday');
  const smokeText = document.getElementById('smoke-hb-stroke');
  const smokeFlourish = document.getElementById('smoke-flourish');
  const blessingEl = document.getElementById('obj-handwritten-blessing');
  const blessingTyped = document.getElementById('blessing-typed');
  const blessingNib = document.getElementById('blessing-nib');
  const returnFrame = document.getElementById('obj-return-note-frame');

  // Prepare SVG stroke lengths for true calligraphy smoke drawing
  const flourishLen = smokeFlourish.getTotalLength ? smokeFlourish.getTotalLength() : 900;
  smokeFlourish.style.strokeDasharray = flourishLen;
  smokeText.style.strokeDasharray = '1200';

  // Exact candle wick screen coordinates (aligned with bday_strawberry_cake.png wick tip)
  const WICK_X = STAGE_W * 0.5;
  const WICK_Y = STAGE_H - %d - %d * 0.96;

  // Pre-generate deterministic bokeh & wave sparkles
  const bokehs = Array.from({length: 42}, (_, i) => ({
    x: prng(i + 1) * STAGE_W,
    y: STAGE_H * (0.48 + prng(i + 51) * 0.48),
    r: 2.5 + prng(i + 101) * 7.5,
    spd: 0.7 + prng(i + 151) * 1.8,
    ph: prng(i + 201) * Math.PI * 2,
  }));

  function renderFrame(t) {
    t = clamp(t, 0, DURATION);

    // 1. Continuous parallax camera drift on sunlit seaside panorama
    const camScale = 1.02 + 0.05 * Math.sin(t * 0.22) + 0.04 * smoothstep(2.4, 5.2, t);
    const camX = Math.sin(t * 0.35) * 16;
    const camY = -14 * smoothstep(2.4, 5.0, t) + 10 * smoothstep(10.5, 13.0, t);
    bgLayer.style.transform = 'translate3d(' + camX.toFixed(1) + 'px,' + camY.toFixed(1) + 'px,0) scale(' + camScale.toFixed(4) + ')';

    // 2. Real-time Canvas sunlit water shimmer + floating warm bokeh + sea breeze ribbons
    octx.clearRect(0, 0, STAGE_W, STAGE_H);
    const warmMood = smoothstep(10.2, 11.4, t) * (1 - smoothstep(17.2, 18.2, t));
    if (warmMood > 0.01) {
      const grad = octx.createRadialGradient(STAGE_W * 0.5, STAGE_H * 0.55, 60, STAGE_W * 0.5, STAGE_H * 0.55, STAGE_W * 0.65);
      grad.addColorStop(0, 'rgba(255, 214, 165,' + (0.28 * warmMood).toFixed(3) + ')');
      grad.addColorStop(1, 'rgba(18, 28, 48,' + (0.58 * warmMood).toFixed(3) + ')');
      octx.fillStyle = grad;
      octx.fillRect(0, 0, STAGE_W, STAGE_H);
    }
    for (let i = 0; i < bokehs.length; i++) {
      const b = bokehs[i];
      const pulse = 0.35 + 0.65 * Math.abs(Math.sin(t * b.spd + b.ph));
      const bx = (b.x + Math.sin(t * 0.6 + b.ph) * 26 + STAGE_W) %% STAGE_W;
      const by = b.y + Math.cos(t * 0.45 + b.ph) * 10;
      octx.beginPath();
      octx.arc(bx, by, b.r * (0.8 + 0.4 * pulse), 0, Math.PI * 2);
      octx.fillStyle = warmMood > 0.3
        ? 'rgba(255,235,190,' + (0.42 * pulse).toFixed(3) + ')'
        : 'rgba(255,252,240,' + (0.52 * pulse).toFixed(3) + ')';
      octx.fill();
    }

    // 3. ACT 1 (0.0s - 5.0s): Seaside Note + Heart Like + Heart Cloud over ocean
    const noteIn = easeOutCubic(smoothstep(0.0, 0.9, t));
    const noteOut = smoothstep(3.2, 4.6, t);
    const noteOp = noteIn * (1 - noteOut);
    noteCard.style.opacity = noteOp.toFixed(3);
    noteCard.style.transform = 'translate3d(0,' + ((1 - noteIn) * 44 - noteOut * 90).toFixed(1) + 'px,0) scale(' + (0.94 + 0.06 * noteIn + 0.12 * noteOut).toFixed(4) + ')';

    const liked = t >= 2.6;
    heartPath.setAttribute('fill', liked ? '%s' : 'none');
    heartCount.textContent = liked ? '521' : '520';
    const heartPulse = liked ? 1 + 0.28 * Math.exp(-(t - 2.6) * 5.0) * Math.sin((t - 2.6) * 18) : 1;
    heartPath.parentElement.style.transform = 'scale(' + heartPulse.toFixed(3) + ')';

    const cloudIn = smoothstep(2.7, 3.8, t);
    const cloudOut = smoothstep(4.7, 5.4, t);
    heartCloud.style.opacity = (cloudIn * (1 - cloudOut)).toFixed(3);
    heartCloud.style.transform = 'translate3d(' + (Math.sin(t * 1.1) * 14).toFixed(1) + 'px,' + ((1 - cloudIn) * 70 - t * 3).toFixed(1) + 'px,0) scale(' + (0.72 + 0.30 * easeOutCubic(cloudIn)).toFixed(4) + ')';

    // 4. ACT 2 (5.0s - 10.5s): 6 Polaroids fly into Heart Collage -> 3D Postcard Flip
    const colIn = smoothstep(4.9, 5.3, t);
    const colOut = smoothstep(9.0, 9.7, t);
    photoCollage.style.opacity = (colIn * (1 - colOut)).toFixed(3);
    polaroids.forEach((el, idx) => {
      const st = 5.0 + idx * 0.34;
      const p = easeOutCubic(smoothstep(st, st + 0.85, t));
      const edx = parseFloat(el.dataset.edx), edy = parseFloat(el.dataset.edy);
      const rot = parseFloat(el.dataset.rot);
      const floatY = Math.sin(t * 1.6 + idx * 1.1) * 6;
      const tx = edx * (1 - p);
      const ty = edy * (1 - p) + floatY * p;
      const curRot = rot + (1 - p) * (idx %% 2 === 0 ? -24 : 24);
      el.style.opacity = clamp(p * 1.3, 0, 1).toFixed(3);
      el.style.transform = 'translate3d(' + tx.toFixed(1) + 'px,' + ty.toFixed(1) + 'px,0) rotate(' + curRot.toFixed(2) + 'deg) scale(' + (0.78 + 0.22 * p).toFixed(3) + ')';
    });

    const pcIn = smoothstep(9.1, 9.7, t);
    const pcOut = smoothstep(10.4, 11.0, t);
    const flipP = easeOutCubic(smoothstep(9.2, 10.05, t));
    postcardFlip.style.opacity = (pcIn * (1 - pcOut)).toFixed(3);
    postcardInner.style.transform = 'rotateY(' + ((1 - flipP) * -88).toFixed(2) + 'deg) scale(' + (0.86 + 0.14 * flipP).toFixed(3) + ')';

    // 5. ACT 3 (10.5s - 15.8s): Hero Strawberry Cake + Real-time Flame + Sea-Breeze Blowout + Curling Smoke
    const cakeIn = easeOutCubic(smoothstep(10.5, 11.3, t));
    const cakeOut = smoothstep(15.3, 16.0, t);
    const cakeOp = cakeIn * (1 - cakeOut);
    cakeEl.style.opacity = cakeOp.toFixed(3);
    cakeEl.style.transform = 'translate3d(0,' + ((1 - cakeIn) * 80 + cakeOut * 40).toFixed(1) + 'px,0) scale(' + (0.90 + 0.10 * cakeIn).toFixed(4) + ')';

    fctx.clearRect(0, 0, STAGE_W, STAGE_H);
    if (cakeOp > 0.02) {
      // Candle flame active 10.7s -> 13.95s, sea breeze hits at 13.35s -> 14.0s
      const litIn = smoothstep(10.7, 11.1, t);
      const blowP = smoothstep(13.35, 13.98, t);
      const flameLife = litIn * (1 - blowP) * cakeOp;

      if (flameLife > 0.02) {
        const flicker = Math.sin(t * 28) * 3.2 + Math.cos(t * 43) * 1.8;
        const bendX = blowP * 38 + flicker * (1 + blowP * 2.5);
        const fH = (44 + Math.sin(t * 19) * 4) * flameLife;
        const fW = 15 * flameLife;

        // Warm ambient candlelight halo illuminating cake top
        const halo = fctx.createRadialGradient(WICK_X + bendX * 0.4, WICK_Y - fH * 0.4, 8, WICK_X, WICK_Y + 30, 260);
        halo.addColorStop(0, 'rgba(255, 224, 130,' + (0.48 * flameLife).toFixed(3) + ')');
        halo.addColorStop(0.5, 'rgba(255, 168, 76,' + (0.18 * flameLife).toFixed(3) + ')');
        halo.addColorStop(1, 'rgba(255, 140, 60, 0)');
        fctx.fillStyle = halo;
        fctx.beginPath();
        fctx.arc(WICK_X, WICK_Y, 260, 0, Math.PI * 2);
        fctx.fill();

        // Outer golden-orange teardrop flame
        fctx.save();
        fctx.translate(WICK_X, WICK_Y);
        fctx.beginPath();
        fctx.moveTo(0, 0);
        fctx.bezierCurveTo(-fW, -fH * 0.35, -fW * 0.6 + bendX, -fH * 0.85, bendX, -fH);
        fctx.bezierCurveTo(fW * 0.6 + bendX, -fH * 0.85, fW, -fH * 0.35, 0, 0);
        const fg = fctx.createLinearGradient(0, 0, bendX, -fH);
        fg.addColorStop(0, 'rgba(56,189,248,0.85)');
        fg.addColorStop(0.28, 'rgba(251,146,60,0.95)');
        fg.addColorStop(0.7, 'rgba(253,224,71,0.98)');
        fg.addColorStop(1, 'rgba(255,255,255,0.95)');
        fctx.fillStyle = fg;
        fctx.fill();
        fctx.restore();
      }

      // Sea-breeze wind ribbons sweeping across (13.2s -> 14.3s)
      const windVis = smoothstep(13.2, 13.5, t) * (1 - smoothstep(13.9, 14.4, t));
      if (windVis > 0.01) {
        fctx.strokeStyle = 'rgba(255,255,255,' + (0.48 * windVis).toFixed(3) + ')';
        fctx.lineWidth = 3;
        fctx.lineCap = 'round';
        for (let k = 0; k < 5; k++) {
          const wy = WICK_Y - 70 + k * 34;
          const wx = ((t - 13.2) * 1400 - 220 + k * 90);
          fctx.beginPath();
          fctx.moveTo(wx - 220, wy);
          fctx.bezierCurveTo(wx - 110, wy - 18, wx - 40, wy + 18, wx + 80, wy - 6);
          fctx.stroke();
        }
      }

      // Real-time curling smoke ribbon & turbulent puffs rising from exact wick tip (13.85s -> 15.8s)
      if (t >= 13.85) {
        const st = t - 13.85;
        const smokeAlpha = smoothstep(13.85, 14.1, t) * (1 - smoothstep(15.3, 15.9, t));
        for (let i = 0; i < 34; i++) {
          const age = st - i * 0.048;
          if (age <= 0) continue;
          const rise = age * 195;
          const curlX = Math.sin(age * 4.2 + i * 0.35) * (16 + age * 26) + age * 22;
          const px = WICK_X + curlX;
          const py = WICK_Y - 8 - rise;
          const rad = 6 + age * 24;
          const a = Math.max(0, (1 - age / 1.85) * 0.36 * smokeAlpha);
          const sg = fctx.createRadialGradient(px, py, 1, px, py, rad);
          sg.addColorStop(0, 'rgba(255,252,248,' + a.toFixed(3) + ')');
          sg.addColorStop(1, 'rgba(255,252,248,0)');
          fctx.fillStyle = sg;
          fctx.beginPath();
          fctx.arc(px, py, rad, 0, Math.PI * 2);
          fctx.fill();
        }
      }
    }

    // Stroke-drawn cursive "Happy Birthday" formed from rising smoke (14.15s -> 15.9s)
    const hbDraw = smoothstep(14.15, 15.35, t);
    const hbOut = smoothstep(15.5, 16.0, t);
    smokeSvg.style.opacity = (smoothstep(14.1, 14.3, t) * (1 - hbOut)).toFixed(3);
    smokeText.style.strokeDashoffset = ((1 - hbDraw) * 1200).toFixed(1);
    smokeText.setAttribute('fill', 'rgba(255,252,248,' + (0.92 * smoothstep(14.95, 15.45, t)).toFixed(3) + ')');
    smokeFlourish.style.strokeDashoffset = ((1 - smoothstep(14.4, 15.35, t)) * flourishLen).toFixed(1);

    // 6. ACT 4 (15.6s - 20.0s): Calligraphy Character-by-Character Blessing + Return to Seaside Note Closing
    const blIn = smoothstep(15.6, 16.1, t);
    const blOut = smoothstep(17.5, 18.0, t);
    blessingEl.style.opacity = (blIn * (1 - blOut)).toFixed(3);
    const chars = Array.from(FULL_BLESSING);
    const typeP = smoothstep(15.8, 17.3, t);
    const shown = Math.floor(typeP * chars.length);
    blessingTyped.textContent = chars.slice(0, shown).join('');
    blessingNib.style.opacity = (typeP > 0.01 && typeP < 0.99 ? 1 : 0);

    const endIn = easeOutCubic(smoothstep(17.6, 18.4, t));
    returnFrame.style.opacity = endIn.toFixed(3);
    returnFrame.style.transform = 'translateY(calc(-50%% + ' + ((1 - endIn) * 32).toFixed(1) + 'px)) scale(' + (0.94 + 0.06 * endIn).toFixed(4) + ')';
  }

  // Register deterministic GSAP timeline proxy + CanvloomMotion seek(t)
  const proxy = { t: 0 };
  const tl = gsap.timeline({ paused: true });
  tl.to(proxy, {
    t: DURATION,
    duration: DURATION,
    ease: 'none',
    onUpdate: () => renderFrame(proxy.t),
  });
  renderFrame(0);

  if (window.CanvloomMotion && typeof window.CanvloomMotion.registerTimeline === 'function') {
    window.CanvloomMotion.registerTimeline(tl, DURATION);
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
		escHTML(openingTitle),
		stageW, stageH,
		noteCardW, noteCardH, noteCardW/2, noteCardH/2,
		inkColor, accentColor, skyTop, skyMid, seaColor,
		func() int {
			if portrait {
				return 44
			}
			return 48
		}(),
		accentColor,
		func() int {
			if portrait {
				return 260
			}
			return 84
		}(),
		func() int {
			if portrait {
				return 540
			}
			return 520
		}(),
		func() int {
			if portrait {
				return 400
			}
			return 380
		}(),
		func() int {
			if portrait {
				return 270
			}
			return 260
		}(),
		func() int {
			if portrait {
				return 840
			}
			return 860
		}(),
		func() int {
			if portrait {
				return 500
			}
			return 480
		}(),
		func() int {
			if portrait {
				return 420
			}
			return 430
		}(),
		func() int {
			if portrait {
				return 250
			}
			return 240
		}(),
		paperBg, accentColor,
		cakeBottom, cakeBoxW, cakeBoxH, cakeBoxW/2,
		smokeTop,
		func() int {
			if portrait {
				return 880
			}
			return 920
		}(),
		func() int {
			if portrait {
				return 440
			}
			return 460
		}(),
		func() int {
			if portrait {
				return 880
			}
			return 960
		}(),
		func() int {
			if portrait {
				return 440
			}
			return 480
		}(),
		inkColor, accentColor,
		func() int {
			if portrait {
				return 36
			}
			return 38
		}(),
		inkColor, accentColor, accentColor,
		func() int {
			if portrait {
				return 860
			}
			return 960
		}(),
		func() int {
			if portrait {
				return 430
			}
			return 480
		}(),
		func() int {
			if portrait {
				return 48
			}
			return 54
		}(),
		inkColor,
		backdropHTML,
		stageW, stageH,
		escHTML(locationText), escHTML(dateText),
		backdropHTML,
		escHTML(openingTitle),
		escHTML(recipient),
		accentColor,
		heartCloudHTML,
		polaroidsHTML.String(),
		escHTML(dateText), accentColor, escHTML(recipient),
		func() int {
			if portrait {
				return 42
			}
			return 46
		}(),
		inkColor, escHTML(postcardNote),
		escHTML(locationText), escHTML(signoff),
		shellDecorHTML,
		cakeHTML,
		stageW, stageH,
		escHTML(recipient), escHTML(signoff),
		accentColor, escHTML(locationText), escHTML(dateText),
		escHTML(closingTitle), escHTML(recipient), escHTML(signoff),
		shellDecorHTML,
		stageW, stageH, seed, message,
		cakeBottom, cakeBoxH,
		accentColor,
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
			"openingTitle": openingTitle,
			"recipient":    recipient,
			"postcardNote": postcardNote,
			"closingTitle": closingTitle,
			"message":      message,
			"dateText":     dateText,
			"locationText": locationText,
			"signoff":      signoff,
			"palette":      paletteName,
			"photoCount":   fmt.Sprintf("%d", len(userPhotos)),
		},
		FallbackUsed: len(userPhotos) == 0,
	}
}

func renderDiaryFallbackCardSVG(kind string, idx int, loc, dt, accent, sea string) string {
	switch kind {
	case "boarding_pass":
		return fmt.Sprintf(`<svg viewBox="0 0 200 180" width="100%%" height="100%%" xmlns="http://www.w3.org/2000/svg"><rect width="200" height="180" fill="#FFF8EE"/><rect x="14" y="16" width="172" height="148" rx="10" fill="#FFFFFF" stroke="#E2D4C0" stroke-width="2"/><rect x="14" y="16" width="172" height="36" rx="10" fill="%s"/><text x="26" y="40" font-size="13" font-weight="700" fill="#FFFFFF">SEASIDE TICKET</text><text x="26" y="84" font-size="16" font-weight="800" fill="#16324F">%s</text><text x="26" y="112" font-size="12" fill="#64748B">%s · GATE 0%d</text><line x1="24" y1="130" x2="176" y2="130" stroke="#CBD5E1" stroke-dasharray="4 4"/></svg>`, sea, escHTML(loc), escHTML(dt), idx+1)
	case "shell_watercolor":
		return fmt.Sprintf(`<svg viewBox="0 0 200 180" width="100%%" height="100%%" xmlns="http://www.w3.org/2000/svg"><rect width="200" height="180" fill="#F0F9FF"/><circle cx="100" cy="88" r="56" fill="#FFE4EC" opacity="0.75"/><path d="M100 42 C132 48 150 82 142 114 C132 136 68 136 58 114 C50 82 68 48 100 42 Z" fill="%s" opacity="0.82"/><path d="M100 42 L100 128 M100 46 L76 122 M100 46 L124 122" stroke="#FFFDF9" stroke-width="2.5"/></svg>`, accent)
	case "vintage_stamp":
		return fmt.Sprintf(`<svg viewBox="0 0 200 180" width="100%%" height="100%%" xmlns="http://www.w3.org/2000/svg"><rect width="200" height="180" fill="#FDF6EC"/><rect x="28" y="20" width="144" height="140" rx="6" fill="#FFFDF9" stroke="%s" stroke-width="2.5" stroke-dasharray="6 4"/><circle cx="100" cy="82" r="34" fill="%s" opacity="0.22"/><text x="100" y="88" text-anchor="middle" font-size="14" font-weight="800" fill="#16324F">POSTMARK</text><text x="100" y="138" text-anchor="middle" font-size="11" fill="#64748B">%s</text></svg>`, accent, sea, escHTML(dt))
	case "handwritten_memo":
		return fmt.Sprintf(`<svg viewBox="0 0 200 180" width="100%%" height="100%%" xmlns="http://www.w3.org/2000/svg"><rect width="200" height="180" fill="#FFFDF5"/><line x1="20" y1="54" x2="180" y2="54" stroke="#E2E8F0"/><line x1="20" y1="90" x2="180" y2="90" stroke="#E2E8F0"/><line x1="20" y1="126" x2="180" y2="126" stroke="#E2E8F0"/><text x="26" y="46" font-size="13" font-weight="700" fill="%s">SEA BREEZE NOTE</text><text x="26" y="82" font-size="13" fill="#334155">海风温柔 · 岁岁安澜</text><text x="26" y="118" font-size="12" fill="#64748B">WISH YOU JOY</text></svg>`, accent)
	default:
		return fmt.Sprintf(`<svg viewBox="0 0 200 180" width="100%%" height="100%%" xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="fb%d" x1="0" y1="0" x2="0" y2="1"><stop offset="0%%" stop-color="#7DD3FC"/><stop offset="55%%" stop-color="#E0F2FE"/><stop offset="56%%" stop-color="%s"/><stop offset="100%%" stop-color="#0C4A6E"/></linearGradient></defs><rect width="200" height="180" fill="url(#fb%d)"/><circle cx="144" cy="48" r="20" fill="#FEF08A" opacity="0.92"/><path d="M0 116 Q50 104 100 116 T200 116 L200 180 L0 180 Z" fill="#FFFFFF" opacity="0.22"/></svg>`, idx, sea, idx)
	}
}
