package agent

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

// NarrativeOverride allows a user to explicitly override any Narrative Director inference.
// Overridden fields are recorded with OverriddenByUser=true and never overwritten by the model.
type NarrativeOverride struct {
	ContentCategory        string   `json:"contentCategory,omitempty"`
	NarrativeMode          string   `json:"narrativeMode,omitempty"`
	Audience               string   `json:"audience,omitempty"`
	AudienceKnowledgeLevel string   `json:"audienceKnowledgeLevel,omitempty"`
	CoreThesis             string   `json:"coreThesis,omitempty"`
	ViewerTakeaway         string   `json:"viewerTakeaway,omitempty"`
	AllowMultiTheme        *bool    `json:"allowMultiTheme,omitempty"`
	AllowTextless          *bool    `json:"allowTextless,omitempty"`
	FactConstraints        []string `json:"factConstraints,omitempty"`
}

// NarrativeProfile is the deterministic pre-planning narrative context built from
// GenerateInput + TaskAnalysis + optional NarrativeOverride (zero LLM calls).
type NarrativeProfile struct {
	ContentCategory        string
	NarrativeMode          string
	Audience               string
	AudienceKnowledgeLevel string
	CommunicationPurpose   string
	CoreThesisOverride     string
	ViewerTakeawayOverride string
	AllowMultiTheme        bool
	AllowTextless          bool
	UserConstraints        []spec.UserExplicitConstraint
	DirectorInferences     []spec.DirectorInference
	FactGuardrails         []string
}

