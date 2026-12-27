package gemini

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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

func TestGeminiStreamChatReasoningConfigMappingAndThoughtsTokenCount(t *testing.T) {
	var capturedBodies []map[string]any
	callIdx := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callIdx++
		var raw map[string]any
		_ = json.NewDecoder(r.Body).Decode(&raw)
		capturedBodies = append(capturedBodies, raw)
		w.Header().Set("Content-Type", "text/event-stream")
		switch callIdx {
		case 1:
			// Reproduces sanitized Round-2 B02-01 Planning Attempt 1: 4096 thinking tokens, 0 visible output!
			_, _ = w.Write([]byte("data: {\"modelVersion\":\"gemini-4-neon\",\"candidates\":[{\"content\":{\"parts\":[]},\"finishReason\":\"MAX_TOKENS\"}],\"usageMetadata\":{\"promptTokenCount\":3040,\"candidatesTokenCount\":0,\"thoughtsTokenCount\":4096,\"totalTokenCount\":7136}}\n\n"))
		case 2:
			// Reproduces sanitized Round-2 B01-01 Implementing: 11316 visible + 9164 thinking = 20480 billable output!
			_, _ = w.Write([]byte("data: {\"modelVersion\":\"gemini-2.5-pro\",\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"<!doctype html>\"}]},\"finishReason\":\"MAX_TOKENS\"}],\"usageMetadata\":{\"promptTokenCount\":1646,\"candidatesTokenCount\":11316,\"thoughtsTokenCount\":9164,\"totalTokenCount\":22126}}\n\n"))
		default:
			// Model without thoughtsTokenCount
			_, _ = w.Write([]byte("data: {\"modelVersion\":\"gemini-2.0-flash\",\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"ok\"}]},\"finishReason\":\"STOP\"}],\"usageMetadata\":{\"promptTokenCount\":500,\"candidatesTokenCount\":120,\"totalTokenCount\":620}}\n\n"))
		}
	}))
	defer srv.Close()

	adapter := NewGenerateAdapter(srv.Client())
	cfg := protocol.ChannelConfig{BaseURL: srv.URL, BaseURLMode: protocol.ModeRoot, APIKey: "AIza-test"}

	// 1. thinkingLevel mode -> emits ONLY thinkingLevel, NEVER thinkingBudget; parses thoughtsTokenCount=4096.
	max1 := 12288
	r1, err := adapter.StreamChat(context.Background(), cfg, protocol.ChatRequest{
		Model:     "gemini-4-neon",
		MaxTokens: &max1,
		Reasoning: &protocol.ReasoningConfig{Mode: "level", Level: "MEDIUM", Budget: 4096}, // Budget MUST be ignored in level mode!
		Messages:  []protocol.ChatMessage{{Role: "user", Content: "plan"}},
	}, nil)
	if err != nil {
		t.Fatalf("call 1 error: %v", err)
	}
	gc1 := capturedBodies[0]["generationConfig"].(map[string]any)
	tc1 := gc1["thinkingConfig"].(map[string]any)
	if tc1["thinkingLevel"] != "MEDIUM" {
		t.Fatalf("expected thinkingLevel=MEDIUM, got %+v", tc1)
	}
	if _, hasBudget := tc1["thinkingBudget"]; hasBudget {
		t.Fatalf("must NEVER emit both thinkingLevel and thinkingBudget: %+v", tc1)
	}
	if r1.Usage == nil || r1.Usage.PromptTokens != 3040 || r1.Usage.CompletionTokens != 0 || r1.Usage.ReasoningTokens != 4096 || !r1.Usage.ReasoningTokensObserved || r1.Usage.BillableOutputTokens != 4096 || r1.Usage.TotalTokens != 7136 {
		t.Fatalf("unexpected usage for B02-01 zero-visible-output repro: %+v", r1.Usage)
	}

	// 2. thinkingBudget mode -> emits ONLY thinkingBudget, NEVER thinkingLevel; bills 11316+9164=20480.
	max2 := 24576
	r2, err := adapter.StreamChat(context.Background(), cfg, protocol.ChatRequest{
		Model:     "gemini-2.5-pro",
		MaxTokens: &max2,
		Reasoning: &protocol.ReasoningConfig{Mode: "budget", Level: "HIGH", Budget: 4096}, // Level MUST be ignored in budget mode!
		Messages:  []protocol.ChatMessage{{Role: "user", Content: "impl"}},
	}, nil)
	if err != nil {
		t.Fatalf("call 2 error: %v", err)
	}
	gc2 := capturedBodies[1]["generationConfig"].(map[string]any)
	tc2 := gc2["thinkingConfig"].(map[string]any)
	if int(tc2["thinkingBudget"].(float64)) != 4096 {
		t.Fatalf("expected thinkingBudget=4096, got %+v", tc2)
	}
	if _, hasLevel := tc2["thinkingLevel"]; hasLevel {
		t.Fatalf("must NEVER emit both thinkingBudget and thinkingLevel: %+v", tc2)
	}
	if r2.Usage == nil || r2.Usage.BillableOutputTokens != 20480 || r2.Usage.ReasoningTokens != 9164 || r2.Usage.CompletionTokens != 11316 {
		t.Fatalf("unexpected usage for B01-01 billable output repro: %+v", r2.Usage)
	}

	// 3. Unsupported model (Reasoning=nil) -> omits thinkingConfig completely; missing thoughtsTokenCount keeps observed=false.
	max3 := 4096
	r3, err := adapter.StreamChat(context.Background(), cfg, protocol.ChatRequest{
		Model:     "gemini-2.0-flash",
		MaxTokens: &max3,
		Messages:  []protocol.ChatMessage{{Role: "user", Content: "simple"}},
	}, nil)
	if err != nil {
		t.Fatalf("call 3 error: %v", err)
	}
	gc3 := capturedBodies[2]["generationConfig"].(map[string]any)
	if _, hasTC := gc3["thinkingConfig"]; hasTC {
		t.Fatalf("expected thinkingConfig omitted for unsupported model, got %+v", gc3)
	}
	if r3.Usage == nil || r3.Usage.ReasoningTokensObserved || r3.Usage.ReasoningTokens != 0 || r3.Usage.BillableOutputTokens != 120 || r3.Usage.UnaccountedTokens != 0 {
		t.Fatalf("unexpected usage when thoughtsTokenCount absent and totals match: %+v", r3.Usage)
	}
}

