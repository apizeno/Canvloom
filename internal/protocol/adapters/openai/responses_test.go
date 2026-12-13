package openai

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/apizeno/Canvloom/internal/protocol"
)

func TestResponsesAdapter_HandlesIncompleteTruncationAndReasoningTokens(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"type\":\"response.output_text.delta\",\"delta\":\"<!doctype html><html><body>partial\"}\n\n")
		fmt.Fprint(w, "data: {\"type\":\"response.incomplete\",\"response\":{\"model\":\"gpt-6.2-sol-2026\",\"status\":\"incomplete\",\"incomplete_details\":{\"reason\":\"max_output_tokens\"},\"usage\":{\"input_tokens\":1200,\"output_tokens\":4096,\"total_tokens\":5296,\"output_tokens_details\":{\"reasoning_tokens\":310}}}}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	adapter := NewResponsesAdapter(srv.Client())
	maxTok := 4096
	res, err := adapter.StreamChat(context.Background(), protocol.ChannelConfig{
		BaseURL:     srv.URL,
		BaseURLMode: protocol.URLMode("root"),
		APIKey:      "test-key",
	}, protocol.ChatRequest{
		Model:     "gpt-6.2-sol",
		MaxTokens: &maxTok,
		Messages:  []protocol.ChatMessage{{Role: "user", Content: "test"}},
	}, nil)
	if err != nil {
		t.Fatalf("StreamChat failed: %v", err)
	}
	if !protocol.IsTruncatedFinishReason(res.FinishReason) {
		t.Fatalf("expected truncated finish reason, got %q", res.FinishReason)
	}
	if res.Model != "gpt-6.2-sol-2026" {
		t.Fatalf("expected returned model gpt-6.2-sol-2026, got %q", res.Model)
	}
	if res.Usage == nil || res.Usage.TotalTokens != 5296 || res.Usage.ReasoningTokens != 310 {
		t.Fatalf("unexpected usage: %+v", res.Usage)
	}
}
