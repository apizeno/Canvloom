package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/motion/resources"
	motionruntime "github.com/apizeno/Canvloom/internal/motion/runtime"
	"github.com/apizeno/Canvloom/internal/motion/skills"
	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol"
)

// TextInvoker abstracts the multi-protocol LLM call so the orchestrator stays provider-agnostic and testable.
type TextInvoker func(ctx context.Context, req protocol.ChatRequest) (*protocol.ChatResult, error)

// GenerateInput captures a user's motion creation request.
type GenerateInput struct {
	Prompt      string
	StylePreset string
	AspectRatio string
	DurationSec int
	LogoURL     string
	Language    string
	Mode        string // fast | standard | pro
	ModelID     string
}

// StageTrace records latency and status of each orchestration stage for observability.
type StageTrace struct {
	Stage      string   `json:"stage"`
	DurationMs int64    `json:"durationMs"`
	SkillRefs  []string `json:"skillRefs,omitempty"`
	Status     string   `json:"status"`
}

// GenerateOutput is the structured result returned by the Motion Agent Orchestrator.
type GenerateOutput struct {
	HTML           string           `json:"html"`
	Spec           *spec.MotionSpec `json:"spec,omitempty"`
	SkillRefs      []string         `json:"skillRefs"`
	StyleProfileID string           `json:"styleProfileId,omitempty"`
	KnowledgeRefs  []string         `json:"knowledgeRefs,omitempty"`
	CaseRefs       []string         `json:"caseRefs,omitempty"`
	PrimitiveRefs  []string         `json:"primitiveRefs,omitempty"`
	Stages         []StageTrace     `json:"stages"`
	Mode           string           `json:"mode"`
	DurationSec    int              `json:"durationSec"`
	AspectRatio    string           `json:"aspectRatio"`
	PromptTokens   int              `json:"-"`
	CompTokens     int              `json:"-"`
	TotalTokens    int              `json:"-"`
	FinishReason   string           `json:"finishReason,omitempty"`
}

// Orchestrator coordinates multi-stage Motion planning (MotionSpec), skill routing, M4 resource retrieval, and deterministic compilation.
type Orchestrator struct {
	skills    *skills.Registry
	resources *resources.Registry
}

func NewOrchestrator(skillReg *skills.Registry) *Orchestrator {
	if skillReg == nil {
		skillReg = skills.NewBuiltinRegistry()
	}
	return &Orchestrator{
		skills:    skillReg,
		resources: resources.DefaultRegistry(),
	}
}

func (o *Orchestrator) Skills() *skills.Registry {
	return o.skills
}

func (o *Orchestrator) Resources() *resources.Registry {
	return o.resources
}

