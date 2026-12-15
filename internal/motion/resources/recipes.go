package resources

import "strings"

// MotionRecipe is a Q3 lightweight routing contract that connects a recognized
// work type to recommended skills, knowledge topics, verified primitives, and
// creative pacing/camera guidance. Full asset packs, visual previews, and
// template cards remain deferred to Q5.
type MotionRecipe struct {
	ID                    string   `json:"id"`
	Version               string   `json:"version"`
	WorkTypes             []string `json:"workTypes"`
	Title                 string   `json:"title"`
	Summary               string   `json:"summary"`
	RecommendedSkills     []string `json:"recommendedSkills"`
	KnowledgeTopics       []string `json:"knowledgeTopics"`
	CaseTags              []string `json:"caseTags"`
	RecommendedPrimitives []string `json:"recommendedPrimitives"`
	PacingAndCamera       string   `json:"pacingAndCamera"`
	Avoid                 []string `json:"avoid"`
	RequiredTools         []string `json:"requiredTools,omitempty"`
	License               string   `json:"license"`
}

// RecipeRouteResult captures the explainable outcome of lightweight recipe routing.
type RecipeRouteResult struct {
	Matched        bool          `json:"matched"`
	FallbackReason string        `json:"fallbackReason,omitempty"`
	Recipe         *MotionRecipe `json:"recipe,omitempty"`
	WorkType       string        `json:"workType"`
	SecondaryTypes []string      `json:"secondaryTypes,omitempty"`
	Confidence     float64       `json:"confidence"`
	Reasons        []string      `json:"reasons"`
	Gaps           []string      `json:"gaps,omitempty"`
}

