package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/protocol"
)

const ProtocolVideos = "openai.videos"

// VideoAdapter implements OpenAI-style async video generation (/v1/videos + polling).
type VideoAdapter struct {
	client *http.Client
}

func NewVideoAdapter(client *http.Client) *VideoAdapter {
	if client == nil {
		client = &http.Client{}
	}
	return &VideoAdapter{client: client}
}

type openAIVideoSubmitPayload struct {
	Model           string   `json:"model"`
	Prompt          string   `json:"prompt"`
	AspectRatio     string   `json:"aspect_ratio,omitempty"`
	Seconds         int      `json:"seconds,omitempty"`
	Resolution      string   `json:"resolution,omitempty"`
	FPS             int      `json:"fps,omitempty"`
	CameraMotion    string   `json:"camera_motion,omitempty"`
	ImageURL        string   `json:"image_url,omitempty"`
	LastFrameImage  string   `json:"last_frame_image,omitempty"`
	ReferenceImages []string `json:"reference_images,omitempty"`
	ReferenceVideos []string `json:"reference_videos,omitempty"`
	ReferenceAudios []string `json:"reference_audios,omitempty"`
}

type openAIVideoResponse struct {
	ID       string `json:"id"`
	TaskID   string `json:"task_id"`
	Status   string `json:"status"`
	Progress int    `json:"progress"`
	VideoURL   string `json:"video_url"`
	ContentURL string `json:"content_url"`
	URL        string `json:"url"`
	Output   *struct {
		URL      string `json:"url"`
		VideoURL string `json:"video_url"`
	} `json:"output"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// Submit submits an async video job. Network/timeout failures return UncertainSubmissionError
// so the scheduler transitions the task to `unknown` rather than blindly double-submitting.
func (a *VideoAdapter) Submit(
	ctx context.Context,
	cfg protocol.ChannelConfig,
	req protocol.VideoSubmitRequest,
) (*protocol.VideoSubmitResult, error) {
	if strings.TrimSpace(req.Model) == "" {
		return nil, errors.New("model is required")
	}
	if strings.TrimSpace(req.Prompt) == "" {
		return nil, errors.New("prompt is required")
	}

	endpoint, err := protocol.BuildEndpointURL(cfg.BaseURL, cfg.BaseURLMode, protocol.OpenAIVideosEndpoint)
	if err != nil {
		return nil, err
	}

	payload := openAIVideoSubmitPayload{
		Model:        req.Model,
		Prompt:       req.Prompt,
		AspectRatio:  strings.TrimSpace(req.AspectRatio),
		Seconds:      req.DurationSec,
		Resolution:   strings.TrimSpace(req.Resolution),
		FPS:          req.FPS,
		CameraMotion: strings.TrimSpace(req.CameraMotion),
	}
	if req.InputImage != nil && req.InputImage.Base64 != "" {
		payload.ImageURL = req.InputImage.DataURL()
	}
	if req.LastFrameImage != nil && req.LastFrameImage.Base64 != "" {
		payload.LastFrameImage = req.LastFrameImage.DataURL()
	}
	if len(req.ReferenceImages) > 1 || (len(req.ReferenceImages) == 1 && (len(req.ReferenceVideos) > 0 || len(req.ReferenceAudios) > 0)) {
		for _, img := range req.ReferenceImages {
			payload.ReferenceImages = append(payload.ReferenceImages, img.DataURL())
		}
	}
	for _, vid := range req.ReferenceVideos {
		payload.ReferenceVideos = append(payload.ReferenceVideos, vid.DataURL())
	}
	for _, aud := range req.ReferenceAudios {
		payload.ReferenceAudios = append(payload.ReferenceAudios, aud.DataURL())
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal video request: %w", err)
	}

	timeout := time.Duration(cfg.TimeoutMs) * time.Millisecond
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("build video submit request: %w", err)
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
		// Upstream might have accepted the paid request before the connection dropped or timed out.
		return nil, &protocol.UncertainSubmissionError{Cause: err}
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseUpstreamError(resp)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		return nil, &protocol.UncertainSubmissionError{Cause: err}
	}

	var parsed openAIVideoResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("decode video submit response: %w", err)
	}
	id := strings.TrimSpace(parsed.ID)
	if id == "" {
		id = strings.TrimSpace(parsed.TaskID)
	}
	if id == "" {
		return nil, errors.New("upstream video response did not include an id")
	}

	return &protocol.VideoSubmitResult{
		UpstreamTaskID: id,
		Status:         normalizeVideoStatus(parsed.Status),
	}, nil
}

// Poll queries the upstream status of a previously submitted async video job.
func (a *VideoAdapter) Poll(
	ctx context.Context,
	cfg protocol.ChannelConfig,
	upstreamTaskID string,
) (*protocol.VideoStatusResult, error) {
	if strings.TrimSpace(upstreamTaskID) == "" {
		return nil, errors.New("upstreamTaskID is required")
	}

	baseEndpoint, err := protocol.BuildEndpointURL(cfg.BaseURL, cfg.BaseURLMode, protocol.OpenAIVideosEndpoint)
	if err != nil {
		return nil, err
	}
	pollURL := strings.TrimRight(baseEndpoint, "/") + "/" + url.PathEscape(upstreamTaskID)

	reqCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodGet, pollURL, nil)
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

	resp, err := a.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("poll video task: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseUpstreamError(resp)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		return nil, err
	}

	var parsed openAIVideoResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("decode poll response: %w", err)
	}

	outputURL := strings.TrimSpace(parsed.VideoURL)
	if outputURL == "" {
		outputURL = strings.TrimSpace(parsed.URL)
	}
	if outputURL == "" {
		outputURL = strings.TrimSpace(parsed.ContentURL)
	}
	if outputURL == "" && parsed.Output != nil {
		outputURL = strings.TrimSpace(parsed.Output.VideoURL)
		if outputURL == "" {
			outputURL = strings.TrimSpace(parsed.Output.URL)
		}
	}

	normStatus := normalizeVideoStatus(parsed.Status)
	if outputURL == "" && normStatus == "succeeded" {
		outputURL = pollURL + "/content"
	} else if outputURL != "" && strings.HasPrefix(outputURL, "/") {
		if baseParsed, uErr := url.Parse(pollURL); uErr == nil {
			if relParsed, rErr := url.Parse(outputURL); rErr == nil {
				outputURL = baseParsed.ResolveReference(relParsed).String()
			}
		}
	}

	errMsg := ""
	if parsed.Error != nil {
		errMsg = strings.TrimSpace(parsed.Error.Message)
	}

	return &protocol.VideoStatusResult{
		UpstreamTaskID: upstreamTaskID,
		Status:         normStatus,
		Progress:       parsed.Progress,
		OutputURL:      outputURL,
		ErrorMessage:   errMsg,
	}, nil
}

// Cancel best-effort requests upstream cancellation for a video job.
func (a *VideoAdapter) Cancel(
	ctx context.Context,
	cfg protocol.ChannelConfig,
	upstreamTaskID string,
) error {
	if strings.TrimSpace(upstreamTaskID) == "" {
		return nil
	}
	baseEndpoint, err := protocol.BuildEndpointURL(cfg.BaseURL, cfg.BaseURLMode, protocol.OpenAIVideosEndpoint)
	if err != nil {
		return err
	}
	cancelURL := strings.TrimRight(baseEndpoint, "/") + "/" + url.PathEscape(upstreamTaskID) + "/cancel"

	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodPost, cancelURL, nil)
	if err != nil {
		return err
	}
	if cfg.APIKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}
	resp, err := a.client.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

func normalizeVideoStatus(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "queued", "pending", "submitted":
		return "queued"
	case "in_progress", "running", "processing":
		return "running"
	case "completed", "succeeded", "success", "done":
		return "succeeded"
	case "canceled", "cancelled":
		return "canceled"
	case "failed", "error":
		return "failed"
	default:
		return "running"
	}
}
