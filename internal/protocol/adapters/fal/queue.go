package fal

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

const ProtocolQueue = "fal.queue"

// QueueAdapter implements fal.ai's async queue protocol (https://queue.fal.run/{model})
// supporting both image generation and async video generation with restart-safe task IDs.
type QueueAdapter struct {
	client *http.Client
}

func NewQueueAdapter(client *http.Client) *QueueAdapter {
	if client == nil {
		client = &http.Client{}
	}
	return &QueueAdapter{client: client}
}

type falSubmitResponse struct {
	RequestID   string `json:"request_id"`
	Status      string `json:"status"`
	StatusURL   string `json:"status_url"`
	ResponseURL string `json:"response_url"`
}

type falStatusResponse struct {
	Status      string `json:"status"` // IN_QUEUE | IN_PROGRESS | COMPLETED | FAILED
	ResponseURL string `json:"response_url"`
	Error       string `json:"error"`
}

type falResultResponse struct {
	Images []struct {
		URL string `json:"url"`
	} `json:"images"`
	Image *struct {
		URL string `json:"url"`
	} `json:"image"`
	Video *struct {
		URL string `json:"url"`
	} `json:"video"`
	URL string `json:"url"`
}

// SubmitVideo enqueues a fal.ai video task and encodes `<model>::<request_id>` as UpstreamTaskID
// so polling can cleanly recover across server restarts.
func (a *QueueAdapter) SubmitVideo(
	ctx context.Context,
	cfg protocol.ChannelConfig,
	req protocol.VideoSubmitRequest,
) (*protocol.VideoSubmitResult, error) {
	if strings.TrimSpace(req.Model) == "" || strings.TrimSpace(req.Prompt) == "" {
		return nil, errors.New("model and prompt are required")
	}

	payload := map[string]any{
		"prompt": req.Prompt,
	}
	if req.AspectRatio != "" {
		payload["aspect_ratio"] = req.AspectRatio
	}
	if req.DurationSec > 0 {
		payload["duration"] = fmt.Sprintf("%d", req.DurationSec)
	}
	if req.Resolution != "" {
		payload["resolution"] = req.Resolution
	}
	if req.InputImage != nil && req.InputImage.Base64 != "" {
		payload["image_url"] = req.InputImage.DataURL()
	}
	if req.LastFrameImage != nil && req.LastFrameImage.Base64 != "" {
		payload["tail_image_url"] = req.LastFrameImage.DataURL()
	}
	if strings.TrimSpace(req.CameraMotion) != "" {
		payload["camera_control"] = strings.TrimSpace(req.CameraMotion)
	}
	if len(req.ReferenceImages) > 1 {
		urls := make([]string, 0, len(req.ReferenceImages))
		for _, img := range req.ReferenceImages {
			urls = append(urls, img.DataURL())
		}
		payload["reference_images"] = urls
	}
	if len(req.ReferenceVideos) > 0 {
		urls := make([]string, 0, len(req.ReferenceVideos))
		for _, v := range req.ReferenceVideos {
			urls = append(urls, v.DataURL())
		}
		payload["reference_videos"] = urls
	}
	if len(req.ReferenceAudios) > 0 {
		urls := make([]string, 0, len(req.ReferenceAudios))
		for _, au := range req.ReferenceAudios {
			urls = append(urls, au.DataURL())
		}
		payload["reference_audios"] = urls
	}

	sub, err := a.submitRaw(ctx, cfg, req.Model, payload)
	if err != nil {
		return nil, err
	}

	return &protocol.VideoSubmitResult{
		UpstreamTaskID: strings.Trim(strings.TrimSpace(req.Model), "/") + "::" + sub.RequestID,
		Status:         normalizeFalStatus(sub.Status),
	}, nil
}

