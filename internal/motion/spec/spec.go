package spec

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

const CurrentSchemaVersion = "1.0"

// Intent describes the user's creative goal and hard constraints.
type Intent struct {
	Type        string   `json:"type"`
	Objective   string   `json:"objective"`
	Audience    string   `json:"audience,omitempty"`
	Constraints []string `json:"constraints,omitempty"`
}

// CanvasSpec defines output dimensions, frame rate, and total duration.
type CanvasSpec struct {
	Width    int `json:"width"`
	Height   int `json:"height"`
	FPS      int `json:"fps"`
	Duration int `json:"duration"`
}

// ArtDirection defines visual concept, palette, typography, composition, and motion language.
type ArtDirection struct {
	Concept        string   `json:"concept"`
	Palette        []string `json:"palette"`
	Typography     string   `json:"typography"`
	Composition    string   `json:"composition"`
	MotionLanguage string   `json:"motionLanguage"`
}

// Scene represents a single timed narrative beat inside the motion piece.
type Scene struct {
	ID            string           `json:"id"`
	Start         float64          `json:"start"`
	End           float64          `json:"end"`
	Purpose       string           `json:"purpose"`
	NarrativeBeat string           `json:"narrativeBeat,omitempty"`
	Visual        string           `json:"visual"`
	Camera        string           `json:"camera,omitempty"`
	Engine        string           `json:"engine,omitempty"`
	Primitives    []string         `json:"primitives,omitempty"`
	Transition    string           `json:"transition,omitempty"`
	Objects       []SceneObject    `json:"objects,omitempty"`
	Relations     []ObjectRelation `json:"relations,omitempty"`
}

// StyleframeRef links a MotionSpec to a real rendered & persisted Q4 Styleframe asset.
type StyleframeRef struct {
	StyleframeID       string  `json:"styleframeId"`
	Version            int     `json:"version,omitempty"`
	SceneID            string  `json:"sceneId"`
	TargetTimeSec      float64 `json:"targetTimeSec"`
	AssetID            string  `json:"assetId,omitempty"`
	ImageSHA256        string  `json:"imageSha256,omitempty"`
	HTMLSHA256         string  `json:"htmlSha256,omitempty"`
	Usage              string  `json:"usage,omitempty"`              // reference_only | production_asset
	VisualReviewStatus string  `json:"visualReviewStatus,omitempty"` // passed | revised_passed | not_evaluated_no_vision | not_evaluated_budget | user_confirmed
	UserConfirmed      bool    `json:"userConfirmed,omitempty"`
}

// MotionAssetManifestEntry is a server-authoritative entry describing an asset authorized
// (or explicitly restricted, e.g., reference_only) for a specific motion run/artifact (Q7 M2).
// Models and generated HTML MUST NEVER self-authorize asset references.
type MotionAssetManifestEntry struct {
	AssetID                   string   `json:"assetId"`
	URL                       string   `json:"url"`
	MimeType                  string   `json:"mimeType"`
	Width                     int      `json:"width,omitempty"`
	Height                    int      `json:"height,omitempty"`
	SHA256                    string   `json:"sha256,omitempty"`
	DerivedAttachmentSHA256s  []string `json:"derivedAttachmentSha256s,omitempty"`
	HasAlpha                  bool     `json:"hasAlpha,omitempty"`
	UsageClass                string   `json:"usageClass"`                            // production_asset | reference_only | subject_anchor
	OriginKind                string   `json:"originKind"`                            // ai_generated | user_upload | subject_library
	License                   string   `json:"license,omitempty"`                     // authoritative license string from SQLite governance
	AuthorizationScope        string   `json:"authorizationScope,omitempty"`          // local_private_use | commercial_licensed | public_redistribution
	PublicRedistributionAllow bool     `json:"publicRedistributionAllowed,omitempty"` // true ONLY for verified open/public-redistribution licenses
	SemanticRole              string   `json:"semanticRole,omitempty"`                // hero_subject | background | material_texture | decorative_layer | detail_asset | glb_3d_assembly
	PartNodeNames             []string `json:"partNodeNames,omitempty"`               // verified GLB 2.0 named 3D part nodes (M4.5-C2)
	AuthorizedForProduction   bool     `json:"authorizedForProduction"`               // true ONLY when explicitly authorized by trusted server
	ObjectID                  string   `json:"objectId,omitempty"`
	Label                     string   `json:"label,omitempty"`
}

