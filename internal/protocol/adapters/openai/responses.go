package openai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/protocol"
)

const ProtocolResponses = "openai.responses"

// ResponsesAdapter implements OpenAI's /v1/responses API with SSE streaming.
type ResponsesAdapter struct {
	client *http.Client
}

func NewResponsesAdapter(client *http.Client) *ResponsesAdapter {
	if client == nil {
		client = &http.Client{}
	}
	return &ResponsesAdapter{client: client}
}

type openAIResponsesInputItem struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type openAIResponsesTextConfig struct {
	Format map[string]any `json:"format,omitempty"`
}

type openAIResponsesRequest struct {
	Model           string                     `json:"model"`
	Instructions    string                     `json:"instructions,omitempty"`
	Input           []openAIResponsesInputItem `json:"input"`
	Stream          bool                       `json:"stream"`
	Temperature     *float64                   `json:"temperature,omitempty"`
	MaxOutputTokens *int                       `json:"max_output_tokens,omitempty"`
	Text            *openAIResponsesTextConfig `json:"text,omitempty"`
}

// StreamChat invokes OpenAI /v1/responses in streaming mode and forwards text deltas.
func (a *ResponsesAdapter) StreamChat(
	ctx context.Context,
	cfg protocol.ChannelConfig,
	req protocol.ChatRequest,
	onDelta func(delta string) error,
) (*protocol.ChatResult, error) {
	if strings.TrimSpace(req.Model) == "" {
		return nil, errors.New("model is required")
	}

	endpoint, err := protocol.BuildEndpointURL(cfg.BaseURL, cfg.BaseURLMode, protocol.OpenAIResponsesEndpoint)
	if err != nil {
		return nil, err
	}

	var instructions []string
	inputs := make([]openAIResponsesInputItem, 0, len(req.Messages))
	for _, m := range req.Messages {
		if m.Role == "system" {
			if strings.TrimSpace(m.Content) != "" {
				instructions = append(instructions, m.Content)
			}
			continue
		}
		if len(m.Images) == 0 {
			inputs = append(inputs, openAIResponsesInputItem{
				Role:    m.Role,
				Content: m.Content,
			})
			continue
		}
		parts := make([]map[string]any, 0, len(m.Images)+1)
		if strings.TrimSpace(m.Content) != "" {
			parts = append(parts, map[string]any{
				"type": "input_text",
				"text": m.Content,
			})
		}
		for _, img := range m.Images {
			parts = append(parts, map[string]any{
				"type":      "input_image",
				"image_url": img.DataURL(),
			})
		}
		inputs = append(inputs, openAIResponsesInputItem{
			Role:    m.Role,
			Content: parts,
		})
	}

	payload := openAIResponsesRequest{
		Model:           req.Model,
		Instructions:    strings.Join(instructions, "\n\n"),
		Input:           inputs,
		Stream:          true,
		Temperature:     req.Temperature,
		MaxOutputTokens: req.MaxTokens,
	}
	if req.ResponseFormat != nil {
		switch strings.ToLower(strings.TrimSpace(req.ResponseFormat.Type)) {
		case "json_schema":
			if len(req.ResponseFormat.Schema) > 0 {
				name := strings.TrimSpace(req.ResponseFormat.Name)
				if name == "" {
					name = "structured_response"
				}
				payload.Text = &openAIResponsesTextConfig{
					Format: map[string]any{
						"type":   "json_schema",
						"name":   name,
						"schema": req.ResponseFormat.Schema,
						"strict": req.ResponseFormat.Strict,
					},
				}
			}
		case "json_object":
			payload.Text = &openAIResponsesTextConfig{
				Format: map[string]any{
					"type": "json_object",
				},
			}
		}
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal responses request: %w", err)
	}

	reqCtx := ctx
	var cancel context.CancelFunc
	if cfg.TimeoutMs > 0 {
		reqCtx, cancel = context.WithTimeout(ctx, time.Duration(cfg.TimeoutMs)*time.Millisecond)
		defer cancel()
	}

	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("build responses request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")
	if cfg.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}
	for k, v := range cfg.Headers {
		if strings.EqualFold(k, "Authorization") && cfg.APIKey != "" {
			continue
		}
		httpReq.Header.Set(k, v)
	}

	resp, err := a.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("upstream responses request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseUpstreamError(resp)
	}

	var fullText strings.Builder
	var fullRefusal strings.Builder
	result := &protocol.ChatResult{Model: req.Model}
	seenTypes := map[string]bool{}
	recordType := func(t string) {
		t = strings.TrimSpace(t)
		if t != "" && !seenTypes[t] {
			seenTypes[t] = true
			result.ContentTypes = append(result.ContentTypes, t)
		}
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "" || data == "[DONE]" {
			continue
		}

		var ev struct {
			Type     string `json:"type"`
			Delta    string `json:"delta"`
			Refusal  string `json:"refusal"`
			Response *struct {
				Model             string `json:"model"`
				Status            string `json:"status"`
				IncompleteDetails *struct {
					Reason string `json:"reason"`
				} `json:"incomplete_details"`
				Output []struct {
					Type    string `json:"type"`
					Content []struct {
						Type    string `json:"type"`
						Text    string `json:"text"`
						Refusal string `json:"refusal"`
					} `json:"content"`
				} `json:"output"`
				Usage *struct {
					InputTokens         int `json:"input_tokens"`
					OutputTokens        int `json:"output_tokens"`
					TotalTokens         int `json:"total_tokens"`
					OutputTokensDetails *struct {
						ReasoningTokens int `json:"reasoning_tokens"`
					} `json:"output_tokens_details"`
				} `json:"usage"`
				Error *struct {
					Code    string `json:"code"`
					Message string `json:"message"`
				} `json:"error"`
			} `json:"response"`
			Error *struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(data), &ev); err != nil {
			continue
		}

		switch ev.Type {
		case "response.output_text.delta":
			if ev.Delta != "" {
				recordType("output_text")
				fullText.WriteString(ev.Delta)
				if onDelta != nil {
					if err := onDelta(ev.Delta); err != nil {
						return nil, err
					}
				}
			}
		case "response.refusal.delta":
			if ev.Delta != "" {
				recordType("refusal")
				fullRefusal.WriteString(ev.Delta)
			}
		case "response.refusal.done":
			if ev.Refusal != "" && fullRefusal.Len() == 0 {
				recordType("refusal")
				fullRefusal.WriteString(ev.Refusal)
			}
		case "response.reasoning_summary_text.delta", "response.reasoning_text.delta":
			recordType("reasoning")
		case "response.completed", "response.incomplete":
			if ev.Response != nil {
				if ev.Response.Model != "" {
					result.Model = ev.Response.Model
				}
				for _, item := range ev.Response.Output {
					if item.Type == "reasoning" {
						recordType("reasoning")
					}
					for _, part := range item.Content {
						if part.Type != "" {
							recordType(part.Type)
						}
						if part.Type == "output_text" && part.Text != "" && fullText.Len() == 0 {
							fullText.WriteString(part.Text)
						}
						if part.Type == "refusal" && part.Refusal != "" && fullRefusal.Len() == 0 {
							fullRefusal.WriteString(part.Refusal)
						}
					}
				}
				if ev.Type == "response.incomplete" || strings.EqualFold(ev.Response.Status, "incomplete") {
					if ev.Response.IncompleteDetails != nil && strings.TrimSpace(ev.Response.IncompleteDetails.Reason) != "" {
						result.FinishReason = "incomplete:" + strings.TrimSpace(ev.Response.IncompleteDetails.Reason)
					} else {
						result.FinishReason = "incomplete"
					}
				} else {
					result.FinishReason = ev.Response.Status
				}
				if ev.Response.Usage != nil {
					u := &protocol.Usage{
						PromptTokens:     ev.Response.Usage.InputTokens,
						CompletionTokens: ev.Response.Usage.OutputTokens,
						TotalTokens:      ev.Response.Usage.TotalTokens,
					}
					if ev.Response.Usage.OutputTokensDetails != nil {
						u.ReasoningTokens = ev.Response.Usage.OutputTokensDetails.ReasoningTokens
					}
					result.Usage = u
				}
			}
		case "response.failed":
			msg := "upstream response failed"
			code := "response_failed"
			if ev.Response != nil && ev.Response.Error != nil {
				if ev.Response.Error.Message != "" {
					msg = ev.Response.Error.Message
				}
				if ev.Response.Error.Code != "" {
					code = ev.Response.Error.Code
				}
			}
			return nil, &protocol.UpstreamError{
				StatusCode: http.StatusBadGateway,
				Code:       code,
				Message:    msg,
			}
		case "error":
			if ev.Error != nil {
				return nil, &protocol.UpstreamError{
					StatusCode: http.StatusBadGateway,
					Code:       ev.Error.Code,
					Message:    ev.Error.Message,
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read responses stream: %w", err)
	}

	result.Text = fullText.String()
	result.Refusal = fullRefusal.String()
	return result, nil
}
