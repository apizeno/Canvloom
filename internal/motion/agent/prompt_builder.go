package agent

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/resources"
	"github.com/apizeno/Canvloom/internal/motion/spec"
)

const (
	// TargetImplementingResourceTokens is the Q4 engineering target for Implementing
	// professional resource context (informed by Q3 Control's 924-token sweet spot).
	TargetImplementingResourceTokens = 1100
)

// AttachedStyleframeRef records an exact verified Styleframe image attached to a model call.
// Image attachment proves visual conditioning input only — NOT final motion visual consistency.
type AttachedStyleframeRef struct {
	StyleframeID string `json:"styleframeId"`
	Version      int    `json:"version"`
	AssetID      string `json:"assetId"`
	ImageSHA256  string `json:"imageSha256"`
}

// PromptFootprint records actual serialized prompt sizes and token estimates across
// every Q4/Q5/Q2 stage (never omitting critical engineering/safety rules to hit targets).
type PromptFootprint struct {
	Stage                    string                    `json:"stage"` // exploration | fused_planning | planning | styleframe_gen | styleframe_critique | implementing | repair
	SystemChars              int                       `json:"systemChars"`
	UserChars                int                       `json:"userChars"`
	EstimatedResourceTokens  int                       `json:"estimatedResourceTokens"`
	EstimatedTotalInputToken int                       `json:"estimatedTotalInputTokens"`
	StyleframeImagesAttached int                       `json:"styleframeImagesAttached,omitempty"`
	VisualRefImagesAttached  int                       `json:"visualRefImagesAttached,omitempty"`
	ImageAttachmentBytes     int                       `json:"imageAttachmentBytes,omitempty"`
	AttachedStyleframes      []AttachedStyleframeRef   `json:"attachedStyleframes,omitempty"`
	AttachedVisualReferences []AttachedVisualReference `json:"attachedVisualReferences,omitempty"`
	InjectedQ5Primitives     []string                  `json:"injectedQ5Primitives,omitempty"`
	InjectedBlocks           []string                  `json:"injectedBlocks,omitempty"`
	BudgetWarning            string                    `json:"budgetWarning,omitempty"`
}

// PromptBuilder converts CreativeBrief, FrozenArtDirection, AssetPlan, Styleframes,
// and essential runtime contracts into concise, non-duplicated staged model inputs (Q4-13).
type PromptBuilder struct{}

