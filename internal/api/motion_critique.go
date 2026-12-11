package api

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/motion/critic"
	motionruntime "github.com/apizeno/Canvloom/internal/motion/runtime"
	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol"
	"github.com/apizeno/Canvloom/internal/router"
	"github.com/apizeno/Canvloom/internal/usage"
	"github.com/gin-gonic/gin"
)

type motionCritiqueReq struct {
	CurrentHTML string           `json:"currentHtml"`
	Keyframes   []string         `json:"keyframes"`
	Timestamps  []float64        `json:"timestamps,omitempty"`
	Prompt      string           `json:"prompt,omitempty"`
	Spec        *spec.MotionSpec `json:"spec,omitempty"`
	AspectRatio string           `json:"aspectRatio"`
	DurationSec int              `json:"durationSec"`
	Language    string           `json:"language"`
	RouteMode   string           `json:"routeMode"`
	ProviderID  string           `json:"providerId"`
	ChannelID   string           `json:"channelId"`
	Model       string           `json:"model"`
}

// CritiqueMotion executes Layer 1 (deterministic technical hard-gate) + Layer 2 (VLM structured
// 7-dimension visual critique with backend-computed weighted score & safe HTML patch verification).
func (h *Handlers) CritiqueMotion(c *gin.Context) {
	var body motionCritiqueReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	currentHTML := strings.TrimSpace(body.CurrentHTML)
	if currentHTML == "" || len(body.Keyframes) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "currentHtml and at least 1 keyframe are required"})
		return
	}
	if len(body.Keyframes) > 6 {
		body.Keyframes = body.Keyframes[:6]
	}

	var images []protocol.ImageInput
	var frameLabels []string
	for i, kf := range body.Keyframes {
		ext, rawBytes, decErr := decodeDataURLFrame(kf)
		if decErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid keyframe %d: %v", i, decErr)})
			return
		}
		mime := "image/jpeg"
		if ext == "png" {
			mime = "image/png"
		} else if ext == "webp" {
			mime = "image/webp"
		}
		images = append(images, protocol.ImageInput{
			MimeType: mime,
			Base64:   base64.StdEncoding.EncodeToString(rawBytes),
			FileName: fmt.Sprintf("keyframe_%d.%s", i+1, ext),
		})
		if i < len(body.Timestamps) {
			frameLabels = append(frameLabels, fmt.Sprintf("Frame %d @ %.2fs", i+1, body.Timestamps[i]))
		} else {
			frameLabels = append(frameLabels, fmt.Sprintf("Frame %d", i+1))
		}
	}

	decision, err := h.routing.Resolve(c.Request.Context(), router.Request{
		Modality:   "text",
		RouteMode:  body.RouteMode,
		ProviderID: body.ProviderID,
		ChannelID:  body.ChannelID,
		ModelID:    body.Model,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ensureMotionTimeout(decision)

	lang := strings.ToLower(strings.TrimSpace(body.Language))
	if lang != "en" {
		lang = "zh"
	}
	langRule := "Write summary, evidence, suggestions, and reviewLimitations in Simplified Chinese."
	if lang == "en" {
		langRule = "Write summary, evidence, suggestions, and reviewLimitations in concise English."
	}

	// Layer 1: Deterministic Technical Hard-Gate
	tech := critic.RunTechnicalCheck(currentHTML, body.Spec)
	techBytes, _ := json.Marshal(tech)

	sysPrompt := fmt.Sprintf(`You are the Canvloom Motion Visual Critic (M5 Two-Layer Quality Audit).
Inspect the attached timestamped keyframe screenshots together with the original brief, MotionSpec, Layer 1 technical check results, and HTML source.

Score these 7 dimensions honestly on a 0-100 scale (the backend will compute the authoritative weighted total):
- visual (20%%): aesthetic craft, palette harmony, material/typography polish
- motion (20%%): motion expressiveness, physical easing, continuity, visual tension
- rhythm (15%%): pacing, holds, climax, transitions, copy readability duration
- creativity (15%%): distinctive visual metaphor appropriate to the brief (not generic web cards)
- intent (10%%): fidelity to the user's goal, narrative clarity, accurate copy
- layout (10%%): focal hierarchy, safe margins, zero clipping/overlap, contrast
- technical (10%%): deterministic timeline, clean rendering, asset/runtime stability

Distinguish intentional whitespace, dark cinema frames, or layered occlusion from genuine defects.
Repair priority: 1) Technical hard failures, 2) Major intent/readability defects, 3) Aesthetic/rhythm polish.
Preserve already strong scenes whenever possible (scene/param scope before global rewrite).

%s
Return ONLY valid JSON with this exact shape (no prose outside JSON):
{
  "passed": true or false,
  "summary": "concise 1-sentence audit verdict",
  "dimensions": {"visual": 85, "motion": 80, "rhythm": 82, "creativity": 84, "intent": 90, "layout": 88, "technical": 100},
  "issues": [
    {
      "id": "issue-01",
      "sceneId": "s02",
      "timeRange": [1.5, 4.0],
      "severity": "critical|major|minor",
      "type": "layout-clipping|motion-rhythm|contrast|intent-mismatch|technical",
      "evidence": "concrete observation from the keyframes/code",
      "suggestion": "targeted fix preserving good scenes",
      "repairScope": "param|scene|global"
    }
  ],
  "reviewLimitations": ["..."],
  "fixedHtml": "complete repaired <!doctype html>...</html> ONLY if passed is false, otherwise empty string"
}
If you provide fixedHtml, bind all animations to window.CanvloomMotion.registerTimeline(tl, DURATION) using local /motion/gsap.min.js and window.CanvloomPrimitives.`, langRule)

	var userBuilder strings.Builder
	userBuilder.WriteString(fmt.Sprintf("Aspect Ratio: %s | Duration: %ds\n", strings.TrimSpace(body.AspectRatio), clampMotionDuration(body.DurationSec)))
	userBuilder.WriteString(fmt.Sprintf("Attached Keyframes: %s\n", strings.Join(frameLabels, ", ")))
	if strings.TrimSpace(body.Prompt) != "" {
		userBuilder.WriteString(fmt.Sprintf("Original User Brief: %s\n", strings.TrimSpace(body.Prompt)))
	}
	if body.Spec != nil {
		if specBytes, mErr := json.Marshal(body.Spec); mErr == nil {
			userBuilder.WriteString(fmt.Sprintf("MotionSpec: %s\n", string(specBytes)))
		}
	}
	userBuilder.WriteString(fmt.Sprintf("Layer 1 Technical Check: %s\n", string(techBytes)))
	userBuilder.WriteString(fmt.Sprintf("Current HTML:\n```html\n%s\n```", currentHTML))

	start := time.Now()
	res, err := h.invokeTextProtocol(c.Request.Context(), decision, protocol.ChatRequest{
		Model: decision.ProviderModelID,
		Messages: []protocol.ChatMessage{
			{Role: "system", Content: sysPrompt},
			{Role: "user", Content: userBuilder.String(), Images: images},
		},
	}, nil)
	durationMs := time.Since(start).Milliseconds()
	if err != nil {
		h.usage.Log(c.Request.Context(), usage.Input{
			ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
			ModelID: decision.ProviderModelID, Modality: "text", RouteMode: decision.RouteMode,
			Status: "failed", DurationMs: durationMs,
		})
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	var pt, ct, tt int
	if res.Usage != nil {
		pt, ct, tt = res.Usage.PromptTokens, res.Usage.CompletionTokens, res.Usage.TotalTokens
	}
	h.usage.Log(c.Request.Context(), usage.Input{
		ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
		ModelID: decision.ProviderModelID, Modality: "text", RouteMode: decision.RouteMode,
		Status: "succeeded", DurationMs: durationMs,
		PromptTokens: pt, CompletionTokens: ct, TotalTokens: tt,
	})

	report, err := critic.ParseAndValidateCritique(res.Text, tech, lang, critic.DefaultPassThreshold)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "visual critic returned invalid JSON: " + err.Error()})
		return
	}

	// Sanitize & technically verify any proposed fixedHtml before returning it
	if report.FixedHTML != "" {
		wrapped := motionruntime.SanitizeAndWrapHTML(report.FixedHTML)
		patchTech := critic.RunTechnicalCheck(wrapped, body.Spec)
		if !patchTech.Passed {
			// Reject unsafe/broken patch rather than regressing the user's canvas
			report.FixedHTML = ""
			report.Status = "needs_review"
			if lang == "en" {
				report.ReviewLimitations = append(report.ReviewLimitations, "Auto-generated patch failed Layer 1 technical verification and was discarded.")
			} else {
				report.ReviewLimitations = append(report.ReviewLimitations, "模型生成的自动修复代码未通过第一层技术硬门槛，已安全丢弃以防回退。")
			}
		} else {
			report.FixedHTML = wrapped
		}
	}

	report.Model = decision.ProviderModelID
	report.RouteMode = decision.RouteMode
	c.JSON(http.StatusOK, report)
}
