package templates

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html"
	"strings"
	"unicode/utf8"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

const (
	TemplateSchemaVersion = "1.0"

	TemplateIDNewYearCodeRainFireworks = "tpl-newyear-code-rain-fireworks"
	TemplateIDSeasideBirthdayPostcard  = "tpl-seaside-birthday-postcard"
)

// BilingualText holds Simplified Chinese and English display text.
type BilingualText struct {
	ZH string `json:"zh"`
	EN string `json:"en"`
}

// TemplateRendererSpec describes deterministic rendering & supported canvas aspect ratios.
type TemplateRendererSpec struct {
	Engine                string   `json:"engine"`
	RequiresThreeJS       bool     `json:"requiresThreeJS"`
	OptionalThreeJS       bool     `json:"optionalThreeJS"`
	OptionalBlenderAssets bool     `json:"optionalBlenderAssets"`
	SupportedAspectRatios []string `json:"supportedAspectRatios"`
	DefaultFPS            int      `json:"defaultFPS"`
	DurationRangeSec      [2]int   `json:"durationRangeSec"`
	DefaultDurationSec    int      `json:"defaultDurationSec"`
}

// TemplateSlot defines a single parameterized slot with hard bounds and governance constraints.
type TemplateSlot struct {
	SlotID                    string   `json:"slotId"`
	Kind                      string   `json:"kind"` // text | list | palette | image_asset | seed
	Required                  bool     `json:"required"`
	MaxChars                  int      `json:"maxChars,omitempty"`
	DefaultValue              string   `json:"defaultValue,omitempty"`
	RequiredUsageClass        string   `json:"requiredUsageClass,omitempty"`
	RequireVerifiedGovernance bool     `json:"requireVerifiedGovernance,omitempty"`
	SceneIDs                  []string `json:"sceneIds,omitempty"`
	EditableProps             []string `json:"editableProps,omitempty"`
}

// TemplateStyleTokens captures visual bounds and palette presets.
type TemplateStyleTokens struct {
	PalettePresets      []string `json:"palettePresets"`
	SafeAreaMarginRatio float64  `json:"safeAreaMarginRatio"`
	MinContrastRatio    float64  `json:"minContrastRatio"`
}

// TemplateSceneDecl declares a locked layout scene in a template.
type TemplateSceneDecl struct {
	SceneID      string  `json:"sceneId"`
	StartSec     float64 `json:"startSec"`
	EndSec       float64 `json:"endSec"`
	Role         string  `json:"role"`
	CameraPreset string  `json:"cameraPreset"`
	LockedLayout bool    `json:"lockedLayout"` // always true: AI cannot rewrite underlying template layout
}

// TemplateAudioAssetRef reserves license and SHA-256 provenance fields for every template audio cue/BGM.
type TemplateAudioAssetRef struct {
	AssetID         string  `json:"assetId"`
	Kind            string  `json:"kind"` // bgm | sfx
	CueID           string  `json:"cueId,omitempty"`
	Event           string  `json:"event"`
	TimeSec         float64 `json:"timeSec"`
	DurationSec     float64 `json:"durationSec,omitempty"`
	FadeInSec       float64 `json:"fadeInSec,omitempty"`
	FadeOutSec      float64 `json:"fadeOutSec,omitempty"`
	VolumeDB        float64 `json:"volumeDb"`
	PlaceholderKind string  `json:"placeholderKind"` // silence | synthetic_test_tone
	License         string  `json:"license"`
	SHA256          string  `json:"sha256"`
}

// TemplateAudioPlan defines deterministic audio sync anchors and placeholder provenance.
type TemplateAudioPlan struct {
	BGMSlot TemplateAudioAssetRef   `json:"bgmSlot"`
	SFXCues []TemplateAudioAssetRef `json:"sfxCues"`
}

// TemplateSecuritySpec declares non-negotiable sandbox and CSP guarantees.
type TemplateSecuritySpec struct {
	StrictCSP                 bool   `json:"strictCSP"`
	Sandbox                   string `json:"sandbox"` // always "allow-scripts"
	ExternalNetworkForbidden  bool   `json:"externalNetworkForbidden"`
	DeterministicSeedRequired bool   `json:"deterministicSeedRequired"`
}

