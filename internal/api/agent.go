package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/protocol"
	"github.com/apizeno/Canvloom/internal/router"
	"github.com/apizeno/Canvloom/internal/usage"
	"github.com/gin-gonic/gin"
)

type AgentPlanNode struct {
	ID           string `json:"id"`
	Type         string `json:"type"` // textGen | imageGen | videoGen | audioGen
	Label        string `json:"label"`
	Prompt       string `json:"prompt"`
	SystemPrompt string `json:"systemPrompt,omitempty"`
	AspectRatio  string `json:"aspectRatio,omitempty"`
	DurationSec  int    `json:"durationSec,omitempty"`
	Voice        string `json:"voice,omitempty"`
}

type AgentPlanEdge struct {
	Source string `json:"source"`
	Target string `json:"target"`
}

type AgentWorkflowPlan struct {
	Title      string          `json:"title"`
	Summary    string          `json:"summary"`
	StyleGuide string          `json:"styleGuide"`
	Nodes      []AgentPlanNode `json:"nodes"`
	Edges      []AgentPlanEdge `json:"edges"`
	Model      string          `json:"model,omitempty"`
	RouteMode  string          `json:"routeMode,omitempty"`
}

// AgentPlanWorkflow asks the user's configured text LLM to decompose a high-level creative goal
// into a complete, ready-to-run multimodal DAG workflow (storyboard script, images, videos, voiceover).
func (h *Handlers) AgentPlanWorkflow(c *gin.Context) {
	var body struct {
		Goal         string `json:"goal"`
		Language     string `json:"language"` // zh | en
		ShotCount    int    `json:"shotCount"`
		IncludeVideo bool   `json:"includeVideo"`
		IncludeAudio bool   `json:"includeAudio"`
		AspectRatio  string `json:"aspectRatio"`
		RouteMode    string `json:"routeMode"`
		ProviderID   string `json:"providerId"`
		ChannelID    string `json:"channelId"`
		Model        string `json:"model"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	goal := strings.TrimSpace(body.Goal)
	if goal == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "goal is required"})
		return
	}
	if body.ShotCount < 1 {
		body.ShotCount = 3
	}
	if body.ShotCount > 6 {
		body.ShotCount = 6
	}
	lang := strings.ToLower(strings.TrimSpace(body.Language))
	if lang != "en" {
		lang = "zh"
	}
	aspectRatio := strings.TrimSpace(body.AspectRatio)
	if aspectRatio == "" {
		aspectRatio = "16:9"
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

	sysPrompt := buildAgentPlanSystemPrompt(lang, body.ShotCount, body.IncludeVideo, body.IncludeAudio, aspectRatio)
	userPrompt := fmt.Sprintf("Creative Goal: %s", goal)

	start := time.Now()
	res, err := h.invokeTextProtocol(c.Request.Context(), decision, protocol.ChatRequest{
		Model: decision.ProviderModelID,
		Messages: []protocol.ChatMessage{
			{Role: "system", Content: sysPrompt},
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

	plan, err := parseAgentPlanJSON(res.Text, aspectRatio)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"error": "agent planner returned invalid workflow JSON: " + err.Error(),
		})
		return
	}
	plan.Model = decision.ProviderModelID
	plan.RouteMode = decision.RouteMode
	c.JSON(http.StatusOK, plan)
}

func buildAgentPlanSystemPrompt(lang string, shots int, includeVideo, includeAudio bool, aspectRatio string) string {
	langInstruction := "Write title, summary, styleGuide, node labels, and prompts in Simplified Chinese."
	if lang == "en" {
		langInstruction = "Write title, summary, styleGuide, node labels, and prompts in clear, vivid English."
	}

	videoRule := "Do NOT create videoGen nodes."
	if includeVideo {
		videoRule = fmt.Sprintf("For each shot imageGen node, create a downstream videoGen node (aspectRatio %q, durationSec 5) connected from that imageGen node to animate the first frame with concrete camera motion.", aspectRatio)
	}
	audioRule := "Do NOT create audioGen nodes."
	if includeAudio {
		audioRule = "Create 1 audioGen node (voice: 'nova' or 'onyx') containing a cohesive narration script matching the shots, connected from the script textGen node."
	}

	return fmt.Sprintf(`You are Canvloom's AI Creative Production Agent.
Your job is to decompose a user's creative goal into a clean, acyclic (DAG) multimodal node workflow ready to run on an infinite canvas.
%s

Rules:
1. Create 1 root "textGen" node ("script") that outputs a concise creative brief & storyboard overview.
2. Create %d "imageGen" storyboard shot nodes ("shot1_img" .. "shot%d_img") connected from "script", each with a rich, self-contained visual prompt keeping subject, palette, and lighting consistent across shots.
3. %s
4. %s
5. Every node "type" MUST be one of: "textGen", "imageGen", "videoGen", "audioGen".
6. Edges MUST form a strict DAG (no cycles, no self-loops).
7. Return STRICT raw JSON only (no markdown fences, no commentary) matching this exact schema:
{
  "title": "Short project title",
  "summary": "1-sentence production overview",
  "styleGuide": "Consistent visual palette, lighting, and tone across all shots",
  "nodes": [
    {
      "id": "script",
      "type": "textGen",
      "label": "Short node title",
      "prompt": "Detailed prompt..."
    }
  ],
  "edges": [
    { "source": "script", "target": "shot1_img" }
  ]
}`, langInstruction, shots, shots, videoRule, audioRule)
}

func parseAgentPlanJSON(raw string, defaultAspect string) (*AgentWorkflowPlan, error) {
	cleaned := strings.TrimSpace(raw)
	if strings.HasPrefix(cleaned, "```") {
		if idx := strings.IndexByte(cleaned, '\n'); idx >= 0 {
			cleaned = cleaned[idx+1:]
		}
		cleaned = strings.TrimSuffix(strings.TrimSpace(cleaned), "```")
		cleaned = strings.TrimSpace(cleaned)
	}
	if start := strings.IndexByte(cleaned, '{'); start >= 0 {
		if end := strings.LastIndexByte(cleaned, '}'); end > start {
			cleaned = cleaned[start : end+1]
		}
	}

	var plan AgentWorkflowPlan
	if err := json.Unmarshal([]byte(cleaned), &plan); err != nil {
		return nil, err
	}
	if len(plan.Nodes) == 0 {
		return nil, errors.New("plan contained no nodes")
	}

	allowed := map[string]bool{
		"textGen":  true,
		"imageGen": true,
		"videoGen": true,
		"audioGen": true,
	}

	validNodes := make([]AgentPlanNode, 0, len(plan.Nodes))
	seen := make(map[string]bool, len(plan.Nodes))
	for i, n := range plan.Nodes {
		if !allowed[n.Type] {
			continue
		}
		id := strings.TrimSpace(n.ID)
		if id == "" {
			id = fmt.Sprintf("node_%d", i+1)
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		n.ID = id
		if strings.TrimSpace(n.Label) == "" {
			n.Label = id
		}
		if n.Type == "videoGen" && strings.TrimSpace(n.AspectRatio) == "" {
			n.AspectRatio = defaultAspect
		}
		if n.Type == "audioGen" && strings.TrimSpace(n.Voice) == "" {
			n.Voice = "nova"
		}
		validNodes = append(validNodes, n)
	}
	if len(validNodes) == 0 {
		return nil, errors.New("no valid runnable nodes in plan")
	}
	plan.Nodes = validNodes

	validEdges := make([]AgentPlanEdge, 0, len(plan.Edges))
	edgeSeen := make(map[string]bool, len(plan.Edges))
	for _, e := range plan.Edges {
		src := strings.TrimSpace(e.Source)
		dst := strings.TrimSpace(e.Target)
		if !seen[src] || !seen[dst] || src == dst {
			continue
		}
		key := src + "->" + dst
		if edgeSeen[key] {
			continue
		}
		edgeSeen[key] = true
		validEdges = append(validEdges, AgentPlanEdge{Source: src, Target: dst})
	}
	plan.Edges = validEdges
	return &plan, nil
}
