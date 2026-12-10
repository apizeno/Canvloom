package fal

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/apizeno/Canvloom/internal/protocol"
)

func TestFalQueueVideoSubmitAndPoll(t *testing.T) {
	var polls atomic.Int32
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Key fal-secret-key" {
			t.Errorf("expected Authorization: Key fal-secret-key, got %q", r.Header.Get("Authorization"))
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/fal-ai/kling-video/v2":
			_, _ = w.Write([]byte(`{"request_id":"req_123","status":"IN_QUEUE"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/fal-ai/kling-video/v2/requests/req_123/status":
			if polls.Add(1) == 1 {
				_, _ = w.Write([]byte(`{"status":"IN_PROGRESS"}`))
			} else {
				_, _ = w.Write([]byte(`{"status":"COMPLETED","response_url":"` + srv.URL + `/fal-ai/kling-video/v2/requests/req_123"}`))
			}
		case r.Method == http.MethodGet && r.URL.Path == "/fal-ai/kling-video/v2/requests/req_123":
			_, _ = w.Write([]byte(`{"video":{"url":"https://cdn.fal.media/out.mp4"}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	adapter := NewQueueAdapter(srv.Client())
	cfg := protocol.ChannelConfig{
		BaseURL:     srv.URL,
		BaseURLMode: protocol.ModeRoot,
		APIKey:      "fal-secret-key",
	}

	sub, err := adapter.SubmitVideo(context.Background(), cfg, protocol.VideoSubmitRequest{
		Model:  "fal-ai/kling-video/v2",
		Prompt: "a glowing lantern city",
	})
	if err != nil {
		t.Fatalf("SubmitVideo: %v", err)
	}
	if sub.UpstreamTaskID != "fal-ai/kling-video/v2::req_123" {
		t.Fatalf("unexpected encoded task id: %q", sub.UpstreamTaskID)
	}

	st1, err := adapter.PollVideo(context.Background(), cfg, sub.UpstreamTaskID)
	if err != nil || st1.Status != "running" {
		t.Fatalf("expected running on poll 1, got %+v err=%v", st1, err)
	}

	st2, err := adapter.PollVideo(context.Background(), cfg, sub.UpstreamTaskID)
	if err != nil || st2.Status != "succeeded" || st2.OutputURL != "https://cdn.fal.media/out.mp4" {
		t.Fatalf("expected succeeded with video URL on poll 2, got %+v err=%v", st2, err)
	}
}
