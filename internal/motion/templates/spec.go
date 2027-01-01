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
	TemplateIDStarRainNewYear          = "tpl-star-rain-newyear"
	TemplateIDChristmasCodeLetter      = "tpl-christmas-code-letter"
	TemplateIDProductLaunchShowcase    = "tpl-product-launch-showcase"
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
	AssetID         string   `json:"assetId"`
	Kind            string   `json:"kind"` // bgm | sfx
	CueID           string   `json:"cueId,omitempty"`
	Event           string   `json:"event"`
	TimeSec         float64  `json:"timeSec"`
	DurationSec     float64  `json:"durationSec,omitempty"`
	FadeInSec       float64  `json:"fadeInSec,omitempty"`
	FadeOutSec      float64  `json:"fadeOutSec,omitempty"`
	VolumeDB        float64  `json:"volumeDb"`
	LoudnessLUFS    float64  `json:"loudnessLufs,omitempty"`
	PlaceholderKind string   `json:"placeholderKind"` // silence | synthetic_test_tone | licensed_asset
	FixtureTags     []string `json:"fixtureTags,omitempty"`
	License         string   `json:"license"`
	SHA256          string   `json:"sha256"`
}

// TemplateAudioPlan defines deterministic audio sync anchors and placeholder provenance.
type TemplateAudioPlan struct {
	BGMSlot        TemplateAudioAssetRef   `json:"bgmSlot"`
	SFXCues        []TemplateAudioAssetRef `json:"sfxCues"`
	TargetLUFS     float64                 `json:"targetLufs,omitempty"`
	IsTestFixture  bool                    `json:"isTestFixture,omitempty"`
	FixtureTags    []string                `json:"fixtureTags,omitempty"`
	DegradedReason string                  `json:"degradedReason,omitempty"`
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

// ShotSpec declares a single modular shot with deterministic seed, camera, objects, transitions, and audio anchors.
type ShotSpec struct {
	ShotID            string   `json:"shotId"`
	StartSec          float64  `json:"startSec"`
	EndSec            float64  `json:"endSec"`
	CameraState       string   `json:"cameraState"`
	ObjectIDs         []string `json:"objectIds"`
	EnterState        string   `json:"enterState"`
	ExitState         string   `json:"exitState"`
	TransitionType    string   `json:"transitionType"`
	EditableFields    []string `json:"editableFields"`
	AudioCues         []string `json:"audioCues"`
	SeekSafe          bool     `json:"seekSafe"`
	DeterministicSeed int      `json:"deterministicSeed"`
}

// ObjectGraphNode declares a causal visual object and its cross-shot continuity.
type ObjectGraphNode struct {
	ObjectID       string   `json:"objectId"`
	Kind           string   `json:"kind"`
	SourceShotID   string   `json:"sourceShotId"`
	TargetShotIDs  []string `json:"targetShotIds,omitempty"`
	EditableFields []string `json:"editableFields,omitempty"`
}

// TransitionEdge declares causal object-state handoff between two shots.
type TransitionEdge struct {
	FromShotID         string   `json:"fromShotId"`
	ToShotID           string   `json:"toShotId"`
	CarryOverObjectIDs []string `json:"carryOverObjectIds"`
	TransitionType     string   `json:"transitionType"`
	OverlapSec         float64  `json:"overlapSec"`
}

// TemplatePatch declares a structured Local Patch against a template's editable slots with Undo support.
type TemplatePatch struct {
	PatchID             string             `json:"patchId"`
	Year                *string            `json:"year,omitempty"`
	Keywords            []string           `json:"keywords,omitempty"`
	Greeting            *string            `json:"greeting,omitempty"`
	Greetings           []string           `json:"greetings,omitempty"`
	DateText            *string            `json:"dateText,omitempty"`
	Subtitle            *string            `json:"subtitle,omitempty"`
	Palette             *string            `json:"palette,omitempty"`
	RainColor           *string            `json:"rainColor,omitempty"`
	TextColor           *string            `json:"textColor,omitempty"`
	CodeCharset         *string            `json:"codeCharset,omitempty"`
	FireworkColors      *string            `json:"fireworkColors,omitempty"`
	CountdownBeatSec    *string            `json:"countdownBeat,omitempty"`
	CountdownEnabled    *bool              `json:"countdownEnabled,omitempty"`
	ParticleTextEnabled *bool              `json:"particleTextEnabled,omitempty"`
	ParticleDensity     *string            `json:"particleDensity,omitempty"`
	ParticleSpeed       *string            `json:"particleSpeed,omitempty"`
	VisualIntensity     *string            `json:"visualIntensity,omitempty"`
	Greeting1           *string            `json:"greeting1,omitempty"`
	Greeting2           *string            `json:"greeting2,omitempty"`
	Greeting3           *string            `json:"greeting3,omitempty"`
	Duration            *string            `json:"duration,omitempty"`
	FPS                 *string            `json:"fps,omitempty"`
	AudioAsset          *string            `json:"audioAsset,omitempty"`
	Recipient           *string            `json:"recipient,omitempty"`
	CodeLines           []string           `json:"codeLines,omitempty"`
	GreetingLines       []string           `json:"greetingLines,omitempty"`
	ParticleColor       *string            `json:"particleColor,omitempty"`
	BackgroundColor     *string            `json:"backgroundColor,omitempty"`
	HeartColor          *string            `json:"heartColor,omitempty"`
	ReplayEnabled       *bool              `json:"replayEnabled,omitempty"`
	LogoURL             *string            `json:"logoUrl,omitempty"`
	ProductName         *string            `json:"productName,omitempty"`
	LaunchHeadline      *string            `json:"launchHeadline,omitempty"`
	AssetMode           *string            `json:"assetMode,omitempty"`
	CTAText             *string            `json:"ctaText,omitempty"`
	ProductImageURL     *string            `json:"productImageUrl,omitempty"`
	AudioPlan           *TemplateAudioPlan `json:"audioPlan,omitempty"`
}

// TemplateSpec is the authoritative schema for Template-First AI Motion Studio prototypes (T1–T7).
type TemplateSpec struct {
	SchemaVersion   string               `json:"schemaVersion"`
	TemplateID      string               `json:"templateId"`
	Version         string               `json:"version"`
	Title           BilingualText        `json:"title"`
	Category        string               `json:"category"`
	License         string               `json:"license"`
	Renderer        TemplateRendererSpec `json:"renderer"`
	Slots           []TemplateSlot       `json:"slots"`
	StyleTokens     TemplateStyleTokens  `json:"styleTokens"`
	Scenes          []TemplateSceneDecl  `json:"scenes"`
	Shots           []ShotSpec           `json:"shots,omitempty"`
	ObjectGraph     []ObjectGraphNode    `json:"objectGraph,omitempty"`
	TransitionGraph []TransitionEdge     `json:"transitionGraph,omitempty"`
	AudioPlan       TemplateAudioPlan    `json:"audioPlan"`
	AssetManifest   []TemplateAssetEntry `json:"assetManifest"`
	Security        TemplateSecuritySpec `json:"security"`
}

// RenderParams carries user/form parameters for deterministic template instantiation (0 LLM calls).
type RenderParams struct {
	AspectRatio           string            `json:"aspectRatio,omitempty"` // 16:9 | 9:16
	Seed                  int               `json:"seed,omitempty"`
	Palette               string            `json:"palette,omitempty"`
	TextSlots             map[string]string `json:"textSlots,omitempty"`
	Keywords              []string          `json:"keywords,omitempty"`
	AssetSlots            map[string]string `json:"assetSlots,omitempty"` // governed local /api/v1/assets/<id>/content URLs only
	StrictAssetGovernance bool              `json:"strictAssetGovernance,omitempty"`
}

// VerifiedAssetEvidence is returned by the authoritative backend asset service when
// a template asset slot (/api/v1/assets/<id>) passes all fail-closed governance checks.
type VerifiedAssetEvidence struct {
	AssetID                   string `json:"assetId"`
	URL                       string `json:"url"`
	MimeType                  string `json:"mimeType"`
	SHA256                    string `json:"sha256"`
	UsageClass                string `json:"usageClass"`
	OriginKind                string `json:"originKind"`
	License                   string `json:"license"`
	AuthorizationScope        string `json:"authorizationScope"`
	PublicRedistributionAllow bool   `json:"publicRedistributionAllowed"`
	Verified                  bool   `json:"verified"`
}

// AssetGovernanceVerifier verifies a local asset ID against authoritative backend storage & governance.
type AssetGovernanceVerifier func(slotID, assetID string) (*VerifiedAssetEvidence, error)

// TemplateError is a structured error returned by TemplateRegistry validation and resolution.
type TemplateError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

func (e *TemplateError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("%s (%s): %s", e.Code, e.Field, e.Message)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// RenderResult is the deterministic output of rendering a template prototype.
type RenderResult struct {
	TemplateID       string                          `json:"templateId"`
	TemplateVer      string                          `json:"templateVersion"`
	AspectRatio      string                          `json:"aspectRatio"`
	Width            int                             `json:"width"`
	Height           int                             `json:"height"`
	Seed             int                             `json:"seed"`
	StrictCSPEnabled bool                            `json:"strictCspEnabled"`
	Spec             *spec.MotionSpec                `json:"spec"`
	HTML             string                          `json:"html"`
	HTMLSHA256       string                          `json:"htmlSha256"`
	AudioPlan        TemplateAudioPlan               `json:"audioPlan"`
	AssetManifest    []TemplateAssetEntry            `json:"assetManifest"`
	AuthorizedAssets []spec.MotionAssetManifestEntry `json:"authorizedAssets,omitempty"`
	ResolvedParams   map[string]string               `json:"resolvedParams"`
	DegradedReasons  []string                        `json:"degradedReasons,omitempty"`
	FallbackUsed     bool                            `json:"fallbackUsed"`
}

// ListT1Templates returns all registered flagship template specifications from the authoritative registry.
func ListT1Templates() []TemplateSpec {
	return DefaultRegistry().List()
}

// RenderTemplate deterministically resolves and renders a registered template via the authoritative registry (0 LLM calls).
func RenderTemplate(templateID string, params RenderParams) (*RenderResult, error) {
	return DefaultRegistry().ResolveTemplateInstance(templateID, params, nil)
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
	// T8-A01: Strict fail-closed boundary — user-supplied template asset slots MUST reference
	// an authoritative governed local asset path (/api/v1/assets/<id>[/content]).
	// Arbitrary inline data:image/* Base64 payloads are strictly forbidden here so they can never
	// bypass SQLite asset governance. Built-in audited SVG/procedural fallbacks are rendered directly
	// by templates when optional asset slots are omitted.
	if _, ok := extractLocalAssetID(s); ok {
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