// BuildExplorationPrompts constructs the Pro multi-candidate Creative Explorer prompt
// (2-3 genuinely distinct concepts; knowledge is consumed here, not dumped into Implementer).
func (PromptBuilder) BuildExplorationPrompts(
	in GenerateInput,
	analysis TaskAnalysis,
	skillContext string,
	resourceContext string,
	candidateCount int,
) (sysPrompt, userPrompt string, fp PromptFootprint) {
	if candidateCount < 2 {
		candidateCount = 2
	}
	if candidateCount > 3 {
		candidateCount = 3
	}
	langRule := "Write all concept titles, metaphors, and visual descriptions in Simplified Chinese."
	if strings.EqualFold(in.Language, "en") {
		langRule = "Write all concept titles, metaphors, and visual descriptions in concise English."
	}
	negNote := ""
	if len(analysis.NegatedConcepts) > 0 {
		negNote = "\n- Explicit user negations (MUST NOT include): " + strings.Join(analysis.NegatedConcepts, ", ")
	}
	logoNote := ""
	if strings.TrimSpace(in.LogoURL) != "" {
		logoNote = fmt.Sprintf("\n- User provided brand logo at %q; every candidate must stage it cleanly.", in.LogoURL)
	}
	resBlock := ""
	if strings.TrimSpace(resourceContext) != "" {
		resBlock = "\n\n" + sanitizeClicheTerms(resourceContext)
	}

	sysPrompt = fmt.Sprintf(`You are the Canvloom Motion Creative Explorer (Stage 0: Concept Exploration).
%s
Canvas: %s, duration: %ds, complexity: %s (%s).
Available trusted engines: %s (NEVER require unsupported WebGL/3D/external video footage).%s%s
%s%s

Generate %d SUBSTANTIVELY DIFFERENT creative concepts.
CRITICAL RULES:
- Candidates MUST differ in visual metaphor, subject presentation, spatial composition, camera/motion language, or storytelling structure — NOT merely palette swaps.
- Respect every explicit user requirement and negation.
- Do NOT add unrequested stamps, seals, dashboard cards, or neon clichés.
- Do NOT output fake numerical scores.

Output ONLY valid JSON:
{
  "candidates": [
    {
      "candidateId": "concept-a",
      "title": "concise title",
      "objective": "core communication goal",
      "visualMetaphor": "distinctive visual metaphor",
      "differentiator": "how this differs structurally from other candidates",
      "subjectDesign": "concrete hero subject geometry, key parts, proportions",
      "composition": "spatial zones, safe margin >=6%%, non-overlapping text/subject layout",
      "narrativeArc": {"opening": "...", "development": "...", "climax": "...", "ending": "..."},
      "visualDirection": {"palette": ["#bg", "#primary", "#accent"], "typography": "...", "materials": "..."},
      "motionLanguage": "easing, choreography, transition style",
      "cameraDirection": "framing and camera movement",
      "requiredEngines": ["gsap-svg"],
      "assetNeedsBrief": ["procedural vector hero subject"],
      "risks": ["potential clutter if labels exceed 3"],
      "estimatedTier": "standard",
      "qualityTargets": ["zero text overlap", "clear focal subject"]
    }
  ],
  "recommendedCandidateId": "concept-a",
  "recommendationReason": "concrete justification based on user requirements, clarity, and feasibility"
}`, langRule, in.AspectRatio, in.DurationSec, analysis.Complexity, analysis.Purpose,
		strings.Join(analysis.AvailableTools, ", "), negNote, logoNote,
		skillContext, resBlock, candidateCount)

	userPrompt = fmt.Sprintf("User Request: %s", strings.TrimSpace(in.Prompt))
	q6Flags := ResolveQ6Flags(in.Q6Flags, 0)
	injectedBlocks := []string{"exploration_contract", "planning_skills", "planning_resources"}
	if q6Flags.NarrativeDirector {
		nProf := BuildNarrativeProfile(in, analysis)
		if ndBlock := BuildNarrativePlanningBlock(nProf, true, false, in.Language); ndBlock != "" {
			sysPrompt += ndBlock
			injectedBlocks = append(injectedBlocks, "q6_narrative_director")
		}
	}
	fp = PromptFootprint{
		Stage:                    "exploration",
		SystemChars:              len(sysPrompt),
		UserChars:                len(userPrompt),
		EstimatedResourceTokens:  resources.EstimateTokens(skillContext) + resources.EstimateTokens(resourceContext),
		EstimatedTotalInputToken: resources.EstimateTokens(sysPrompt) + resources.EstimateTokens(userPrompt),
		InjectedBlocks:           injectedBlocks,
	}
	return sysPrompt, userPrompt, fp
}