// BuildNarrativeProfile deterministically separates explicit user constraints from
// adaptive director inferences while honoring any user NarrativeOverride (zero LLM calls).
func BuildNarrativeProfile(in GenerateInput, analysis TaskAnalysis) NarrativeProfile {
	cat := analysis.ContentCategory
	if cat == "" {
		cat = "general"
	}
	mode := analysis.NarrativeMode
	if mode == "" {
		mode = "progressive_explanation"
	}
	allowMulti := analysis.AllowMultiTheme
	allowTextless := analysis.AllowTextless

	// Default adaptive audience/purpose inference by category.
	audience := "普通大众观众"
	knowledgeLevel := "general"
	purpose := "inform_mechanism"
	if strings.EqualFold(in.Language, "en") {
		audience = "general audience"
	}

	switch cat {
	case "explainer_science":
		purpose = "inform_mechanism"
	case "industrial_breakdown":
		audience = pickLang(in.Language, "关注产品工艺与工程原理的观众", "design- and engineering-curious viewers")
		purpose = "inform_mechanism"
	case "data_story":
		audience = pickLang(in.Language, "决策者与数据关注者", "decision-makers and data-minded viewers")
		purpose = "inform_mechanism"
	case "product_showcase":
		audience = pickLang(in.Language, "潜在用户与消费者", "prospective users and customers")
		purpose = "persuade_product"
	case "brand_narrative":
		audience = pickLang(in.Language, "品牌受众与潜在客户", "brand audience")
		purpose = "evoke_emotion"
	case "festive_ceremonial":
		audience = pickLang(in.Language, "节庆与仪式受众", "celebration guests and recipients")
		purpose = "celebrate_ritual"
	case "emotional_mood", "abstract_visual":
		audience = pickLang(in.Language, "视觉与艺术欣赏者", "visual and art viewers")
		purpose = "aesthetic_exploration"
	default:
		purpose = "general"
	}

	// Explicit user constraints (immutable).
	var constraints []spec.UserExplicitConstraint
	addConstraint := func(field, val string) {
		if v := strings.TrimSpace(val); v != "" {
			constraints = append(constraints, spec.UserExplicitConstraint{
				Field:     field,
				Value:     v,
				Source:    "user_explicit",
				Immutable: true,
			})
		}
	}
	addConstraint("aspectRatio", in.AspectRatio)
	if in.DurationSec > 0 {
		addConstraint("durationSec", fmt.Sprintf("%d", in.DurationSec))
	}
	addConstraint("language", in.Language)
	addConstraint("stylePreset", in.StylePreset)
	addConstraint("logoUrl", in.LogoURL)
	for _, neg := range analysis.NegatedConcepts {
		addConstraint("negation", neg)
	}
	if allowMulti {
		addConstraint("multi_theme", "true")
	}
	if allowTextless {
		addConstraint("textless", "true")
	}

	// Director inferences (explicitly marked overridable).
	inferences := []spec.DirectorInference{
		{Field: "contentCategory", Value: cat, Confidence: "medium", Overridable: true},
		{Field: "narrativeMode", Value: mode, Confidence: "medium", Overridable: true},
		{Field: "audience", Value: audience, Confidence: "low", Overridable: true},
		{Field: "audienceKnowledgeLevel", Value: knowledgeLevel, Confidence: "low", Overridable: true},
		{Field: "communicationPurpose", Value: purpose, Confidence: "medium", Overridable: true},
	}

	prof := NarrativeProfile{
		ContentCategory:        cat,
		NarrativeMode:          mode,
		Audience:               audience,
		AudienceKnowledgeLevel: knowledgeLevel,
		CommunicationPurpose:   purpose,
		AllowMultiTheme:        allowMulti,
		AllowTextless:          allowTextless,
		UserConstraints:        constraints,
		DirectorInferences:     inferences,
		FactGuardrails: []string{
			"Distinguish user_provided_fact, director_inference, general_knowledge, and conceptual_illustration.",
			"Never fabricate product specs, benchmark numbers, experimental percentages, research conclusions, or third-party endorsements not provided by the user.",
			"Guardrails are planning constraints only (externalFactChecked=false), never external fact verification.",
		},
	}

	// Apply explicit user overrides without losing audit trail.
	if ov := in.NarrativeOverride; ov != nil {
		markOverride := func(field, val string) {
			addConstraint("override."+field, val)
			for i := range prof.DirectorInferences {
				if prof.DirectorInferences[i].Field == field {
					prof.DirectorInferences[i].Value = val
					prof.DirectorInferences[i].OverriddenByUser = true
					return
				}
			}
			prof.DirectorInferences = append(prof.DirectorInferences, spec.DirectorInference{
				Field:            field,
				Value:            val,
				Confidence:       "high",
				Overridable:      true,
				OverriddenByUser: true,
			})
		}
		if v := strings.TrimSpace(ov.ContentCategory); v != "" {
			prof.ContentCategory = v
			markOverride("contentCategory", v)
		}
		if v := strings.TrimSpace(ov.NarrativeMode); v != "" {
			prof.NarrativeMode = v
			markOverride("narrativeMode", v)
		}
		if v := strings.TrimSpace(ov.Audience); v != "" {
			prof.Audience = v
			markOverride("audience", v)
		}
		if v := strings.TrimSpace(ov.AudienceKnowledgeLevel); v != "" {
			prof.AudienceKnowledgeLevel = v
			markOverride("audienceKnowledgeLevel", v)
		}
		if v := strings.TrimSpace(ov.CoreThesis); v != "" {
			prof.CoreThesisOverride = v
			markOverride("coreThesis", v)
		}
		if v := strings.TrimSpace(ov.ViewerTakeaway); v != "" {
			prof.ViewerTakeawayOverride = v
			markOverride("viewerTakeaway", v)
		}
		if ov.AllowMultiTheme != nil {
			prof.AllowMultiTheme = *ov.AllowMultiTheme
			markOverride("allowMultiTheme", fmt.Sprintf("%v", *ov.AllowMultiTheme))
		}
		if ov.AllowTextless != nil {
			prof.AllowTextless = *ov.AllowTextless
			markOverride("allowTextless", fmt.Sprintf("%v", *ov.AllowTextless))
		}
		for _, fc := range ov.FactConstraints {
			if t := strings.TrimSpace(fc); t != "" {
				prof.FactGuardrails = appendUnique(prof.FactGuardrails, t)
				addConstraint("user_fact", t)
			}
		}
	}

	return prof
}

// IsFreeformVisualMode returns true when the task should NOT be forced into an
// explanatory thesis / 4-beat lecture structure.
func (p NarrativeProfile) IsFreeformVisualMode() bool {
	if p.AllowTextless {
		return true
	}
	switch p.NarrativeMode {
	case "emotional_montage", "non_linear_visual", "pure_visual":
		return true
	}
	switch p.ContentCategory {
	case "emotional_mood", "abstract_visual", "festive_ceremonial":
		return true
	}
	return false
}