// Generate runs the requested execution tier (`fast` = 1 pass, `standard`/`pro` = Planning MotionSpec -> Implementing HTML).
func (o *Orchestrator) Generate(ctx context.Context, in GenerateInput, invoke TextInvoker) (*GenerateOutput, error) {
	mode := normalizeMode(in.Mode)
	lang := "zh"
	if strings.EqualFold(strings.TrimSpace(in.Language), "en") {
		lang = "en"
	}
	ratio := strings.TrimSpace(in.AspectRatio)
	if ratio == "" {
		ratio = "16:9"
	}
	dur := in.DurationSec
	if dur < 3 {
		dur = 8
	}
	if dur > 360 {
		dur = 360
	}

	resSel := o.resources.SelectForTask(in.Prompt, in.StylePreset, ratio)

	out := &GenerateOutput{
		Mode:           mode,
		DurationSec:    dur,
		AspectRatio:    ratio,
		SkillRefs:      make([]string, 0),
		StyleProfileID: resSel.ProfileID(),
		KnowledgeRefs:  resSel.KnowledgeIDs(),
		CaseRefs:       resSel.CaseIDs(),
		PrimitiveRefs:  resSel.PrimitiveIDs(),
		Stages:         make([]StageTrace, 0, 2),
	}

	var motionSpec *spec.MotionSpec

	// Stage 1: Planning (standard & pro tiers produce a validated MotionSpec storyboard first)
	if mode != "fast" {
		planStart := time.Now()
		planSkills := o.skills.SelectForStage("planning")
		planSkillCtx, planIDs := skills.RenderContext(planSkills)
		out.SkillRefs = appendUnique(out.SkillRefs, planIDs...)

		planSys := buildPlanningSystemPrompt(lang, dur, ratio, in.StylePreset, in.LogoURL, planSkillCtx, resSel.RenderPlanningContext())
		planUser := fmt.Sprintf("Creative Brief: %s", strings.TrimSpace(in.Prompt))

		planRes, err := invoke(ctx, protocol.ChatRequest{
			Model:     in.ModelID,
			MaxTokens: intPtr(2048),
			Messages: []protocol.ChatMessage{
				{Role: "system", Content: planSys},
				{Role: "user", Content: planUser},
			},
		})
		if err != nil {
			out.Stages = append(out.Stages, StageTrace{
				Stage: "planning", DurationMs: time.Since(planStart).Milliseconds(),
				SkillRefs: planIDs, Status: "failed",
			})
			return nil, fmt.Errorf("motion planning stage failed: %w", err)
		}
		accumulateUsage(out, planRes.Usage)

		parsed, parseErr := spec.ParseSpecJSON(planRes.Text, dur, ratio)
		if parseErr != nil {
			// Graceful fallback: record planning warning and continue directly to implementation
			out.Stages = append(out.Stages, StageTrace{
				Stage: "planning", DurationMs: time.Since(planStart).Milliseconds(),
				SkillRefs: planIDs, Status: "fallback",
			})
		} else {
			parsed.SkillRefs = planIDs
			parsed.PrimitiveRefs = appendUnique(parsed.PrimitiveRefs, resSel.PrimitiveIDs()...)
			motionSpec = parsed
			out.Spec = parsed
			out.Stages = append(out.Stages, StageTrace{
				Stage: "planning", DurationMs: time.Since(planStart).Milliseconds(),
				SkillRefs: planIDs, Status: "succeeded",
			})
		}
	}

	// Stage 2: Implementing (compile MotionSpec + skills + CanvloomPrimitives into deterministic GSAP 3 HTML)
	implStart := time.Now()
	implSkills := o.skills.SelectForStage("implementing")
	if mode == "fast" {
		implSkills = o.skills.List()
	}
	implSkillCtx, implIDs := skills.RenderContext(implSkills)
	out.SkillRefs = appendUnique(out.SkillRefs, implIDs...)

	implSys := buildImplementingSystemPrompt(lang, dur, ratio, in.StylePreset, in.LogoURL, implSkillCtx, resSel.RenderImplementationContext())
	implUser := buildImplementingUserPrompt(in.Prompt, motionSpec)

	implRes, err := invoke(ctx, protocol.ChatRequest{
		Model:     in.ModelID,
		MaxTokens: intPtr(8192),
		Messages: []protocol.ChatMessage{
			{Role: "system", Content: implSys},
			{Role: "user", Content: implUser},
		},
	})
	if err != nil {
		out.Stages = append(out.Stages, StageTrace{
			Stage: "implementing", DurationMs: time.Since(implStart).Milliseconds(),
			SkillRefs: implIDs, Status: "failed",
		})
		return nil, fmt.Errorf("motion implementation stage failed: %w", err)
	}
	accumulateUsage(out, implRes.Usage)
	out.FinishReason = implRes.FinishReason

	html := motionruntime.SanitizeAndWrapHTML(implRes.Text)
	if html == "" {
		return nil, fmt.Errorf("model returned empty motion HTML")
	}
	out.HTML = html
	out.Stages = append(out.Stages, StageTrace{
		Stage: "implementing", DurationMs: time.Since(implStart).Milliseconds(),
		SkillRefs: implIDs, Status: "succeeded",
	})

	// Stage 2.5: Automatic Technical Hard-Gate Recovery (if truncated or missing GSAP timeline)
	tech := critic.RunTechnicalCheck(out.HTML, motionSpec)
	if mode != "fast" && (!tech.Passed || strings.EqualFold(out.FinishReason, "length")) {
		repairStart := time.Now()
		var reasons []string
		if strings.EqualFold(out.FinishReason, "length") {
			reasons = append(reasons, "previous output was truncated (finish_reason=length) before closing </html> and <script>")
		}
		for _, iss := range tech.BlockingIssues {
			reasons = append(reasons, iss.Evidence)
		}
		repairPrompt := fmt.Sprintf(
			"%s\n\nCRITICAL TECHNICAL RECOVERY:\nYour previous HTML failed deterministic verification (%s).\nRegenerate a MORE COMPACT, 100%% COMPLETE single HTML5 document (target 3,500-6,500 characters total so it NEVER truncates). Simplify verbose SVG paths while keeping crisp visual craft, and MUST include the full <script> with gsap.timeline + window.CanvloomMotion.registerTimeline(tl, %d) and closing </body></html>.",
			implUser, strings.Join(reasons, "; "), dur,
		)
		repRes, repErr := invoke(ctx, protocol.ChatRequest{
			Model:     in.ModelID,
			MaxTokens: intPtr(8192),
			Messages: []protocol.ChatMessage{
				{Role: "system", Content: implSys},
				{Role: "user", Content: repairPrompt},
			},
		})
		if repErr == nil && repRes != nil {
			accumulateUsage(out, repRes.Usage)
			repHTML := motionruntime.SanitizeAndWrapHTML(repRes.Text)
			repTech := critic.RunTechnicalCheck(repHTML, motionSpec)
			if repHTML != "" && (repTech.Passed || repTech.Score > tech.Score) {
				out.HTML = repHTML
				out.FinishReason = repRes.FinishReason
				out.Stages = append(out.Stages, StageTrace{
					Stage: "tech-repair", DurationMs: time.Since(repairStart).Milliseconds(),
					SkillRefs: implIDs, Status: "succeeded",
				})
			} else {
				out.Stages = append(out.Stages, StageTrace{
					Stage: "tech-repair", DurationMs: time.Since(repairStart).Milliseconds(),
					SkillRefs: implIDs, Status: "failed",
				})
			}
		} else {
			out.Stages = append(out.Stages, StageTrace{
				Stage: "tech-repair", DurationMs: time.Since(repairStart).Milliseconds(),
				SkillRefs: implIDs, Status: "failed",
			})
		}
	}

	return out, nil
}

