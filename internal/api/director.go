package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/protocol"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/anthropic"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/gemini"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/openai"
	"github.com/apizeno/Canvloom/internal/router"
	"github.com/apizeno/Canvloom/internal/usage"
	"github.com/gin-gonic/gin"
)

type DirectorQuestion struct {
	ID       string   `json:"id"`
	Question string   `json:"question"`
	Options  []string `json:"options"`
}

type DirectorClarifyResponse struct {
	Summary   string             `json:"summary"`
	Questions []DirectorQuestion `json:"questions"`
	Model     string             `json:"model"`
	RouteMode string             `json:"routeMode"`
}

type DirectorAnswer struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// DirectorClarify asks the user's configured text LLM to generate 3 concise,
// clickable clarifying questions before running an expensive video/image model.
func (h *Handlers) DirectorClarify(c *gin.Context) {
	var body struct {
		Modality   string `json:"modality"` // video | image
		Prompt     string `json:"prompt"`
		Language   string `json:"language"` // zh | en
		RouteMode  string `json:"routeMode"`
		ProviderID string `json:"providerId"`
		ChannelID  string `json:"channelId"`
		Model      string `json:"model"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if strings.TrimSpace(body.Prompt) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "prompt is required"})
		return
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

	modality := strings.ToLower(strings.TrimSpace(body.Modality))
	if modality != "image" {
		modality = "video"
	}
	lang := strings.ToLower(strings.TrimSpace(body.Language))
	if lang != "en" {
		lang = "zh"
	}

	systemPrompt := buildClarifySystemPrompt(modality, lang)
	userPrompt := fmt.Sprintf("User idea (%s): %s", modality, strings.TrimSpace(body.Prompt))

	start := time.Now()
	res, err := h.invokeTextProtocol(c.Request.Context(), decision, protocol.ChatRequest{
		Model: decision.ProviderModelID,
		Messages: []protocol.ChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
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

	parsed, err := parseClarifyJSON(res.Text)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"error": "director model returned unexpected format; try again or use Quick Refine",
		})
		return
	}
	parsed.Model = decision.ProviderModelID
	parsed.RouteMode = decision.RouteMode
	c.JSON(http.StatusOK, parsed)
}

// DirectorRefine streams an enhanced, production-ready video or image prompt via SSE.
func (h *Handlers) DirectorRefine(c *gin.Context) {
	var body struct {
		Modality   string           `json:"modality"` // video | image
		Prompt     string           `json:"prompt"`
		Language   string           `json:"language"` // zh | en
		Answers    []DirectorAnswer `json:"answers"`
		ExtraNote  string           `json:"extraNote"`
		RouteMode  string           `json:"routeMode"`
		ProviderID string           `json:"providerId"`
		ChannelID  string           `json:"channelId"`
		Model      string           `json:"model"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if strings.TrimSpace(body.Prompt) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "prompt is required"})
		return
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

	modality := strings.ToLower(strings.TrimSpace(body.Modality))
	if modality != "image" {
		modality = "video"
	}
	lang := strings.ToLower(strings.TrimSpace(body.Language))
	if lang != "en" {
		lang = "zh"
	}

	systemPrompt := buildRefineSystemPrompt(modality, lang)
	var userBuilder strings.Builder
	userBuilder.WriteString("Original idea:\n")
	userBuilder.WriteString(strings.TrimSpace(body.Prompt))
	if len(body.Answers) > 0 {
		userBuilder.WriteString("\n\nConfirmed creative preferences:\n")
		for _, a := range body.Answers {
			if strings.TrimSpace(a.Answer) != "" {
				userBuilder.WriteString(fmt.Sprintf("- %s: %s\n", strings.TrimSpace(a.Question), strings.TrimSpace(a.Answer)))
			}
		}
	}
	if strings.TrimSpace(body.ExtraNote) != "" {
		userBuilder.WriteString("\nAdditional user notes:\n")
		userBuilder.WriteString(strings.TrimSpace(body.ExtraNote))
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)

	flusher, _ := c.Writer.(http.Flusher)
	writeSSE := func(event string, payload any) {
		b, _ := json.Marshal(payload)
		fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event, string(b))
		if flusher != nil {
			flusher.Flush()
		}
	}

	writeSSE("start", gin.H{"model": decision.ProviderModelID, "routeMode": decision.RouteMode})

	start := time.Now()
	res, err := h.invokeTextProtocol(c.Request.Context(), decision, protocol.ChatRequest{
		Model: decision.ProviderModelID,
		Messages: []protocol.ChatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userBuilder.String()},
		},
	}, func(delta string) error {
		writeSSE("delta", gin.H{"delta": delta})
		return nil
	})
	durationMs := time.Since(start).Milliseconds()

	if err != nil {
		h.usage.Log(c.Request.Context(), usage.Input{
			ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
			ModelID: decision.ProviderModelID, Modality: "text", RouteMode: decision.RouteMode,
			Status: "failed", DurationMs: durationMs,
		})
		writeSSE("error", gin.H{"error": err.Error()})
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

	writeSSE("done", gin.H{
		"text":  strings.TrimSpace(res.Text),
		"model": decision.ProviderModelID,
		"usage": res.Usage,
	})
}