// ObjectAssetBinding binds a MotionSpec 2.0 SceneObject to a persisted local asset ID.
// ImageFrameConfig holds strictly bounded, declarative framing & crop parameters
// for an image_layer object (M4 set_image_frame). Controls internal image framing
// without altering the object's outer canvas trajectory or timeline.
type ImageFrameConfig struct {
	Fit       string      `json:"fit,omitempty"`       // contain | cover | fill
	Zoom      *float64    `json:"zoom,omitempty"`      // 0.25 .. 4.0
	PosX      *float64    `json:"posX,omitempty"`      // 0 .. 100 (%)
	PosY      *float64    `json:"posY,omitempty"`      // 0 .. 100 (%)
	CropInset *[4]float64 `json:"cropInset,omitempty"` // [top, right, bottom, left] % (0..45 each)
}

type ObjectAssetBinding struct {
	AssetID                string            `json:"assetId"`
	AssetSHA256            string            `json:"assetSha256,omitempty"`
	URL                    string            `json:"url,omitempty"`
	MimeType               string            `json:"mimeType,omitempty"`
	Width                  int               `json:"width,omitempty"`
	Height                 int               `json:"height,omitempty"`
	UsageClass             string            `json:"usageClass"`           // production_asset
	OriginKind             string            `json:"originKind,omitempty"` // ai_generated | user_upload | legacy_unclassified
	LayerKind              string            `json:"layerKind,omitempty"`  // html_img | svg_image | canvas_limited
	FitMode                string            `json:"fitMode,omitempty"`    // contain | cover | fill
	HasAlpha               bool              `json:"hasAlpha,omitempty"`
	Frame                  *ImageFrameConfig `json:"frame,omitempty"`
	InternalPixelsEditable bool              `json:"internalPixelsEditable"` // always false for raster layers
}

// VisualStylePaletteEntry maps a color hex from the visual styleframe to its intended design role.
type VisualStylePaletteEntry struct {
	Hex  string `json:"hex"`
	Role string `json:"role"` // e.g. background | primary_surface | hero_accent | secondary_accent | ink_text
}

// VisualStyleSceneMapping maps styleframe visual motifs and motion intent to concrete MotionSpec scenes and objects.
type VisualStyleSceneMapping struct {
	SceneID      string   `json:"sceneId"`
	ObjectIDs    []string `json:"objectIds,omitempty"`
	MotifRef     string   `json:"motifRef"`
	MotionIntent string   `json:"motionIntent"`
}

// VisualStyleContract is the lightweight, optional, version-compatible visual design contract
// extracted by a vision-aware Planner from a reference_only native styleframe (Q7 M4.5-A).
// It NEVER overrides user hard constraints, authorized AssetManifest, or CSP/security rules.
type VisualStyleContract struct {
	SourceStyleframeAssetID string                    `json:"sourceStyleframeAssetId,omitempty"`
	SourceStyleframeSHA256  string                    `json:"sourceStyleframeSha256,omitempty"`
	Palette                 []VisualStylePaletteEntry `json:"palette"`
	Composition             string                    `json:"composition"`
	NegativeSpace           string                    `json:"negativeSpace"`
	PrimaryMotifs           []string                  `json:"primaryMotifs"`
	TypographyHierarchy     string                    `json:"typographyHierarchy"`
	SceneMappings           []VisualStyleSceneMapping `json:"sceneMappings"`
}