// BuildFusedPlanningPrompts produces a single-call prompt that outputs
// CreativeBrief + AssetPlan + MotionSpec together (avoiding duplicate Explorer + Planner calls).
func (PromptBuilder) BuildFusedPlanningPrompts(
	in GenerateInput,
	analysis TaskAnalysis,
	skillContext string,
	resourceContext string,
	selectedConcept *CreativeConcept,
) (sysPrompt, userPrompt string, fp PromptFootprint) {
	w, h := spec.DimensionsForRatio(in.AspectRatio)
	langRule := "Write all titles, brief fields, artDirection, and scene descriptions in Simplified Chinese."
	if strings.EqualFold(in.Language, "en") {
		langRule = "Write all titles, brief fields, artDirection, and scene descriptions in concise English."
	}
	styleNote := ""
	if strings.TrimSpace(in.StylePreset) != "" {
		styleNote = fmt.Sprintf("\n- Optional style hint: %s (user intent always takes precedence).", in.StylePreset)
	}
	logoNote := ""
	if strings.TrimSpace(in.LogoURL) != "" {
		logoNote = fmt.Sprintf("\n- User provided Logo asset at %q (mark as user_provided in assetPlan).", in.LogoURL)
	}
	negNote := ""
	if len(analysis.NegatedConcepts) > 0 {
		negNote = "\n- Explicit user negations (MUST NOT include): " + strings.Join(analysis.NegatedConcepts, ", ")
	}
	resBlock := ""
	if strings.TrimSpace(resourceContext) != "" {
		resBlock = "\n\n" + sanitizeClicheTerms(resourceContext)
	}

	sysPrompt = fmt.Sprintf(`You are the Canvloom Motion Creative Director & Production Planner (Q4 Fused Planning).
%s
Canvas: %dx%d (%s), 60fps, duration: %ds | Task: %s, complexity=%s, estimatedScenes=%d.
Supported engines: gsap-svg, gsap-html, gsap-canvas (NEVER claim unsupported WebGL/3D).%s%s%s
%s%s

Distill all design knowledge into concrete, non-cliché production decisions. Do NOT force unrequested seals, stamps, dashboard cards, or neon effects.
Output ONLY a single valid JSON object with keys "creativeBrief" and "spec":
{
  "creativeBrief": {
    "schemaVersion": "1.0",
    "candidateId": "concept-a",
    "userHardConstraints": ["explicit user requirements that must not be altered"],
    "objective": "clear communication goal",
    "targetAudience": "intended viewer",
    "coreConcept": "specific visual concept",
    "visualMetaphor": "core visual metaphor",
    "subjects": [{"name": "hero object", "structure": "geometry & silhouette", "keyParts": ["part1","part2"], "relativeScale": "60%% canvas height", "spatialRelation": "center-left", "appearanceAnchor": "consistent finish & lines"}],
    "artDirection": {
      "visualGoal": "concise aesthetic goal",
      "palette": [{"role": "background", "hex": "#F4F2EB"}, {"role": "primary", "hex": "#182A34"}, {"role": "accent", "hex": "#006B65"}],
      "typography": {"primaryStyle": "clean sans/serif", "scaleHierarchy": "title > subtitle > callout", "contrastRule": ">=4.5:1 contrast"},
      "materials": "surface & lighting treatment"
    },
    "composition": {"safeMarginPercent": 7, "focalZone": "where hero sits", "textAndLabelZones": "dedicated non-overlapping text track", "hierarchy": ["1. hero", "2. headline", "3. callouts"]},
    "narrativeArc": {"opening": "...", "development": "...", "climax": "...", "ending": "..."},
    "cameraAndRhythm": "camera path and pacing beats",
    "keyFramesSpec": [{"sceneId": "s02", "targetTimeSec": 3.0, "purpose": "hero state", "verifyFocus": "subject geometry & non-overlapping labels", "priority": 1}],
    "assetPlan": {"items": [{"id": "asset-1", "name": "hero vector", "category": "procedural_supported", "role": "hero_subject", "sceneIds": ["s01","s02"], "necessity": "required", "recommendedEngine": "gsap-svg", "feasibility": "supported", "fallbackStrategy": "clean SVG"}]},
    "avoid": ["text overlap", "element occlusion", "clipped edges"]
  },
  "spec": {
    "schemaVersion": "1.0",
    "title": "concise title",
    "intent": {"type": "product-explainer|brand-intro|kinetic-type|data-story|narrative", "objective": "...", "audience": "..."},
    "canvas": {"width": %d, "height": %d, "fps": 60, "duration": %d},
    "seed": 2026,
    "artDirection": {"concept": "...", "palette": ["#hex1","#hex2","#hex3"], "typography": "...", "composition": "...", "motionLanguage": "..."},
    "scenes": [{"id": "s01", "start": 0, "end": 2.5, "purpose": "hook", "visual": "concrete visual & anchors", "camera": "dolly-in", "engine": "gsap-svg", "primitives": ["maskReveal"], "transition": "continuous"}],
    "qualityRequirements": ["zero text overlap", "safe margin >=6%%", "high contrast"]
  }
}`, langRule, w, h, in.AspectRatio, in.DurationSec, analysis.Purpose, analysis.Complexity, analysis.EstimatedScenes,
		styleNote, logoNote, negNote, skillContext, resBlock, w, h, in.DurationSec)

	var ub strings.Builder
	ub.WriteString("User Request: " + strings.TrimSpace(in.Prompt))
	if selectedConcept != nil {
		if b, err := json.Marshal(selectedConcept); err == nil {
			ub.WriteString("\n\nSelected Creative Concept (expand faithfully into creativeBrief and MotionSpec):\n" + string(b))
		}
	}
	userPrompt = ub.String()

	q6Flags := ResolveQ6Flags(in.Q6Flags, 0)
	injectedBlocks := []string{"fused_brief_spec_contract", "planning_skills", "planning_resources"}
	if q6Flags.NarrativeDirector || q6Flags.MotionSpecV2 {
		nProf := BuildNarrativeProfile(in, analysis)
		if ndBlock := BuildNarrativePlanningBlock(nProf, q6Flags.NarrativeDirector, q6Flags.MotionSpecV2, in.Language); ndBlock != "" {
			sysPrompt += ndBlock
			if q6Flags.NarrativeDirector {
				injectedBlocks = append(injectedBlocks, "q6_narrative_director")
			}
			if q6Flags.MotionSpecV2 {
				injectedBlocks = append(injectedBlocks, "q6_motion_spec_v2")
			}
		}
	}

	fp = PromptFootprint{
		Stage:                    "fused_planning",
		SystemChars:              len(sysPrompt),
		UserChars:                len(userPrompt),
		EstimatedResourceTokens:  resources.EstimateTokens(skillContext) + resources.EstimateTokens(resourceContext),
		EstimatedTotalInputToken: resources.EstimateTokens(sysPrompt) + resources.EstimateTokens(userPrompt),
		InjectedBlocks:           injectedBlocks,
	}
	return sysPrompt, userPrompt, fp
}

