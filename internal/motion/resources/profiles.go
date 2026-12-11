package resources

import "strings"

// StyleProfile upgrades legacy UI presets into composable backend design constraints.
// User intent, explicit colors, and uploaded assets ALWAYS take precedence over a profile.
type StyleProfile struct {
	ID               string   `json:"id"`
	Name             string   `json:"name"`
	NameZh           string   `json:"nameZh"`
	Composition      string   `json:"composition"`
	PaletteGuidance  string   `json:"paletteGuidance"`
	MotionLanguage   string   `json:"motionLanguage"`
	PreferredEngines []string `json:"preferredEngines"`
	Skills           []string `json:"skills"`
	CaseTags         []string `json:"caseTags"`
	KnowledgeTags    []string `json:"knowledgeTags"`
	AntiPatterns     []string `json:"antiPatterns"`
}

func builtinProfiles() []StyleProfile {
	return []StyleProfile{
		{
			ID:               "card-product-show",
			Name:             "Card UI Product Show",
			NameZh:           "卡片动效产品秀",
			Composition:      "Hero product visual anchored off-center or centered with floating metric callouts and generous surrounding whitespace.",
			PaletteGuidance:  "Default to crisp airy light surface with soft slate ink and one focused brand accent; yield immediately to any user-specified color or brand asset.",
			MotionLanguage:   "Tactile spring arrival, staggered callout reveal, subtle depth parallax, clean settle.",
			PreferredEngines: []string{"gsap-html", "gsap-svg"},
			Skills:           []string{"motion-director", "art-direction", "motion-design", "motion-engineering"},
			CaseTags:         []string{"product", "ui", "card", "saas"},
			KnowledgeTags:    []string{"layout", "spring", "stagger"},
			AntiPatterns:     []string{"cluttered multi-column dashboard walls", "unreadable tiny UI text"},
		},
		{
			ID:               "ink-knowledge",
			Name:             "Editorial Ink Explainer",
			NameZh:           "墨印知识科普",
			Composition:      "High-contrast editorial split or generous paper canvas with bold kinetic headline, crisp rule lines, and an accent seal.",
			PaletteGuidance:  "Default to warm paper off-white + charcoal ink + vermilion or muted accent; override if the user requests a different palette.",
			MotionLanguage:   "Decisive editorial mask wipes, rhythmic kinetic typography beats, crisp seal stamp settle.",
			PreferredEngines: []string{"gsap-html", "gsap-svg"},
			Skills:           []string{"motion-director", "art-direction", "motion-design", "motion-engineering"},
			CaseTags:         []string{"editorial", "explainer", "typography", "knowledge"},
			KnowledgeTags:    []string{"editorial", "typography", "narrative"},
			AntiPatterns:     []string{"dark cyberpunk neon glow", "floating glassmorphic web cards"},
		},
		{
			ID:               "black-gold-corp",
			Name:             "Obsidian Gold Keynote",
			NameZh:           "黑金企业宣传片",
			Composition:      "Widescreen cinematic framing with centered monumental title, sweeping specular light band, and disciplined KPI proof beat.",
			PaletteGuidance:  "Default to deep obsidian charcoal + champagne gold accent + warm ivory typography unless user specifies another brand palette.",
			MotionLanguage:   "Measured slow camera push-in, diagonal specular sweep, authoritative ease-out typography, smooth counter roll.",
			PreferredEngines: []string{"gsap-html", "gsap-svg"},
			Skills:           []string{"motion-director", "art-direction", "motion-design", "motion-engineering"},
			CaseTags:         []string{"brand", "keynote", "data", "luxury"},
			KnowledgeTags:    []string{"camera", "rhythm", "contrast"},
			AntiPatterns:     []string{"cartoonish bounce easing", "overcrowded bullet lists"},
		},
		{
			ID:               "3d-product-explainer",
			Name:             "3D Exploded Hardware",
			NameZh:           "3D 产品原理拆解",
			Composition:      "Subject-first isometric or layered cutaway architecture with clean SVG technical callout leader lines and spatial breathing room.",
			PaletteGuidance:  "Default to precision engineering slate/teal or neutral studio surface adapted to user hardware material; user colors override.",
			MotionLanguage:   "Mechanical inertia, phased vertical/isometric layer separation, sequential component spotlight, clean reassembly lockup.",
			PreferredEngines: []string{"gsap-svg", "gsap-html"},
			Skills:           []string{"motion-director", "art-direction", "motion-design", "motion-engineering"},
			CaseTags:         []string{"product", "exploded", "hardware", "engineering"},
			KnowledgeTags:    []string{"exploded", "camera", "svg"},
			AntiPatterns:     []string{"flat webpage card grids", "meaningless decorative particles", "overlapping dense callouts"},
		},
		{
			ID:               "logo-sweep-intro",
			Name:             "Logo Specular Sweep",
			NameZh:           "Logo 扫光片头",
			Composition:      "Centered monumental brand mark with orbital light geometry and a single crisp tagline lockup.",
			PaletteGuidance:  "Adapt backdrop contrast to the uploaded Logo or user brand color; default to deep graphite with subtle specular sheen.",
			MotionLanguage:   "Anticipation converge, diagonal specular light sweep across mark edges, subtle spring lockup, steady hold.",
			PreferredEngines: []string{"gsap-svg", "gsap-html"},
			Skills:           []string{"motion-director", "art-direction", "motion-design", "motion-engineering"},
			CaseTags:         []string{"logo", "brand", "intro", "reveal"},
			KnowledgeTags:    []string{"logo", "easing", "reveal"},
			AntiPatterns:     []string{"busy multi-scene clutter in a 5s ident", "stretching or cropping the uploaded logo"},
		},
		{
			ID:               "minimal-brand",
			Name:             "Swiss Minimal Narrative",
			NameZh:           "极简品牌叙事",
			Composition:      "Swiss typographic grid with bold color-block fields, geometric shape transitions, and clean asymmetrical balance.",
			PaletteGuidance:  "Default to high-contrast modernist primary/neutral blocks; always adopt user brand palette when specified.",
			MotionLanguage:   "Crisp geometric wipe transitions, shape-continuity morphs, snappy editorial pacing.",
			PreferredEngines: []string{"gsap-svg", "gsap-html"},
			Skills:           []string{"motion-director", "art-direction", "motion-design", "motion-engineering"},
			CaseTags:         []string{"minimal", "brand", "geometric", "transition"},
			KnowledgeTags:    []string{"minimal", "typography", "narrative"},
			AntiPatterns:     []string{"heavy drop shadows", "blurry glassmorphism", "unmotivated particles"},
		},
		{
			ID:               "pixel-explainer",
			Name:             "Retro Pixel Explainer",
			NameZh:           "像素动画讲解",
			Composition:      "Crisp pixel-grid stage with stepped RPG dialog frame, status meters, and iconic pixel sprites.",
			PaletteGuidance:  "Vibrant 16-bit palette with high-contrast readable dialog panel; respect user theme overrides.",
			MotionLanguage:   "Stepped retro cadence (`steps()`), snappy HUD bar fills, playful icon hops, crisp wipe cuts.",
			PreferredEngines: []string{"gsap-html", "gsap-svg"},
			Skills:           []string{"motion-director", "art-direction", "motion-design", "motion-engineering"},
			CaseTags:         []string{"pixel", "retro", "explainer", "knowledge"},
			KnowledgeTags:    []string{"pixel", "narrative", "readability"},
			AntiPatterns:     []string{"blurry anti-aliased gradients that break pixel aesthetic", "walls of tiny text"},
		},
		{
			ID:               "app-feature-demo",
			Name:             "App Interactive Walkthrough",
			NameZh:           "App 交互功能演示",
			Composition:      "Focused product frame highlighting one workflow step at a time with an animated pointer and clear confirmation feedback.",
			PaletteGuidance:  "Clean neutral studio backdrop framing a realistic light or dark app viewport matching the user's product.",
			MotionLanguage:   "Smooth curved cursor travel, tactile click ripple, zoomed focus shift onto active control, crisp toast confirmation.",
			PreferredEngines: []string{"gsap-html", "gsap-svg"},
			Skills:           []string{"motion-director", "art-direction", "motion-design", "motion-engineering"},
			CaseTags:         []string{"app", "ui", "interaction", "product"},
			KnowledgeTags:    []string{"layout", "camera", "stagger"},
			AntiPatterns:     []string{"showing an entire unreadable miniature webpage at once", "instantaneous teleporting cursor"},
		},
	}
}

// ResolveProfile matches a style preset ID or display label to a structured StyleProfile.
// Returns nil when no preset matches so purely custom user prompts stay unforced.
func (r *Registry) ResolveProfile(stylePreset string) *StyleProfile {
	q := strings.ToLower(strings.TrimSpace(stylePreset))
	if q == "" {
		return nil
	}
	for i := range r.profiles {
		p := &r.profiles[i]
		if strings.ToLower(p.ID) == q {
			cp := *p
			return &cp
		}
		if strings.Contains(q, strings.ToLower(p.ID)) ||
			strings.Contains(q, strings.ToLower(p.Name)) ||
			(p.NameZh != "" && strings.Contains(q, strings.ToLower(p.NameZh))) {
			cp := *p
			return &cp
		}
	}
	return nil
}