// TemplateAssetEntry tracks provenance, license, and SHA-256 of template visual/audio assets.
type TemplateAssetEntry struct {
	AssetID string `json:"assetId"`
	Kind    string `json:"kind"` // inline_svg_fallback | synthetic_audio_placeholder | user_asset_slot
	License string `json:"license"`
	SHA256  string `json:"sha256"`
	Note    string `json:"note,omitempty"`
}

// TemplateSpec is the authoritative schema for Template-First AI Motion Studio prototypes (T1).
type TemplateSpec struct {
	SchemaVersion string               `json:"schemaVersion"`
	TemplateID    string               `json:"templateId"`
	Version       string               `json:"version"`
	Title         BilingualText        `json:"title"`
	Category      string               `json:"category"`
	License       string               `json:"license"`
	Renderer      TemplateRendererSpec `json:"renderer"`
	Slots         []TemplateSlot       `json:"slots"`
	StyleTokens   TemplateStyleTokens  `json:"styleTokens"`
	Scenes        []TemplateSceneDecl  `json:"scenes"`
	AudioPlan     TemplateAudioPlan    `json:"audioPlan"`
	AssetManifest []TemplateAssetEntry `json:"assetManifest"`
	Security      TemplateSecuritySpec `json:"security"`
}

// RenderParams carries user/form parameters for deterministic template instantiation (0 LLM calls).
type RenderParams struct {
	AspectRatio string            `json:"aspectRatio,omitempty"` // 16:9 | 9:16
	Seed        int               `json:"seed,omitempty"`
	Palette     string            `json:"palette,omitempty"`
	TextSlots   map[string]string `json:"textSlots,omitempty"`
	Keywords    []string          `json:"keywords,omitempty"`
	AssetSlots  map[string]string `json:"assetSlots,omitempty"` // optional local/data URL for logo or photo
}

// RenderResult is the deterministic output of rendering a template prototype.
type RenderResult struct {
	TemplateID     string               `json:"templateId"`
	TemplateVer    string               `json:"templateVersion"`
	AspectRatio    string               `json:"aspectRatio"`
	Width          int                  `json:"width"`
	Height         int                  `json:"height"`
	Seed           int                  `json:"seed"`
	Spec           *spec.MotionSpec     `json:"spec"`
	HTML           string               `json:"html"`
	HTMLSHA256     string               `json:"htmlSha256"`
	AudioPlan      TemplateAudioPlan    `json:"audioPlan"`
	AssetManifest  []TemplateAssetEntry `json:"assetManifest"`
	ResolvedParams map[string]string    `json:"resolvedParams"`
	FallbackUsed   bool                 `json:"fallbackUsed"`
}

// ListT1Templates returns the two T1 flagship template specifications.
func ListT1Templates() []TemplateSpec {
	return []TemplateSpec{
		NewYearCodeRainFireworksSpec(),
		SeasideBirthdayPostcardSpec(),
	}
}

// RenderTemplate deterministically renders a registered T1 template without any LLM calls.
func RenderTemplate(templateID string, params RenderParams) (*RenderResult, error) {
	switch strings.TrimSpace(templateID) {
	case TemplateIDNewYearCodeRainFireworks:
		return RenderNewYearCodeRainFireworks(params), nil
	case TemplateIDSeasideBirthdayPostcard:
		return RenderSeasideBirthdayPostcard(params), nil
	default:
		return nil, fmt.Errorf("unknown T1 templateId %q", templateID)
	}
}

func normalizeAspectRatio(raw string) (ratio string, w, h int) {
	if strings.TrimSpace(raw) == "9:16" {
		return "9:16", 540, 960
	}
	return "16:9", 960, 540
}

func clampText(raw, fallback string, maxRunes int) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		s = fallback
	}
	if maxRunes <= 0 || utf8.RuneCountInString(s) <= maxRunes {
		return s
	}
	runes := []rune(s)
	if maxRunes <= 1 {
		return string(runes[:maxRunes])
	}
	return strings.TrimSpace(string(runes[:maxRunes-1])) + "…"
}

func sanitizeLocalAssetURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	low := strings.ToLower(s)
	// Strict CSP & zero-external-network boundary: only allow relative local API paths or inline data:image/*
	if strings.HasPrefix(low, "/api/v1/assets/") || strings.HasPrefix(low, "data:image/png;base64,") || strings.HasPrefix(low, "data:image/jpeg;base64,") || strings.HasPrefix(low, "data:image/svg+xml;base64,") {
		return s
	}
	return ""
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func escHTML(s string) string {
	return html.EscapeString(s)
}