// BuildNarrativePlanningBlock produces concise, high-signal Narrative Director and/or
// MotionSpec 2.0 planning directives without repeating Q3/Q4/Q5 resource prose.
func BuildNarrativePlanningBlock(profile NarrativeProfile, enableNarrative, enableSpecV2 bool, lang string) string {
	if !enableNarrative && !enableSpecV2 {
		return ""
	}
	var sb strings.Builder

	if enableNarrative {
		sb.WriteString("\n\nNarrative Director Contract (Q6-A):\n")
		sb.WriteString(fmt.Sprintf("- Detected contentCategory=%s | narrativeMode=%s | inferredAudience=%s (%s) | purpose=%s.\n",
			profile.ContentCategory, profile.NarrativeMode, profile.Audience, profile.AudienceKnowledgeLevel, profile.CommunicationPurpose))
		if profile.CoreThesisOverride != "" {
			sb.WriteString(fmt.Sprintf("- USER-OVERRIDDEN coreThesis (MUST honor): %s\n", profile.CoreThesisOverride))
		}
		if profile.ViewerTakeawayOverride != "" {
			sb.WriteString(fmt.Sprintf("- USER-OVERRIDDEN viewerTakeaway (MUST honor): %s\n", profile.ViewerTakeawayOverride))
		}
		sb.WriteString("- Establish an explicit chain: User Request -> Core Expression Goal -> Information Organization -> Visual Entities (semanticBindings) -> Animation Behavior.\n")

		if profile.IsFreeformVisualMode() {
			sb.WriteString("- ANTI-TEMPLATING (Freeform/Atmospheric/Visual Mode): Do NOT force a lecture thesis, 4-step explainer template, or explanatory subtitles. Mood, rhythm, ceremony, or pure visual resonance may be the primary goal.\n")
			if profile.AllowTextless {
				sb.WriteString("- USER REQUESTED TEXTLESS / PURE VISUAL: Omit on-screen explanatory copy unless explicitly requested; let geometry, light, and motion carry the piece.\n")
			}
		} else {
			sb.WriteString("- Content Value & Comprehension: State one concrete, understandable mechanism or core insight (avoid empty slogans, generic buzzwords, or repeating the same idea across scenes).\n")
			sb.WriteString("- Terminology Clarity: Never assume every viewer knows domain jargon; pair first-appearance technical terms with a plain analogy and a concrete visual entity in terminologyGloss.\n")
			sb.WriteString("- Visual-Semantic Alignment: Every major visual object and animation behavior MUST embody the actual mechanism, assembly, data change, or filtering process — never substitute pretty but theme-unrelated geometric shapes.\n")
		}
		if profile.AllowMultiTheme {
			sb.WriteString("- Multi-theme / non-linear user intent detected: preserve distinct threads rather than collapsing them into one rigid thesis.\n")
		}
		sb.WriteString("- Fact Boundaries (externalFactChecked=false): Use reasonable general knowledge for mechanisms, mark illustrative examples as conceptual_illustration, and NEVER invent product specs, benchmark numbers, study findings, or third-party endorsements.\n")
		sb.WriteString("- Distinguish explicit user requirements (userConstraints) from model inferences (directorInferences, overridable=true).\n")
	}

	if enableSpecV2 {
		sb.WriteString("\n\nMotionSpec 2.0 Object Contract (Q6-B — Hybrid Object-Annotated Canvas):\n")
		sb.WriteString("- Set \"schemaVersion\": \"2.0\". Keep full HTML/SVG/Canvas/GSAP creative freedom; this is NOT a rigid scene compiler.\n")
		sb.WriteString("- Declare ONLY key semantic/editable objects in scenes[].objects (max 12/scene, 48 total; decorative particles/extra paths do NOT need registration).\n")
		sb.WriteString("- Each declared object requires globally unique id (e.g. \"obj-s01-title\"), label, role, renderKind (\"html\"|\"svg\"|\"canvas-custom\"|\"hybrid\"), lifecycle [start,end], semanticMeaning, and candidate editableProps (never claim DOM text/style editability on canvas-custom layers).\n")
		sb.WriteString("- Use persistsAcrossScenes=true for continuous cross-scene hero objects; use dependsOn[] so internal parts never appear before their parent shell.\n")
		sb.WriteString("- Populate semanticBindings[] linking key concepts to visualEntityId, visualForm, and motionBehavior.\n")
	}

	// Compact schema reminder for v2 fields (no redundant prose).
	if enableNarrative || enableSpecV2 {
		sb.WriteString("\nAdditional JSON fields to include in the MotionSpec object:\n")
		if enableNarrative {
			sb.WriteString(`  "narrative": {"contentCategory": "...", "narrativeMode": "...", "audience": "...", "audienceKnowledgeLevel": "general", "communicationPurpose": "...", "coreThesis": "...", "viewerTakeaway": "...", "terminologyGloss": [{"term": "...", "plainAnalogy": "...", "visualEntityId": "obj-..."}], "factBoundaries": [{"kind": "conceptual_illustration", "statement": "..."}], "externalFactChecked": false},` + "\n")
			sb.WriteString(`  "semanticBindings": [{"concept": "...", "visualEntityId": "obj-...", "visualForm": "...", "motionBehavior": "..."}],` + "\n")
		}
		if enableSpecV2 {
			sb.WriteString(`  // Inside each scene in "scenes": optional "narrativeBeat", "objects": [{"id": "obj-...", "label": "...", "role": "headline|hero_subject|callout|diagram_part|background", "renderKind": "html|svg|canvas-custom|hybrid", "zIndex": 10, "lifecycle": [0.1, 2.8], "persistsAcrossScenes": false, "copyText": "...", "semanticMeaning": "...", "dependsOn": [], "editableProps": ["text","position","scale","color","visibility","timing"], "motionAnchors": [{"timeSec": 0.1, "action": "enter"}]}], "relations": [{"from": "obj-...", "to": "obj-...", "kind": "spatial_above|causal_triggers|assembly_part|callout_targets"}]` + "\n")
		}
	}

	_ = lang
	return sb.String()
}

