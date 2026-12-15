package openai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestResponsesAdapter_SerializesInstructionsImagesTextFormatAndExtractsRefusal(t *testing.T) {
	var captured map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&captured)
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"type\":\"response.refusal.delta\",\"delta\":\"Cannot inspect attached images.\"}\n\n")
		fmt.Fprint(w, "data: {\"type\":\"response.completed\",\"response\":{\"model\":\"gpt-6.2-sol\",\"status\":\"completed\",\"usage\":{\"input_tokens\":500,\"output_tokens\":20,\"total_tokens\":520}}}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer srv.Close()

	adapter := NewResponsesAdapter(srv.Client())
	res, err := adapter.StreamChat(context.Background(), protocol.ChannelConfig{
		BaseURL:     srv.URL,
		BaseURLMode: protocol.URLMode("root"),
		APIKey:      "test-key",
	}, protocol.ChatRequest{
		Model: "gpt-6.2-sol",
		ResponseFormat: &protocol.ResponseFormat{
			Type:   "json_schema",
			Name:   "canvloom_visual_critique",
			Strict: true,
			Schema: map[string]any{"type": "object", "additionalProperties": false},
		},
		Messages: []protocol.ChatMessage{
			{Role: "system", Content: "You are VisualCritic."},
			{
				Role:    "user",
				Content: "Inspect 2 frames",
				Images: []protocol.ImageInput{
					{MimeType: "image/jpeg", Base64: base64.StdEncoding.EncodeToString([]byte("img1"))},
					{MimeType: "image/jpeg", Base64: base64.StdEncoding.EncodeToString([]byte("img2"))},
				},
			},
		},
	}, nil)
	if err != nil {
		t.Fatalf("StreamChat failed: %v", err)
	}
	if captured["instructions"] != "You are VisualCritic." {
		t.Fatalf("expected system instructions preserved, got %#v", captured["instructions"])
	}
	textCfg, ok := captured["text"].(map[string]any)
	if !ok {
		t.Fatalf("expected text.format in responses payload, got %#v", captured["text"])
	}
	fmtCfg, _ := textCfg["format"].(map[string]any)
	if fmtCfg["type"] != "json_schema" || fmtCfg["name"] != "canvloom_visual_critique" || fmtCfg["strict"] != true {
		t.Fatalf("unexpected text.format: %#v", fmtCfg)
	}
	inputs, _ := captured["input"].([]any)
	msg0, _ := inputs[0].(map[string]any)
	parts, _ := msg0["content"].([]any)
	if len(parts) != 3 {
		t.Fatalf("expected 1 input_text + 2 input_image parts, got %d", len(parts))
	}
	img1, _ := parts[1].(map[string]any)
	if img1["type"] != "input_image" || !strings.HasPrefix(fmt.Sprint(img1["image_url"]), "data:image/jpeg;base64,") {
		t.Fatalf("unexpected input_image part: %#v", img1)
	}
	if res.Refusal != "Cannot inspect attached images." {
		t.Fatalf("expected refusal extracted, got %q", res.Refusal)
	}
	if len(res.ContentTypes) == 0 || res.ContentTypes[0] != "refusal" {
		t.Fatalf("expected refusal in ContentTypes, got %v", res.ContentTypes)
	}
}
