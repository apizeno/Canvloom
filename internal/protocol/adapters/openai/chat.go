package openai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/protocol"
)

const ProtocolChat = "openai.chat"

// ChatAdapter implements OpenAI-compatible Chat Completions (streaming + connection test).
type ChatAdapter struct {
	client *http.Client
}

// NewChatAdapter constructs a ChatAdapter with an optional custom HTTP client.
func NewChatAdapter(client *http.Client) *ChatAdapter {
	if client == nil {
		client = &http.Client{}
	}
	return &ChatAdapter{client: client}
}

type openAIChatMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type openAIChatRequest struct {
	Model       string              `json:"model"`
	Messages    []openAIChatMessage `json:"messages"`
	Stream      bool                `json:"stream"`
	Temperature *float64            `json:"temperature,omitempty"`
	MaxTokens   *int                `json:"max_tokens,omitempty"`
}

type openAIStreamChunk struct {
	Model   string `json:"model"`
	Choices []struct {
		Delta struct {
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason *string `json:"finish_reason"`
	} `json:"choices"`
	Usage *struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

type openAIErrorBody struct {
	Error struct {
		Message string `json:"message"`
		Type    string `json:"type"`
		Code    any    `json:"code"`
	} `json:"error"`
}

// StreamChat invokes an OpenAI-compatible chat completions endpoint in streaming mode.
func (a *ChatAdapter) StreamChat(
	ctx context.Context,
	cfg protocol.ChannelConfig,
	req protocol.ChatRequest,
	onDelta func(delta string) error,
) (*protocol.ChatResult, error) {
	if strings.TrimSpace(req.Model) == "" {
		return nil, errors.New("model is required")
	}

	endpoint, err := protocol.BuildEndpointURL(cfg.BaseURL, cfg.BaseURLMode, protocol.OpenAIChatEndpoint)
	if err != nil {
		return nil, err
	}

	wireMessages := make([]openAIChatMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		if len(m.Images) == 0 {
			wireMessages = append(wireMessages, openAIChatMessage{
				Role:    m.Role,
				Content: m.Content,
			})
			continue
		}
		parts := make([]map[string]any, 0, len(m.Images)+1)
		if strings.TrimSpace(m.Content) != "" {
			parts = append(parts, map[string]any{
				"type": "text",
				"text": m.Content,
			})
		}
		for _, img := range m.Images {
			parts = append(parts, map[string]any{
				"type": "image_url",
				"image_url": map[string]string{
					"url": img.DataURL(),
				},
			})
		}
		wireMessages = append(wireMessages, openAIChatMessage{
			Role:    m.Role,
			Content: parts,
		})
	}

	payload := openAIChatRequest{
		Model:       req.Model,
		Messages:    wireMessages,
		Stream:      true,
		Temperature: req.Temperature,
		MaxTokens:   req.MaxTokens,
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal chat request: %w", err)
	}

	reqCtx := ctx
	var cancel context.CancelFunc
	if cfg.TimeoutMs > 0 {
		reqCtx, cancel = context.WithTimeout(ctx, time.Duration(cfg.TimeoutMs)*time.Millisecond)
		defer cancel()
	}

	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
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
		return nil, fmt.Errorf("upstream request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseUpstreamError(resp)
	}

	var fullText strings.Builder
	result := &protocol.ChatResult{Model: req.Model}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, ":") {
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if data == "[DONE]" {
			break
		}

		var chunk openAIStreamChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			continue
		}
		if chunk.Model != "" {
			result.Model = chunk.Model
		}
		if chunk.Usage != nil {
			result.Usage = &protocol.Usage{
				PromptTokens:     chunk.Usage.PromptTokens,
				CompletionTokens: chunk.Usage.CompletionTokens,
				TotalTokens:      chunk.Usage.TotalTokens,
			}
		}
		for _, choice := range chunk.Choices {
			if choice.Delta.Content != "" {
				fullText.WriteString(choice.Delta.Content)
				if onDelta != nil {
					if err := onDelta(choice.Delta.Content); err != nil {
						return nil, err
					}
				}
			}
			if choice.FinishReason != nil && *choice.FinishReason != "" {
				result.FinishReason = *choice.FinishReason
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read stream: %w", err)
	}

	result.Text = fullText.String()
	return result, nil
}

// TestConnection performs a non-billing GET /models probe against the provider.
func (a *ChatAdapter) TestConnection(ctx context.Context, cfg protocol.ChannelConfig) (*protocol.TestResult, error) {
	mode := cfg.BaseURLMode
	if mode == protocol.ModeCustom {
		// For custom chat endpoints, fall back to root /v1/models check or report configured URL.
		mode = protocol.ModeRoot
	}
	modelsURL, err := protocol.BuildEndpointURL(cfg.BaseURL, mode, protocol.OpenAIModelsEndpoint)
	if err != nil {
		return nil, err
	}

	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodGet, modelsURL, nil)
	if err != nil {
		return nil, err
	}
	if cfg.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}
	for k, v := range cfg.Headers {
		if strings.EqualFold(k, "Authorization") && cfg.APIKey != "" {
			continue
		}
		httpReq.Header.Set(k, v)
	}

	start := time.Now()
	resp, err := a.client.Do(httpReq)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		return &protocol.TestResult{
			OK:        false,
			FinalURL:  modelsURL,
			LatencyMs: latency,
			Message:   err.Error(),
		}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		upErr := parseUpstreamError(resp)
		return &protocol.TestResult{
			OK:        false,
			FinalURL:  modelsURL,
			Status:    resp.StatusCode,
			LatencyMs: latency,
			Message:   upErr.Message,
		}, nil
	}

	var parsed struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	_ = json.Unmarshal(body, &parsed)

	seen := make(map[string]struct{}, len(parsed.Data))
	models := make([]string, 0, len(parsed.Data))
	for _, m := range parsed.Data {
		id := strings.TrimSpace(m.ID)
		if id == "" {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		models = append(models, id)
		if len(models) >= 500 {
			break
		}
	}
	sort.Strings(models)

	msg := "Connection verified"
	if len(models) > 0 {
		msg = fmt.Sprintf("Connected (%d models discovered)", len(models))
	}

	return &protocol.TestResult{
		OK:        true,
		FinalURL:  modelsURL,
		Status:    resp.StatusCode,
		LatencyMs: latency,
		Models:    models,
		Message:   msg,
	}, nil
}

func parseUpstreamError(resp *http.Response) *protocol.UpstreamError {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 16*1024))
	var parsed openAIErrorBody
	_ = json.Unmarshal(body, &parsed)

	msg := strings.TrimSpace(parsed.Error.Message)
	if msg == "" {
		msg = strings.TrimSpace(string(body))
	}
	if len(msg) > 300 {
		msg = msg[:300] + "..."
	}
	if msg == "" {
		msg = http.StatusText(resp.StatusCode)
	}

	code := "upstream_error"
	retryable := false
	switch resp.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		code = "auth_error"
	case http.StatusTooManyRequests:
		code = "rate_limited"
		retryable = true
	default:
		if resp.StatusCode >= 500 {
			code = "upstream_server_error"
			retryable = true
		}
	}

	return &protocol.UpstreamError{
		StatusCode: resp.StatusCode,
		Code:       code,
		Message:    msg,
		Retryable:  retryable,
	}
}
