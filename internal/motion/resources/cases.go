package resources

// CaseEntry represents a motion design reference case.
// Legacy M4 entries are strictly typed as resourceKind="text_blueprint".
// Q5 Reference Library 2.0 entries carry real previews, keyframes, executable
// source, provenance/license, technicalVerification, and version/hash-bound humanReview.
type CaseEntry struct {
	ID                    string   `json:"id"`
	Title                 string   `json:"title"`
	TitleZh               string   `json:"titleZh,omitempty"`
	Category              string   `json:"category"` // brand | typography | product | data | explainer | abstract | transition | app | festive | diorama | portfolio
	WorkTypes             []string `json:"workTypes,omitempty"`
	RecipeIDs             []string `json:"recipeIds,omitempty"`
	Tags                  []string `json:"tags"`
	AspectRatio           string   `json:"aspectRatio"`
	AspectRatios          []string `json:"aspectRatios,omitempty"`
	DurationSec           int      `json:"durationSec"`
	Concept               string   `json:"concept"`
	Composition           string   `json:"composition"`
	MotionLanguage        string   `json:"motionLanguage"`
	Transitions           string   `json:"transitions"`
	SceneBlueprint        []string `json:"sceneBlueprint"`
	RecommendedPrimitives []string `json:"recommendedPrimitives"`
	AntiPatterns          []string `json:"antiPatterns"`
	Engine                string   `json:"engine"`
	Version               string   `json:"version"`
	License               string   `json:"license"`
	ValidationStatus      string   `json:"validationStatus"`
	// Q5 Reference Library 2.0 orthogonal metadata & admission fields
	ResourceKind          ResourceKind             `json:"resourceKind,omitempty"`
	Maturity              ResourceMaturity         `json:"maturity,omitempty"`
	VisualTraits          *VisualTraits            `json:"visualTraits,omitempty"`
	MotionTraits          *MotionTraits            `json:"motionTraits,omitempty"`
	Preview               *ReferencePreview        `json:"preview,omitempty"`
	Keyframes             []ReferenceKeyframe      `json:"keyframes,omitempty"`
	Implementation        *ReferenceImplementation `json:"implementation,omitempty"`
	Dependencies          *ReferenceDependencies   `json:"dependencies,omitempty"`
	Provenance            *ReferenceProvenance     `json:"provenance,omitempty"`
	TechnicalVerification *TechnicalVerification   `json:"technicalVerification,omitempty"`
	HumanReview           *HumanReviewRecord       `json:"humanReview,omitempty"`
	ReuseBoundary         *ReuseBoundary           `json:"reuseBoundary,omitempty"`
	DesignAnalysisPath    string                   `json:"designAnalysisPath,omitempty"`
	MotionAnalysisPath    string                   `json:"motionAnalysisPath,omitempty"`
	StructuredTextSummary string                   `json:"structuredTextSummary,omitempty"`
	ContentSHA256         string                   `json:"contentSha256,omitempty"`
	ProductionAdmitted    bool                     `json:"productionAdmitted,omitempty"`
	AdmissionReasons      []string                 `json:"admissionReasons,omitempty"`
}

func legacyTextBlueprintDefaults(items []CaseEntry) []CaseEntry {
	for i := range items {
		items[i].ResourceKind = ResourceKindTextBlueprint
		items[i].Maturity = MaturityCuratedApproved
		items[i].ValidationStatus = "text_blueprint"
		items[i].TechnicalVerification = &TechnicalVerification{
			Status: "not_applicable",
			Notes:  "Legacy M4 text blueprint without rendered preview or executable source.",
		}
		items[i].Provenance = &ReferenceProvenance{
			SourceType:            "legacy_m4_blueprint",
			License:               items[i].License,
			LicenseNote:           "Retains original M4 metadata tag (Apache-2.0); no external upstream asset attached; pending maintainer unification review.",
			RedistributionAllowed: true,
			AttributionRequired:   false,
		}
		items[i].ProductionAdmitted = false
		items[i].AdmissionReasons = []string{"resourceKind \"text_blueprint\" is not a visual reference or executable case"}
	}
	return items
}

