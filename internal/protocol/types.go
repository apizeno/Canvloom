package protocol

import (
	"fmt"
	"strings"
)

// ChannelConfig holds resolved connection details for an adapter invocation.
type ChannelConfig struct {
	BaseURL     string
	BaseURLMode URLMode
	APIKey      string
	Headers     map[string]string
	TimeoutMs   int
}

// ImageInput carries an inline image (base64 + MIME type) resolved from a local asset
// for Vision (Chat), Img2Img (Image), and Img2Video (Video) requests.
type ImageInput struct {
	MimeType string `json:"mimeType"`
	Base64   string `json:"base64"`
	FileName string `json:"fileName,omitempty"`
}

// DataURL formats the inline image as a standard RFC 2397 data URI.
func (i ImageInput) DataURL() string {
	mime := i.MimeType
	if mime == "" {
		mime = "image/png"
	}
	return "data:" + mime + ";base64," + i.Base64
}

// ChatMessage represents a single role/content message, optionally carrying inline images for Vision.
type ChatMessage struct {
	Role    string       `json:"role"`
	Content string       `json:"content"`
	Images  []ImageInput `json:"images,omitempty"`
}

// ResponseFormat requests structured JSON output when supported by the target protocol.
type ResponseFormat struct {
	Type   string         `json:"type"` // json_schema | json_object
	Name   string         `json:"name,omitempty"`
	Schema map[string]any `json:"schema,omitempty"`
	Strict bool           `json:"strict,omitempty"`
}

// ReasoningConfig specifies optional vendor-agnostic reasoning/thinking control.
// Adapters map ONLY the supported mode (never sending both level and budget simultaneously)
// and omit the field completely when Mode is empty or unsupported.
type ReasoningConfig struct {
	Mode   string `json:"mode,omitempty"`   // "level" | "budget" | ""
	Level  string `json:"level,omitempty"`  // e.g. "LOW" | "MEDIUM" | "HIGH"
	Budget int    `json:"budget,omitempty"` // explicit thinking token budget (>0)
}

// ChatRequest is the normalized text generation request.
type ChatRequest struct {
	Model          string           `json:"model"`
	Messages       []ChatMessage    `json:"messages"`
	Temperature    *float64         `json:"temperature,omitempty"`
	MaxTokens      *int             `json:"maxTokens,omitempty"`
	ResponseFormat *ResponseFormat  `json:"responseFormat,omitempty"`
	Reasoning      *ReasoningConfig `json:"reasoning,omitempty"`
}

// Usage captures normalized token counts when provided by upstream.
// Explicitly distinguishes visible output tokens (CompletionTokens), thinking tokens (ReasoningTokens),
// provider total tokens (TotalTokens), and billable output tokens (BillableOutputTokens) so
// protocols that bill thinking separately (e.g. Gemini) never under-count cost and protocols
// whose completion_tokens already includes reasoning_tokens (e.g. OpenAI) never double-count.
type Usage struct {
	PromptTokens            int  `json:"promptTokens,omitempty"`
	CompletionTokens        int  `json:"completionTokens,omitempty"`
	TotalTokens             int  `json:"totalTokens,omitempty"`
	ReasoningTokens         int  `json:"reasoningTokens,omitempty"`
	ReasoningTokensObserved bool `json:"reasoningTokensObserved,omitempty"`
	BillableOutputTokens    int  `json:"billableOutputTokens,omitempty"`
	UnaccountedTokens       int  `json:"unaccountedTokens,omitempty"`
}

// EffectiveBillableOutputTokens returns the output token count to use for cost estimation.
// When BillableOutputTokens is populated by the protocol adapter, it is used directly;
// otherwise CompletionTokens is used (preventing double-counting on OpenAI-compatible APIs).
func (u Usage) EffectiveBillableOutputTokens() int {
	if u.BillableOutputTokens > 0 {
		return u.BillableOutputTokens
	}
	return u.CompletionTokens
}

// IsTruncatedFinishReason reports whether a provider finish/stop reason indicates
// output truncation due to token or context limits across OpenAI, Anthropic, and Gemini.
func IsTruncatedFinishReason(reason string) bool {
	r := strings.ToLower(strings.TrimSpace(reason))
	switch r {
	case "length", "max_tokens", "max_output_tokens", "incomplete", "incomplete:max_output_tokens", "model_context_window_exceeded":
		return true
	default:
		return strings.Contains(r, "max_output_tokens") || strings.Contains(r, "max_tokens")
	}
}

// ChatResult is returned after a streaming or non-streaming chat completion finishes.
type ChatResult struct {
	Text         string   `json:"text"`
	Refusal      string   `json:"refusal,omitempty"`
	ContentTypes []string `json:"contentTypes,omitempty"`
	FinishReason string   `json:"finishReason,omitempty"`
	Usage        *Usage   `json:"usage,omitempty"`
	Model        string   `json:"model,omitempty"`
}

