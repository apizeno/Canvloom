package openai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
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
	Model      string `json:"model"`
	Prompt     string `json:"prompt"`
	N          int    `json:"n,omitempty"`
	Size       string `json:"size,omitempty"`
	Quality    string `json:"quality,omitempty"`
	Background string `json:"background,omitempty"`
}

type openAIImageResponse struct {
	Model        string `json:"model,omitempty"`
	OutputFormat string `json:"output_format,omitempty"`
	Quality      string `json:"quality,omitempty"`
	Size         string `json:"size,omitempty"`
	Usage        *struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
		TotalTokens  int `json:"total_tokens"`
	} `json:"usage,omitempty"`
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

	var (
		endpoint    string
		bodyBytes   []byte
		contentType string
		err         error
	)

	if len(req.InputImages) > 0 {
		endpoint, err = protocol.BuildEndpointURL(cfg.BaseURL, cfg.BaseURLMode, protocol.OpenAIImageEditsEndpoint)
		if err != nil {
			return nil, err
		}
		if cfg.BaseURLMode == protocol.ModeCustom && strings.HasSuffix(endpoint, "/generations") {
			endpoint = strings.TrimSuffix(endpoint, "/generations") + "/edits"
		}
		n := req.Count
		if n < 1 {
			n = 1
		}
		if n > 4 {
			n = 4
		}
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		_ = mw.WriteField("model", req.Model)
		_ = mw.WriteField("prompt", req.Prompt)
		_ = mw.WriteField("n", fmt.Sprintf("%d", n))
		if s := strings.TrimSpace(req.Size); s != "" {
			_ = mw.WriteField("size", s)
		}
		if q := strings.TrimSpace(req.Quality); q != "" {
			_ = mw.WriteField("quality", q)
		}
		if bg := strings.TrimSpace(req.Background); bg != "" && bg != "auto" {
			_ = mw.WriteField("background", bg)
		}
		fieldName := "image"
		if len(req.InputImages) > 1 {
			fieldName = "image[]"
		}
		for idx, img := range req.InputImages {
			rawImg, decErr := base64.StdEncoding.DecodeString(img.Base64)
			if decErr != nil {
				return nil, fmt.Errorf("decode input image %d: %w", idx, decErr)
			}
			mimeType := img.MimeType
			if mimeType == "" {
				mimeType = http.DetectContentType(rawImg)
			}
			fileName := img.FileName
			if fileName == "" {
				fileName = fmt.Sprintf("reference_%d.png", idx+1)
			}
			h := make(textproto.MIMEHeader)
			h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, fieldName, strings.ReplaceAll(fileName, `"`, "")))
			h.Set("Content-Type", mimeType)
			part, partErr := mw.CreatePart(h)
			if partErr != nil {
				return nil, fmt.Errorf("create image form part: %w", partErr)
			}
			if _, writeErr := part.Write(rawImg); writeErr != nil {
				return nil, fmt.Errorf("write image form part: %w", writeErr)
			}
		}
		if req.MaskImage != nil && req.MaskImage.Base64 != "" {
			rawMask, decErr := base64.StdEncoding.DecodeString(req.MaskImage.Base64)
			if decErr != nil {
				return nil, fmt.Errorf("decode mask image: %w", decErr)
			}
			mh := make(textproto.MIMEHeader)
			mh.Set("Content-Disposition", `form-data; name="mask"; filename="mask.png"`)
			mh.Set("Content-Type", "image/png")
			mpart, mErr := mw.CreatePart(mh)
			if mErr != nil {
				return nil, fmt.Errorf("create mask form part: %w", mErr)
			}
			if _, writeErr := mpart.Write(rawMask); writeErr != nil {
				return nil, fmt.Errorf("write mask form part: %w", writeErr)
			}
		}
		if closeErr := mw.Close(); closeErr != nil {
			return nil, fmt.Errorf("finalize image multipart request: %w", closeErr)
		}
		bodyBytes = buf.Bytes()
		contentType = mw.FormDataContentType()
	} else {
		endpoint, err = protocol.BuildEndpointURL(cfg.BaseURL, cfg.BaseURLMode, protocol.OpenAIImagesEndpoint)
		if err != nil {
			return nil, err
		}

		n := req.Count
		if n < 1 {
			n = 1
		}
		if n > 4 {
			n = 4
		}
		bg := strings.TrimSpace(req.Background)
		if bg == "auto" {
			bg = ""
		}
		payload := openAIImageRequest{
			Model:      req.Model,
			Prompt:     req.Prompt,
			N:          n,
			Size:       strings.TrimSpace(req.Size),
			Quality:    strings.TrimSpace(req.Quality),
			Background: bg,
		}
		bodyBytes, err = json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("marshal image request: %w", err)
		}
		contentType = "application/json"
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
	httpReq.Header.Set("Content-Type", contentType)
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

	decodeItem := func(item struct {
		B64JSON       string `json:"b64_json"`
		URL           string `json:"url"`
		RevisedPrompt string `json:"revised_prompt"`
	}) (*protocol.ImageResult, error) {
		r := &protocol.ImageResult{RevisedPrompt: item.RevisedPrompt}
		if item.B64JSON != "" {
			decoded, err := base64.StdEncoding.DecodeString(item.B64JSON)
			if err != nil {
				return nil, fmt.Errorf("decode base64 image: %w", err)
			}
			r.Bytes = decoded
			r.MimeType = http.DetectContentType(decoded)
			return r, nil
		}
		if item.URL != "" {
			r.UpstreamURL = item.URL
			return r, nil
		}
		return nil, errors.New("upstream image response contained neither b64_json nor url")
	}

	result, err := decodeItem(parsed.Data[0])
	if err != nil {
		return nil, err
	}
	result.Model = strings.TrimSpace(parsed.Model)
	result.OutputFormat = strings.TrimSpace(parsed.OutputFormat)
	for _, extra := range parsed.Data[1:] {
		if dec, decErr := decodeItem(extra); decErr == nil {
			dec.Model = result.Model
			dec.OutputFormat = result.OutputFormat
			result.Additional = append(result.Additional, *dec)
		}
	}
	imgUsage := &protocol.ImageUsage{
		ImagesReturned: 1 + len(result.Additional),
		UsageReported:  false,
		BillingStatus:  "unknown",
	}
	if parsed.Usage != nil {
		imgUsage.InputTokens = parsed.Usage.InputTokens
		imgUsage.OutputTokens = parsed.Usage.OutputTokens
		imgUsage.TotalTokens = parsed.Usage.TotalTokens
		if imgUsage.TotalTokens == 0 && (imgUsage.InputTokens > 0 || imgUsage.OutputTokens > 0) {
			imgUsage.TotalTokens = imgUsage.InputTokens + imgUsage.OutputTokens
		}
		imgUsage.UsageReported = true
	}
	result.Usage = imgUsage
	return result, nil
}