// BuildStyleframePrompts builds a focused, lightweight prompt to render one static
// HTML/SVG/Canvas Styleframe at a target scene & timestamp (Q4-06).
func (PromptBuilder) BuildStyleframePrompts(
	lang string,
	sfSpec StyleframeSpec,
	brief *CreativeBrief,
	sp *spec.MotionSpec,
	logoURL string,
	priorDefects []string,
) (sysPrompt, userPrompt string, fp PromptFootprint) {
	langRule := "Write all on-screen labels and titles in crisp Simplified Chinese."
	if strings.EqualFold(lang, "en") {
		langRule = "Write all on-screen labels and titles in crisp English."
	}
	logoNote := ""
	if strings.TrimSpace(logoURL) != "" {
		logoNote = fmt.Sprintf("\n- Embed user Logo via <img src=%q style=\"object-fit:contain\" />.", logoURL)
	}

	sysPrompt = fmt.Sprintf(`You are the Canvloom Styleframe Visual Designer (Q4 Static Key Visual Proof).
Output ONLY a single complete, self-contained HTML5 document (<!doctype html> ... </html>) that renders ONE crisp, static keyframe composition at %dx%d (%s).
%s%s
Rules:
- This is a STATIC Styleframe for scene %s at t=%.2fs — do NOT write a GSAP animation loop, opacity:0/height:0 hidden initial states, or external network/font requests. All hero visuals and typography MUST be 100%% visible immediately on initial static paint.
- Use a single coordinated <svg viewBox="0 0 %d %d"> (or crisp HTML/Canvas 2D) with rich, accurate subject geometry, clear key parts, disciplined spatial zones, >=6%% safe margins, high foreground/background contrast, and ZERO text overlap or clipping.
- Every label/callout must sit in a dedicated non-overlapping track and point accurately to its target component.
- Follow the CreativeBrief palette, typography, materials, and explicit Avoid rules strictly.`,
		sfSpec.Width, sfSpec.Height, sfSpec.AspectRatio, langRule, logoNote,
		sfSpec.SceneID, sfSpec.TargetTimeSec, sfSpec.Width, sfSpec.Height)

	var ub strings.Builder
	ub.WriteString(fmt.Sprintf("Styleframe Target: %s (scene=%s, t=%.2fs)\n", sfSpec.StyleframeID, sfSpec.SceneID, sfSpec.TargetTimeSec))
	if brief != nil {
		ub.WriteString("User Original Prompt: " + brief.UserOriginalPrompt + "\n")
		if len(brief.UserHardConstraints) > 0 {
			ub.WriteString("User Hard Constraints: " + strings.Join(brief.UserHardConstraints, "; ") + "\n")
		}
		if len(brief.Subjects) > 0 {
			sb, _ := json.Marshal(brief.Subjects)
			ub.WriteString("Subjects: " + string(sb) + "\n")
		}
		adB, _ := json.Marshal(brief.ArtDirection)
		ub.WriteString("ArtDirection: " + string(adB) + "\n")
		compB, _ := json.Marshal(brief.Composition)
		ub.WriteString("Composition: " + string(compB) + "\n")
		if len(brief.Avoid) > 0 {
			ub.WriteString("Avoid: " + strings.Join(brief.Avoid, "; ") + "\n")
		}
	}
	if sp != nil {
		for _, sc := range sp.Scenes {
			if sc.ID == sfSpec.SceneID {
				ub.WriteString(fmt.Sprintf("Target Scene Visual: %s (camera=%s, purpose=%s)\n", sc.Visual, sc.Camera, sc.Purpose))
				break
			}
		}
	}
	if len(priorDefects) > 0 {
		ub.WriteString("\nSTYLEFRAME REVISION REQUIRED — fix every listed defect:\n")
		for i, d := range priorDefects {
			ub.WriteString(fmt.Sprintf("%d. %s\n", i+1, d))
		}
	}
	userPrompt = ub.String()

	fp = PromptFootprint{
		Stage:                    "styleframe_gen",
		SystemChars:              len(sysPrompt),
		UserChars:                len(userPrompt),
		EstimatedResourceTokens:  0,
		EstimatedTotalInputToken: resources.EstimateTokens(sysPrompt) + resources.EstimateTokens(userPrompt),
		InjectedBlocks:           []string{"styleframe_contract", "brief_visual_core"},
	}
	return sysPrompt, userPrompt, fp
}