// AssetChoreographyItem defines how a single verified production_asset collaborates
// with procedural typography, diagrams, and camera motion inside MotionSpec 2.0 (Q7 M4.5-B).
type AssetChoreographyItem struct {
	AssetID                string   `json:"assetId"`
	ObjectID               string   `json:"objectId"`
	SemanticRole           string   `json:"semanticRole"` // hero_subject | background | material_texture | decorative_layer | detail_asset
	SceneIDs               []string `json:"sceneIds"`
	MotionRole             string   `json:"motionRole"`                       // e.g. mask_reveal_with_parallax | ambient_backdrop_drift | detail_focus_callout
	ProceduralCompanionIDs []string `json:"proceduralCompanionIds,omitempty"` // independent procedural text/SVG objects choreographed with this asset
	InternalPixelsEditable bool     `json:"internalPixelsEditable"`           // MUST always be false for 2D raster bitmaps
}

// AssetChoreographyContract is the lightweight, optional, version-compatible multi-layer
// choreography plan derived by a vision-aware Planner from verified production_asset images (Q7 M4.5-B).
// Strictly enforces 1:1 raster-to-object honesty and NEVER overrides user hard constraints or CSP.
type AssetChoreographyContract struct {
	Items             []AssetChoreographyItem `json:"items"`
	CameraSynergyNote string                  `json:"cameraSynergyNote"`
	ProceduralBalance string                  `json:"proceduralBalance"`
}

// MotionSpec is the versioned intermediate protocol connecting creative direction,
// deterministic code implementation, visual critique, and localized scene refinement.
type MotionSpec struct {
	SchemaVersion        string                     `json:"schemaVersion"`
	Title                string                     `json:"title"`
	Intent               Intent                     `json:"intent"`
	Narrative            *Narrative                 `json:"narrative,omitempty"`
	SemanticBindings     []SemanticBinding          `json:"semanticBindings,omitempty"`
	Canvas               CanvasSpec                 `json:"canvas"`
	Seed                 int                        `json:"seed"`
	ArtDirection         ArtDirection               `json:"artDirection"`
	ArtDirectionHash     string                     `json:"artDirectionHash,omitempty"`
	CreativeBriefVersion int                        `json:"creativeBriefVersion,omitempty"`
	StyleframeRefs       []StyleframeRef            `json:"styleframeRefs,omitempty"`
	StyleframeContract   *VisualStyleContract       `json:"styleframeContract,omitempty"`
	AssetChoreography    *AssetChoreographyContract `json:"assetChoreography,omitempty"`
	AssetManifest        []MotionAssetManifestEntry `json:"assetManifest,omitempty"`
	Scenes               []Scene                    `json:"scenes"`
	QualityRequirements  []string                   `json:"qualityRequirements,omitempty"`
	SkillRefs            []string                   `json:"skillRefs,omitempty"`
	PrimitiveRefs        []string                   `json:"primitiveRefs,omitempty"`
	LifecycleRepairs     []LifecycleIssue           `json:"lifecycleRepairs,omitempty"`
	ExtraFields          map[string]json.RawMessage `json:"-"`
}

var allowedEngines = map[string]bool{
	"":             true,
	"gsap-svg":     true,
	"gsap-html":    true,
	"gsap-canvas":  true,
	"three-hybrid": true,
}

var knownBuiltinPrimitives = map[string]bool{
	"splitTextReveal": true,
	"maskReveal":      true,
	"drawSvgPath":     true,
	"countUp":         true,
	"cameraPush":      true,
	"explodeLayers":   true,
	"lightSweep":      true,
	"staggerCards":    true,
	"heroParallax":    true,
	"glowPulse":       true,
	"barChartGrow":    true,
	"wipeTransition":  true,
}

// DeterministicFix records a low-cost structural normalization applied to a MotionSpec (Q1-08).
type DeterministicFix struct {
	Field  string `json:"field"`
	Action string `json:"action"`
}