// BuildFastNarrativeGuidance returns a compact zero-extra-call narrative directive for Fast mode.
func BuildFastNarrativeGuidance(profile NarrativeProfile, enableNarrative bool) string {
	if !enableNarrative {
		return ""
	}
	if profile.IsFreeformVisualMode() {
		note := "\n- Narrative Guidance (Fast, freeform visual): Focus on atmosphere, rhythm, and visual resonance; do not force lecture copy."
		if profile.AllowTextless {
			note += " Honor user request for textless/pure-visual output."
		}
		return note
	}
	return fmt.Sprintf(
		"\n- Narrative Guidance (Fast, category=%s, mode=%s, audience=%s): Deliver one concrete understandable insight with plain terms (no academic jargon dumping, no fabricated specs/metrics), and ensure visual shapes & motion directly embody the mechanism rather than unrelated decoration.",
		profile.ContentCategory, profile.NarrativeMode, profile.Audience,
	)
}

// BuildImplementingNarrativeAndBindingBlock builds the Implementing-stage directive that
// actively consumes Narrative, SemanticBindings, and MotionSpec 2.0 object IDs so they
// drive real HTML/SVG/GSAP output rather than remaining unused planning prose.
func BuildImplementingNarrativeAndBindingBlock(sp *spec.MotionSpec, q6 Q6EffectiveFlags) string {
	if !q6.NarrativeDirector && !q6.MotionSpecV2 {
		return ""
	}
	var sb strings.Builder

	if q6.NarrativeDirector && sp != nil && sp.Narrative != nil {
		sb.WriteString("\n\nNarrative & Semantic Execution Contract (Q6-A — MUST drive visuals and motion):\n")
		if sp.Narrative.CoreThesis != "" {
			sb.WriteString("- Core Thesis / Expression Goal: " + sp.Narrative.CoreThesis + "\n")
		}
		if sp.Narrative.ViewerTakeaway != "" {
			sb.WriteString("- Target Viewer Takeaway: " + sp.Narrative.ViewerTakeaway + "\n")
		}
		if sp.Narrative.AllowTextless {
			sb.WriteString("- Textless/Pure-Visual Mode: keep on-screen text minimal or absent as requested.\n")
		}
		if len(sp.Narrative.TerminologyGloss) > 0 {
			gb, _ := json.Marshal(sp.Narrative.TerminologyGloss)
			sb.WriteString("- Terminology Gloss (explain visually/plainly on first appearance): " + string(gb) + "\n")
		}
		if len(sp.SemanticBindings) > 0 {
			sbBytes, _ := json.Marshal(sp.SemanticBindings)
			sb.WriteString("- Visual-Semantic Bindings (animate these exact visual mechanisms, not generic shapes): " + string(sbBytes) + "\n")
		}
		sb.WriteString("- Fact Boundary: Do NOT add fabricated numbers, product specs, or unverified claims to on-screen copy.\n")
	}

	if q6.MotionSpecV2 {
		sb.WriteString("\n\nHybrid Object-Annotated Canvas Binding Contract (Q6-B/M3):\n")
		sb.WriteString("- Keep full HTML/SVG/Canvas/CSS/GSAP creative freedom. You do NOT need to annotate decorative particles or every sub-path.\n")
		sb.WriteString("- Wrap each scene root with data-cv-scene=\"<sceneId>\" matching MotionSpec.scenes[].id.\n")
		sb.WriteString("- Attach data-cv-obj=\"<objectId>\" (and optionally data-cv-role=\"<role>\") to each declared MotionSpec object's primary container — each objectId MUST appear AT MOST ONCE in the DOM (never duplicate data-cv-obj IDs).\n")
		sb.WriteString("- For text-bearing declared objects, place data-cv-text=\"<objectId>\" on the leaf text element containing the copy.\n")
		sb.WriteString("- For canvas-custom layers, attach data-cv-obj=\"<objectId>\" on the <canvas> or its wrapper only; never fake DOM nodes for canvas pixels.\n")
		sb.WriteString("- Respect object dependsOn ordering so internal/child parts do not appear before their parent shell.\n")
	}

	return sb.String()
}

