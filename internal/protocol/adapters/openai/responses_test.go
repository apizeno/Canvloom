package openai

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/protocol"
)

func TestResponsesStreamChatSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/responses" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer sk-resp-test" {
			t.Errorf("unexpected auth header: %q", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)

		events := []string{
			`event: response.output_text.delta` + "\n" + `data: {"type":"response.output_text.delta","delta":"Hello "}`,
			`event: response.output_text.delta` + "\n" + `data: {"type":"response.output_text.delta","delta":"Responses!"}`,
			`event: response.completed` + "\n" + `data: {"type":"response.completed","response":{"model":"gpt-4.1-mini","status":"completed","usage":{"input_tokens":9,"output_tokens":4,"total_tokens":13}}}`,
		}
		for _, ev := range events {
			fmt.Fprintf(w, "%s\n\n", ev)
			flusher.Flush()
		}
	}))
	defer srv.Close()

	adapter := NewResponsesAdapter(srv.Client())
	var streamed strings.Builder
	res, err := adapter.StreamChat(
		context.Background(),
		protocol.ChannelConfig{
			BaseURL:     srv.URL,
			BaseURLMode: protocol.ModeRoot,
			APIKey:      "sk-resp-test",
		},
		protocol.ChatRequest{
			Model: "gpt-4.1-mini",
			Messages: []protocol.ChatMessage{
				{Role: "system", Content: "Be brief."},
				{Role: "user", Content: "Hi"},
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
	if streamed.String() != "Hello Responses!" || res.Text != "Hello Responses!" {
		t.Fatalf("unexpected text: %q", res.Text)
	}
	if res.Usage == nil || res.Usage.TotalTokens != 13 {
		t.Fatalf("expected total tokens=13, got %+v", res.Usage)
	}
}