// Validate checks structural integrity, required fields, scene time bounds,
// duration coverage, primitive references, and supported engines (Q1-08).
func (s *MotionSpec) Validate() error {
	issues := s.ValidateDetailed(nil)
	if len(issues) > 0 {
		return errors.New(strings.Join(issues, "; "))
	}
	return nil
}

// ValidateDetailed returns all structural validation errors so planning retries
// can receive exact, actionable diagnostics.
func (s *MotionSpec) ValidateDetailed(knownPrimitives map[string]bool) []string {
	if s == nil {
		return []string{"motion spec is nil"}
	}
	if knownPrimitives == nil {
		knownPrimitives = knownBuiltinPrimitives
	}
	var errs []string
	if strings.TrimSpace(s.Title) == "" {
		errs = append(errs, "motion spec title is required")
	}
	if s.Canvas.Duration < 3 || s.Canvas.Duration > 360 {
		errs = append(errs, fmt.Errorf("invalid canvas duration: %d", s.Canvas.Duration).Error())
	}
	if strings.TrimSpace(s.Intent.Objective) == "" {
		errs = append(errs, "intent.objective is required")
	}
	if strings.TrimSpace(s.ArtDirection.Concept) == "" {
		errs = append(errs, "artDirection.concept is required")
	}
	if len(s.ArtDirection.Palette) == 0 {
		errs = append(errs, "artDirection.palette must include at least one color")
	}
	if len(s.Scenes) == 0 {
		errs = append(errs, "at least one scene is required")
		return errs
	}

	seen := make(map[string]bool, len(s.Scenes))
	maxEnd := 0.0
	for i, sc := range s.Scenes {
		if strings.TrimSpace(sc.ID) == "" {
			errs = append(errs, fmt.Sprintf("scene %d missing id", i))
		} else if seen[sc.ID] {
			errs = append(errs, fmt.Sprintf("duplicate scene id %q", sc.ID))
		} else {
			seen[sc.ID] = true
		}
		if sc.Start < 0 || sc.End <= sc.Start {
			errs = append(errs, fmt.Sprintf("scene %q has invalid time range [%.2f, %.2f]", sc.ID, sc.Start, sc.End))
		}
		if sc.End > float64(s.Canvas.Duration)+0.5 {
			errs = append(errs, fmt.Sprintf("scene %q end %.2f exceeds canvas duration %d", sc.ID, sc.End, s.Canvas.Duration))
		}
		if strings.TrimSpace(sc.Visual) == "" {
			errs = append(errs, fmt.Sprintf("scene %q missing visual description", sc.ID))
		}
		if !allowedEngines[strings.ToLower(strings.TrimSpace(sc.Engine))] {
			errs = append(errs, fmt.Sprintf("scene %q uses unsupported engine %q", sc.ID, sc.Engine))
		}
		for _, pref := range sc.Primitives {
			if p := strings.TrimSpace(pref); p != "" && !knownPrimitives[p] {
				errs = append(errs, fmt.Sprintf("scene %q references unknown primitive %q", sc.ID, p))
			}
		}
		if sc.End > maxEnd {
			maxEnd = sc.End
		}
	}
	if s.Canvas.Duration >= 3 && maxEnd < float64(s.Canvas.Duration)*0.5 {
		errs = append(errs, fmt.Sprintf("scenes only cover %.2fs of %ds total duration", maxEnd, s.Canvas.Duration))
	}
	if s.IsV2() {
		errs = append(errs, s.ValidateV2()...)
	}
	return errs
}