func builtinCases() []CaseEntry {
	return legacyTextBlueprintDefaults([]CaseEntry{
		{
			ID:                    "case-logo-specular-ident",
			Title:                 "Minimalist Specular Logo Ident",
			Category:              "brand",
			Tags:                  []string{"logo", "brand", "intro", "reveal", "sweep", "vfx"},
			AspectRatio:           "16:9",
			DurationSec:           5,
			Concept:               "Orbital light convergence unveiling a centered emblem with a diagonal specular edge sweep.",
			Composition:           "Centered hero mark occupying 28-36% of stage height with generous negative space and one crisp tagline below.",
			MotionLanguage:        "Anticipation ring draw -> crisp specular sheen sweep -> gentle spring settle -> 1.0s clean hold.",
			Transitions:           "Continuous light-beam reveal into steady hero lockup.",
			SceneBlueprint:        []string{"s01 (0-1.4s): SVG orbital arcs draw in", "s02 (1.4-3.4s): Logo rises with diagonal specular sweep", "s03 (3.4-5.0s): Tagline wipes in and locks steady"},
			RecommendedPrimitives: []string{"drawSvgPath", "lightSweep", "glowPulse", "cameraPush"},
			AntiPatterns:          []string{"Cluttering a 5s ident with bullet points", "Distorting uploaded logo aspect ratio"},
			Engine:                "gsap-svg",
			Version:               "1.0.0",
			License:               "Apache-2.0",
			ValidationStatus:      "verified",
		},
		{
			ID:                    "case-editorial-kinetic-type",
			Title:                 "Editorial Paper & Ink Kinetic Typography",
			Category:              "typography",
			Tags:                  []string{"editorial", "typography", "ink", "explainer", "knowledge", "minimal"},
			AspectRatio:           "16:9",
			DurationSec:           8,
			Concept:               "High-contrast modernist print poster brought to life through rhythmic typographic beats and disciplined ink contrast.",
			Composition:           "Asymmetrical editorial split (62/38) with bold serif/sans display type, hairline dividers, and generous warm paper margins.",
			MotionLanguage:        "Crisp masked word reveals on deliberate beats, hairline SVG rule drawing, decisive typography settle.",
			Transitions:           "Directional geometric mask wipe carrying ink tone across acts.",
			SceneBlueprint:        []string{"s01 (0-2.2s): Hero question reveals via masked headline", "s02 (2.2-5.4s): Split panel wipes in with 3 staggered insight beats", "s03 (5.4-8.0s): Summary lockup with clean typographic resolve"},
			RecommendedPrimitives: []string{"splitTextReveal", "maskReveal", "drawSvgPath", "wipeTransition"},
			AntiPatterns:          []string{"Dark neon gradients", "Floating glossy SaaS cards"},
			Engine:                "gsap-html",
			Version:               "1.0.0",
			License:               "Apache-2.0",
			ValidationStatus:      "verified",
		},
		{
			ID:                    "case-industrial-exploded-hardware",
			Title:                 "Isometric Exploded Hardware Architecture",
			Category:              "product",
			Tags:                  []string{"product", "exploded", "hardware", "3d", "engineering", "architecture"},
			AspectRatio:           "16:9",
			DurationSec:           8,
			Concept:               "Precision industrial cutaway showing optical lens, processor die, and battery core separating along a clean isometric axis.",
			Composition:           "Centered isometric stack on left/center with clean SVG elbow leader lines pointing to concise technical labels.",
			MotionLanguage:        "Mechanical inertia, phased vertical layer separation, sequential component focus highlight, synchronized reassembly.",
			Transitions:           "Continuous camera dolly-in during separation and pull-back on reassembly.",
			SceneBlueprint:        []string{"s01 (0-1.6s): Assembled device silhouette enters with dolly-in", "s02 (1.6-4.2s): Layers explode apart along Y axis", "s03 (4.2-6.4s): SVG leader lines draw and spotlight each core module", "s04 (6.4-8.0s): Clean reassembly & title lockup"},
			RecommendedPrimitives: []string{"explodeLayers", "drawSvgPath", "cameraPush", "splitTextReveal"},
			AntiPatterns:          []string{"Web dashboard card grid", "Overlapping dense text callouts"},
			Engine:                "gsap-svg",
			Version:               "1.0.0",
			License:               "Apache-2.0",
			ValidationStatus:      "verified",
		},
		{
			ID:                    "case-obsidian-gold-keynote",
			Title:                 "Obsidian & Gold Executive Keynote",
			Category:              "brand",
			Tags:                  []string{"brand", "keynote", "luxury", "corporate", "data", "kpi"},
			AspectRatio:           "16:9",
			DurationSec:           8,
			Concept:               "Authoritative widescreen brand opener pairing sculpted gold light sweeps with crisp annual performance metrics.",
			Composition:           "Widescreen 2.35-feel framing with centered monumental title transitioning into a balanced 3-metric proof horizon.",
			MotionLanguage:        "Slow authoritative camera push-in, measured ease-out typography, synchronized metric counter roll.",
			Transitions:           "Horizontal light-curtain wipe from title act to KPI proof act.",
			SceneBlueprint:        []string{"s01 (0-2.6s): Specular gold line & monumental headline", "s02 (2.6-5.8s): 3 KPI counters roll up with hairline dividers", "s03 (5.8-8.0s): Vision tagline lockup"},
			RecommendedPrimitives: []string{"cameraPush", "lightSweep", "splitTextReveal", "countUp", "wipeTransition"},
			AntiPatterns:          []string{"Playful rubber-band bounces", "Crowded paragraphs"},
			Engine:                "gsap-html",
			Version:               "1.0.0",
			License:               "Apache-2.0",
			ValidationStatus:      "verified",
		},
		{
			ID:                    "case-data-story-chart",
			Title:                 "Animated Data Comparison & Metric Story",
			Category:              "data",
			Tags:                  []string{"data", "chart", "analytics", "kpi", "explainer", "bar"},
			AspectRatio:           "16:9",
			DurationSec:           8,
			Concept:               "Clear visual data narrative contrasting baseline vs. breakthrough performance with synchronized bars and delta callout.",
			Composition:           "Clean axis baseline occupying lower 65% with prominent insight headline above and highlighted peak bar.",
			MotionLanguage:        "Staggered baseline-anchored bar growth, crisp SVG trend arc draw, animated delta counter.",
			Transitions:           "Smooth focus zoom onto peak metric.",
			SceneBlueprint:        []string{"s01 (0-1.8s): Title and clean chart baseline draw in", "s02 (1.8-4.8s): Bars grow sequentially with value counters", "s03 (4.8-8.0s): Peak bar highlights with SVG trend arrow & takeaway"},
			RecommendedPrimitives: []string{"barChartGrow", "countUp", "drawSvgPath", "splitTextReveal"},
			AntiPatterns:          []string{"Unlabeled axes", "Simultaneous flashing numbers"},
			Engine:                "gsap-svg",
			Version:               "1.0.0",
			License:               "Apache-2.0",
			ValidationStatus:      "verified",
		},
		{
			ID:                    "case-card-product-showcase",
			Title:                 "Tactile Product Feature Card Showcase",
			Category:              "product",
			Tags:                  []string{"product", "ui", "card", "saas", "brand", "showcase"},
			AspectRatio:           "16:9",
			DurationSec:           8,
			Concept:               "Crisp studio hero product card surrounded by floating feature badges and live status indicators.",
			Composition:           "Hero product frame centered-left with 2-3 staggered floating callout pills on the right and clean studio background.",
			MotionLanguage:        "Elastic tactile entrance, staggered floating badges with gentle parallax drift, crisp metric highlight.",
			Transitions:           "Focus shift from hero overview to key feature callouts.",
			SceneBlueprint:        []string{"s01 (0-2.0s): Hero card lifts into frame with subtle parallax", "s02 (2.0-5.4s): Feature badges stagger in with metric roll", "s03 (5.4-8.0s): Clean lockup with headline & CTA badge"},
			RecommendedPrimitives: []string{"staggerCards", "heroParallax", "countUp", "splitTextReveal"},
			AntiPatterns:          []string{"Cluttered full-screen dashboard", "Tiny unreadable UI labels"},
			Engine:                "gsap-html",
			Version:               "1.0.0",
			License:               "Apache-2.0",
			ValidationStatus:      "verified",
		},
		{
			ID:                    "case-swiss-minimal-narrative",
			Title:                 "Swiss Color-Block Brand Narrative",
			Category:              "transition",
			Tags:                  []string{"minimal", "brand", "geometric", "transition", "story", "narrative"},
			AspectRatio:           "16:9",
			DurationSec:           8,
			Concept:               "Bold Swiss geometric color blocks morphing across acts to tell a concise 3-part brand story.",
			Composition:           "Strong asymmetrical geometric blocks with crisp oversized sans typography and clean negative space.",
			MotionLanguage:        "Snappy directional wipe transitions, rhythmic geometric scale shifts, zero decorative clutter.",
			Transitions:           "Full-bleed color-block wipe carrying momentum from scene to scene.",
			SceneBlueprint:        []string{"s01 (0-2.5s): Act I bold color field & opening statement", "s02 (2.5-5.5s): Horizontal wipe into Act II contrasting block & proof", "s03 (5.5-8.0s): Geometric collapse into Act III brand lockup"},
			RecommendedPrimitives: []string{"wipeTransition", "maskReveal", "splitTextReveal"},
			AntiPatterns:          []string{"Drop shadows and glossy glassmorphism", "Random floating particles"},
			Engine:                "gsap-html",
			Version:               "1.0.0",
			License:               "Apache-2.0",
			ValidationStatus:      "verified",
		},
		{
			ID:                    "case-pixel-retro-explainer",
			Title:                 "16-Bit Retro RPG Knowledge Explainer",
			Category:              "explainer",
			Tags:                  []string{"pixel", "retro", "explainer", "knowledge", "game", "story"},
			AspectRatio:           "16:9",
			DurationSec:           8,
			Concept:               "Charming 16-bit RPG HUD dialog and pixel diagram explaining a concept in bite-sized visual steps.",
			Composition:           "Upper visual pixel stage (60%) paired with a crisp framed RPG dialog box below (40%) and status progress bar.",
			MotionLanguage:        "Stepped retro motion cadence, snappy progress bar fill, crisp icon pop.",
			Transitions:           "Classic horizontal pixel-curtain wipe between knowledge steps.",
			SceneBlueprint:        []string{"s01 (0-2.4s): Title badge & pixel hero icon hop in", "s02 (2.4-5.6s): Dialog beat & stat bar fills step-by-step", "s03 (5.6-8.0s): Achievement unlocked summary banner"},
			RecommendedPrimitives: []string{"barChartGrow", "staggerCards", "wipeTransition"},
			AntiPatterns:          []string{"Blurry smooth glow gradients", "Overlong dense dialog text"},
			Engine:                "gsap-html",
			Version:               "1.0.0",
			License:               "Apache-2.0",
			ValidationStatus:      "verified",
		},
		{
			ID:                    "case-app-interactive-walkthrough",
			Title:                 "Focused App Workflow Walkthrough",
			Category:              "app",
			Tags:                  []string{"app", "ui", "interaction", "product", "demo", "workflow"},
			AspectRatio:           "16:9",
			DurationSec:           8,
			Concept:               "Clean app viewport demonstrating a single hero action with smooth pointer travel, click ripple, and instant confirmation.",
			Composition:           "Centered crisp window frame with enlarged active control area so every label is legible even on mobile.",
			MotionLanguage:        "Curved pointer glide -> tactile press ripple -> subtle camera zoom-in on result -> toast slide-in.",
			Transitions:           "Smooth viewport focus pan from input trigger to output state.",
			SceneBlueprint:        []string{"s01 (0-2.0s): Clean app window enters and highlights primary button", "s02 (2.0-5.0s): Pointer glides, clicks with ripple, panel updates", "s03 (5.0-8.0s): Success toast confirms & pulls back to overview"},
			RecommendedPrimitives: []string{"cameraPush", "staggerCards", "maskReveal"},
			AntiPatterns:          []string{"Tiny full-page screenshot with illegible 8px text", "Teleporting cursor"},
			Engine:                "gsap-html",
			Version:               "1.0.0",
			License:               "Apache-2.0",
			ValidationStatus:      "verified",
		},
		{
			ID:                    "case-science-diagram-flow",
			Title:                 "Vector Mechanism & Process Flow Explainer",
			Category:              "explainer",
			Tags:                  []string{"explainer", "knowledge", "science", "diagram", "svg", "process"},
			AspectRatio:           "16:9",
			DurationSec:           10,
			Concept:               "Clean vector diagram illustrating a 3-stage physical or software pipeline with animated signal paths.",
			Composition:           "Left-to-right 3-node schematic anchored on a clean neutral canvas with bold step numbers and concise captions.",
			MotionLanguage:        "Sequential node appearance linked by animated SVG signal lines and gentle state pulses.",
			Transitions:           "Continuous left-to-right directional flow guiding the eye.",
			SceneBlueprint:        []string{"s01 (0-2.5s): Stage 1 node & concept title appear", "s02 (2.5-6.5s): SVG flow paths draw sequentially through Stages 2 & 3", "s03 (6.5-10.0s): Full loop highlights with concise summary"},
			RecommendedPrimitives: []string{"drawSvgPath", "staggerCards", "glowPulse", "splitTextReveal"},
			AntiPatterns:          []string{"Showing all arrows and labels at t=0", "Crossing tangled connector lines"},
			Engine:                "gsap-svg",
			Version:               "1.0.0",
			License:               "Apache-2.0",
			ValidationStatus:      "verified",
		},
		{
			ID:                    "case-abstract-geometric-rhythm",
			Title:                 "Abstract Geometric Kinetic Rhythm",
			Category:              "abstract",
			Tags:                  []string{"abstract", "geometric", "rhythm", "vfx", "kinetic", "creative"},
			AspectRatio:           "16:9",
			DurationSec:           6,
			Concept:               "Sculptural geometric forms orbiting, intersecting, and snapping on musical visual beats.",
			Composition:           "Balanced radial or diagonal tension with bold contrasting shapes and clean typographic overlay.",
			MotionLanguage:        "Snappy expo.out impulses interleaved with calm breathing drifts.",
			Transitions:           "Shape-scale match cuts bridging beats without blank frames.",
			SceneBlueprint:        []string{"s01 (0-2.0s): Primary geometric core expands on beat", "s02 (2.0-4.2s): Secondary arcs orbit & intersect with kinetic headline", "s03 (4.2-6.0s): Elements snap into clean emblem lockup"},
			RecommendedPrimitives: []string{"drawSvgPath", "heroParallax", "lightSweep", "splitTextReveal"},
			AntiPatterns:          []string{"Chaotic uncoordinated jitter", "Low-contrast text over busy shapes"},
			Engine:                "gsap-svg",
			Version:               "1.0.0",
			License:               "Apache-2.0",
			ValidationStatus:      "verified",
		},
		{
			ID:                    "case-vertical-social-hook",
			Title:                 "9:16 Vertical Social Product Hook",
			Category:              "brand",
			Tags:                  []string{"vertical", "9:16", "social", "mobile", "hook", "product", "brand"},
			AspectRatio:           "9:16",
			DurationSec:           6,
			Concept:               "High-impact vertical mobile reel opener with instant 0.3s hook, visual proof, and clean bottom-safe lockup.",
			Composition:           "Vertical 3-zone stack keeping key typography in the central 60% safe band away from social chrome.",
			MotionLanguage:        "Fast vertical wipe entry, punchy staggered headline beats, decisive final settle.",
			Transitions:           "Upward vertical mask wipe matching mobile scroll ergonomics.",
			SceneBlueprint:        []string{"s01 (0-1.6s): Instant bold hook headline & hero visual", "s02 (1.6-4.2s): Vertical wipe to proof metric & visual highlight", "s03 (4.2-6.0s): Centered brand mark & CTA lockup"},
			RecommendedPrimitives: []string{"maskReveal", "splitTextReveal", "countUp", "wipeTransition"},
			AntiPatterns:          []string{"Horizontal 16:9 layout squished into portrait", "Text colliding with top/bottom edges"},
			Engine:                "gsap-html",
			Version:               "1.0.0",
			License:               "Apache-2.0",
			ValidationStatus:      "verified",
		},
	})
}
