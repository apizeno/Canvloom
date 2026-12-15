package resources

// KnowledgeEntry represents a curated, versioned domain knowledge item injected
// into the Motion Agent on demand.
type KnowledgeEntry struct {
	ID                string   `json:"id"`
	Title             string   `json:"title"`
	Topic             string   `json:"topic"` // visual-design | motion-principles | camera-and-space | visual-storytelling | technical-implementation | quality-and-performance | layout-and-composition | typography-hierarchy | defect-repair | external-knowledge
	Tags              []string `json:"tags"`
	Language          string   `json:"language,omitempty"` // zh | en | bilingual
	Summary           string   `json:"summary"`
	Rules             []string `json:"rules"`
	AntiPatterns      []string `json:"antiPatterns"`
	ApplicableTasks   []string `json:"applicableTasks,omitempty"`
	ApplicableStyles  []string `json:"applicableStyles,omitempty"`
	AntiTriggers      []string `json:"antiTriggers,omitempty"`
	DefectTypes       []string `json:"defectTypes,omitempty"`
	Stages            []string `json:"stages,omitempty"` // planning | implementing | repair
	ApplicableEngines []string `json:"applicableEngines"`
	Required          bool     `json:"required,omitempty"` // true for mandatory core runtime contract
	LegacyBaseline    bool     `json:"legacyBaseline,omitempty"`
	Source            string   `json:"source,omitempty"`     // builtin | m8_approved
	SourceKind        string   `json:"sourceKind,omitempty"` // original M8 candidate kind: knowledge | skill | primitive | case
	SourceURL         string   `json:"sourceUrl,omitempty"`
	ReviewedAt        string   `json:"reviewedAt,omitempty"`
	TagsDerived       bool     `json:"tagsDerived,omitempty"`
	SanitizedMarkers  []string `json:"sanitizedMarkers,omitempty"`
	Version           string   `json:"version"`
	License           string   `json:"license"`
	ValidationStatus  string   `json:"validationStatus"`
}