// SanitizeReferences deterministically strips unknown primitive references and
// clamps minor duration overflows before falling back to an LLM retry (Q1-08).
func (s *MotionSpec) SanitizeReferences(knownPrimitives map[string]bool) []DeterministicFix {
	if s == nil {
		return nil
	}
	if knownPrimitives == nil {
		knownPrimitives = knownBuiltinPrimitives
	}
	var fixes []DeterministicFix
	for i := range s.Scenes {
		if len(s.Scenes[i].Primitives) > 0 {
			kept := make([]string, 0, len(s.Scenes[i].Primitives))
			for _, pref := range s.Scenes[i].Primitives {
				p := strings.TrimSpace(pref)
				if p == "" {
					continue
				}
				if knownPrimitives[p] {
					kept = append(kept, p)
				} else {
					fixes = append(fixes, DeterministicFix{
						Field:  fmt.Sprintf("scenes[%d].primitives", i),
						Action: fmt.Sprintf("removed unknown primitive %q", p),
					})
				}
			}
			s.Scenes[i].Primitives = kept
		}
	}
	if len(s.PrimitiveRefs) > 0 {
		kept := make([]string, 0, len(s.PrimitiveRefs))
		for _, pref := range s.PrimitiveRefs {
			p := strings.TrimSpace(pref)
			if knownPrimitives[p] {
				kept = append(kept, p)
			}
		}
		s.PrimitiveRefs = kept
	}
	return fixes
}

// Normalize fills safe defaults before validation.
func (s *MotionSpec) Normalize(fallbackDuration int, aspectRatio string) {
	if strings.TrimSpace(s.SchemaVersion) == "" {
		s.SchemaVersion = CurrentSchemaVersion
	}
	if s.Seed == 0 {
		s.Seed = 2026
	}
	if s.Canvas.FPS <= 0 {
		s.Canvas.FPS = 60
	}
	if s.Canvas.Duration <= 0 {
		s.Canvas.Duration = fallbackDuration
	}
	if s.Canvas.Width <= 0 || s.Canvas.Height <= 0 {
		s.Canvas.Width, s.Canvas.Height = DimensionsForRatio(aspectRatio)
	}
	for i := range s.Scenes {
		if strings.TrimSpace(s.Scenes[i].ID) == "" {
			s.Scenes[i].ID = fmt.Sprintf("s%02d", i+1)
		}
		if strings.TrimSpace(s.Scenes[i].Engine) == "" {
			s.Scenes[i].Engine = "gsap-svg"
		}
		if s.Scenes[i].End > float64(s.Canvas.Duration) {
			s.Scenes[i].End = float64(s.Canvas.Duration)
		}
	}
	if s.IsV2() {
		s.NormalizeV2()
	}
}

// DimensionsForRatio maps standard aspect ratio strings to canonical pixel dimensions.
func DimensionsForRatio(ratio string) (int, int) {
	switch strings.TrimSpace(ratio) {
	case "9:16":
		return 1080, 1920
	case "1:1":
		return 1080, 1080
	case "4:3":
		return 1440, 1080
	case "3:4":
		return 1080, 1440
	case "21:9":
		return 2560, 1080
	case "2:3":
		return 1080, 1620
	default:
		return 1920, 1080
	}
}

var specFenceRe = regexp.MustCompile("(?s)```(?:json)?\\s*(\\{.*?\\})\\s*```")

// ParseSpecJSON extracts, normalizes, deterministically sanitizes known primitive
// references, and validates a MotionSpec from raw LLM output.
func ParseSpecJSON(raw string, fallbackDuration int, aspectRatio string) (*MotionSpec, error) {
	s := strings.TrimSpace(raw)
	if m := specFenceRe.FindStringSubmatch(s); len(m) > 1 {
		s = strings.TrimSpace(m[1])
	}
	if start := strings.Index(s, "{"); start >= 0 {
		if end := strings.LastIndex(s, "}"); end > start {
			s = s[start : end+1]
		}
	}
	var out MotionSpec
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil, fmt.Errorf("parse MotionSpec JSON: %w", err)
	}
	out.Normalize(fallbackDuration, aspectRatio)
	out.SanitizeReferences(nil)
	if err := out.Validate(); err != nil {
		return nil, err
	}
	return &out, nil
}
