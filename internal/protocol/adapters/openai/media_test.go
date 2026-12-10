package openai

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/apizeno/Canvloom/internal/protocol"
)

func TestImageAdapterB64Success(t *testing.T) {
	pngSample := []byte("\x89PNG\r\n\x1a\nfake-image")
	b64 := base64.StdEncoding.EncodeToString(pngSample)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/images/generations" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"b64_json":"` + b64 + `","revised_prompt":"A glowing lantern city"}]}`))
	}))
	defer srv.Close()

	adapter := NewImageAdapter(srv.Client())
	res, err := adapter.Generate(context.Background(), protocol.ChannelConfig{
		BaseURL:     srv.URL,
		BaseURLMode: protocol.ModeRoot,
		APIKey:      "test-key",
	}, protocol.ImageRequest{
		Model:  "gpt-image-1",
		Prompt: "lantern city",
	})
	if err != nil {
		t.Fatalf("Generate error: %v", err)
	}
	if len(res.Bytes) != len(pngSample) || res.RevisedPrompt != "A glowing lantern city" {
		t.Fatalf("unexpected image result: %+v", res)
	}
}

func TestAudioAdapterSpeechSuccess(t *testing.T) {
	fakeMP3 := []byte("ID3fake-mp3-audio-bytes")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/audio/speech" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		_, _ = w.Write(fakeMP3)
	}))
	defer srv.Close()

	adapter := NewAudioAdapter(srv.Client())
	res, err := adapter.Speech(context.Background(), protocol.ChannelConfig{
		BaseURL:     srv.URL,
		BaseURLMode: protocol.ModeRoot,
		APIKey:      "test-key",
	}, protocol.AudioSpeechRequest{
		Model:          "tts-1",
		Input:          "Hello Canvloom",
		Voice:          "alloy",
		ResponseFormat: "mp3",
	})
	if err != nil {
		t.Fatalf("Speech error: %v", err)
	}
	if string(res.Bytes) != string(fakeMP3) || res.MimeType != "audio/mpeg" {
		t.Fatalf("unexpected audio result: %+v", res)
	}
}