// TestResult reports the outcome of a non-billing provider connection test.
type TestResult struct {
	OK        bool     `json:"ok"`
	FinalURL  string   `json:"finalUrl"`
	Status    int      `json:"status"`
	LatencyMs int64    `json:"latencyMs"`
	Models    []string `json:"models,omitempty"`
	Message   string   `json:"message"`
}

// UpstreamError represents a normalized, redacted upstream failure.
type UpstreamError struct {
	StatusCode int
	Code       string
	Message    string
	Retryable  bool
}

func (e *UpstreamError) Error() string {
	return fmt.Sprintf("upstream error (%d %s): %s", e.StatusCode, e.Code, e.Message)
}

// ImageRequest is the normalized text-to-image, image-to-image, or inpainting generation request.
type ImageRequest struct {
	Model       string       `json:"model"`
	Prompt      string       `json:"prompt"`
	Size        string       `json:"size,omitempty"`
	Quality     string       `json:"quality,omitempty"`
	Count       int          `json:"count,omitempty"`      // 1..4 variations
	Background  string       `json:"background,omitempty"` // auto | opaque | transparent
	InputImages []ImageInput `json:"inputImages,omitempty"`
	MaskImage   *ImageInput  `json:"maskImage,omitempty"`
}

// ImageUsage captures real upstream image-generation usage when reported by a provider.
// Unreported fields remain zero/unknown rather than being forged.
type ImageUsage struct {
	InputTokens    int    `json:"inputTokens,omitempty"`
	OutputTokens   int    `json:"outputTokens,omitempty"`
	TotalTokens    int    `json:"totalTokens,omitempty"`
	ImagesReturned int    `json:"imagesReturned,omitempty"`
	UsageReported  bool   `json:"usageReported"`
	BillingStatus  string `json:"billingStatus,omitempty"` // actual | estimated | unknown | submission_uncertain
}

// ImageResult holds either raw decoded image bytes or an upstream URL to persist locally,
// along with honest provider-returned model identity and usage when available.
type ImageResult struct {
	Bytes         []byte
	MimeType      string
	UpstreamURL   string
	RevisedPrompt string
	Model         string        // Actual upstream model returned, empty when unreported
	OutputFormat  string        // e.g. png | jpeg | webp when reported
	Usage         *ImageUsage   // Non-nil when upstream returned usage or normalized image count
	Additional    []ImageResult // Extra images when Count > 1
}

// AudioSpeechRequest is the normalized TTS generation request.
type AudioSpeechRequest struct {
	Model          string   `json:"model"`
	Input          string   `json:"input"`
	Voice          string   `json:"voice"`
	ResponseFormat string   `json:"responseFormat,omitempty"`
	Speed          *float64 `json:"speed,omitempty"`
}

// AudioSpeechResult holds the generated audio binary and MIME type.
type AudioSpeechResult struct {
	Bytes    []byte
	MimeType string
	Ext      string
}

// VideoSubmitRequest is the normalized async video generation submission request.
type VideoSubmitRequest struct {
	Model             string       `json:"model"`
	Prompt            string       `json:"prompt"`
	AspectRatio       string       `json:"aspectRatio,omitempty"`
	DurationSec       int          `json:"durationSec,omitempty"`
	Resolution        string       `json:"resolution,omitempty"`
	FPS               int          `json:"fps,omitempty"`
	CameraMotion      string       `json:"cameraMotion,omitempty"`
	InputImageAssetID string       `json:"inputImageAssetId,omitempty"`
	LastFrameAssetID  string       `json:"lastFrameAssetId,omitempty"`
	ReferenceAssetIDs []string     `json:"referenceAssetIds,omitempty"`
	InputImage        *ImageInput  `json:"-"` // Resolved transiently from InputImageAssetID at submission time
	LastFrameImage    *ImageInput  `json:"-"` // Resolved transiently from LastFrameAssetID at submission time
	ReferenceImages   []ImageInput `json:"-"` // Resolved multi-reference images (up to 12 total refs)
	ReferenceVideos   []ImageInput `json:"-"` // Resolved multi-reference videos
	ReferenceAudios   []ImageInput `json:"-"` // Resolved multi-reference audios
}

// VideoSubmitResult holds the upstream task ID returned upon submission.
type VideoSubmitResult struct {
	UpstreamTaskID string `json:"upstreamTaskId"`
	Status         string `json:"status"`
}

// VideoStatusResult captures normalized polling status for an async video job.
type VideoStatusResult struct {
	UpstreamTaskID string `json:"upstreamTaskId"`
	Status         string `json:"status"` // queued | running | succeeded | failed | canceled
	Progress       int    `json:"progress"`
	OutputURL      string `json:"outputUrl,omitempty"`
	ErrorMessage   string `json:"errorMessage,omitempty"`
}

// ErrUncertainSubmission indicates the HTTP submission timed out or dropped before a response
// was received, so the upstream may have already accepted and billed the task.
type UncertainSubmissionError struct {
	Cause error
}

func (e *UncertainSubmissionError) Error() string {
	return fmt.Sprintf("submission outcome uncertain (upstream may have accepted task): %v", e.Cause)
}

func (e *UncertainSubmissionError) Unwrap() error {
	return e.Cause
}
