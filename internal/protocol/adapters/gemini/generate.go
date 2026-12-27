package gemini

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/protocol"
)

const ProtocolGenerate = "gemini.generate"

// GenerateAdapter implements Google Gemini GenerateContent / streamGenerateContent API.
type GenerateAdapter struct {
	client *http.Client
}

func NewGenerateAdapter(client *http.Client) *GenerateAdapter {
	if client == nil {
		client = &http.Client{}
	}
	return &GenerateAdapter{client: client}
}

type geminiInlineData struct {
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

type geminiPart struct {
	Text       string            `json:"text,omitempty"`
	InlineData *geminiInlineData `json:"inlineData,omitempty"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiThinkingConfig struct {
	ThinkingLevel  string `json:"thinkingLevel,omitempty"`
	ThinkingBudget *int   `json:"thinkingBudget,omitempty"`
}

type geminiGenConfig struct {
	Temperature      *float64              `json:"temperature,omitempty"`
	MaxOutputTokens  *int                  `json:"maxOutputTokens,omitempty"`
	ResponseMimeType string                `json:"responseMimeType,omitempty"`
	ThinkingConfig   *geminiThinkingConfig `json:"thinkingConfig,omitempty"`
}

type geminiRequest struct {
	SystemInstruction *geminiContent   `json:"systemInstruction,omitempty"`
	Contents          []geminiContent  `json:"contents"`
	GenerationConfig  *geminiGenConfig `json:"generationConfig,omitempty"`
}

type geminiChunk struct {
	ModelVersion string `json:"modelVersion"`
	Candidates   []struct {
		Content struct {
			Parts []geminiPart `json:"parts"`
		} `json:"content"`
		FinishReason string `json:"finishReason"`
	} `json:"candidates"`
	UsageMetadata *struct {
		PromptTokenCount     int  `json:"promptTokenCount"`
		CandidatesTokenCount int  `json:"candidatesTokenCount"`
		ThoughtsTokenCount   *int `json:"thoughtsTokenCount,omitempty"`
		TotalTokenCount      int  `json:"totalTokenCount"`
	} `json:"usageMetadata"`
}

// StreamChat invokes Gemini streamGenerateContent?alt=sse with x-goog-api-key header auth.
func (a *GenerateAdapter) StreamChat(
	ctx context.Context,
	cfg protocol.ChannelConfig,
	req protocol.ChatRequest,
	onDelta func(delta string) error,
) (*protocol.ChatResult, error) {
	if strings.TrimSpace(req.Model) == "" {
		return nil, errors.New("model is required")
	}

	endpoint, err := protocol.BuildModelEndpointURL(cfg.BaseURL, cfg.BaseURLMode, protocol.GeminiStreamEndpoint, req.Model)
	if err != nil {
		return nil, err
	}
	u, err := url.Parse(endpoint)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	if q.Get("alt") == "" {
		q.Set("alt", "sse")
	}
	u.RawQuery = q.Encode()

	var systemParts []geminiPart
	contents := make([]geminiContent, 0, len(req.Messages))
	for _, m := range req.Messages {
		if m.Role == "system" {
			if strings.TrimSpace(m.Content) != "" {
				systemParts = append(systemParts, geminiPart{Text: m.Content})
			}
			continue
		}
		role := "user"
		if m.Role == "assistant" || m.Role == "model" {
			role = "model"
		}
		parts := make([]geminiPart, 0, len(m.Images)+1)
		for _, img := range m.Images {
			mimeType := img.MimeType
			if mimeType == "" {
				mimeType = "image/png"
			}
			parts = append(parts, geminiPart{
				InlineData: &geminiInlineData{
					MimeType: mimeType,
					Data:     img.Base64,
				},
			})
		}
		if strings.TrimSpace(m.Content) != "" || len(parts) == 0 {
			parts = append(parts, geminiPart{Text: m.Content})
		}
		contents = append(contents, geminiContent{
			Role:  role,
			Parts: parts,
		})
	}

	payload := geminiRequest{Contents: contents}
	if len(systemParts) > 0 {
		payload.SystemInstruction = &geminiContent{Parts: systemParts}
	}
	var respMime string
	if req.ResponseFormat != nil && (req.ResponseFormat.Type == "json_object" || req.ResponseFormat.Type == "json_schema") {
		respMime = "application/json"
	}
	var thinkCfg *geminiThinkingConfig
	if req.Reasoning != nil {
		switch strings.ToLower(strings.TrimSpace(req.Reasoning.Mode)) {
		case "level":
			if lvl := strings.ToUpper(strings.TrimSpace(req.Reasoning.Level)); lvl != "" {
				thinkCfg = &geminiThinkingConfig{ThinkingLevel: lvl}
			}
		case "budget":
			if req.Reasoning.Budget > 0 {
				b := req.Reasoning.Budget
				thinkCfg = &geminiThinkingConfig{ThinkingBudget: &b}
			}
		}
	}
	if req.Temperature != nil || req.MaxTokens != nil || respMime != "" || thinkCfg != nil {
		payload.GenerationConfig = &geminiGenConfig{
			Temperature:      req.Temperature,
			MaxOutputTokens:  req.MaxTokens,
			ResponseMimeType: respMime,
			ThinkingConfig:   thinkCfg,
		}
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal gemini request: %w", err)
	}

	reqCtx := ctx
	var cancel context.CancelFunc
	if cfg.TimeoutMs > 0 {
		reqCtx, cancel = context.WithTimeout(ctx, time.Duration(cfg.TimeoutMs)*time.Millisecond)
		defer cancel()
	}

	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodPost, u.String(), bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("build gemini request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")
	if cfg.APIKey != "" {
		httpReq.Header.Set("x-goog-api-key", cfg.APIKey)
	}
	for k, v := range cfg.Headers {
		if strings.EqualFold(k, "x-goog-api-key") && cfg.APIKey != "" {
			continue
		}
		httpReq.Header.Set(k, v)
	}

	resp, err := a.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("upstream gemini request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseGeminiError(resp)
	}

	var fullText strings.Builder
	result := &protocol.ChatResult{}
	parseErrors := 0
	validChunks := 0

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

		var chunk geminiChunk
		if err := json.Unmarshal([]byte(data), &chunk); err != nil {
			parseErrors++
			continue
		}
		validChunks++
		if chunk.ModelVersion != "" {
			result.Model = chunk.ModelVersion
		}
		if chunk.UsageMetadata != nil {
			u := &protocol.Usage{
				PromptTokens:     chunk.UsageMetadata.PromptTokenCount,
				CompletionTokens: chunk.UsageMetadata.CandidatesTokenCount,
				TotalTokens:      chunk.UsageMetadata.TotalTokenCount,
			}
			if chunk.UsageMetadata.ThoughtsTokenCount != nil {
				u.ReasoningTokens = *chunk.UsageMetadata.ThoughtsTokenCount
				u.ReasoningTokensObserved = true
				// Gemini excludes thoughtsTokenCount from candidatesTokenCount and bills both at output rate.
				u.BillableOutputTokens = u.CompletionTokens + u.ReasoningTokens
			} else {
				u.BillableOutputTokens = u.CompletionTokens
				// Missing thoughtsTokenCount with a positive gap vs totalTokenCount: preserve unaccounted gap
				// instead of forging zero thinking tokens or reporting an incomplete cost as complete.
				if gap := u.TotalTokens - (u.PromptTokens + u.CompletionTokens); gap > 0 {
					u.UnaccountedTokens = gap
				}
			}
			result.Usage = u
		}
		for _, cand := range chunk.Candidates {
			for _, part := range cand.Content.Parts {
				if part.Text != "" {
					fullText.WriteString(part.Text)
					if onDelta != nil {
						if err := onDelta(part.Text); err != nil {
							return nil, err
						}
					}
				}
			}
			if cand.FinishReason != "" {
				result.FinishReason = cand.FinishReason
			}
		}
	}

	if err := scanner.Err(); err != nil {
		// Only when upstream ALREADY delivered a complete STOP candidate and then
		// dropped the trailing chunk/connection with EOF/ErrUnexpectedEOF do we
		// preserve the complete response cleanly with 0 duplicate paid calls.
		// Non-STOP finish reasons (MAX_TOKENS/SAFETY/etc.), partial streams, and
		// unknown transport errors MUST fail closed.
		if (errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF)) &&
			fullText.Len() > 0 &&
			strings.EqualFold(strings.TrimSpace(result.FinishReason), "STOP") {
			result.Text = fullText.String()
			return result, nil
		}
		category := "upstream_interrupted"
		if fullText.Len() > 0 || result.FinishReason != "" {
			category = "incomplete_stream"
		} else if parseErrors > 0 && validChunks == 0 {
			category = "parse_error"
		}
		return nil, &StreamEOFError{
			Category:     category,
			Err:          err,
			PartialBytes: fullText.Len(),
			FinishReason: result.FinishReason,
			ParseErrors:  parseErrors,
			Retryable:    false,
		}
	}

	if fullText.Len() == 0 && parseErrors > 0 && validChunks == 0 {
		return nil, &StreamEOFError{
			Category:     "parse_error",
			Err:          errors.New("all gemini SSE data frames failed JSON parsing"),
			PartialBytes: 0,
			FinishReason: result.FinishReason,
			ParseErrors:  parseErrors,
			Retryable:    false,
		}
	}

	result.Text = fullText.String()
	return result, nil
}

// StreamEOFError describes a structured Gemini SSE stream interruption or parse failure.
// Category is one of: "upstream_interrupted" | "incomplete_stream" | "parse_error".
// Retryable is always false inside the adapter so callers must obey task budget,
// deadline, cancel, and call-ledger limits without silently triggering duplicate paid calls.
type StreamEOFError struct {
	Category     string
	Err          error
	PartialBytes int
	FinishReason string
	ParseErrors  int
	Retryable    bool
}

func (e *StreamEOFError) Error() string {
	return fmt.Sprintf("read gemini stream [%s]: %v (partialBytes=%d, finishReason=%q, parseErrors=%d, retryable=%t)", e.Category, e.Err, e.PartialBytes, e.FinishReason, e.ParseErrors, e.Retryable)
}

func (e *StreamEOFError) Unwrap() error { return e.Err }

// TestConnection performs a non-billing GET /v1beta/models check against Gemini.
func (a *GenerateAdapter) TestConnection(ctx context.Context, cfg protocol.ChannelConfig) (*protocol.TestResult, error) {
	mode := cfg.BaseURLMode
	if mode == protocol.ModeCustom {
		mode = protocol.ModeRoot
	}
	modelsURL, err := protocol.BuildEndpointURL(cfg.BaseURL, mode, protocol.GeminiModelsEndpoint)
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
		httpReq.Header.Set("x-goog-api-key", cfg.APIKey)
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
		upErr := parseGeminiError(resp)
		return &protocol.TestResult{
			OK:        false,
			FinalURL:  modelsURL,
			Status:    resp.StatusCode,
			LatencyMs: latency,
			Message:   upErr.Message,
		}, nil
	}

	var parsed struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	_ = json.Unmarshal(body, &parsed)

	models := make([]string, 0, len(parsed.Models))
	for _, m := range parsed.Models {
		id := strings.TrimPrefix(strings.TrimSpace(m.Name), "models/")
		if id != "" {
			models = append(models, id)
		}
	}
	sort.Strings(models)

	msg := "Gemini connection verified"
	if len(models) > 0 {
		msg = fmt.Sprintf("Connected (%d Gemini models discovered)", len(models))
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

func parseGeminiError(resp *http.Response) *protocol.UpstreamError {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 16*1024))
	var parsed struct {
		Error struct {
			Message string `json:"message"`
			Status  string `json:"status"`
		} `json:"error"`
	}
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

	code := parsed.Error.Status
	if code == "" {
		code = "upstream_error"
	}
	return &protocol.UpstreamError{
		StatusCode: resp.StatusCode,
		Code:       code,
		Message:    msg,
		Retryable:  resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500,
	}
}
