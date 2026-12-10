package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/protocol"
)

const ProtocolAudioSpeech = "openai.audio.speech"

// AudioAdapter implements OpenAI-compatible Audio Speech (/v1/audio/speech).
type AudioAdapter struct {
	client *http.Client
}

func NewAudioAdapter(client *http.Client) *AudioAdapter {
	if client == nil {
		client = &http.Client{}
	}
	return &AudioAdapter{client: client}
}

type openAIAudioSpeechRequest struct {
	Model          string   `json:"model"`
	Input          string   `json:"input"`
	Voice          string   `json:"voice"`
	ResponseFormat string   `json:"response_format,omitempty"`
	Speed          *float64 `json:"speed,omitempty"`
}

// Speech invokes an OpenAI-compatible text-to-speech endpoint and returns raw audio bytes.
func (a *AudioAdapter) Speech(
	ctx context.Context,
	cfg protocol.ChannelConfig,
	req protocol.AudioSpeechRequest,
) (*protocol.AudioSpeechResult, error) {
	if strings.TrimSpace(req.Model) == "" {
		return nil, errors.New("model is required")
	}
	if strings.TrimSpace(req.Input) == "" {
		return nil, errors.New("input text is required")
	}
	voice := strings.TrimSpace(req.Voice)
	if voice == "" {
		voice = "alloy"
	}
	format := strings.ToLower(strings.TrimSpace(req.ResponseFormat))
	if format == "" {
		format = "mp3"
	}

	endpoint, err := protocol.BuildEndpointURL(cfg.BaseURL, cfg.BaseURLMode, protocol.OpenAIAudioSpeechEndpoint)
	if err != nil {
		return nil, err
	}

	payload := openAIAudioSpeechRequest{
		Model:          req.Model,
		Input:          req.Input,
		Voice:          voice,
		ResponseFormat: format,
		Speed:          req.Speed,
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal audio request: %w", err)
	}

	timeout := time.Duration(cfg.TimeoutMs) * time.Millisecond
	if timeout <= 0 {
		timeout = 120 * time.Second
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("build audio request: %w", err)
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
		return nil, fmt.Errorf("upstream audio request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseUpstreamError(resp)
	}

	audioBytes, err := io.ReadAll(io.LimitReader(resp.Body, 40*1024*1024))
	if err != nil {
		return nil, fmt.Errorf("read audio response: %w", err)
	}
	if len(audioBytes) == 0 {
		return nil, errors.New("upstream returned empty audio response")
	}

	mimeType := strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0])
	if mimeType == "" || mimeType == "application/octet-stream" {
		mimeType = mimeForAudioFormat(format)
	}

	return &protocol.AudioSpeechResult{
		Bytes:    audioBytes,
		MimeType: mimeType,
		Ext:      "." + format,
	}, nil
}

func mimeForAudioFormat(format string) string {
	switch format {
	case "wav":
		return "audio/wav"
	case "opus":
		return "audio/opus"
	case "flac":
		return "audio/flac"
	case "aac":
		return "audio/aac"
	default:
		return "audio/mpeg"
	}
}