func intPtr(v int) *int { return &v }

func normalizeMode(m string) string {
	switch strings.ToLower(strings.TrimSpace(m)) {
	case "fast":
		return "fast"
	case "pro":
		return "pro"
	default:
		return "standard"
	}
}

func accumulateUsage(out *GenerateOutput, u *protocol.Usage) {
	if u == nil {
		return
	}
	out.PromptTokens += u.PromptTokens
	out.CompTokens += u.CompletionTokens
	out.TotalTokens += u.TotalTokens
}

func appendUnique(dst []string, items ...string) []string {
	seen := make(map[string]bool, len(dst))
	for _, s := range dst {
		seen[s] = true
	}
	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			dst = append(dst, item)
		}
	}
	return dst
}

func buildPlanningSystemPrompt(lang string, durationSec int, aspectRatio, stylePreset, logoURL, skillContext, resourceContext string) string {
	w, h := spec.DimensionsForRatio(aspectRatio)
	langRule := "Write title, intent, artDirection, and scene descriptions in Simplified Chinese."
	if lang == "en" {
		langRule = "Write title, intent, artDirection, and scene descriptions in concise English."
	}
	styleNote := ""
	if strings.TrimSpace(stylePreset) != "" {
		styleNote = fmt.Sprintf("\n- Optional style direction hint: %s (adapt thoughtfully; user intent takes precedence).", stylePreset)
	}
	logoNote := ""
	if strings.TrimSpace(logoURL) != "" {
		logoNote = fmt.Sprintf("\n- User provided a brand Logo asset at %q; plan a clean reveal moment for it.", logoURL)
	}
	resBlock := ""
	if strings.TrimSpace(resourceContext) != "" {
		resBlock = "\n\n" + resourceContext
	}

	return fmt.Sprintf(`You are the Canvloom Motion Creative Director (Stage 1: Planning).
%s
Canvas: %dx%d (%s), 60fps, total duration: %d seconds.%s%s
%s%s

Output ONLY valid JSON matching MotionSpec v1.0 (no markdown prose outside JSON):
{
  "schemaVersion": "1.0",
  "title": "concise project title",
  "intent": {"type": "brand-intro|product-explainer|kinetic-type|data-story|narrative", "objective": "core communication goal", "audience": "target viewer"},
  "canvas": {"width": %d, "height": %d, "fps": 60, "duration": %d},
  "seed": 2026,
  "artDirection": {
    "concept": "distinctive visual metaphor (avoid generic web-app card clichés)",
    "palette": ["#hexBg", "#hexPrimary", "#hexAccent"],
    "typography": "font scale & hierarchy plan",
    "composition": "spatial framing & safe-margin plan",
    "motionLanguage": "easing, stagger, and transition rhythm"
  },
  "scenes": [
    {"id": "s01", "start": 0, "end": 2.5, "purpose": "hook", "visual": "concrete visual state & motion", "camera": "dolly-in", "engine": "gsap-svg", "primitives": ["maskReveal"], "transition": "continuous"}
  ],
  "qualityRequirements": ["readable copy", "zero clipping", "clear focal hierarchy"]
}`, langRule, w, h, aspectRatio, durationSec, styleNote, logoNote, skillContext, resBlock, w, h, durationSec)
}

