package openai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/protocol"
)

func TestChatAdapter_VisionPayload(t *testing.T) {
	var captured map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &captured)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"A cat\"}}]}\n\ndata: [DONE]\n\n"))
	}))
	defer srv.Close()

	adapter := NewChatAdapter(srv.Client())
	res, err := adapter.StreamChat(context.Background(), protocol.ChannelConfig{
		BaseURL:     srv.URL,
		BaseURLMode: protocol.ModeRoot,
	}, protocol.ChatRequest{
		Model: "gpt-4o",
		Messages: []protocol.ChatMessage{{
			Role:    "user",
			Content: "Describe this image",
			Images: []protocol.ImageInput{{
				MimeType: "image/png",
				Base64:   base64.StdEncoding.EncodeToString([]byte("fakepng")),
			}},
		}},
	}, nil)
	if err != nil {
		t.Fatalf("StreamChat error: %v", err)
	}
	if res.Text != "A cat" {
		t.Fatalf("unexpected text %q", res.Text)
	}
	msgs, ok := captured["messages"].([]any)
	if !ok || len(msgs) != 1 {
		t.Fatalf("expected 1 message, got %#v", captured["messages"])
	}
	msg := msgs[0].(map[string]any)
	parts, ok := msg["content"].([]any)
	if !ok || len(parts) != 2 {
		t.Fatalf("expected 2 content parts (text + image_url), got %#v", msg["content"])
	}
	imgPart := parts[1].(map[string]any)
	if imgPart["type"] != "image_url" {
		t.Fatalf("expected image_url part, got %#v", imgPart)
	}
}

func TestImageAdapter_Img2ImgMultipartEdits(t *testing.T) {
	var gotPath, gotContentType, gotModel, gotPrompt, gotFileName string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotContentType = r.Header.Get("Content-Type")
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			t.Errorf("ParseMultipartForm: %v", err)
		}
		gotModel = r.FormValue("model")
		gotPrompt = r.FormValue("prompt")
		if _, fh, err := r.FormFile("image"); err == nil && fh != nil {
			gotFileName = fh.Filename
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"b64_json":"` + base64.StdEncoding.EncodeToString([]byte("outpng")) + `"}]}`))
	}))
	defer srv.Close()

	adapter := NewImageAdapter(srv.Client())
	res, err := adapter.Generate(context.Background(), protocol.ChannelConfig{
		BaseURL:     srv.URL,
		BaseURLMode: protocol.ModeRoot,
	}, protocol.ImageRequest{
		Model:  "gpt-image-1",
		Prompt: "Turn into watercolor",
		InputImages: []protocol.ImageInput{{
			MimeType: "image/png",
			Base64:   base64.StdEncoding.EncodeToString([]byte("srcpng")),
			FileName: "portrait.png",
		}},
	})
	if err != nil {
		t.Fatalf("Generate img2img error: %v", err)
	}
	if gotPath != "/v1/images/edits" {
		t.Fatalf("expected /v1/images/edits, got %q", gotPath)
	}
	if !strings.HasPrefix(gotContentType, "multipart/form-data;") {
		t.Fatalf("expected multipart/form-data, got %q", gotContentType)
	}
	if gotModel != "gpt-image-1" || gotPrompt != "Turn into watercolor" || gotFileName != "portrait.png" {
		t.Fatalf("unexpected form fields: model=%q prompt=%q file=%q", gotModel, gotPrompt, gotFileName)
	}
	if string(res.Bytes) != "outpng" {
		t.Fatalf("unexpected output bytes %q", string(res.Bytes))
	}
}

func TestVideoAdapter_Img2VideoPayload(t *testing.T) {
	var captured map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &captured)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"vid_123","status":"queued"}`))
	}))
	defer srv.Close()

	adapter := NewVideoAdapter(srv.Client())
	res, err := adapter.Submit(context.Background(), protocol.ChannelConfig{
		BaseURL:     srv.URL,
		BaseURLMode: protocol.ModeRoot,
	}, protocol.VideoSubmitRequest{
		Model:  "sora-2",
		Prompt: "Camera slowly orbits the product",
		InputImage: &protocol.ImageInput{
			MimeType: "image/jpeg",
			Base64:   base64.StdEncoding.EncodeToString([]byte("frame0")),
		},
	})
	if err != nil {
		t.Fatalf("Submit error: %v", err)
	}
	if res.UpstreamTaskID != "vid_123" {
		t.Fatalf("unexpected task id %q", res.UpstreamTaskID)
	}
	imgURL, _ := captured["image_url"].(string)
	if !strings.HasPrefix(imgURL, "data:image/jpeg;base64,") {
		t.Fatalf("expected data URI in image_url, got %q", imgURL)
	}
}

func TestImageAdapter_InpaintWithMaskPart(t *testing.T) {
	var gotMaskName string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			t.Errorf("ParseMultipartForm: %v", err)
		}
		if _, fh, err := r.FormFile("mask"); err == nil && fh != nil {
			gotMaskName = fh.Filename
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"b64_json":"` + base64.StdEncoding.EncodeToString([]byte("inpainted")) + `"}]}`))
	}))
	defer srv.Close()

	adapter := NewImageAdapter(srv.Client())
	res, err := adapter.Generate(context.Background(), protocol.ChannelConfig{
		BaseURL:     srv.URL,
		BaseURLMode: protocol.ModeRoot,
	}, protocol.ImageRequest{
		Model:  "gpt-image-1",
		Prompt: "Replace cap with brushed gold",
		InputImages: []protocol.ImageInput{{
			MimeType: "image/png",
			Base64:   base64.StdEncoding.EncodeToString([]byte("src")),
		}},
		MaskImage: &protocol.ImageInput{
			MimeType: "image/png",
			Base64:   base64.StdEncoding.EncodeToString([]byte("maskpng")),
		},
	})
	if err != nil {
		t.Fatalf("Generate inpaint error: %v", err)
	}
	if gotMaskName != "mask.png" {
		t.Fatalf("expected mask.png part, got %q", gotMaskName)
	}
	if string(res.Bytes) != "inpainted" {
		t.Fatalf("unexpected bytes %q", string(res.Bytes))
	}
}

func TestVideoAdapter_LastFrameAndCameraMotion(t *testing.T) {
	var captured map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &captured)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"vid_456","status":"queued"}`))
	}))
	defer srv.Close()

	adapter := NewVideoAdapter(srv.Client())
	_, err := adapter.Submit(context.Background(), protocol.ChannelConfig{
		BaseURL:     srv.URL,
		BaseURLMode: protocol.ModeRoot,
	}, protocol.VideoSubmitRequest{
		Model:        "kling-v2",
		Prompt:       "Smooth orbit transition",
		CameraMotion: "orbit",
		InputImage: &protocol.ImageInput{
			MimeType: "image/png",
			Base64:   base64.StdEncoding.EncodeToString([]byte("first")),
		},
		LastFrameImage: &protocol.ImageInput{
			MimeType: "image/png",
			Base64:   base64.StdEncoding.EncodeToString([]byte("last")),
		},
	})
	if err != nil {
		t.Fatalf("Submit error: %v", err)
	}
	if captured["camera_motion"] != "orbit" {
		t.Fatalf("expected camera_motion orbit, got %#v", captured["camera_motion"])
	}
	lastURL, _ := captured["last_frame_image"].(string)
	if !strings.HasPrefix(lastURL, "data:image/png;base64,") {
		t.Fatalf("expected data URI in last_frame_image, got %q", lastURL)
	}
}
