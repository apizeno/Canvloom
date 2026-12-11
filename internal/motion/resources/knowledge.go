package resources

// KnowledgeEntry represents a curated, versioned domain knowledge item injected
// into the Motion Agent on demand.
type KnowledgeEntry struct {
	ID                string   `json:"id"`
	Title             string   `json:"title"`
	Topic             string   `json:"topic"` // visual-design | motion-principles | camera-and-space | visual-storytelling | technical-implementation | quality-and-performance
	Tags              []string `json:"tags"`
	Summary           string   `json:"summary"`
	Rules             []string `json:"rules"`
	AntiPatterns      []string `json:"antiPatterns"`
	ApplicableEngines []string `json:"applicableEngines"`
	Version           string   `json:"version"`
	License           string   `json:"license"`
	ValidationStatus  string   `json:"validationStatus"`
}

func builtinKnowledge() []KnowledgeEntry {
	return []KnowledgeEntry{
		{
			ID:      "kb-visual-design",
			Title:   "Visual Hierarchy, Palette & Negative Space",
			Topic:   "visual-design",
			Tags:    []string{"design", "layout", "typography", "color", "palette", "contrast", "minimal", "editorial", "brand", "poster"},
			Summary: "Establish a single unmistakable focal point per scene using scale contrast, deliberate negative space (30-45%), and a disciplined 3-role palette (canvas/surface, ink/primary, accent).",
			Rules: []string{
				"Reserve at least 30% breathing room; keep all essential typography inside an 8% safe margin.",
				"Maintain >= 4.5:1 contrast for body/annotations and >= 3:1 for display titles.",
				"Use at most 2 type roles (display + mono/technical caption) with clear size ratio >= 2.2x.",
				"Respect user-specified colors, brand assets, or light/editorial themes; never force dark neon backgrounds.",
			},
			AntiPatterns: []string{
				"Generic web dashboard cards or boxed grids when the prompt asks for storytelling or product visuals.",
				"Competing neon gradients and decorative glows that wash out the primary subject.",
			},
			ApplicableEngines: []string{"gsap-html", "gsap-svg", "gsap-canvas"},
			Version:           "1.0.0",
			License:           "Apache-2.0",
			ValidationStatus:  "verified",
		},
		{
			ID:      "kb-motion-principles",
			Title:   "Physical Motion Language, Easing & Stagger Rhythm",
			Topic:   "motion-principles",
			Tags:    []string{"motion", "easing", "rhythm", "timing", "stagger", "choreography", "logo", "reveal", "kinetic", "spring"},
			Summary: "Choreograph motion with anticipation, primary impulse, follow-through, and readable settle windows instead of uniform linear fades.",
			Rules: []string{
				"Use crisp deceleration (power3.out / expo.out) for arrivals, swift acceleration (power2.in) for exits, and subtle overshoot (back.out(1.25)) only for tactile UI/badge pops.",
				"Stagger secondary elements by 0.05s-0.11s so the viewer's eye follows a clear directional vector.",
				"Hold key headlines and data callouts readable for at least 1.2s-1.8s before transitioning.",
				"Vary motion curves by object mass: heavy structures move slower with firm settle; light accents react quicker.",
			},
			AntiPatterns: []string{
				"Uniform opacity-only fade-ins applied identically to every element.",
				"Continuous jitter or competing idle loops that distract from the hero beat.",
			},
			ApplicableEngines: []string{"gsap-html", "gsap-svg", "gsap-canvas"},
			Version:           "1.0.0",
			License:           "Apache-2.0",
			ValidationStatus:  "verified",
		},
		{
			ID:      "kb-camera-and-space",
			Title:   "Camera Staging, Parallax & Spatial Continuity",
			Topic:   "camera-and-space",
			Tags:    []string{"camera", "3d", "exploded", "parallax", "hardware", "product", "architecture", "space", "depth", "orbit", "zoom"},
			Summary: "Create spatial depth through layered foreground/midground/background parallax, deliberate push/pull camera moves, and continuous match-cut transitions.",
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
			ApplicableEngines: []string{"gsap-html", "gsap-svg", "gsap-canvas"},
			Version:           "1.0.0",
			License:           "Apache-2.0",
			ValidationStatus:  "verified",
		},
		{
			ID:      "kb-visual-storytelling",
			Title:   "Visual Storytelling & Scene Beat Architecture",
			Topic:   "visual-storytelling",
			Tags:    []string{"story", "narrative", "explainer", "knowledge", "brand", "keynote", "intro", "data", "chart", "app"},
			Summary: "Structure every motion piece into clear narrative acts: Hook/Establish -> Build/Explain -> Climax/Proof -> Clean Resolution.",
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
			ApplicableEngines: []string{"gsap-html", "gsap-svg", "gsap-canvas"},
			Version:           "1.0.0",
			License:           "Apache-2.0",
			ValidationStatus:  "verified",
		},
		{
			ID:      "kb-technical-implementation",
			Title:   "Deterministic GSAP 3 & Canvloom Runtime Engineering",
			Topic:   "technical-implementation",
			Tags:    []string{"gsap", "svg", "canvas", "deterministic", "timeline", "runtime", "primitives", "seek", "export", "code"},
			Summary: "Bind every visual change to window.__canvloomTimeline so preview scrubbing, keyframe audit, and frame-by-frame MP4 export are 100% deterministic.",
			Rules: []string{
				"Create a single master timeline `window.__canvloomTimeline = gsap.timeline({ paused: false })` whose total duration matches the target duration.",
				"Never use `setInterval`, `setTimeout`, unseeded `Math.random()`, `Date.now()`, or CSS `@keyframes` for primary animated content.",
				"Prefer `window.CanvloomPrimitives` helpers (`splitTextReveal`, `maskWipeReveal`, `explodedLayers`, `cameraPushPull`, `barChartGrow`, `svgPathDraw`, `wipeTransition`, etc.) and pass the master timeline + explicit start time.",
				"Use GPU-friendly transforms (`x`, `y`, `scale`, `rotation`, `opacity`, `clipPath`, SVG `strokeDashoffset`) and `box-sizing: border-box`.",
			},
			AntiPatterns: []string{
				"External CDN `<script>` tags, `fetch()`/`XHR` network calls, or remote Google Font links blocked by sandbox CSP.",
				"Animating layout-thrashing properties (`width`, `height`, `top`, `left`) when transform/clipPath suffices.",
			},
			ApplicableEngines: []string{"gsap-html", "gsap-svg", "gsap-canvas"},
			Version:           "1.0.0",
			License:           "Apache-2.0",
			ValidationStatus:  "verified",
		},
		{
			ID:      "kb-quality-and-performance",
			Title:   "Quality Guardrails, Readability & Seek Stability",
			Topic:   "quality-and-performance",
			Tags:    []string{"quality", "audit", "performance", "overflow", "clipping", "readability", "seek", "pixel", "fps"},
			Summary: "Prevent common motion defects: text clipping, mid-transition overlaps, zero-opacity frames, and non-deterministic seek drift.",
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
			ApplicableEngines: []string{"gsap-html", "gsap-svg", "gsap-canvas"},
			Version:           "1.0.0",
			License:           "Apache-2.0",
			ValidationStatus:  "verified",
		},
	}
}
