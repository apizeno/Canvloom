package agent

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/motion/spec"
)

// RepairAction is a single prioritized, scoped fix derived from a VisualDefect.
type RepairAction struct {
	DefectID    string `json:"defectId"`
	Priority    int    `json:"priority"` // 1=critical, 2=major visual defect, 3=major subjective, 4=minor
	Scope       string `json:"scope"`    // param | scene | global
	TargetScene string `json:"targetScene,omitempty"`
	Instruction string `json:"instruction"`
}

// RepairPlan captures the minimal targeted edits needed to resolve visual defects
// while preserving working scenes, narrative, and user intent.
type RepairPlan struct {
	ShouldRepair  bool           `json:"shouldRepair"`
	SkipReason    string         `json:"skipReason,omitempty"`
	Actions       []RepairAction `json:"actions,omitempty"`
	PreserveRules []string       `json:"preserveRules,omitempty"`
}

// RepairPlanner translates a VisualCritiqueReport into a minimal, prioritized RepairPlan.
type RepairPlanner struct{}

// BuildPlan filters and prioritizes defects, avoiding unnecessary full rewrites when
// the critique passed or contains no actionable critical/major defects.
func (RepairPlanner) BuildPlan(rep *critic.VisualCritiqueReport) RepairPlan {
	if rep == nil {
		return RepairPlan{ShouldRepair: false, SkipReason: "no visual critique report available"}
	}
	if rep.EvaluationStatus != "evaluated" && rep.EvaluationStatus != "partial" {
		return RepairPlan{ShouldRepair: false, SkipReason: fmt.Sprintf("visual critique status is %s", rep.EvaluationStatus)}
	}
	if rep.Passed {
		return RepairPlan{ShouldRepair: false, SkipReason: "visual critique passed quality threshold with zero critical defects"}
	}

	actions := make([]RepairAction, 0, len(rep.Defects))
	hasActionable := false
	for _, d := range rep.Defects {
		prio := 4
		switch {
		case d.Severity == "critical":
			prio = 1
			hasActionable = true
		case d.Severity == "major" && d.Category != "subjective_aesthetic":
			prio = 2
			hasActionable = true
		case d.Severity == "major":
			prio = 3
			hasActionable = true
		}
		instr := strings.TrimSpace(d.Suggestion)
		if instr == "" {
			instr = strings.TrimSpace(d.Evidence)
		}
		if instr == "" {
			continue
		}
		actions = append(actions, RepairAction{
			DefectID:    d.ID,
			Priority:    prio,
			Scope:       d.RepairScope,
			TargetScene: d.SceneID,
			Instruction: fmt.Sprintf("[%s/%s] %s (evidence: %s)", d.Severity, d.Type, instr, d.Evidence),
		})
	}

	sort.SliceStable(actions, func(i, j int) bool {
		return actions[i].Priority < actions[j].Priority
	})

	if !hasActionable {
		return RepairPlan{
			ShouldRepair: false,
			SkipReason:   "no critical or major visual defects to repair",
			Actions:      actions,
		}
	}

	return RepairPlan{
		ShouldRepair: true,
		Actions:      actions,
		PreserveRules: []string{
			"Apply the smallest necessary HTML/CSS/SVG/GSAP changes to fix the listed defects; do NOT rewrite unrelated working scenes from scratch.",
			"Preserve the original user brief, narrative beats, brand copy, color direction, and scene timestamps unless a defect explicitly targets them.",
			"Keep all animations bound to window.CanvloomMotion.registerTimeline(tl, DURATION) using local /motion/gsap.min.js and window.CanvloomPrimitives.",
		},
	}
}

// BuildTargetedRepairPrompts builds focused system and user prompts for Q2 visual defect repair.
func (RepairPlanner) BuildTargetedRepairPrompts(
	lang string,
	brief string,
	aspectRatio string,
	durationSec int,
	currentHTML string,
	sp *spec.MotionSpec,
	plan RepairPlan,
) (string, string) {
	return (RepairPlanner{}).BuildTargetedRepairPromptsWithKnowledge(
		lang, brief, aspectRatio, durationSec, currentHTML, sp, plan, "",
	)
}