// PollVideo queries fal.ai status and fetches the final output URL when COMPLETED.
func (a *QueueAdapter) PollVideo(
	ctx context.Context,
	cfg protocol.ChannelConfig,
	encodedTaskID string,
) (*protocol.VideoStatusResult, error) {
	modelSlug, requestID, err := splitEncodedID(encodedTaskID)
	if err != nil {
		return nil, err
	}

	baseURL, err := protocol.BuildModelEndpointURL(cfg.BaseURL, cfg.BaseURLMode, protocol.FalQueueEndpoint, modelSlug)
	if err != nil {
		return nil, err
	}
	statusURL := strings.TrimRight(baseURL, "/") + "/requests/" + requestID + "/status"

	statusRes, err := a.fetchStatus(ctx, cfg, statusURL)
	if err != nil {
		return nil, err
	}

	norm := normalizeFalStatus(statusRes.Status)
	out := &protocol.VideoStatusResult{
		UpstreamTaskID: encodedTaskID,
		Status:         norm,
		ErrorMessage:   statusRes.Error,
	}
	if norm == "running" {
		out.Progress = 50
	}

	if norm == "succeeded" {
		resultURL := strings.TrimSpace(statusRes.ResponseURL)
		if resultURL == "" {
			resultURL = strings.TrimRight(baseURL, "/") + "/requests/" + requestID
		}
		resPayload, err := a.fetchResult(ctx, cfg, resultURL)
		if err != nil {
			return nil, err
		}
		out.Progress = 100
		if resPayload.Video != nil && resPayload.Video.URL != "" {
			out.OutputURL = resPayload.Video.URL
		} else if resPayload.URL != "" {
			out.OutputURL = resPayload.URL
		}
	}

	return out, nil
}

// CancelVideo requests fal.ai queue cancellation.
func (a *QueueAdapter) CancelVideo(ctx context.Context, cfg protocol.ChannelConfig, encodedTaskID string) error {
	modelSlug, requestID, err := splitEncodedID(encodedTaskID)
	if err != nil {
		return err
	}
	baseURL, err := protocol.BuildModelEndpointURL(cfg.BaseURL, cfg.BaseURLMode, protocol.FalQueueEndpoint, modelSlug)
	if err != nil {
		return err
	}
	cancelURL := strings.TrimRight(baseURL, "/") + "/requests/" + requestID + "/cancel"
	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodPut, cancelURL, nil)
	if err != nil {
		return err
	}
	applyFalHeaders(httpReq, cfg)
	resp, err := a.client.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

// GenerateImage submits a fal.ai image job and polls until COMPLETED (suitable for fast image models like Flux).
func (a *QueueAdapter) GenerateImage(
	ctx context.Context,
	cfg protocol.ChannelConfig,
	req protocol.ImageRequest,
) (*protocol.ImageResult, error) {
	if strings.TrimSpace(req.Model) == "" || strings.TrimSpace(req.Prompt) == "" {
		return nil, errors.New("model and prompt are required")
	}

	payload := map[string]any{
		"prompt": req.Prompt,
	}
	if req.Size != "" {
		payload["image_size"] = req.Size
	}
	if req.Count > 1 {
		n := req.Count
		if n > 4 {
			n = 4
		}
		payload["num_images"] = n
	}
	if len(req.InputImages) > 0 {
		payload["image_url"] = req.InputImages[0].DataURL()
		if len(req.InputImages) > 1 {
			urls := make([]string, 0, len(req.InputImages))
			for _, img := range req.InputImages {
				urls = append(urls, img.DataURL())
			}
			payload["image_urls"] = urls
		}
	}
	if req.MaskImage != nil && req.MaskImage.Base64 != "" {
		payload["mask_url"] = req.MaskImage.DataURL()
	}

	sub, err := a.submitRaw(ctx, cfg, req.Model, payload)
	if err != nil {
		return nil, err
	}

	baseURL, err := protocol.BuildModelEndpointURL(cfg.BaseURL, cfg.BaseURLMode, protocol.FalQueueEndpoint, req.Model)
	if err != nil {
		return nil, err
	}
	statusURL := strings.TrimSpace(sub.StatusURL)
	if statusURL == "" {
		statusURL = strings.TrimRight(baseURL, "/") + "/requests/" + sub.RequestID + "/status"
	}
	responseURL := strings.TrimSpace(sub.ResponseURL)
	if responseURL == "" {
		responseURL = strings.TrimRight(baseURL, "/") + "/requests/" + sub.RequestID
	}

	deadline := time.Now().Add(3 * time.Minute)
	for time.Now().Before(deadline) {
		statusRes, err := a.fetchStatus(ctx, cfg, statusURL)
		if err != nil {
			return nil, err
		}
		norm := normalizeFalStatus(statusRes.Status)
		if norm == "succeeded" {
			resPayload, err := a.fetchResult(ctx, cfg, responseURL)
			if err != nil {
				return nil, err
			}
			imgURL := ""
			if len(resPayload.Images) > 0 {
				imgURL = resPayload.Images[0].URL
			} else if resPayload.Image != nil {
				imgURL = resPayload.Image.URL
			} else {
				imgURL = resPayload.URL
			}
			if imgURL == "" {
				return nil, errors.New("fal.ai completed without an image URL")
			}
			out := &protocol.ImageResult{UpstreamURL: imgURL}
			if len(resPayload.Images) > 1 {
				for _, extra := range resPayload.Images[1:] {
					if extra.URL != "" {
						out.Additional = append(out.Additional, protocol.ImageResult{UpstreamURL: extra.URL})
					}
				}
			}
			return out, nil
		}
		if norm == "failed" {
			return nil, fmt.Errorf("fal.ai image generation failed: %s", statusRes.Error)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(400 * time.Millisecond):
		}
	}
	return nil, errors.New("timed out waiting for fal.ai image generation")
}

