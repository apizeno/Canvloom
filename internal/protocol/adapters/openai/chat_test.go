package openai

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/protocol"
)

func TestStreamChatSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-secret" {
			t.Errorf("unexpected auth header: %q", got)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)

		chunks := []string{
			`{"model":"gpt-4o-mini","choices":[{"delta":{"content":"Hello"}}]}`,
			`{"model":"gpt-4o-mini","choices":[{"delta":{"content":" Canvloom!"}}]}`,
			`{"model":"gpt-4o-mini","choices":[{"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":10,"completion_tokens":4,"total_tokens":14}}`,
		}
		for _, c := range chunks {
			fmt.Fprintf(w, "data: %s\n\n", c)
			flusher.Flush()
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
		flusher.Flush()
	}))
	defer srv.Close()

	adapter := NewChatAdapter(srv.Client())
	var streamed strings.Builder
	res, err := adapter.StreamChat(
		context.Background(),
		protocol.ChannelConfig{
			BaseURL:     srv.URL,
			BaseURLMode: protocol.ModeRoot,
			APIKey:      "test-secret",
		},
		protocol.ChatRequest{
			Model: "gpt-4o-mini",
			Messages: []protocol.ChatMessage{
				{Role: "user", Content: "Say hello"},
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
	if streamed.String() != "Hello Canvloom!" || res.Text != "Hello Canvloom!" {
		t.Fatalf("unexpected text: streamed=%q result=%q", streamed.String(), res.Text)
	}
	if res.Usage == nil || res.Usage.TotalTokens != 14 {
		t.Fatalf("expected usage total=14, got %+v", res.Usage)
	}
}

func TestStreamChatUnauthorized(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"Invalid API key"}}`))
	}))
	defer srv.Close()

	adapter := NewChatAdapter(srv.Client())
	_, err := adapter.StreamChat(
		context.Background(),
		protocol.ChannelConfig{
			BaseURL:     srv.URL,
			BaseURLMode: protocol.ModeRoot,
			APIKey:      "bad-key",
		},
		protocol.ChatRequest{
			Model:    "gpt-4o-mini",
			Messages: []protocol.ChatMessage{{Role: "user", Content: "hi"}},
		},
		nil,
	)
	var upErr *protocol.UpstreamError
	if !errors.As(err, &upErr) {
		t.Fatalf("expected UpstreamError, got %v", err)
	}
	if upErr.Code != "auth_error" || upErr.Retryable {
		t.Fatalf("unexpected normalized error: %+v", upErr)
	}
}