// BuildStyleframeCritiquePrompts builds the VLM Styleframe inspection prompt (Q4-08).
func (PromptBuilder) BuildStyleframeCritiquePrompts(
	lang string,
	sfSpec StyleframeSpec,
	brief *CreativeBrief,
) (sysPrompt, userPrompt string) {
	langRule := "Write summary, defects, and extractedLayoutNotes in Simplified Chinese."
	if strings.EqualFold(lang, "en") {
		langRule = "Write summary, defects, and extractedLayoutNotes in concise English."
	}
	sysPrompt = fmt.Sprintf(`You are the Canvloom Styleframe Art Critic (Q4 Visual Proof Review).
Inspect the attached REAL rendered Styleframe screenshot for scene %s (t=%.2fs). %s
Evaluate strictly on 0-100 scale (use null if unverifiable):
- subjectAccuracy: is the hero subject structurally accurate, recognizable, and complete?
- composition: balanced framing, >=6%% safe margins, clear focal zone?
- typography: crisp legibility, hierarchy, zero overlap or clipping?
- colorAndMaterial: coherent palette, contrast, and surface quality?
- hierarchy: clear 1->2->3 visual reading order?
- promptAdherence: honors user hard requirements and negations?
- feasibility: cleanly animatable in GSAP+SVG/HTML/Canvas?
Mark text overlap, clipping, severe occlusion, or wrong subject as severity "critical" or "major" with category "vlm_visual_defect".
In extractedLayoutNotes, record 2-4 concise concrete observations of actual subject placement, key parts, and label zones so the motion Implementer follows this rendered layout faithfully.
Return ONLY valid JSON matching the schema.`, sfSpec.SceneID, sfSpec.TargetTimeSec, langRule)

	var ub strings.Builder
	if brief != nil {
		ub.WriteString("User Request: " + brief.UserOriginalPrompt + "\n")
		if len(brief.UserHardConstraints) > 0 {
			ub.WriteString("Hard Constraints: " + strings.Join(brief.UserHardConstraints, "; ") + "\n")
		}
		if len(brief.Avoid) > 0 {
			ub.WriteString("Avoid: " + strings.Join(brief.Avoid, "; ") + "\n")
		}
	}
	ub.WriteString(fmt.Sprintf("Target Styleframe: %s | Subject: %s | Composition: %s",
		sfSpec.StyleframeID, sfSpec.VisualSubject, sfSpec.Composition))
	return sysPrompt, ub.String()
}