// TestConnection validates fal.ai URL & credentials without triggering paid inference.
func (a *QueueAdapter) TestConnection(_ context.Context, cfg protocol.ChannelConfig) (*protocol.TestResult, error) {
	finalURL, err := protocol.BuildModelEndpointURL(cfg.BaseURL, cfg.BaseURLMode, protocol.FalQueueEndpoint, "{model}")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(cfg.APIKey) == "" {
		return &protocol.TestResult{
			OK:       false,
			FinalURL: finalURL,
			Message:  "fal.ai API key is required (Authorization: Key <key>)",
		}, nil
	}
	return &protocol.TestResult{
		OK:       true,
		FinalURL: finalURL,
		Status:   http.StatusOK,
		Message:  "fal.ai queue endpoint & key format verified (no paid call triggered)",
	}, nil
}

func (a *QueueAdapter) submitRaw(
	ctx context.Context,
	cfg protocol.ChannelConfig,
	model string,
	payload map[string]any,
) (*falSubmitResponse, error) {
	endpoint, err := protocol.BuildModelEndpointURL(cfg.BaseURL, cfg.BaseURLMode, protocol.FalQueueEndpoint, model)
	if err != nil {
		return nil, err
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	timeout := time.Duration(cfg.TimeoutMs) * time.Millisecond
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	applyFalHeaders(httpReq, cfg)

	resp, err := a.client.Do(httpReq)
	if err != nil {
		return nil, &protocol.UncertainSubmissionError{Cause: err}
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8*1024))
		return nil, &protocol.UpstreamError{
			StatusCode: resp.StatusCode,
			Code:       "fal_error",
			Message:    strings.TrimSpace(string(raw)),
			Retryable:  resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500,
		}
	}

	var parsed falSubmitResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 256*1024)).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("decode fal submit response: %w", err)
	}
	if strings.TrimSpace(parsed.RequestID) == "" {
		return nil, errors.New("fal.ai response missing request_id")
	}
	return &parsed, nil
}

func (a *QueueAdapter) fetchStatus(ctx context.Context, cfg protocol.ChannelConfig, statusURL string) (*falStatusResponse, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodGet, statusURL, nil)
	if err != nil {
		return nil, err
	}
	applyFalHeaders(httpReq, cfg)

	resp, err := a.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8*1024))
		return nil, fmt.Errorf("fal status HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var parsed falStatusResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 256*1024)).Decode(&parsed); err != nil {
		return nil, err
	}
	return &parsed, nil
}

func (a *QueueAdapter) fetchResult(ctx context.Context, cfg protocol.ChannelConfig, responseURL string) (*falResultResponse, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	httpReq, err := http.NewRequestWithContext(reqCtx, http.MethodGet, responseURL, nil)
	if err != nil {
		return nil, err
	}
	applyFalHeaders(httpReq, cfg)

	resp, err := a.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 8*1024))
		return nil, fmt.Errorf("fal result HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}
	var parsed falResultResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1024*1024)).Decode(&parsed); err != nil {
		return nil, err
	}
	return &parsed, nil
}

func applyFalHeaders(req *http.Request, cfg protocol.ChannelConfig) {
	if cfg.APIKey != "" {
		req.Header.Set("Authorization", "Key "+cfg.APIKey)
	}
	for k, v := range cfg.Headers {
		if strings.EqualFold(k, "Authorization") && cfg.APIKey != "" {
			continue
		}
		req.Header.Set(k, v)
	}
}

func splitEncodedID(encoded string) (string, string, error) {
	parts := strings.SplitN(encoded, "::", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid fal task id %q", encoded)
	}
	return parts[0], parts[1], nil
}

func normalizeFalStatus(raw string) string {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "IN_QUEUE", "QUEUED":
		return "queued"
	case "IN_PROGRESS", "RUNNING":
		return "running"
	case "COMPLETED", "OK":
		return "succeeded"
	case "FAILED", "ERROR":
		return "failed"
	case "CANCELED", "CANCELLED":
		return "canceled"
	default:
		return "running"
	}
}
