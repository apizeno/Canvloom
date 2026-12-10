package openai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/protocol"
)

const ProtocolImagesGenerate = "openai.images.generate"

// ImageAdapter implements OpenAI-compatible Images Generation (/v1/images/generations).
type ImageAdapter struct {
	client *http.Client
}

func NewImageAdapter(client *http.Client) *ImageAdapter {
	if client == nil {
		client = &http.Client{}
	}
	return &ImageAdapter{client: client}
}

type openAIImageRequest struct {
	Model   string `json:"model"`
	Prompt  string `json:"prompt"`
	N       int    `json:"n,omitempty"`
	Size    string `json:"size,omitempty"`
	Quality string `json:"quality,omitempty"`
}

type openAIImageResponse struct {
	Data []struct {
		B64JSON       string `json:"b64_json"`
		URL           string `json:"url"`
		RevisedPrompt string `json:"revised_prompt"`
	} `json:"data"`
}

// Generate invokes an OpenAI-compatible images generation endpoint.
func (a *ImageAdapter) Generate(
	ctx context.Context,
	cfg protocol.ChannelConfig,
	req protocol.ImageRequest,
) (*protocol.ImageResult, error) {
	if strings.TrimSpace(req.Model) == "" {
		return nil, errors.New("model is required")
	}
	if strings.TrimSpace(req.Prompt) == "" {
		return nil, errors.New("prompt is required")
	}

	endpoint, err := protocol.BuildEndpointURL(cfg.BaseURL, cfg.BaseURLMode, protocol.OpenAIImagesEndpoint)
	if err != nil {
		return nil, err
	}

	payload := openAIImageRequest{
		Model:   req.Model,
		Prompt:  req.Prompt,
		N:       1,
		Size:    strings.TrimSpace(req.Size),
		Quality: strings.TrimSpace(req.Quality),
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal image request: %w", err)
	}

	timeout := time.Duration(cfg.TimeoutMs) * time.Millisecond
	if timeout <= 0 {
		timeout = 180 * time.Second
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("build image request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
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
		return nil, fmt.Errorf("upstream image request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseUpstreamError(resp)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 40*1024*1024))
	if err != nil {
		return nil, fmt.Errorf("read image response: %w", err)
	}

	var parsed openAIImageResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("decode image response: %w", err)
	}
	if len(parsed.Data) == 0 {
		return nil, errors.New("upstream returned no image data")
	}

	first := parsed.Data[0]
	result := &protocol.ImageResult{
		RevisedPrompt: first.RevisedPrompt,
	}

	if first.B64JSON != "" {
		decoded, err := base64.StdEncoding.DecodeString(first.B64JSON)
		if err != nil {
			return nil, fmt.Errorf("decode base64 image: %w", err)
		}
		result.Bytes = decoded
		result.MimeType = http.DetectContentType(decoded)
		return result, nil
	}

	if first.URL != "" {
		result.UpstreamURL = first.URL
		return result, nil
	}

	return nil, errors.New("upstream image response contained neither b64_json nor url")
}