// BuildImplementingPrompts constructs the Q4 Implementer prompts, ensuring:
//  1. Implementer consumes FrozenArtDirection, compact CreativeBrief, AssetPlan,
//     MotionSpec, verified Styleframe constraints, and core engineering contracts.
//  2. Does NOT re-inject full raw Q3 Skills/Recipes/Knowledge prose.
//  3. Records exact serialized System/User chars, resource tokens, and image attachments.
func (PromptBuilder) BuildImplementingPrompts(
	in GenerateInput,
	analysis TaskAnalysis,
	coreEngineeringSkill string,
	primitiveSignatures string,
	brief *CreativeBrief,
	frozen *FrozenArtDirection,
	sp *spec.MotionSpec,
	styleframes []StyleframeArtifact,
	attachImages bool,
	attachedImageCount int,
	attachedImageBytes int,
) (sysPrompt, userPrompt string, fp PromptFootprint) {
	langRule := "Write all on-screen copy, labels, and typography in crisp Simplified Chinese."
	if strings.EqualFold(in.Language, "en") {
		langRule = "Write all on-screen copy, labels, and typography in crisp English."
	}
	logoNote := ""
	if strings.TrimSpace(in.LogoURL) != "" {
		logoNote = fmt.Sprintf("\n- Embed the user's Logo via <img src=%q style=\"object-fit:contain\" />.", in.LogoURL)
	}

	// Keep engineering contract complete and never omit critical safety/runtime rules.
	resourceBlock := strings.TrimSpace(coreEngineeringSkill)
	if strings.TrimSpace(primitiveSignatures) != "" {
		if resourceBlock != "" {
			resourceBlock += "\n\n"
		}
		resourceBlock += strings.TrimSpace(primitiveSignatures)
	}
	resTokens := resources.EstimateTokens(resourceBlock)
	budgetWarning := ""
	if resTokens > TargetImplementingResourceTokens {
		budgetWarning = fmt.Sprintf("implementing resource context (%d est tokens) exceeded target (%d); critical engineering/safety rules preserved without truncation", resTokens, TargetImplementingResourceTokens)
	}

	sysPrompt = fmt.Sprintf(`You are the Canvloom Motion Engineer (Q4 Guided Deterministic GSAP 3 Implementation).
Output ONLY a single complete, self-contained HTML5 document starting with <!doctype html> and ending with </html>.
%s
Canvas aspect ratio: %s | Total duration: %d seconds | Task complexity: %s (%s).%s

Verified Local Runtime & Primitives (already loaded locally; NO external CDNs or network calls):
- GSAP 3 global: gsap
- Trusted Runtime: window.CanvloomMotion.registerTimeline(tl, %d) and window.CanvloomMotion.createRng(seed)
- Verified Primitives: window.CanvloomPrimitives.{splitTextReveal, maskReveal, drawSvgPath, countUp, cameraPush, explodeLayers, lightSweep, staggerCards, heroParallax, glowPulse, barChartGrow, wipeTransition}

Core Craft & Safety Contract:
- Strictly obey the FrozenArtDirection (palette roles, subject structure, spatial zones, >=6%% safe margins, typography hierarchy, materials, and Avoid rules).
- Styleframes are visual design anchors (usage=reference_only): animate the real procedural SVG/HTML/Canvas subject smoothly across all scenes — NEVER substitute a static image for real animation.
- Zero text overlap, zero clipping, zero unanchored callouts, 100%% complete closing </script></body></html>.

%s

Mandatory Script Structure:
<script>
  (function () {
    const DURATION = %d;
    const tl = gsap.timeline({ paused: true });
    // Build all scenes at exact timestamps on tl
    window.CanvloomMotion.registerTimeline(tl, DURATION);
  })();
</script>`, langRule, in.AspectRatio, in.DurationSec, analysis.Complexity, analysis.Purpose, logoNote,
		in.DurationSec, resourceBlock, in.DurationSec)

	var ub strings.Builder
	injected := []string{"user_prompt", "core_engineering_contract"}
	ub.WriteString("Original User Request: " + strings.TrimSpace(in.Prompt) + "\n")

	if brief != nil && len(brief.UserHardConstraints) > 0 {
		ub.WriteString("User Hard Constraints: " + strings.Join(brief.UserHardConstraints, "; ") + "\n")
	}
	if frozen != nil {
		injected = append(injected, "frozen_art_direction:"+frozen.Hash[:minInt(12, len(frozen.Hash))])
		fb, _ := json.Marshal(frozen)
		ub.WriteString("\nFrozenArtDirection (authoritative visual & layout contract — DO NOT deviate):\n```json\n" + string(fb) + "\n```\n")
	}
	if brief != nil {
		injected = append(injected, "compact_creative_brief")
		// Emit only non-duplicated brief fields (NarrativeArc + AssetPlan), avoiding repeating ArtDirection already in FrozenArtDirection.
		compactBrief := map[string]any{
			"objective":    brief.Objective,
			"narrativeArc": brief.NarrativeArc,
			"assetPlan":    brief.AssetPlan,
		}
		if cb, err := json.Marshal(compactBrief); err == nil {
			ub.WriteString("\nNarrative & Asset Plan:\n```json\n" + string(cb) + "\n```\n")
		}
	}
	if attachImages && attachedImageCount > 0 {
		injected = append(injected, fmt.Sprintf("styleframe_images:%d", attachedImageCount))
		ub.WriteString(fmt.Sprintf("\nVisual Styleframe Reference: %d real rendered Styleframe image(s) are attached to this message. Match their subject geometry, proportions, spatial zones, palette, and typography hierarchy at the corresponding scene timestamps while animating smoothly.\n", attachedImageCount))
	} else if frozen != nil && len(frozen.StyleframeEvidence) > 0 {
		// Text-only guidance: provide compact verified SVG subject snippet ONLY from styleframes approved in FrozenArtDirection.
		approvedKeys := make(map[string]bool, len(frozen.StyleframeEvidence))
		for _, ref := range frozen.StyleframeEvidence {
			approvedKeys[fmt.Sprintf("%s@v%d", ref.StyleframeID, ref.Version)] = true
		}
		for _, sf := range styleframes {
			if !approvedKeys[fmt.Sprintf("%s@v%d", sf.Spec.StyleframeID, sf.Version)] {
				continue
			}
			if snip := ExtractBoundedSVGSubjectSnippet(sf, 1400); snip != "" {
				injected = append(injected, "styleframe_svg_snippet:"+sf.Spec.StyleframeID)
				ub.WriteString(fmt.Sprintf("\nVerified Styleframe %s Structure Reference (usage=%s, scene=%s t=%.2fs):\n```html\n%s\n```\n",
					sf.Spec.StyleframeID, sf.Spec.Usage, sf.Spec.SceneID, sf.Spec.TargetTimeSec, snip))
				break
			}
		}
	}
	if sp != nil {
		injected = append(injected, "motion_spec")
		specBytes, _ := json.MarshalIndent(sp, "", "  ")
		ub.WriteString("\nApproved MotionSpec Storyboard:\n```json\n" + string(specBytes) + "\n```")
	}
	userPrompt = ub.String()

	q6Flags := ResolveQ6Flags(in.Q6Flags, 0)
	if q6ImplBlock := BuildImplementingNarrativeAndBindingBlock(sp, q6Flags); q6ImplBlock != "" {
		sysPrompt += q6ImplBlock
		if q6Flags.NarrativeDirector {
			injected = append(injected, "q6_narrative_execution")
		}
		if q6Flags.MotionSpecV2 {
			injected = append(injected, "q6_object_binding_contract")
		}
	}

	fp = PromptFootprint{
		Stage:                    "implementing",
		SystemChars:              len(sysPrompt),
		UserChars:                len(userPrompt),
		EstimatedResourceTokens:  resTokens,
		EstimatedTotalInputToken: resources.EstimateTokens(sysPrompt) + resources.EstimateTokens(userPrompt),
		StyleframeImagesAttached: attachedImageCount,
		ImageAttachmentBytes:     attachedImageBytes,
		InjectedBlocks:           injected,
		BudgetWarning:            budgetWarning,
	}
	return sysPrompt, userPrompt, fp
}

// sanitizeClicheTerms strips known Q3-observed unrequested visual cliché terms
// (such as forced seal/stamp recommendations) when feeding planning knowledge.
func sanitizeClicheTerms(s string) string {
	r := strings.NewReplacer(
		"crisp takeaway seal/summary hold", "crisp summary hold",
		"takeaway seal", "clean summary",
	)
	return r.Replace(s)
}