func (h *Handlers) invokeTextProtocol(
	ctx context.Context,
	decision *router.Decision,
	req protocol.ChatRequest,
	onDelta func(string) error,
) (*protocol.ChatResult, error) {
	switch decision.ProtocolType {
	case openai.ProtocolResponses:
		return h.responses.StreamChat(ctx, decision.ChannelConfig, req, onDelta)
	case anthropic.ProtocolMessages:
		return h.anthropic.StreamChat(ctx, decision.ChannelConfig, req, onDelta)
	case gemini.ProtocolGenerate:
		return h.gemini.StreamChat(ctx, decision.ChannelConfig, req, onDelta)
	default:
		return h.chat.StreamChat(ctx, decision.ChannelConfig, req, onDelta)
	}
}

func buildClarifySystemPrompt(modality, lang string) string {
	langInstruction := "Write summary, questions, and options in Simplified Chinese."
	if lang == "en" {
		langInstruction = "Write summary, questions, and options in English."
	}
	focus := "visual style, camera movement/framing, lighting/mood or pacing"
	if modality == "image" {
		focus = "art style, composition/shot framing, lighting/color palette"
	}
	return fmt.Sprintf(`You are an expert AI film & visual director helping a creator clarify their %s generation prompt before spending compute.
%s
Return ONLY valid JSON (no markdown fences, no extra prose) matching this exact schema:
{
  "summary": "One short sentence confirming the core subject",
  "questions": [
    {"id": "q1", "question": "Short question 1", "options": ["Option A", "Option B", "Option C", "Option D"]},
    {"id": "q2", "question": "Short question 2", "options": ["Option A", "Option B", "Option C", "Option D"]},
    {"id": "q3", "question": "Short question 3", "options": ["Option A", "Option B", "Option C", "Option D"]}
  ]
}
Keep each question concise (<= 14 words) and focus on %s.`, modality, langInstruction, focus)
}

func buildRefineSystemPrompt(modality, lang string) string {
	langInstruction := "Output the final prompt in Simplified Chinese."
	if lang == "en" {
		langInstruction = "Output the final prompt in English."
	}
	if modality == "image" {
		return fmt.Sprintf(`You are an expert AI art director. Rewrite the user's idea into a vivid, precise, ready-to-use image generation prompt covering subject details, environment, composition, lighting, color palette, and texture.
%s
Output ONLY the final prompt text itself — no explanations, no headings, no quotation marks.`, langInstruction)
	}
	return fmt.Sprintf(`You are an expert AI film director. Rewrite the user's idea into a vivid, cohesive, ready-to-use video generation prompt covering subject action, setting, camera movement & shot size, lighting, atmosphere, and motion pacing.
%s
Output ONLY the final prompt text itself — no explanations, no headings, no quotation marks.`, langInstruction)
}

func parseClarifyJSON(raw string) (*DirectorClarifyResponse, error) {
	trimmed := strings.TrimSpace(raw)
	// Strip optional markdown code fences like ```json ... ```
	if strings.HasPrefix(trimmed, "```") {
		if idx := strings.Index(trimmed, "\n"); idx != -1 {
			trimmed = trimmed[idx+1:]
		}
		trimmed = strings.TrimSuffix(strings.TrimSpace(trimmed), "```")
		trimmed = strings.TrimSpace(trimmed)
	}
	start := strings.Index(trimmed, "{")
	end := strings.LastIndex(trimmed, "}")
	if start >= 0 && end > start {
		trimmed = trimmed[start : end+1]
	}

	var out DirectorClarifyResponse
	if err := json.Unmarshal([]byte(trimmed), &out); err != nil {
		return nil, err
	}
	if len(out.Questions) == 0 {
		return nil, fmt.Errorf("no clarifying questions returned")
	}
	return &out, nil
}
