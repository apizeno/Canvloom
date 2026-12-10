package anthropic

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/protocol"
)

func TestAnthropicStreamChatSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/messages" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("x-api-key") != "sk-ant-test" {
			t.Errorf("missing x-api-key header")
		}
		if r.Header.Get("anthropic-version") == "" {
			t.Errorf("missing anthropic-version header")
		}
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)

		events := []string{
			`event: message_start` + "\n" + `data: {"type":"message_start","message":{"model":"claude-sonnet-4-20250514","usage":{"input_tokens":12}}}`,
			`event: content_block_delta` + "\n" + `data: {"type":"content_block_delta","delta":{"type":"text_delta","text":"Hello "}}`,
			`event: content_block_delta` + "\n" + `data: {"type":"content_block_delta","delta":{"type":"text_delta","text":"Claude!"}}`,
			`event: message_delta` + "\n" + `data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":5}}`,
		}
		for _, ev := range events {
			fmt.Fprintf(w, "%s\n\n", ev)
			flusher.Flush()
		}
	}))
	defer srv.Close()

	adapter := NewMessagesAdapter(srv.Client())
	var streamed strings.Builder
	res, err := adapter.StreamChat(
		context.Background(),
		protocol.ChannelConfig{
			BaseURL:     srv.URL,
			BaseURLMode: protocol.ModeRoot,
			APIKey:      "sk-ant-test",
		},
		protocol.ChatRequest{
			Model: "claude-sonnet-4-20250514",
			Messages: []protocol.ChatMessage{
				{Role: "system", Content: "Be concise."},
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
	if streamed.String() != "Hello Claude!" || res.Text != "Hello Claude!" {
		t.Fatalf("unexpected text: %q", res.Text)
	}
	if res.Usage == nil || res.Usage.TotalTokens != 17 {
		t.Fatalf("expected total tokens=17, got %+v", res.Usage)
	}
}
