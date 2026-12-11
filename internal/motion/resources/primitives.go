package resources

// PrimitiveInfo documents a deterministic GSAP 3 primitive exposed on window.CanvloomPrimitives.
type PrimitiveInfo struct {
	ID            string   `json:"id"`
	Version       string   `json:"version"`
	Category      string   `json:"category"` // typography | graphics | camera | transition | data | fx | rhythm
	Description   string   `json:"description"`
	Engine        string   `json:"engine"`
	Signature     string   `json:"signature"`
	DefaultParams string   `json:"defaultParams"`
	Constraints   []string `json:"constraints"`
	Tags          []string `json:"tags"`
	TestStatus    string   `json:"testStatus"`
}

func builtinPrimitives() []PrimitiveInfo {
	return []PrimitiveInfo{
		{
			ID:            "splitTextReveal",
			Version:       "1.0.0",
			Category:      "typography",
			Description:   "Splits a headline into spans and reveals them with crisp masked upward motion.",
			Engine:        "gsap-html",
			Signature:     "CanvloomPrimitives.splitTextReveal(tl, selector, startAt, { duration, stagger, y, ease })",
			DefaultParams: `{"duration":0.7,"stagger":0.06,"y":36,"ease":"power3.out"}`,
			Constraints:   []string{"Single text element", "Deterministic seek via master timeline"},
			Tags:          []string{"text", "headline", "typography", "reveal", "editorial", "brand"},
			TestStatus:    "verified",
		},
		{
			ID:            "maskReveal",
			Version:       "1.0.0",
			Category:      "transition",
			Description:   "Directional CSS clip-path wipe reveal for headlines, panels, or visual blocks.",
			Engine:        "gsap-html",
			Signature:     "CanvloomPrimitives.maskReveal(tl, selector, startAt, { direction, duration, ease })",
			DefaultParams: `{"direction":"up","duration":0.75,"ease":"power3.inOut"}`,
			Constraints:   []string{"No layout shift", "Seek-safe clipPath"},
			Tags:          []string{"mask", "wipe", "reveal", "editorial", "minimal", "transition"},
			TestStatus:    "verified",
		},
		{
			ID:            "drawSvgPath",
			Version:       "1.0.0",
			Category:      "graphics",
			Description:   "Draws SVG paths, leader lines, or geometric emblems using deterministic stroke-dashoffset animation.",
			Engine:        "gsap-svg",
			Signature:     "CanvloomPrimitives.drawSvgPath(tl, selector, startAt, { duration, stagger, ease })",
			DefaultParams: `{"duration":1.1,"stagger":0.08,"ease":"power2.inOut"}`,
			Constraints:   []string{"SVG geometry elements with getTotalLength()"},
			Tags:          []string{"svg", "path", "line", "callout", "logo", "diagram", "exploded"},
			TestStatus:    "verified",
		},
		{
			ID:            "countUp",
			Version:       "1.0.0",
			Category:      "data",
			Description:   "Deterministic animated KPI number counter with prefix, suffix, and decimal precision.",
			Engine:        "gsap-html",
			Signature:     "CanvloomPrimitives.countUp(tl, selector, startAt, { from, to, duration, prefix, suffix, decimals })",
			DefaultParams: `{"from":0,"to":100,"duration":1.4,"decimals":0}`,
			Constraints:   []string{"Seek-safe onUpdate formatter"},
			Tags:          []string{"data", "metric", "kpi", "counter", "number", "keynote", "chart"},
			TestStatus:    "verified",
		},
		{
			ID:            "cameraPush",
			Version:       "1.0.0",
			Category:      "camera",
			Description:   "Smooth cinematic camera dolly push-in, pull-back, or pan on an inner stage wrapper.",
			Engine:        "gsap-html",
			Signature:     "CanvloomPrimitives.cameraPush(tl, selector, startAt, { fromScale, toScale, x, y, duration, ease })",
			DefaultParams: `{"fromScale":1.0,"toScale":1.07,"x":0,"y":0,"duration":3.0,"ease":"power1.inOut"}`,
			Constraints:   []string{"Apply to inner camera wrapper inside overflow:hidden stage"},
			Tags:          []string{"camera", "dolly", "zoom", "push", "pull", "keynote", "brand", "exploded"},
			TestStatus:    "verified",
		},
		{
			ID:            "explodeLayers",
			Version:       "1.0.0",
			Category:      "camera",
			Description:   "Separates stacked isometric/3D hardware or architecture layers along Y/Z with crisp mechanical easing.",
			Engine:        "gsap-html",
			Signature:     "CanvloomPrimitives.explodeLayers(tl, selector, startAt, { spreadY, duration, stagger, ease })",
			DefaultParams: `{"spreadY":46,"duration":1.1,"stagger":0.08,"ease":"power3.out"}`,
			Constraints:   []string{"Ordered layer elements inside a shared stage"},
			Tags:          []string{"exploded", "3d", "hardware", "layers", "architecture", "product", "engineering"},
			TestStatus:    "verified",
		},
		{
			ID:            "lightSweep",
			Version:       "1.0.0",
			Category:      "fx",
			Description:   "Diagonal specular light sheen sweeping across logos, titles, or hero surfaces.",
			Engine:        "gsap-html",
			Signature:     "CanvloomPrimitives.lightSweep(tl, selector, startAt, { fromX, toX, duration, ease })",
			DefaultParams: `{"fromX":"-110%","toX":"120%","duration":1.2,"ease":"power2.inOut"}`,
			Constraints:   []string{"Overlay element inside overflow:hidden container"},
			Tags:          []string{"light", "sweep", "specular", "logo", "brand", "keynote", "vfx"},
			TestStatus:    "verified",
		},
		{
			ID:            "staggerCards",
			Version:       "1.0.0",
			Category:      "rhythm",
			Description:   "Staggered rhythmic entrance for feature cards, diagram nodes, or modular blocks.",
			Engine:        "gsap-html",
			Signature:     "CanvloomPrimitives.staggerCards(tl, selector, startAt, { y, scale, duration, stagger, ease })",
			DefaultParams: `{"y":28,"scale":0.94,"duration":0.7,"stagger":0.14,"ease":"back.out(1.5)"}`,
			Constraints:   []string{"Keep item count <= 8 for visual clarity"},
			Tags:          []string{"stagger", "grid", "card", "ui", "product", "app", "rhythm"},
			TestStatus:    "verified",
		},
		{
			ID:            "heroParallax",
			Version:       "1.0.0",
			Category:      "camera",
			Description:   "Continuous multi-layer parallax drift across background, hero, and foreground elements.",
			Engine:        "gsap-html",
			Signature:     "CanvloomPrimitives.heroParallax(tl, [{ el, x, y, scale }], startAt, { duration, ease })",
			DefaultParams: `{"duration":4,"ease":"sine.inOut"}`,
			Constraints:   []string{"Pass array of { el, x, y, scale } descriptors"},
			Tags:          []string{"parallax", "camera", "depth", "space", "product", "brand"},
			TestStatus:    "verified",
		},
		{
			ID:            "glowPulse",
			Version:       "1.0.0",
			Category:      "fx",
			Description:   "Subtle breathing scale/opacity pulse for focal highlights, rings, or status beacons.",
			Engine:        "gsap-html",
			Signature:     "CanvloomPrimitives.glowPulse(tl, selector, startAt, { duration, minOpacity, maxOpacity, scale })",
			DefaultParams: `{"duration":2.4,"minOpacity":0.35,"maxOpacity":0.88,"scale":1.08}`,
			Constraints:   []string{"Use sparingly on focal accents only"},
			Tags:          []string{"glow", "pulse", "logo", "vfx", "beacon"},
			TestStatus:    "verified",
		},
		{
			ID:            "barChartGrow",
			Version:       "1.0.0",
			Category:      "data",
			Description:   "Staggered vertical or horizontal bar-chart growth from baseline using GPU scaleY/scaleX.",
			Engine:        "gsap-html",
			Signature:     "CanvloomPrimitives.barChartGrow(tl, selector, startAt, { duration, stagger, axis, ease })",
			DefaultParams: `{"duration":0.85,"stagger":0.08,"axis":"y","ease":"power3.out"}`,
			Constraints:   []string{"Uses transformOrigin bottom/left for crisp GPU scaling"},
			Tags:          []string{"chart", "bar", "data", "analytics", "kpi", "explainer"},
			TestStatus:    "verified",
		},
		{
			ID:            "wipeTransition",
			Version:       "1.0.0",
			Category:      "transition",
			Description:   "Continuous cross-scene directional wipe transition connecting outgoing and incoming scenes without blank frames.",
			Engine:        "gsap-html",
			Signature:     "CanvloomPrimitives.wipeTransition(tl, outSelector, inSelector, startAt, { duration, direction, ease })",
			DefaultParams: `{"duration":0.65,"direction":"left","ease":"power3.inOut"}`,
			Constraints:   []string{"Both scene containers positioned inset:0"},
			Tags:          []string{"transition", "scene", "wipe", "cut", "minimal", "story", "narrative"},
			TestStatus:    "verified",
		},
	}
}