func builtinRecipes() []MotionRecipe {
	return []MotionRecipe{
		{
			ID:                    "recipe-3d-product-explainer",
			Version:               "1.0.0",
			WorkTypes:             []string{"3d-product-explainer"},
			Title:                 "Exploded Hardware & Mechanical Principle Breakdown",
			Summary:               "Layered isometric/orthographic cutaway with phased mechanical separation and anchored SVG technical callouts.",
			RecommendedSkills:     []string{"industrial-breakdown"},
			KnowledgeTopics:       []string{"camera-and-space", "layout-and-composition"},
			CaseTags:              []string{"exploded", "hardware", "product", "engineering"},
			RecommendedPrimitives: []string{"explodeLayers", "drawSvgPath", "cameraPush", "splitTextReveal"},
			PacingAndCamera:       "Establish assembled silhouette (0-20%) -> phased vertical/isometric layer separation with gentle dolly-in (20-55%) -> sequential component callout highlights (55-82%) -> clean reassembly lockup (82-100%).",
			Avoid:                 []string{"web dashboard card grids", "floating unanchored callout lines", "claiming real WebGL 3D when using 2D SVG/CSS layers"},
			License:               "MIT",
		},
		{
			ID:                    "recipe-card-product-show",
			Version:               "1.0.0",
			WorkTypes:             []string{"card-product-show"},
			Title:                 "Tactile Product Feature Card Showcase",
			Summary:               "Focused hero product frame paired with restrained floating metric badges and tactile spring choreography.",
			RecommendedSkills:     []string{"brand-typography"},
			KnowledgeTopics:       []string{"layout-and-composition", "motion-principles"},
			CaseTags:              []string{"product", "card", "ui", "showcase"},
			RecommendedPrimitives: []string{"staggerCards", "heroParallax", "countUp", "splitTextReveal"},
			PacingAndCamera:       "Hero frame lift with subtle parallax (0-25%) -> 2-3 staggered feature callouts with live metric roll (25-70%) -> balanced product + headline lockup (70-100%).",
			Avoid:                 []string{"dense 6-card SaaS walls", "tiny unreadable micro-copy", "overlapping floating badges over the main title"},
			License:               "MIT",
		},
		{
			ID:                    "recipe-knowledge-explainer",
			Version:               "1.0.0",
			WorkTypes:             []string{"knowledge-explainer"},
			Title:                 "Editorial Knowledge, Diagram & Map Explainer",
			Summary:               "Information-first editorial storytelling with disciplined typographic hierarchy, progressive diagrams/routes, and generous margins.",
			RecommendedSkills:     []string{"editorial-explainer"},
			KnowledgeTopics:       []string{"typography-hierarchy", "layout-and-composition", "visual-storytelling"},
			CaseTags:              []string{"explainer", "knowledge", "editorial", "diagram", "data"},
			RecommendedPrimitives: []string{"maskReveal", "drawSvgPath", "splitTextReveal", "wipeTransition"},
			PacingAndCamera:       "Immediate thesis hook (0-22%) -> progressive diagram/route/data reveal in 2 clear steps (22-75%) -> crisp takeaway seal/summary hold (75-100%).",
			Avoid:                 []string{"dumping all annotations at t=0", "dark neon tech clichés when editorial/historical clarity is requested", "crossing tangled connector arrows"},
			License:               "MIT",
		},
		{
			ID:                    "recipe-brand-narrative",
			Version:               "1.0.0",
			WorkTypes:             []string{"brand-narrative"},
			Title:                 "Editorial & Minimalist Brand Narrative",
			Summary:               "Bold typographic rhythm, sculptural color/shape continuity, and restrained spatial framing tailored to brand voice.",
			RecommendedSkills:     []string{"brand-typography"},
			KnowledgeTopics:       []string{"typography-hierarchy", "camera-and-space", "visual-design"},
			CaseTags:              []string{"brand", "minimal", "keynote", "narrative", "transition"},
			RecommendedPrimitives: []string{"splitTextReveal", "wipeTransition", "maskReveal", "lightSweep", "cameraPush"},
			PacingAndCamera:       "Monumental opening statement (0-30%) -> continuous directional color/shape wipe into proof act (30-68%) -> poised brand lockup held >=1.0s (68-100%).",
			Avoid:                 []string{"generic glassmorphic widgets", "unmotivated floating particles", "weak foreground/background contrast"},
			License:               "MIT",
		},
		{
			ID:                    "recipe-logo-intro",
			Version:               "1.0.0",
			WorkTypes:             []string{"logo-intro"},
			Title:                 "Focused Brand Logo Ident & Specular Reveal",
			Summary:               "Compact, high-craft emblem convergence with diagonal light sweep and a single clean tagline resolve.",
			RecommendedSkills:     []string{"brand-typography"},
			KnowledgeTopics:       []string{"motion-principles", "visual-design"},
			CaseTags:              []string{"logo", "brand", "intro", "reveal"},
			RecommendedPrimitives: []string{"drawSvgPath", "lightSweep", "glowPulse", "cameraPush"},
			PacingAndCamera:       "Anticipation geometry converge (0-28%) -> logo mark reveal + specular sweep (28-68%) -> tagline lockup & calm hold (68-100%).",
			Avoid:                 []string{"stretching uploaded logo aspect ratio", "cramming multi-paragraph copy into a short ident"},
			License:               "MIT",
		},
		{
			ID:                    "recipe-app-feature-demo",
			Version:               "1.0.0",
			WorkTypes:             []string{"app-feature-demo"},
			Title:                 "Focused App Interaction Walkthrough",
			Summary:               "Enlarged, legible product viewport showcasing one clear user action via curved cursor travel, click feedback, and state confirmation.",
			RecommendedSkills:     []string{"editorial-explainer"},
			KnowledgeTopics:       []string{"layout-and-composition", "camera-and-space"},
			CaseTags:              []string{"app", "ui", "interaction", "workflow"},
			RecommendedPrimitives: []string{"cameraPush", "staggerCards", "maskReveal"},
			PacingAndCamera:       "Clean app frame entry (0-22%) -> smooth cursor glide + tactile click + camera focus zoom on active control (22-68%) -> confirmation toast & pull-back (68-100%).",
			Avoid:                 []string{"miniature full-page screenshots with illegible text", "teleporting cursor jumps"},
			License:               "MIT",
		},
		{
			ID:                    "recipe-pixel-explainer",
			Version:               "1.0.0",
			WorkTypes:             []string{"pixel-explainer"},
			Title:                 "Crisp Pixel-Art & Retro HUD Explainer",
			Summary:               "Integer-aligned pixel stage with stepped retro motion cadence, clean dialog framing, and crisp status bars.",
			RecommendedSkills:     []string{"editorial-explainer"},
			KnowledgeTopics:       []string{"layout-and-composition", "quality-and-performance"},
			CaseTags:              []string{"pixel", "retro", "explainer", "game"},
			RecommendedPrimitives: []string{"barChartGrow", "staggerCards", "wipeTransition"},
			PacingAndCamera:       "Title badge & pixel hero hop (0-25%) -> stepped dialog beats & bar fills (25-72%) -> achievement lockup (72-100%).",
			Avoid:                 []string{"blurry anti-aliased glow gradients", "cramped dense dialog walls"},
			License:               "MIT",
		},
		{
			ID:                    "recipe-festive-card",
			Version:               "1.0.0",
			WorkTypes:             []string{"festive-card"},
			Title:                 "Festive Greeting & Ceremonial Invitation Card",
			Summary:               "Warm celebratory framing with ornamental border draw, layered emblem/motif reveal, and centered blessing typography.",
			RecommendedSkills:     []string{"brand-typography"},
			KnowledgeTopics:       []string{"typography-hierarchy", "layout-and-composition"},
			CaseTags:              []string{"brand", "editorial", "reveal", "typography"},
			RecommendedPrimitives: []string{"drawSvgPath", "maskReveal", "lightSweep", "splitTextReveal"},
			PacingAndCamera:       "Ornamental frame/motif draw (0-28%) -> festive centerpiece bloom + headline reveal (28-68%) -> warm blessing & signature hold (68-100%).",
			Avoid:                 []string{"chaotic overlapping confetti over greeting text", "cold corporate dashboard aesthetics"},
			License:               "MIT",
		},
		{
			ID:                    "recipe-miniature-diorama",
			Version:               "1.0.0",
			WorkTypes:             []string{"miniature-diorama"},
			Title:                 "Layered Paper-Craft & Isometric Miniature Diorama",
			Summary:               "Multi-plane depth staging with tactile layered silhouettes, soft drop shadows, and smooth parallax camera drift.",
			RecommendedSkills:     []string{"industrial-breakdown"},
			KnowledgeTopics:       []string{"camera-and-space", "layout-and-composition"},
			CaseTags:              []string{"3d", "parallax", "product", "architecture"},
			RecommendedPrimitives: []string{"heroParallax", "explodeLayers", "cameraPush", "maskReveal"},
			PacingAndCamera:       "Base plane unfolds (0-25%) -> layered midground/foreground paper planes rise with parallax (25-68%) -> gentle camera push-in & title settle (68-100%).",
			Avoid:                 []string{"flat single-plane clip art without depth separation", "excessive shadow blur obscuring shapes"},
			License:               "MIT",
		},
		{
			ID:                    "recipe-web-portfolio-recap",
			Version:               "1.0.0",
			WorkTypes:             []string{"web-portfolio-recap"},
			Title:                 "Editorial Web Portfolio & Year-in-Review Recap",
			Summary:               "Scroll-inspired chapter transitions combining bold KPI milestones, clean project highlights, and cohesive typographic pacing.",
			RecommendedSkills:     []string{"brand-typography", "editorial-explainer"},
			KnowledgeTopics:       []string{"typography-hierarchy", "camera-and-space", "visual-storytelling"},
			CaseTags:              []string{"data", "keynote", "brand", "showcase"},
			RecommendedPrimitives: []string{"wipeTransition", "countUp", "staggerCards", "splitTextReveal"},
			PacingAndCamera:       "Chapter opener headline (0-24%) -> vertical/horizontal scroll-wipe into KPI counters & highlight frames (24-72%) -> signature closing lockup (72-100%).",
			Avoid:                 []string{"cramming 10 tiny thumbnails onto one screen", "abrupt hard cuts without scroll/wipe momentum"},
			License:               "MIT",
		},
	}
}