func TestGeminiMissingThoughtsTokenCountWithTotalGapVsExplicitZero(t *testing.T) {
	callIdx := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callIdx++
		w.Header().Set("Content-Type", "text/event-stream")
		if callIdx == 1 {
			// Provider omits thoughtsTokenCount, yet totalTokenCount (7000) > prompt (2000) + candidates (1000) -> gap=4000!
			_, _ = w.Write([]byte("data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"ok\"}]},\"finishReason\":\"STOP\"}],\"usageMetadata\":{\"promptTokenCount\":2000,\"candidatesTokenCount\":1000,\"totalTokenCount\":7000}}\n\n"))
		} else {
			// Provider explicitly reports thoughtsTokenCount: 0 -> observed zero thinking, gap=0!
			_, _ = w.Write([]byte("data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"ok\"}]},\"finishReason\":\"STOP\"}],\"usageMetadata\":{\"promptTokenCount\":2000,\"candidatesTokenCount\":1000,\"thoughtsTokenCount\":0,\"totalTokenCount\":3000}}\n\n"))
		}
	}))
	defer srv.Close()

	adapter := NewGenerateAdapter(srv.Client())
	cfg := protocol.ChannelConfig{BaseURL: srv.URL, BaseURLMode: protocol.ModeRoot, APIKey: "AIza-test"}

	rGap, err := adapter.StreamChat(context.Background(), cfg, protocol.ChatRequest{
		Model: "gemini-4-neon", Messages: []protocol.ChatMessage{{Role: "user", Content: "a"}},
	}, nil)
	if err != nil {
		t.Fatalf("gap call error: %v", err)
	}
	if rGap.Usage == nil || rGap.Usage.ReasoningTokensObserved || rGap.Usage.UnaccountedTokens != 4000 {
		t.Fatalf("expected ReasoningTokensObserved=false and UnaccountedTokens=4000, got %+v", rGap.Usage)
	}

	rZero, err := adapter.StreamChat(context.Background(), cfg, protocol.ChatRequest{
		Model: "gemini-4-neon", Messages: []protocol.ChatMessage{{Role: "user", Content: "b"}},
	}, nil)
	if err != nil {
		t.Fatalf("zero call error: %v", err)
	}
	if rZero.Usage == nil || !rZero.Usage.ReasoningTokensObserved || rZero.Usage.ReasoningTokens != 0 || rZero.Usage.UnaccountedTokens != 0 {
		t.Fatalf("expected explicit zero thinking ReasoningTokensObserved=true UnaccountedTokens=0, got %+v", rZero.Usage)
	}
}

type eofReader struct {
	data []byte
	pos  int
	err  error
}

func (r *eofReader) Read(p []byte) (int, error) {
	if r.pos < len(r.data) {
		n := copy(p, r.data[r.pos:])
		r.pos += n
		return n, nil
	}
	return 0, r.err
}