func buildImplementingSystemPrompt(lang string, durationSec int, aspectRatio, stylePreset, logoURL, skillContext, primitiveContext string) string {
	langRule := "Write all on-screen copy, labels, and typography in crisp Simplified Chinese."
	if lang == "en" {
		langRule = "Write all on-screen copy, labels, and typography in crisp English."
	}
	styleNote := ""
	if strings.TrimSpace(stylePreset) != "" {
		styleNote = fmt.Sprintf("\n- Style reference: %s (tailor visuals to the MotionSpec rather than generic templates).", stylePreset)
	}
	logoNote := ""
	if strings.TrimSpace(logoURL) != "" {
		logoNote = fmt.Sprintf("\n- Embed the user's Logo via <img src=%q style=\"object-fit:contain\" />.", logoURL)
	}
	primBlock := ""
	if strings.TrimSpace(primitiveContext) != "" {
		primBlock = "\n\n" + primitiveContext
	}

	return fmt.Sprintf(`You are the Canvloom Motion Engineer (Stage 2: Deterministic GSAP 3 Implementation).
Output ONLY a single complete, self-contained HTML5 document starting with <!doctype html> and ending with </html>.
%s
Canvas aspect ratio: %s | Total duration: %d seconds.%s%s
%s%s

Verified Local Runtime & Primitives Available (already loaded via local scripts):
- GSAP 3 global: gsap
- Trusted Runtime: window.CanvloomMotion.registerTimeline(tl, %d) and window.CanvloomMotion.createRng(seed)
- Verified Primitives: window.CanvloomPrimitives.{splitTextReveal, maskReveal, drawSvgPath, countUp, cameraPush, explodeLayers, lightSweep, staggerCards, heroParallax, glowPulse, barChartGrow, wipeTransition}
- Keep SVG geometry and CSS clean and compact (target 3,500-7,000 chars total) so the entire document including the GSAP <script> and closing </html> is never truncated.

Mandatory Script Structure:
<script>
  (function () {
    const DURATION = %d;
    const tl = gsap.timeline({ paused: true });
    // Build all scenes at exact timestamps on tl using GSAP + SVG/Canvas + CanvloomPrimitives
    window.CanvloomMotion.registerTimeline(tl, DURATION);
  })();
</script>`, langRule, aspectRatio, durationSec, styleNote, logoNote, skillContext, primBlock, durationSec, durationSec)
}

func buildImplementingUserPrompt(brief string, sp *spec.MotionSpec) string {
	if sp == nil {
		return fmt.Sprintf("Motion Brief: %s", strings.TrimSpace(brief))
	}
	specBytes, _ := json.MarshalIndent(sp, "", "  ")
	return fmt.Sprintf("Original Brief: %s\n\nApproved MotionSpec Storyboard (follow scenes, palette, typography, and timestamps closely):\n```json\n%s\n```",
		strings.TrimSpace(brief), string(specBytes))
}
