package anthropic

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

const (
	ProtocolMessages  = "anthropic.messages"
	defaultAPIVersion = "2023-06-01"
	defaultMaxTokens  = 4096
)

// MessagesAdapter implements Anthropic Messages API (/v1/messages) with SSE streaming.
type MessagesAdapter struct {
	client *http.Client
}

func NewMessagesAdapter(client *http.Client) *MessagesAdapter {
	if client == nil {
		client = &http.Client{}
	}
	return &MessagesAdapter{client: client}
}

type anthropicMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type anthropicRequest struct {
	Model       string             `json:"model"`
	MaxTokens   int                `json:"max_tokens"`
	System      string             `json:"system,omitempty"`
	Messages    []anthropicMessage `json:"messages"`
	Stream      bool               `json:"stream"`
	Temperature *float64           `json:"temperature,omitempty"`
}

type anthropicErrorResp struct {
	Error struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

// StreamChat invokes Anthropic Messages API in streaming mode and forwards text deltas.
func (a *MessagesAdapter) StreamChat(
	ctx context.Context,
	cfg protocol.ChannelConfig,
	req protocol.ChatRequest,
	onDelta func(delta string) error,
) (*protocol.ChatResult, error) {
	if strings.TrimSpace(req.Model) == "" {
		return nil, errors.New("model is required")
	}

	endpoint, err := protocol.BuildEndpointURL(cfg.BaseURL, cfg.BaseURLMode, protocol.AnthropicMessagesEndpoint)
	if err != nil {
		return nil, err
	}

	var systemParts []string
	messages := make([]anthropicMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		if m.Role == "system" {
			if strings.TrimSpace(m.Content) != "" {
				systemParts = append(systemParts, m.Content)
			}
			continue
		}
		if len(m.Images) == 0 {
			messages = append(messages, anthropicMessage{
				Role:    m.Role,
				Content: m.Content,
			})
			continue
		}
		blocks := make([]map[string]any, 0, len(m.Images)+1)
		for _, img := range m.Images {
			mediaType := img.MimeType
			if mediaType == "" {
				mediaType = "image/png"
			}
			blocks = append(blocks, map[string]any{
				"type": "image",
				"source": map[string]string{
					"type":       "base64",
					"media_type": mediaType,
					"data":       img.Base64,
				},
			})
		}
		if strings.TrimSpace(m.Content) != "" {
			blocks = append(blocks, map[string]any{
				"type": "text",
				"text": m.Content,
			})
		}
		messages = append(messages, anthropicMessage{
			Role:    m.Role,
			Content: blocks,
		})
	}

	maxTokens := defaultMaxTokens
	if req.MaxTokens != nil && *req.MaxTokens > 0 {
		maxTokens = *req.MaxTokens
	}

	payload := anthropicRequest{
		Model:       req.Model,
		MaxTokens:   maxTokens,
		System:      strings.Join(systemParts, "\n\n"),
		Messages:    messages,
		Stream:      true,
		Temperature: req.Temperature,
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal anthropic request: %w", err)
	}

	reqCtx := ctx
	var cancel context.CancelFunc
	if cfg.TimeoutMs > 0 {
		reqCtx, cancel = context.WithTimeout(ctx, time.Duration(cfg.TimeoutMs)*time.Millisecond)
		defer cancel()
	}

	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("build anthropic request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")
	httpReq.Header.Set("anthropic-version", defaultAPIVersion)
	if cfg.APIKey != "" {
		httpReq.Header.Set("x-api-key", cfg.APIKey)
	}
	for k, v := range cfg.Headers {
		if strings.EqualFold(k, "x-api-key") && cfg.APIKey != "" {
			continue
		}
		httpReq.Header.Set(k, v)
	}

	resp, err := a.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("upstream anthropic request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseAnthropicError(resp)
	}

	var fullText strings.Builder
	result := &protocol.ChatResult{Model: req.Model}
	usage := &protocol.Usage{}
	hasUsage := false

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
			Type    string `json:"type"`
			Message *struct {
				Model string `json:"model"`
				Usage *struct {
					InputTokens int `json:"input_tokens"`
				} `json:"usage"`
			} `json:"message"`
			Delta *struct {
				Type       string `json:"type"`
				Text       string `json:"text"`
				StopReason string `json:"stop_reason"`
			} `json:"delta"`
			Usage *struct {
				OutputTokens int `json:"output_tokens"`
			} `json:"usage"`
			Error *struct {
				Type    string `json:"type"`
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(data), &ev); err != nil {
			continue
		}

		switch ev.Type {
		case "message_start":
			if ev.Message != nil {
				if ev.Message.Model != "" {
					result.Model = ev.Message.Model
				}
				if ev.Message.Usage != nil {
					usage.PromptTokens = ev.Message.Usage.InputTokens
					hasUsage = true
				}
			}
		case "content_block_delta":
			if ev.Delta != nil && ev.Delta.Type == "text_delta" && ev.Delta.Text != "" {
				fullText.WriteString(ev.Delta.Text)
				if onDelta != nil {
					if err := onDelta(ev.Delta.Text); err != nil {
						return nil, err
					}
				}
			}
		case "message_delta":
			if ev.Delta != nil && ev.Delta.StopReason != "" {
				result.FinishReason = ev.Delta.StopReason
			}
			if ev.Usage != nil {
				usage.CompletionTokens = ev.Usage.OutputTokens
				hasUsage = true
			}
		case "error":
			if ev.Error != nil {
				return nil, &protocol.UpstreamError{
					StatusCode: http.StatusBadGateway,
					Code:       ev.Error.Type,
					Message:    ev.Error.Message,
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read anthropic stream: %w", err)
	}

	if hasUsage {
		usage.TotalTokens = usage.PromptTokens + usage.CompletionTokens
		result.Usage = usage
	}
	result.Text = fullText.String()
	return result, nil
}

// TestConnection performs a non-billing GET /v1/models check against Anthropic.
func (a *MessagesAdapter) TestConnection(ctx context.Context, cfg protocol.ChannelConfig) (*protocol.TestResult, error) {
	mode := cfg.BaseURLMode
	if mode == protocol.ModeCustom {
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
	httpReq.Header.Set("anthropic-version", defaultAPIVersion)
	if cfg.APIKey != "" {
		httpReq.Header.Set("x-api-key", cfg.APIKey)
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
		upErr := parseAnthropicError(resp)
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
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	_ = json.Unmarshal(body, &parsed)

	models := make([]string, 0, len(parsed.Data))
	for _, m := range parsed.Data {
		if id := strings.TrimSpace(m.ID); id != "" {
			models = append(models, id)
		}
	}
	sort.Strings(models)

	msg := "Anthropic connection verified"
	if len(models) > 0 {
		msg = fmt.Sprintf("Connected (%d Anthropic models discovered)", len(models))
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

func parseAnthropicError(resp *http.Response) *protocol.UpstreamError {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 16*1024))
	var parsed anthropicErrorResp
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

	code := parsed.Error.Type
	if code == "" {
		code = "upstream_error"
	}
	retryable := resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500

	return &protocol.UpstreamError{
		StatusCode: resp.StatusCode,
		Code:       code,
		Message:    msg,
		Retryable:  retryable,
	}
}
