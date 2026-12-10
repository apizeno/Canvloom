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
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		_ = mw.WriteField("model", req.Model)
		_ = mw.WriteField("prompt", req.Prompt)
		_ = mw.WriteField("n", "1")
		if s := strings.TrimSpace(req.Size); s != "" {
			_ = mw.WriteField("size", s)
		}
		if q := strings.TrimSpace(req.Quality); q != "" {
			_ = mw.WriteField("quality", q)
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

		payload := openAIImageRequest{
			Model:   req.Model,
			Prompt:  req.Prompt,
			N:       1,
			Size:    strings.TrimSpace(req.Size),
			Quality: strings.TrimSpace(req.Quality),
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