// BuildTargetedRepairPromptsWithKnowledge extends targeted repair prompts with
// Q3 defect-matched professional repair knowledge when task routing is enabled.
func (RepairPlanner) BuildTargetedRepairPromptsWithKnowledge(
	lang string,
	brief string,
	aspectRatio string,
	durationSec int,
	currentHTML string,
	sp *spec.MotionSpec,
	plan RepairPlan,
	repairKnowledgeContext string,
) (string, string) {
	langRule := "Keep all on-screen copy and labels in crisp Simplified Chinese unless the original brief is in English."
	if strings.EqualFold(lang, "en") {
		langRule = "Keep all on-screen copy and labels in crisp English."
	}

	kbBlock := ""
	if strings.TrimSpace(repairKnowledgeContext) != "" {
		kbBlock = "\n\n" + strings.TrimSpace(repairKnowledgeContext)
	}

	sysPrompt := fmt.Sprintf(`You are the Canvloom Motion Targeted Repair Engineer (Q2 QualityLoop).
You are fixing specific visual defects found in real rendered screenshots of an existing GSAP 3 HTML5 motion piece.
Output ONLY a single complete, self-contained HTML5 document starting with <!doctype html> and ending with </html>.
%s
Canvas aspect ratio: %s | Total duration: %d seconds.

Mandatory Preservation & Repair Rules:
- Make the MINIMUM necessary targeted edits to eliminate every listed critical and major defect (text overlap, clipping, low contrast, occlusion, misalignment, transition glitch, or blank frame).
- Do NOT discard working scenes, narrative structure, visual style, or explicit user requirements.
- Enforce >=6%% safe margins, clear text/background contrast, and non-overlapping text/graphic zones.
- Keep deterministic playback: const DURATION = %d; const tl = gsap.timeline({ paused: true }); window.CanvloomMotion.registerTimeline(tl, DURATION);
- Use ONLY local /motion/gsap.min.js, /motion/canvloom-runtime.js, and /motion/canvloom-primitives.js (NO external CDNs or network fetches).%s`, langRule, aspectRatio, durationSec, durationSec, kbBlock)

	var ub strings.Builder
	ub.WriteString(fmt.Sprintf("Original User Brief: %s\n\n", strings.TrimSpace(brief)))
	if sp != nil {
		if b, err := json.Marshal(sp); err == nil {
			ub.WriteString(fmt.Sprintf("MotionSpec Reference: %s\n\n", string(b)))
		}
	}
	return BuildTargetedRepairPromptsWithArtDirection(sysPrompt, ub.String(), currentHTML, plan, nil)
}

// BuildTargetedRepairPromptsWithFrozenArtDirection injects FrozenArtDirection
// constraints into targeted repair so Q2 repair stays faithful to Q4 frozen design.
func (RepairPlanner) BuildTargetedRepairPromptsWithFrozenArtDirection(
	lang string,
	brief string,
	aspectRatio string,
	durationSec int,
	currentHTML string,
	sp *spec.MotionSpec,
	plan RepairPlan,
	repairKnowledgeContext string,
	frozen *FrozenArtDirection,
) (string, string) {
	sysP, baseUser := (RepairPlanner{}).BuildTargetedRepairPromptsWithKnowledge(
		lang, brief, aspectRatio, durationSec, "", sp, plan, repairKnowledgeContext,
	)
	if frozen == nil {
		return (RepairPlanner{}).BuildTargetedRepairPromptsWithKnowledge(
			lang, brief, aspectRatio, durationSec, currentHTML, sp, plan, repairKnowledgeContext,
		)
	}
	// Strip the empty trailing html block from baseUser and re-append with FrozenArtDirection.
	if idx := strings.Index(baseUser, "\nCurrent HTML to patch:"); idx >= 0 {
		baseUser = baseUser[:idx]
	}
	var ub strings.Builder
	ub.WriteString(baseUser)
	if fb, err := json.Marshal(frozen); err == nil {
		ub.WriteString(fmt.Sprintf("\nFrozenArtDirection (MUST preserve subject, palette, layout rules, and Avoid list; hash=%s):\n%s\n", frozen.Hash, string(fb)))
	}
	ub.WriteString(fmt.Sprintf("\nCurrent HTML to patch:\n```html\n%s\n```", currentHTML))
	return sysP, ub.String()
}

func BuildTargetedRepairPromptsWithArtDirection(sysPrompt, prefixUser, currentHTML string, plan RepairPlan, _ *FrozenArtDirection) (string, string) {
	var ub strings.Builder
	ub.WriteString(prefixUser)
	ub.WriteString("Prioritized Targeted Repair Plan (fix Priority 1 & 2 defects first):\n")
	for i, a := range plan.Actions {
		sceneTag := ""
		if a.TargetScene != "" {
			sceneTag = fmt.Sprintf(" scene=%s", a.TargetScene)
		}
		ub.WriteString(fmt.Sprintf("%d. (P%d, scope=%s%s) %s\n", i+1, a.Priority, a.Scope, sceneTag, a.Instruction))
	}
	ub.WriteString("\nPreservation Constraints:\n")
	for _, r := range plan.PreserveRules {
		ub.WriteString("- " + r + "\n")
	}
	ub.WriteString(fmt.Sprintf("\nCurrent HTML to patch:\n```html\n%s\n```", currentHTML))
	return sysPrompt, ub.String()
}