// RouteRecipe selects the best matching lightweight MotionRecipe for the given
// workType and available tools. Never fabricates a match when workType is unknown
// or general; explicitly records tool/capability gaps when unmet.
func (r *Registry) RouteRecipe(workType string, secondaryTypes []string, availableTools []string) RecipeRouteResult {
	wt := strings.ToLower(strings.TrimSpace(workType))
	res := RecipeRouteResult{
		WorkType:       wt,
		SecondaryTypes: append([]string(nil), secondaryTypes...),
		Reasons:        make([]string, 0, 4),
		Gaps:           make([]string, 0, 2),
	}

	if wt == "" || wt == "general" {
		res.Matched = false
		res.FallbackReason = "no_specific_work_type_fallback_general"
		res.Reasons = append(res.Reasons, "generic or unspecified work type; using general task routing without forcing a recipe")
		return res
	}

	if wt == "music-visualizer" {
		res.Matched = false
		res.FallbackReason = "audio_analysis_capability_gap_fallback_general"
		res.Reasons = append(res.Reasons, "music/audio visualizer detected; no real-time audio spectrum analysis runtime available, falling back to procedural visual rhythm")
		res.Gaps = append(res.Gaps, "real-time-audio-analysis-unavailable")
		return res
	}

	toolSet := make(map[string]bool, len(availableTools))
	for _, t := range availableTools {
		toolSet[strings.ToLower(strings.TrimSpace(t))] = true
	}

	for i := range r.recipes {
		rec := &r.recipes[i]
		for _, candidateWT := range rec.WorkTypes {
			if strings.EqualFold(candidateWT, wt) {
				// Verify required tools if declared
				missingTools := make([]string, 0)
				if len(toolSet) > 0 {
					for _, req := range rec.RequiredTools {
						if !toolSet[strings.ToLower(req)] {
							missingTools = append(missingTools, req)
						}
					}
				}
				if len(missingTools) > 0 {
					res.Matched = false
					res.FallbackReason = "missing_required_tools_fallback_general"
					res.Gaps = append(res.Gaps, "missing-tools:"+strings.Join(missingTools, ","))
					res.Reasons = append(res.Reasons, "matched recipe "+rec.ID+" skipped due to unavailable tools: "+strings.Join(missingTools, ", "))
					return res
				}
				cp := *rec
				res.Matched = true
				res.Recipe = &cp
				res.Confidence = 0.88
				res.Reasons = append(res.Reasons, "matched lightweight recipe "+rec.ID+" for workType="+wt)
				if len(secondaryTypes) > 0 {
					res.Reasons = append(res.Reasons, "secondary work types will supplement retrieval within shared stage budget: "+strings.Join(secondaryTypes, ", "))
				}
				return res
			}
		}
	}

	res.Matched = false
	res.FallbackReason = "unmapped_work_type_fallback_general"
	res.Reasons = append(res.Reasons, "no recipe registered for workType="+wt+"; falling back to general task routing")
	return res
}