func builtinKnowledge() []KnowledgeEntry {
	return []KnowledgeEntry{
		{
			ID:       "kb-visual-design",
			Title:    "Visual Hierarchy, Palette & Negative Space",
			Topic:    "visual-design",
			Tags:     []string{"design", "layout", "typography", "color", "palette", "contrast", "minimal", "editorial", "brand", "poster"},
			Language: "bilingual",
			Summary:  "Establish a single unmistakable focal point per scene using scale contrast, deliberate negative space (30-45%), and a disciplined 3-role palette (canvas/surface, ink/primary, accent).",
			Rules: []string{
				"Reserve generous breathing room appropriate to the brief's density; keep all essential typography inside safe margins.",
				"Maintain >= 4.5:1 contrast for body/annotations and >= 3:1 for display titles.",
				"Use at most 2 type roles (display + mono/technical caption) with clear size hierarchy.",
				"Respect user-specified colors, brand assets, or light/editorial themes; never force dark neon backgrounds.",
			},
			AntiPatterns: []string{
				"Generic web dashboard cards or boxed grids when the prompt asks for storytelling or product visuals.",
				"Competing neon gradients and decorative glows that wash out the primary subject.",
			},
			Stages:            []string{"planning", "implementing"},
			ApplicableEngines: []string{"gsap-html", "gsap-svg", "gsap-canvas"},
			LegacyBaseline:    true,
			Source:            "builtin",
			Version:           "1.1.0",
			License:           "Apache-2.0",
			ValidationStatus:  "verified",
		},
		{
			ID:       "kb-motion-principles",
			Title:    "Physical Motion Language, Easing & Stagger Rhythm",
			Topic:    "motion-principles",
			Tags:     []string{"motion", "easing", "rhythm", "timing", "stagger", "choreography", "logo", "reveal", "kinetic", "spring"},
			Language: "bilingual",
			Summary:  "Choreograph motion with anticipation, primary impulse, follow-through, and readable settle windows instead of uniform linear fades.",
			Rules: []string{
				"Use crisp deceleration (power3.out / expo.out) for arrivals, swift acceleration (power2.in) for exits, and subtle overshoot (back.out(1.25)) only for tactile UI/badge pops.",
				"Stagger secondary elements by 0.05s-0.11s so the viewer's eye follows a clear directional vector.",
				"Hold key headlines and data callouts readable for at least 1.2s-1.8s (scaled to duration) before transitioning.",
				"Vary motion curves by object mass: heavy structures move slower with firm settle; light accents react quicker.",
			},
			AntiPatterns: []string{
				"Uniform opacity-only fade-ins applied identically to every element.",
				"Continuous jitter or competing idle loops that distract from the hero beat.",
			},
			Stages:            []string{"planning", "implementing"},
			ApplicableEngines: []string{"gsap-html", "gsap-svg", "gsap-canvas"},
			LegacyBaseline:    true,
			Source:            "builtin",
			Version:           "1.1.0",
			License:           "Apache-2.0",
			ValidationStatus:  "verified",
		},
		{
			ID:       "kb-camera-and-space",
			Title:    "Camera Staging, Parallax & Spatial Continuity",
			Topic:    "camera-and-space",
			Tags:     []string{"camera", "3d", "exploded", "parallax", "hardware", "product", "architecture", "space", "depth", "orbit", "zoom", "diorama"},
			Language: "bilingual",
			Summary:  "Create spatial depth through layered foreground/midground/background parallax, deliberate push/pull camera moves, and continuous match-cut transitions.",
			Rules: []string{
				"Anchor a shared stage wrapper for subtle camera push-in (scale 1.0 -> 1.06) or lateral pan so scenes feel filmed rather than pasted.",
				"Separate depth planes with distinct motion speeds (background 0.35x, hero 1.0x, foreground accents 1.35x).",
				"For exploded hardware or architecture views, separate layers along a clear isometric or vertical axis before revealing callout leader lines.",
				"Keep at least one shared geometric, color, or directional anchor across consecutive scene transitions.",
			},
			AntiPatterns: []string{
				"Hard cuts to blank black frames between scenes.",
				"Claiming true WebGL 3D when rendering 2D CSS transforms without honest depth staging.",
			},
			ApplicableTasks:   []string{"3d-product-explainer", "miniature-diorama", "card-product-show"},
			Stages:            []string{"planning", "implementing"},
			ApplicableEngines: []string{"gsap-html", "gsap-svg", "gsap-canvas"},
			LegacyBaseline:    true,
			Source:            "builtin",
			Version:           "1.1.0",
			License:           "Apache-2.0",
			ValidationStatus:  "verified",
		},
		{
			ID:       "kb-visual-storytelling",
			Title:    "Visual Storytelling & Scene Beat Architecture",
			Topic:    "visual-storytelling",
			Tags:     []string{"story", "narrative", "explainer", "knowledge", "brand", "keynote", "intro", "data", "chart", "app", "history", "map"},
			Language: "bilingual",
			Summary:  "Structure every motion piece into clear narrative acts: Hook/Establish -> Build/Explain -> Climax/Proof -> Clean Resolution.",
			Rules: []string{
				"Open with an immediate visual hook within the first 0.3s-0.6s (never leave frame 0 empty).",
				"Assign each scene exactly one communicative job (establish subject, reveal mechanism, prove metric, or resolve brand).",
				"Scale scene count to duration: 5s -> 2-3 scenes, 8s-12s -> 3-4 scenes, 15s+ -> 4-6 scenes.",
				"End with a balanced hero lockup held steady for the final 0.8s-1.2s so the frame lands cleanly.",
			},
			AntiPatterns: []string{
				"Cramming all copy, metrics, and diagrams onto screen simultaneously in scene 1.",
				"Leaving overlapping exit elements behind the next scene's headline.",
			},
			Stages:            []string{"planning"},
			ApplicableEngines: []string{"gsap-html", "gsap-svg", "gsap-canvas"},
			LegacyBaseline:    true,
			Source:            "builtin",
			Version:           "1.1.0",
			License:           "Apache-2.0",
			ValidationStatus:  "verified",
		},
		{
			ID:       "kb-technical-implementation",
			Title:    "Deterministic GSAP 3 & Canvloom Trusted Runtime Contract",
			Topic:    "technical-implementation",
			Tags:     []string{"gsap", "svg", "canvas", "deterministic", "timeline", "runtime", "primitives", "seek", "export", "code"},
			Language: "bilingual",
			Summary:  "Bind every visual change to a paused master GSAP timeline registered via window.CanvloomMotion.registerTimeline(tl, DURATION) so preview scrubbing, keyframe audit, and MP4 export are 100% deterministic.",
			Rules: []string{
				"Load ONLY local runtime scripts: `/motion/gsap.min.js`, `/motion/canvloom-runtime.js`, and `/motion/canvloom-primitives.js` (strict sandbox=\"allow-scripts\", NO allow-same-origin, NO external CDNs or network fetches).",
				"Create ONE paused master timeline `const tl = gsap.timeline({ paused: true });` matching the target duration and register it with `window.CanvloomMotion.registerTimeline(tl, DURATION);`.",
				"Never use `setInterval`, `setTimeout`, unseeded `Math.random()`, `Date.now()`, `fetch()`, or `XMLHttpRequest`; use `const rng = window.CanvloomMotion.createRng(SEED);` for deterministic procedural visuals.",
				"Use ONLY verified `window.CanvloomPrimitives` helpers (`splitTextReveal`, `maskReveal`, `drawSvgPath`, `countUp`, `cameraPush`, `explodeLayers`, `lightSweep`, `staggerCards`, `heroParallax`, `glowPulse`, `barChartGrow`, `wipeTransition`) passing `tl` and explicit start timestamps.",
				"Use GPU-friendly transforms (`x`, `y`, `scale`, `rotation`, `opacity`, `clipPath`, SVG `strokeDashoffset`) and `box-sizing: border-box`.",
			},
			AntiPatterns: []string{
				"External CDN `<script>` tags, `fetch()`/`XHR` network calls, or remote Google Font links blocked by sandbox CSP.",
				"Unregistered timelines, `paused: false` timelines without `registerTimeline`, or hallucinated primitive names.",
				"Animating layout-thrashing properties (`width`, `height`, `top`, `left`) when transform/clipPath suffices.",
			},
			Stages:            []string{"implementing", "repair"},
			ApplicableEngines: []string{"gsap-html", "gsap-svg", "gsap-canvas"},
			Required:          true,
			LegacyBaseline:    true,
			Source:            "builtin",
			Version:           "1.2.0",
			License:           "Apache-2.0",
			ValidationStatus:  "verified",
		},
		{
			ID:       "kb-quality-and-performance",
			Title:    "Quality Guardrails, Readability & Seek Stability",
			Topic:    "quality-and-performance",
			Tags:     []string{"quality", "audit", "performance", "overflow", "clipping", "readability", "seek", "pixel", "fps"},
			Language: "bilingual",
			Summary:  "Prevent common motion defects: text clipping, mid-transition overlaps, zero-opacity frames, and non-deterministic seek drift.",
			Rules: []string{
				"Verify that seeking backward from the end to 0.5s or 50% restores exact element opacity, transforms, and SVG dash offsets.",
				"Set explicit `overflow: hidden` on `#stage` and size typography with `clamp()` or viewport-proportional units (`vmin`/`vw`) so 16:9, 9:16, and 1:1 never clip.",
				"Keep DOM/SVG node counts lean (< 180 animated nodes) to guarantee smooth 60fps playback and crisp frame capture.",
				"When a user uploads a logo URL, render it with `object-fit: contain` and graceful fallback styling so it never stretches or breaks layout.",
			},
			AntiPatterns: []string{
				"Fixed pixel coordinates assuming 1920x1080 that overflow on 9:16 portrait or 1:1 square canvases.",
				"Leaving `opacity: 0` at `t=0` with a long delay before anything appears.",
			},
			Stages:            []string{"implementing", "repair"},
			ApplicableEngines: []string{"gsap-html", "gsap-svg", "gsap-canvas"},
			LegacyBaseline:    true,
			Source:            "builtin",
			Version:           "1.1.0",
			License:           "Apache-2.0",
			ValidationStatus:  "verified",
		},
		// --- Q3-11 High-Reuse Professional Knowledge (excluded when DisableTaskRouting=true) ---
		{
			ID:       "kb-layout-safe-margins",
			Title:    "Safe-Zone Composition, Grid Partitioning & Non-Overlapping Callouts",
			Topic:    "layout-and-composition",
			Tags:     []string{"layout", "composition", "margin", "safe-margin", "callout", "grid", "alignment", "clipping", "overlap", "exploded", "diagram", "card", "editorial"},
			Language: "bilingual",
			Summary:  "Partition the canvas into explicit non-overlapping visual and text zones scaled to aspect ratio so headlines, annotations, and hero geometry never collide or clip.",
			Rules: []string{
				"Define an explicit safe zone inset (`6%-8%` horizontal, `6%-9%` vertical; wider vertical safe bands on `9:16` portrait) and keep every text node and label anchor strictly inside it.",
				"Separate hero subject zone and copy/callout zone cleanly (e.g., 60/40 asymmetric split or centered subject with dedicated outer annotation columns) rather than floating text on top of complex geometry.",
				"For technical callouts or diagram labels, route SVG elbow leader lines horizontally from distinct vertical slots spaced by at least 2.2x label line-height so adjacent labels cannot collide.",
				"Explicitly hide outgoing scene containers (`autoAlpha: 0` / `opacity: 0`) before incoming scene typography reaches full opacity to eliminate ghosted double-text overlays.",
			},
			AntiPatterns: []string{
				"Stacking badges, subtitles, and SVG callouts at overlapping absolute coordinates.",
				"Placing wide headlines near right/bottom edges without `max-width` or responsive `clamp()` sizing.",
			},
			ApplicableTasks:   []string{"3d-product-explainer", "knowledge-explainer", "card-product-show", "brand-narrative", "app-feature-demo", "web-portfolio-recap", "festive-card", "miniature-diorama"},
			Stages:            []string{"planning", "implementing"},
			ApplicableEngines: []string{"gsap-html", "gsap-svg", "gsap-canvas"},
			LegacyBaseline:    false,
			Source:            "builtin",
			Version:           "1.0.0",
			License:           "MIT",
			ValidationStatus:  "verified",
		},
		{
			ID:       "kb-typography-hierarchy",
			Title:    "Bilingual Typography Scale, Contrast & Legible Reading Windows",
			Topic:    "typography-hierarchy",
			Tags:     []string{"typography", "font", "headline", "contrast", "readability", "chinese", "editorial", "brand", "minimal", "keynote", "magazine", "festive", "subtitle"},
			Language: "bilingual",
			Summary:  "Build unmistakable 3-tier visual hierarchy (display headline, concise subhead, micro metadata) with disciplined line lengths and verified reading holds.",
			Rules: []string{
				"Enforce clear scale contrast across tiers (display title `2.2x-3.0x` larger than caption/metadata) with tight display leading (`1.08-1.22`) and comfortable body leading (`1.35-1.5`).",
				"Keep Chinese display headlines concise (`4-12` characters per line) and English headlines `2-6` words per line; prevent awkward single-character orphan wraps.",
				"Guarantee foreground/background contrast (`>= 4.5:1` for labels, `>= 3:1` for large titles); when placing text over rich imagery or gradients, add a subtle tonal scrim behind the text zone.",
				"Hold settled headline beats proportionally to word count (typically `1.2s-2.0s` on an 8s piece) so viewers can read effortlessly before exit.",
			},
			AntiPatterns: []string{
				"Three or more competing text blocks of similar font size on screen simultaneously.",
				"Thin light-gray captions over busy animated graphics or bright paper highlights.",
			},
			ApplicableTasks:   []string{"brand-narrative", "knowledge-explainer", "festive-card", "web-portfolio-recap", "card-product-show", "logo-intro"},
			Stages:            []string{"planning", "implementing"},
			ApplicableEngines: []string{"gsap-html", "gsap-svg"},
			LegacyBaseline:    false,
			Source:            "builtin",
			Version:           "1.0.0",
			License:           "MIT",
			ValidationStatus:  "verified",
		},
		{
			ID:       "kb-camera-choreography",
			Title:    "Purposeful Camera Moves, Focal Progression & Continuous Scene Bridges",
			Topic:    "camera-and-space",
			Tags:     []string{"camera", "transition", "dolly", "pan", "zoom", "continuity", "bridge", "pacing", "narrative", "story", "cinematic", "recap", "diorama"},
			Language: "bilingual",
			Summary:  "Treat the viewport as a filmed camera stage with motivated framing shifts and continuous visual anchors across scene boundaries.",
			Rules: []string{
				"Pair each narrative beat with one motivated camera state (wide establish -> targeted push-in on detail -> lateral pan to proof -> calm pull-back lockup); avoid simultaneous conflicting pan+zoom+rotation.",
				"Bridge consecutive scenes with directional continuity (wipe along travel vector, scale-through focal object, or color-field carry) with a tight `0.25s-0.55s` overlap so no frame drops to empty black.",
				"Keep camera zoom bounds restrained (`0.96-1.12` on text-bearing stages) so peripheral typography never drifts outside safe margins.",
			},
			AntiPatterns: []string{
				"Abrupt opacity-0 black gaps between scenes.",
				"Unmotivated constant shaking or excessive zoom that crops headlines.",
			},
			ApplicableTasks:   []string{"3d-product-explainer", "brand-narrative", "knowledge-explainer", "miniature-diorama", "web-portfolio-recap", "app-feature-demo"},
			Stages:            []string{"planning", "implementing"},
			ApplicableEngines: []string{"gsap-html", "gsap-svg", "gsap-canvas"},
			LegacyBaseline:    false,
			Source:            "builtin",
			Version:           "1.0.0",
			License:           "MIT",
			ValidationStatus:  "verified",
		},
		{
			ID:       "kb-defect-repair-layout",
			Title:    "Targeted Visual Defect Repair: Overlap, Clipping, Occlusion & Contrast",
			Topic:    "defect-repair",
			Tags:     []string{"repair", "overlap", "text_overlap", "clipping", "overflow", "occlusion", "contrast", "low_contrast", "misalignment", "readability", "margin"},
			Language: "bilingual",
			Summary:  "Minimal-diff surgical fixes for layout and legibility defects found in rendered screenshots without rewriting working scenes.",
			Rules: []string{
				"For `text_overlap` or ghosted transition text: verify outgoing scene elements reach `opacity: 0` at or before the incoming scene's start timestamp, and separate static label containers into non-overlapping flex/grid slots or distinct Y-coordinates.",
				"For `clipping` or `overflow`: tighten font size with `clamp()`, add `max-width` + `padding` inside `#stage` (`6%-8%` safe margin), and reduce translate/scale amplitudes that push elements past viewport edges.",
				"For `occlusion` or `misalignment`: adjust explicit `z-index` layering so hero text stays above decorative vectors, shift callout anchor coordinates onto visible target geometry, and avoid placing labels over busy SVG cores.",
				"For `low_contrast`: darken/lighten the text color or add a localized subtle scrim plate behind the affected text without altering the user's overall color direction.",
			},
			AntiPatterns: []string{
				"Rewriting unrelated working scenes from scratch when only one label or timestamp overlaps.",
				"Hiding broken elements permanently instead of fixing their position or contrast.",
			},
			DefectTypes:       []string{"text_overlap", "clipping", "overflow", "occlusion", "low_contrast", "misalignment", "readability", "layout"},
			Stages:            []string{"repair"},
			ApplicableEngines: []string{"gsap-html", "gsap-svg", "gsap-canvas"},
			LegacyBaseline:    false,
			Source:            "builtin",
			Version:           "1.0.0",
			License:           "MIT",
			ValidationStatus:  "verified",
		},
		{
			ID:       "kb-defect-repair-motion",
			Title:    "Targeted Visual Defect Repair: Blank Frames, Abrupt Cuts & Seek Drift",
			Topic:    "defect-repair",
			Tags:     []string{"repair", "blank_frame", "transition_glitch", "pacing", "rhythm", "motion", "seek", "timing", "abrupt"},
			Language: "bilingual",
			Summary:  "Minimal-diff timeline fixes for empty opening/transition frames, jarring motion jumps, and deterministic seek regressions.",
			Rules: []string{
				"For `blank_frame` at t=0 or between scenes: ensure the backdrop and initial focal anchor are visible by `t <= 0.25s`, and align outgoing exit tweens to overlap incoming entrance tweens by `0.2s-0.4s`.",
				"For `transition_glitch` or `abrupt` cuts: replace instant `set` jumps with `0.35s-0.6s` `power3.inOut` mask/transform bridges and remove conflicting tweens targeting the same CSS property at overlapping timestamps.",
				"For `seek_drift` or frozen state: confirm all animated properties are driven by `tl.fromTo(...)` or explicit initial CSS states registered on the single `window.CanvloomMotion.registerTimeline(tl, DURATION)` master timeline.",
			},
			AntiPatterns: []string{
				"Adding `setTimeout` or `requestAnimationFrame` patches that break deterministic frame export.",
				"Compressing all scenes into the first 2 seconds and leaving the tail static or blank.",
			},
			DefectTypes:       []string{"blank_frame", "transition_glitch", "pacing", "rhythm", "motion_abrupt", "seek_drift", "timing"},
			Stages:            []string{"repair"},
			ApplicableEngines: []string{"gsap-html", "gsap-svg", "gsap-canvas"},
			LegacyBaseline:    false,
			Source:            "builtin",
			Version:           "1.0.0",
			License:           "MIT",
			ValidationStatus:  "verified",
		},
	}
}
