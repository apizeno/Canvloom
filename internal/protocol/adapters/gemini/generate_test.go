package gemini

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/protocol"
)

func TestGeminiStreamChatSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1beta/models/gemini-2.5-flash:streamGenerateContent" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.URL.Query().Get("alt") != "sse" {
			t.Errorf("expected alt=sse query param")
		}
		if r.Header.Get("x-goog-api-key") != "AIza-test" {
			t.Errorf("missing x-goog-api-key header")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)

		chunks := []string{
			`{"candidates":[{"content":{"parts":[{"text":"Hello "}]}}]}`,
			`{"candidates":[{"content":{"parts":[{"text":"Gemini!"}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":8,"candidatesTokenCount":3,"totalTokenCount":11}}`,
		}
		for _, c := range chunks {
			fmt.Fprintf(w, "data: %s\n\n", c)
			flusher.Flush()
		}
	}))
	defer srv.Close()

	adapter := NewGenerateAdapter(srv.Client())
	var streamed strings.Builder
	res, err := adapter.StreamChat(
		context.Background(),
		protocol.ChannelConfig{
			BaseURL:     srv.URL,
			BaseURLMode: protocol.ModeRoot,
			APIKey:      "AIza-test",
		},
		protocol.ChatRequest{
			Model: "gemini-2.5-flash",
			Messages: []protocol.ChatMessage{
				{Role: "user", Content: "Say hi"},
			},
		},
		func(delta string) error {
			streamed.WriteString(delta)
			return nil
		},
	)
	if err != nil {
		t.Fatalf("StreamChat error: %v", err)
	}
	if streamed.String() != "Hello Gemini!" || res.Text != "Hello Gemini!" {
		t.Fatalf("unexpected text: %q", res.Text)
	}
	if res.Usage == nil || res.Usage.TotalTokens != 11 {
		t.Fatalf("expected total tokens=11, got %+v", res.Usage)
	}
	if res.Model != "" {
		t.Fatalf("expected empty res.Model when upstream omits modelVersion, got %q", res.Model)
	}
}

func TestGeminiStreamChatCapturesUpstreamModelVersion(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		chunks := []string{
			`{"candidates":[{"content":{"parts":[{"text":"ok"}]}}],"modelVersion":"gemini-4-neon-upstream"}`,
		}
		for _, c := range chunks {
			fmt.Fprintf(w, "data: %s\n\n", c)
			flusher.Flush()
		}
	}))
	defer srv.Close()

	adapter := NewGenerateAdapter(srv.Client())
	res, err := adapter.StreamChat(
		context.Background(),
		protocol.ChannelConfig{
			BaseURL:     srv.URL,
			BaseURLMode: protocol.ModeRoot,
			APIKey:      "AIza-test",
		},
		protocol.ChatRequest{
			Model: "gemini-4-neon",
			Messages: []protocol.ChatMessage{
				{Role: "user", Content: "hi"},
			},
		},
		nil,
	)
	if err != nil {
		t.Fatalf("StreamChat error: %v", err)
	}
	if res.Model != "gemini-4-neon-upstream" {
		t.Fatalf("expected upstream modelVersion %q, got %q", "gemini-4-neon-upstream", res.Model)
	}
}

func TestGeminiStreamChatResponseMimeTypeAndMaxTokensTruncation(t *testing.T) {
	var seenMime string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var reqBody struct {
			GenerationConfig *struct {
				ResponseMimeType string `json:"responseMimeType"`
			} `json:"generationConfig"`
		}
		_ = json.NewDecoder(r.Body).Decode(&reqBody)
		if reqBody.GenerationConfig != nil {
			seenMime = reqBody.GenerationConfig.ResponseMimeType
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"{\\\"scoreScale\\\":\\\"0-100\\\"\"}]},\"finishReason\":\"MAX_TOKENS\"}],\"usageMetadata\":{\"promptTokenCount\":1200,\"candidatesTokenCount\":3072,\"totalTokenCount\":4272}}\n\n"))
	}))
	defer srv.Close()

	adapter := NewGenerateAdapter(srv.Client())
	res, err := adapter.StreamChat(
		context.Background(),
		protocol.ChannelConfig{
			BaseURL:     srv.URL,
			BaseURLMode: protocol.ModeRoot,
			APIKey:      "AIza-test",
		},
		protocol.ChatRequest{
			Model:          "gemini-4-neon",
			ResponseFormat: &protocol.ResponseFormat{Type: "json_object"},
			Messages:       []protocol.ChatMessage{{Role: "user", Content: "critique"}},
		},
		nil,
	)
	if err != nil {
		t.Fatalf("StreamChat error: %v", err)
	}
	if seenMime != "application/json" {
		t.Fatalf("expected responseMimeType=application/json, got %q", seenMime)
	}
	if !protocol.IsTruncatedFinishReason(res.FinishReason) {
		t.Fatalf("expected MAX_TOKENS recognized as truncated finishReason, got %q", res.FinishReason)
	}
}
