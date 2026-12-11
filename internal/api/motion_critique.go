package api

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/protocol"
	"github.com/apizeno/Canvloom/internal/router"
	"github.com/apizeno/Canvloom/internal/usage"
	"github.com/gin-gonic/gin"
)

type motionCritiqueReq struct {
	CurrentHTML string   `json:"currentHtml"`
	Keyframes   []string `json:"keyframes"`
	AspectRatio string   `json:"aspectRatio"`
	DurationSec int      `json:"durationSec"`
	Language    string   `json:"language"`
	RouteMode   string   `json:"routeMode"`
	ProviderID  string   `json:"providerId"`
	ChannelID   string   `json:"channelId"`
	Model       string   `json:"model"`
}

type motionCritiqueResult struct {
	Passed    bool     `json:"passed"`
	Summary   string   `json:"summary"`
	Issues    []string `json:"issues"`
	FixedHTML string   `json:"fixedHtml,omitempty"`
	Model     string   `json:"model,omitempty"`
	RouteMode string   `json:"routeMode,omitempty"`
}

// CritiqueMotion sends sampled keyframe screenshots + HTML source to a vision-capable LLM
// to inspect for clipping, overlap, low contrast, or layout defects and optionally auto-patch the HTML.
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

	lang := strings.ToLower(strings.TrimSpace(body.Language))
	if lang != "en" {
		lang = "zh"
	}
	langRule := "Write summary and issues in Simplified Chinese."
	if lang == "en" {
		langRule = "Write summary and issues in concise English."
	}

	sysPrompt := fmt.Sprintf(`You are Canvloom VLM Visual Critic for 60fps GSAP HTML5 motion graphics.
Inspect the attached keyframe screenshots (sampled across the animation timeline) together with the HTML source code.
Check for:
1. Text clipping or elements overflowing outside the viewport
2. Overlapping text / cards / badges that reduce legibility
3. Low contrast between text and background
4. Empty/blank frames or unbalanced margins

%s
Return ONLY valid JSON with this exact shape (no markdown fences outside JSON):
{
  "passed": true or false,
  "summary": "one-sentence visual audit verdict",
  "issues": ["issue 1", "issue 2"],
  "fixedHtml": "complete fixed <!doctype html>...</html> ONLY if passed is false, otherwise empty string"
}
If you provide fixedHtml, preserve <script src="/motion/gsap.min.js"></script>, window.__canvloomMotion, and the postMessage sync protocol.`, langRule)

	userPrompt := fmt.Sprintf("Aspect Ratio: %s | Duration: %ds\nCurrent HTML:\n```html\n%s\n```",
		strings.TrimSpace(body.AspectRatio), clampMotionDuration(body.DurationSec), currentHTML)

	start := time.Now()
	res, err := h.invokeTextProtocol(c.Request.Context(), decision, protocol.ChatRequest{
		Model: decision.ProviderModelID,
		Messages: []protocol.ChatMessage{
			{Role: "system", Content: sysPrompt},
			{Role: "user", Content: userPrompt, Images: images},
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

	parsed, err := parseCritiqueJSON(res.Text)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "visual critic returned invalid JSON: " + err.Error()})
		return
	}
	if parsed.FixedHTML != "" {
		parsed.FixedHTML = normalizeMotionHTML(parsed.FixedHTML)
	}
	parsed.Model = decision.ProviderModelID
	parsed.RouteMode = decision.RouteMode
	c.JSON(http.StatusOK, parsed)
}

var critiqueFenceRe = regexp.MustCompile("(?s)```(?:json)?\\s*(\\{.*?\\})\\s*```")

func parseCritiqueJSON(raw string) (*motionCritiqueResult, error) {
	s := strings.TrimSpace(raw)
	if m := critiqueFenceRe.FindStringSubmatch(s); len(m) > 1 {
		s = strings.TrimSpace(m[1])
	}
	if start := strings.Index(s, "{"); start >= 0 {
		if end := strings.LastIndex(s, "}"); end > start {
			s = s[start : end+1]
		}
	}
	var out motionCritiqueResult
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil, err
	}
	if out.Issues == nil {
		out.Issues = []string{}
	}
	return &out, nil
}
