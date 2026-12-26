package resources

import "strings"

// MotionRecipe connects a recognized work type to recommended skills, knowledge
// topics, verified primitives, creative pacing/camera guidance, and (in Q5)
// optional curated visual references & executable cases (filtered through the
// strict production admission gate). Recipes are creative methodologies, never
// rigid templates forcing unrequested visual motifs.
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
	// Q5 Curated Recipe Methodology Extensions
	NarrativeOptions       []string `json:"narrativeOptions,omitempty"`
	CompositionRules       []string `json:"compositionRules,omitempty"`
	TypographyHierarchy    string   `json:"typographyHierarchy,omitempty"`
	TransitionCombos       []string `json:"transitionCombos,omitempty"`
	VisualReferenceIDs     []string `json:"visualReferenceIds,omitempty"`
	ExecutableCaseIDs      []string `json:"executableCaseIds,omitempty"`
	CapabilityRequirements []string `json:"capabilityRequirements,omitempty"`
	FallbackPlan           string   `json:"fallbackPlan,omitempty"`
	ParameterizableAxes    []string `json:"parameterizableAxes,omitempty"`
	AntiTemplateGuard      []string `json:"antiTemplateGuard,omitempty"`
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
			ID:                     "recipe-3d-product-explainer",
			Version:                "2.0.0",
			WorkTypes:              []string{"3d-product-explainer"},
			Title:                  "Exploded Hardware & Mechanical Principle Breakdown",
			Summary:                "Layered isometric/orthographic cutaway with phased mechanical separation and anchored SVG technical callouts.",
			RecommendedSkills:      []string{"industrial-breakdown"},
			KnowledgeTopics:        []string{"camera-and-space", "layout-and-composition"},
			CaseTags:               []string{"exploded", "hardware", "product", "engineering"},
			RecommendedPrimitives:  []string{"explodeLayers", "drawSvgPath", "cameraPush", "splitTextReveal"},
			PacingAndCamera:        "Establish assembled silhouette (0-20%) -> phased vertical/isometric layer separation with gentle dolly-in (20-55%) -> sequential component callout highlights (55-82%) -> clean reassembly lockup (82-100%).",
			Avoid:                  []string{"web dashboard card grids", "floating unanchored callout lines", "claiming real WebGL 3D when using 2D SVG/CSS layers"},
			License:                "MIT",
			NarrativeOptions:       []string{"assembled-explode-reassemble", "dual-viewport-orthographic-cross-section", "signal-and-power-flow-cutaway"},
			CompositionRules:       []string{"reserve >=7% safe margin", "separate hero subject zone (left 50-55%) from dedicated non-crossing callout rail (right 30-35%)", "keep all internal parts hidden until outer housing opens"},
			TypographyHierarchy:    "Crisp technical sans title + compact monospace spec callouts (>=4.5:1 contrast)",
			TransitionCombos:       []string{"assembled hold -> phased axis separation -> spotlight focus -> clean reassembly"},
			VisualReferenceIDs:     []string{"ref-b01-optical-cutaway", "ref-b01-exploded-energy-core"},
			ExecutableCaseIDs:      []string{"ref-b01-optical-cutaway", "ref-b01-exploded-energy-core"},
			CapabilityRequirements: []string{"gsap-svg"},
			FallbackPlan:           "When true 3D is unavailable, render clean isometric or orthographic layered SVG with honest 2.5D depth staging.",
			ParameterizableAxes:    []string{"subject", "palette", "aspectRatio", "duration", "layerCount"},
			AntiTemplateGuard:      []string{"user subject and palette always override reference colors", "never force a fixed camera lens or battery product on unrelated hardware prompts"},
		},
		{
			ID:                     "recipe-card-product-show",
			Version:                "2.0.0",
			WorkTypes:              []string{"card-product-show"},
			Title:                  "Tactile Product Feature Card Showcase",
			Summary:                "Focused hero product frame paired with restrained floating metric badges and tactile spring choreography.",
			RecommendedSkills:      []string{"brand-typography"},
			KnowledgeTopics:        []string{"layout-and-composition", "motion-principles"},
			CaseTags:               []string{"product", "card", "ui", "showcase"},
			RecommendedPrimitives:  []string{"staggerCards", "heroParallax", "countUp", "splitTextReveal"},
			PacingAndCamera:        "Hero frame lift with subtle parallax (0-25%) -> 2-3 staggered feature callouts with live metric roll (25-70%) -> balanced product + headline lockup (70-100%).",
			Avoid:                  []string{"dense 6-card SaaS walls", "tiny unreadable micro-copy", "overlapping floating badges over the main title"},
			License:                "MIT",
			NarrativeOptions:       []string{"hero-product-plus-metric-pills", "before-after-value-split", "feature-spotlight-sequence"},
			CompositionRules:       []string{"one unmistakable hero frame occupying 45-55% of stage", "at most 3 floating spec pills aligned on clear grid rails", "keep >=7% safe margin"},
			TypographyHierarchy:    "Bold display headline + tabular-nums KPI counters + short 2-4 word micro-labels",
			TransitionCombos:       []string{"tactile elevation entrance -> gentle parallax drift -> clean lockup hold"},
			VisualReferenceIDs:     []string{"ref-card-product-hero"},
			ExecutableCaseIDs:      []string{"ref-card-product-hero"},
			CapabilityRequirements: []string{"gsap-html", "gsap-svg"},
			FallbackPlan:           "Adapt smoothly across 16:9, 9:16, and 1:1 by stacking hero above spec pills on portrait canvases.",
			ParameterizableAxes:    []string{"productSubject", "palette", "aspectRatio", "metricCount", "tone"},
			AntiTemplateGuard:      []string{"never force SaaS card grids when the user asks for an editorial or narrative showcase", "user brand colors always override reference palette"},
		},
		{
			ID:                     "recipe-knowledge-explainer",
			Version:                "2.0.0",
			WorkTypes:              []string{"knowledge-explainer"},
			Title:                  "Editorial Knowledge, Diagram & Map Explainer",
			Summary:                "Information-first editorial storytelling with disciplined typographic hierarchy, progressive diagrams/routes, and generous margins.",
			RecommendedSkills:      []string{"editorial-explainer"},
			KnowledgeTopics:        []string{"typography-hierarchy", "layout-and-composition", "visual-storytelling"},
			CaseTags:               []string{"explainer", "knowledge", "editorial", "diagram", "data"},
			RecommendedPrimitives:  []string{"maskReveal", "drawSvgPath", "splitTextReveal", "wipeTransition"},
			PacingAndCamera:        "Immediate thesis hook (0-22%) -> progressive diagram/route/data reveal in 2-3 clear steps (22-75%) -> crisp takeaway summary hold (75-100%).",
			Avoid:                  []string{"dumping all annotations at t=0", "dark neon tech clichés when editorial/historical clarity is requested", "crossing tangled connector arrows", "unrequested decorative stamps or ghosted duplicate text"},
			License:                "MIT",
			NarrativeOptions:       []string{"thesis-mechanism-summary", "three-step-causal-flow", "timeline-or-route-progression"},
			CompositionRules:       []string{"asymmetric 60/40 or clean horizontal 3-stage flow", "strictly non-overlapping diagram nodes and captions", "generous 30-40% negative space"},
			TypographyHierarchy:    "Clear editorial thesis title + numbered stage headers + concise single-line annotations",
			TransitionCombos:       []string{"masked headline entry -> progressive SVG path draw -> deliberate readability hold"},
			VisualReferenceIDs:     []string{"ref-b02-diagram-mechanism"},
			ExecutableCaseIDs:      []string{"ref-b02-diagram-mechanism"},
			CapabilityRequirements: []string{"gsap-svg", "gsap-html"},
			FallbackPlan:           "Works cleanly on pure-text models via structured layout zone proportions and non-crossing diagram node coordinates.",
			ParameterizableAxes:    []string{"topic", "stepCount", "palette", "aspectRatio", "diagramType"},
			AntiTemplateGuard:      []string{"never add unrequested ink seals, stamps, or ghosted duplicate text (allow them only when explicitly requested by the user)"},
		},
		{
			ID:                     "recipe-brand-narrative",
			Version:                "2.0.0",
			WorkTypes:              []string{"brand-narrative"},
			Title:                  "Editorial & Minimalist Brand Narrative",
			Summary:                "Bold typographic rhythm, sculptural color/shape continuity, and restrained spatial framing tailored to brand voice.",
			RecommendedSkills:      []string{"brand-typography"},
			KnowledgeTopics:        []string{"typography-hierarchy", "camera-and-space", "visual-design"},
			CaseTags:               []string{"brand", "minimal", "keynote", "narrative", "transition"},
			RecommendedPrimitives:  []string{"splitTextReveal", "wipeTransition", "maskReveal", "lightSweep", "cameraPush"},
			PacingAndCamera:        "Monumental opening statement (0-30%) -> continuous directional color/shape wipe into proof act (30-68%) -> poised brand lockup held >=1.0s (68-100%).",
			Avoid:                  []string{"generic glassmorphic widgets", "unmotivated floating particles", "weak foreground/background contrast"},
			License:                "MIT",
			NarrativeOptions:       []string{"three-act-manifesto-wipe", "magazine-editorial-spread", "geometric-metaphor-resolve"},
			CompositionRules:       []string{"Swiss editorial grid with strong scale contrast", "single focal statement per act", "deliberate >=1.0s calm final hold"},
			TypographyHierarchy:    "Oversized display statement + refined uppercase eyebrow + restrained closing lockup",
			TransitionCombos:       []string{"directional geometric mask wipe -> scale match-cut -> poised brand settle"},
			VisualReferenceIDs:     []string{"ref-b03-editorial-brand"},
			ExecutableCaseIDs:      []string{"ref-b03-editorial-brand"},
			CapabilityRequirements: []string{"gsap-html", "gsap-svg"},
			FallbackPlan:           "Adapts cleanly to both light editorial and dark luxury palettes dictated by the user prompt.",
			ParameterizableAxes:    []string{"brandVoice", "palette", "aspectRatio", "actCount"},
			AntiTemplateGuard:      []string{"never lock into one color scheme or fixed magazine masthead; adapt grid and tone to user intent"},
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
			ID:                     "recipe-festive-card",
			Version:                "2.0.0",
			WorkTypes:              []string{"festive-card"},
			Title:                  "Festive Greeting & Ceremonial Invitation Card",
			Summary:                "Warm celebratory framing with ornamental border draw, layered emblem/motif reveal, and centered blessing typography.",
			RecommendedSkills:      []string{"brand-typography"},
			KnowledgeTopics:        []string{"typography-hierarchy", "layout-and-composition"},
			CaseTags:               []string{"brand", "editorial", "reveal", "typography"},
			RecommendedPrimitives:  []string{"drawSvgPath", "maskReveal", "lightSweep", "splitTextReveal"},
			PacingAndCamera:        "Ornamental frame/motif draw (0-28%) -> festive centerpiece bloom + headline reveal (28-68%) -> warm blessing & signature hold (68-100%).",
			Avoid:                  []string{"chaotic overlapping confetti over greeting text", "cold corporate dashboard aesthetics"},
			License:                "MIT",
			NarrativeOptions:       []string{"ceremonial-border-and-centerpiece", "folded-invitation-reveal", "seasonal-emblem-bloom"},
			CompositionRules:       []string{"symmetrical ceremonial framing with >=10% outer border breathing room", "clear unoccluded center band for greeting typography"},
			TypographyHierarchy:    "Ceremonial display greeting + delicate date/occasion eyebrow + clean signature footer",
			TransitionCombos:       []string{"ornamental SVG path draw -> layered radial mask bloom -> diagonal specular sweep"},
			VisualReferenceIDs:     []string{"ref-festive-ceremonial-card"},
			ExecutableCaseIDs:      []string{"ref-festive-ceremonial-card"},
			CapabilityRequirements: []string{"gsap-svg", "gsap-html"},
			FallbackPlan:           "Supports any cultural festival or milestone theme by parameterizing border geometry and color roles.",
			ParameterizableAxes:    []string{"occasion", "palette", "motifGeometry", "aspectRatio"},
			AntiTemplateGuard:      []string{"never hardcode a single holiday palette (e.g. red-gold) when the user specifies another festival or occasion"},
		},
		{
			ID:                     "recipe-miniature-diorama",
			Version:                "2.0.0",
			WorkTypes:              []string{"miniature-diorama"},
			Title:                  "Layered Paper-Craft & Isometric Miniature Diorama",
			Summary:                "Multi-plane depth staging with tactile layered silhouettes, soft drop shadows, and smooth parallax camera drift.",
			RecommendedSkills:      []string{"industrial-breakdown"},
			KnowledgeTopics:        []string{"camera-and-space", "layout-and-composition"},
			CaseTags:               []string{"3d", "parallax", "product", "architecture"},
			RecommendedPrimitives:  []string{"heroParallax", "explodeLayers", "cameraPush", "maskReveal"},
			PacingAndCamera:        "Base plane unfolds (0-25%) -> layered midground/foreground paper planes rise with parallax (25-68%) -> gentle camera push-in & title settle (68-100%).",
			Avoid:                  []string{"flat single-plane clip art without depth separation", "excessive shadow blur obscuring shapes"},
			License:                "MIT",
			NarrativeOptions:       []string{"pop-up-paper-planes-rise", "layered-landscape-parallax-drift", "architectural-silhouette-diorama"},
			CompositionRules:       []string{"4-5 distinct depth planes (sky/far/mid/hero/foreground) with progressive tonal contrast", "soft directional paper shadow separating adjacent layers", "uncluttered title zone in upper sky plane"},
			TypographyHierarchy:    "Refined editorial title perched in clean upper depth band + subtle subtitle",
			TransitionCombos:       []string{"staggered depth-plane rise -> multi-speed parallax drift -> gentle camera focus"},
			VisualReferenceIDs:     []string{"ref-papercraft-diorama"},
			ExecutableCaseIDs:      []string{"ref-papercraft-diorama"},
			CapabilityRequirements: []string{"gsap-svg"},
			FallbackPlan:           "Honestly staged as 2.5D layered SVG paper-craft without claiming WebGL 3D.",
			ParameterizableAxes:    []string{"sceneTheme", "depthPlaneCount", "lightingMood", "aspectRatio"},
			AntiTemplateGuard:      []string{"never reuse a fixed pavilion or landscape silhouette for unrelated diorama subjects"},
		},
		{
			ID:                     "recipe-web-portfolio-recap",
			Version:                "2.0.0",
			WorkTypes:              []string{"web-portfolio-recap"},
			Title:                  "Editorial Web Portfolio & Year-in-Review Recap",
			Summary:                "Scroll-inspired chapter transitions combining bold KPI milestones, clean project highlights, and cohesive typographic pacing.",
			RecommendedSkills:      []string{"brand-typography", "editorial-explainer"},
			KnowledgeTopics:        []string{"typography-hierarchy", "camera-and-space", "visual-storytelling"},
			CaseTags:               []string{"data", "keynote", "brand", "showcase"},
			RecommendedPrimitives:  []string{"wipeTransition", "countUp", "staggerCards", "splitTextReveal"},
			PacingAndCamera:        "Chapter opener headline (0-24%) -> vertical/horizontal scroll-wipe into KPI counters & highlight frames (24-72%) -> signature closing lockup (72-100%).",
			Avoid:                  []string{"cramming 10 tiny thumbnails onto one screen", "abrupt hard cuts without scroll/wipe momentum"},
			License:                "MIT",
			NarrativeOptions:       []string{"chapter-scroll-kpi-highlights", "editorial-case-reel", "milestone-timeline-recap"},
			CompositionRules:       []string{"clean chapter header bar with progress indicator", "at most 3 highlight frames or 3 KPI columns per act", "generous whitespace avoiding miniature illegible grids"},
			TypographyHierarchy:    "Editorial chapter index + bold tabular KPI numbers + crisp project captions",
			TransitionCombos:       []string{"vertical/horizontal scroll-wipe -> staggered chart & card reveal -> signature closing hold"},
			VisualReferenceIDs:     []string{"ref-web-portfolio-recap"},
			ExecutableCaseIDs:      []string{"ref-web-portfolio-recap"},
			CapabilityRequirements: []string{"gsap-html", "gsap-svg"},
			FallbackPlan:           "Cleanly adapts between widescreen 16:9 web-showcase and vertical 9:16 mobile recap.",
			ParameterizableAxes:    []string{"recapTopic", "chapterCount", "palette", "aspectRatio"},
			AntiTemplateGuard:      []string{"never force fixed year numbers or placeholder portfolio names; bind strictly to user prompt content"},
		},
	}
}

// GetRecipe looks up a trusted built-in recipe by exact ID (case-insensitive trimmed).
func (r *Registry) GetRecipe(id string) (MotionRecipe, bool) {
	want := strings.ToLower(strings.TrimSpace(id))
	if want == "" {
		return MotionRecipe{}, false
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, rec := range r.recipes {
		if strings.ToLower(strings.TrimSpace(rec.ID)) == want {
			return rec, true
		}
	}
	return MotionRecipe{}, false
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