func (r *eofReader) Close() error { return nil }

type mockRoundTripper func(*http.Request) (*http.Response, error)

func (f mockRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestQ8M4GeminiStreamEOFBoundaries(t *testing.T) {
	cases := []struct {
		name           string
		payload        string
		readErr        error
		wantErr        bool
		wantCategory   string
		wantText       string
		wantPartialMin int
	}{
		{
			name:     "normal_upstream_close",
			payload:  "data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"<html>ok</html>\"}]},\"finishReason\":\"STOP\"}]}\n\n",
			readErr:  io.EOF,
			wantErr:  false,
			wantText: "<html>ok</html>",
		},
		{
			name:     "complete_stop_then_trailing_unexpected_eof",
			payload:  "data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"<html>complete</html>\"}]},\"finishReason\":\"STOP\"}]}\n\n",
			readErr:  io.ErrUnexpectedEOF,
			wantErr:  false,
			wantText: "<html>complete</html>",
		},
		{
			name:     "duplicate_terminal_stop_frames_then_trailing_eof",
			payload:  "data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"<html>dup-stop</html>\"}]},\"finishReason\":\"STOP\"}]}\n\ndata: {\"candidates\":[{\"content\":{\"parts\":[]},\"finishReason\":\"STOP\"}]}\n\n",
			readErr:  io.ErrUnexpectedEOF,
			wantErr:  false,
			wantText: "<html>dup-stop</html>",
		},
		{
			name:           "partial_stream_unexpected_eof_fails_closed",
			payload:        "data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"<!doctype html><div>truncated\"}]}}]}\n\n",
			readErr:        io.ErrUnexpectedEOF,
			wantErr:        true,
			wantCategory:   "incomplete_stream",
			wantPartialMin: 10,
		},
		{
			name:           "non_stop_max_tokens_then_unexpected_eof_fails_closed",
			payload:        "data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"<!doctype html><div>cut\"}]},\"finishReason\":\"MAX_TOKENS\"}]}\n\n",
			readErr:        io.ErrUnexpectedEOF,
			wantErr:        true,
			wantCategory:   "incomplete_stream",
			wantPartialMin: 10,
		},
		{
			name:           "empty_stream_unexpected_eof_fails_closed",
			payload:        "",
			readErr:        io.ErrUnexpectedEOF,
			wantErr:        true,
			wantCategory:   "upstream_interrupted",
			wantPartialMin: 0,
		},
		{
			name:           "unparseable_json_frames_classified_as_parse_error",
			payload:        "data: {not-valid-json\n\n",
			readErr:        io.EOF,
			wantErr:        true,
			wantCategory:   "parse_error",
			wantPartialMin: 0,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			httpCalls := 0
			client := &http.Client{
				Transport: mockRoundTripper(func(req *http.Request) (*http.Response, error) {
					httpCalls++
					return &http.Response{
						StatusCode: http.StatusOK,
						Header:     http.Header{"Content-Type": []string{"text/event-stream"}},
						Body:       &eofReader{data: []byte(tc.payload), err: tc.readErr},
					}, nil
				}),
			}
			adapter := NewGenerateAdapter(client)
			cfg := protocol.ChannelConfig{BaseURL: "https://example.invalid", BaseURLMode: protocol.ModeRoot, APIKey: "test-key"}
			res, err := adapter.StreamChat(context.Background(), cfg, protocol.ChatRequest{
				Model:    "gemini-4-neon",
				Messages: []protocol.ChatMessage{{Role: "user", Content: "test"}},
			}, nil)

			if httpCalls != 1 {
				t.Fatalf("expected exact 1 upstream HTTP call (zero silent duplicate paid retries), got %d", httpCalls)
			}
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected StreamEOFError, got nil (res=%+v)", res)
				}
				var eofErr *StreamEOFError
				if !errors.As(err, &eofErr) {
					t.Fatalf("expected *StreamEOFError, got %T: %v", err, err)
				}
				if eofErr.Category != tc.wantCategory {
					t.Fatalf("expected Category=%q, got %q (err=%v)", tc.wantCategory, eofErr.Category, eofErr)
				}
				if eofErr.Retryable {
					t.Fatalf("adapter StreamEOFError MUST have Retryable=false to prevent silent duplicate paid calls")
				}
				if eofErr.PartialBytes < tc.wantPartialMin {
					t.Fatalf("expected PartialBytes >= %d, got %d", tc.wantPartialMin, eofErr.PartialBytes)
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if res.Text != tc.wantText {
					t.Fatalf("expected text %q, got %q", tc.wantText, res.Text)
				}
			}
		})
	}
}