// ApplyNarrativeProfileToSpec ensures deterministic UserConstraints, DirectorInferences,
// and user overrides are preserved on the parsed MotionSpec after Planning.
func ApplyNarrativeProfileToSpec(sp *spec.MotionSpec, profile NarrativeProfile, enableNarrative, enableSpecV2 bool) {
	if sp == nil {
		return
	}
	if enableSpecV2 && strings.TrimSpace(sp.SchemaVersion) != spec.SchemaVersionV2 {
		sp.SchemaVersion = spec.SchemaVersionV2
	}
	if !enableNarrative {
		return
	}
	if sp.Narrative == nil {
		sp.Narrative = &spec.Narrative{
			ContentCategory:        profile.ContentCategory,
			NarrativeMode:          profile.NarrativeMode,
			Audience:               profile.Audience,
			AudienceKnowledgeLevel: profile.AudienceKnowledgeLevel,
			CommunicationPurpose:   profile.CommunicationPurpose,
		}
	}
	sp.Narrative.ExternalFactChecked = false
	if profile.CoreThesisOverride != "" {
		sp.Narrative.CoreThesis = profile.CoreThesisOverride
	}
	if profile.ViewerTakeawayOverride != "" {
		sp.Narrative.ViewerTakeaway = profile.ViewerTakeawayOverride
	}
	if profile.AllowMultiTheme {
		sp.Narrative.AllowMultiTheme = true
	}
	if profile.AllowTextless {
		sp.Narrative.AllowTextless = true
	}
	// Preserve deterministic immutable user constraints & director inferences.
	if len(sp.Narrative.UserConstraints) == 0 {
		sp.Narrative.UserConstraints = append([]spec.UserExplicitConstraint(nil), profile.UserConstraints...)
	}
	if len(sp.Narrative.DirectorInferences) == 0 {
		sp.Narrative.DirectorInferences = append([]spec.DirectorInference(nil), profile.DirectorInferences...)
	} else {
		// Propagate user override flags onto any matching model-emitted inference.
		overridden := make(map[string]string)
		for _, inf := range profile.DirectorInferences {
			if inf.OverriddenByUser {
				overridden[inf.Field] = inf.Value
			}
		}
		for i := range sp.Narrative.DirectorInferences {
			if val, ok := overridden[sp.Narrative.DirectorInferences[i].Field]; ok {
				sp.Narrative.DirectorInferences[i].Value = val
				sp.Narrative.DirectorInferences[i].OverriddenByUser = true
			}
		}
	}
	if len(sp.Narrative.FactGuardrails) == 0 {
		sp.Narrative.FactGuardrails = append([]string(nil), profile.FactGuardrails...)
	}
	sp.NormalizeV2()
}

func pickLang(lang, zh, en string) string {
	if strings.EqualFold(strings.TrimSpace(lang), "en") {
		return en
	}
	return zh
}
