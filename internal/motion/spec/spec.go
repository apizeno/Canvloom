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
	ID         string   `json:"id"`
	Start      float64  `json:"start"`
	End        float64  `json:"end"`
	Purpose    string   `json:"purpose"`
	Visual     string   `json:"visual"`
	Camera     string   `json:"camera,omitempty"`
	Engine     string   `json:"engine,omitempty"`
	Primitives []string `json:"primitives,omitempty"`
	Transition string   `json:"transition,omitempty"`
}

// MotionSpec is the versioned intermediate protocol connecting creative direction,
// deterministic code implementation, visual critique, and localized scene refinement.
type MotionSpec struct {
	SchemaVersion       string       `json:"schemaVersion"`
	Title               string       `json:"title"`
	Intent              Intent       `json:"intent"`
	Canvas              CanvasSpec   `json:"canvas"`
	Seed                int          `json:"seed"`
	ArtDirection        ArtDirection `json:"artDirection"`
	Scenes              []Scene      `json:"scenes"`
	QualityRequirements []string     `json:"qualityRequirements,omitempty"`
	SkillRefs           []string     `json:"skillRefs,omitempty"`
	PrimitiveRefs       []string     `json:"primitiveRefs,omitempty"`
}

var allowedEngines = map[string]bool{
	"":            true,
	"gsap-svg":    true,
	"gsap-html":   true,
	"gsap-canvas": true,
}

// Validate checks structural integrity, scene time bounds, and supported engines.
func (s *MotionSpec) Validate() error {
	if s == nil {
		return errors.New("motion spec is nil")
	}
	if strings.TrimSpace(s.Title) == "" {
		return errors.New("motion spec title is required")
	}
	if s.Canvas.Duration < 3 || s.Canvas.Duration > 360 {
		return fmt.Errorf("invalid canvas duration: %d", s.Canvas.Duration)
	}
	if len(s.Scenes) == 0 {
		return errors.New("at least one scene is required")
	}

	seen := make(map[string]bool, len(s.Scenes))
	for i, sc := range s.Scenes {
		if strings.TrimSpace(sc.ID) == "" {
			return fmt.Errorf("scene %d missing id", i)
		}
		if seen[sc.ID] {
			return fmt.Errorf("duplicate scene id %q", sc.ID)
		}
		seen[sc.ID] = true
		if sc.Start < 0 || sc.End <= sc.Start {
			return fmt.Errorf("scene %q has invalid time range [%.2f, %.2f]", sc.ID, sc.Start, sc.End)
		}
		if sc.End > float64(s.Canvas.Duration)+0.5 {
			return fmt.Errorf("scene %q end %.2f exceeds canvas duration %d", sc.ID, sc.End, s.Canvas.Duration)
		}
		if !allowedEngines[strings.ToLower(strings.TrimSpace(sc.Engine))] {
			return fmt.Errorf("scene %q uses unsupported engine %q", sc.ID, sc.Engine)
		}
	}
	return nil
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

// ParseSpecJSON extracts, normalizes, and validates a MotionSpec from raw LLM output.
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
	if err := out.Validate(); err != nil {
		return nil, err
	}
	return &out, nil
}
