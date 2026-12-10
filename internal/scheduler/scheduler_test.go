package scheduler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/project"
	"github.com/apizeno/Canvloom/internal/protocol"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/openai"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

func TestSchedulerVideoLifecycleAndRecovery(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	var pollCount atomic.Int32
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/v1/videos":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"vid_upstream_1","status":"queued"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/v1/videos/vid_upstream_1":
			n := pollCount.Add(1)
			w.Header().Set("Content-Type", "application/json")
			if n == 1 {
				_, _ = w.Write([]byte(`{"id":"vid_upstream_1","status":"running","progress":45}`))
			} else {
				_, _ = w.Write([]byte(`{"id":"vid_upstream_1","status":"succeeded","progress":100,"video_url":"` + srv.URL + `/download/out.mp4"}`))
			}
		case r.Method == http.MethodGet && r.URL.Path == "/download/out.mp4":
			w.Header().Set("Content-Type", "video/mp4")
			_, _ = w.Write([]byte("fake-mp4-video-bytes"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	creds, _ := credential.NewStore(db, "", "test-key")
	provSvc := provider.NewService(db, creds)
	projSvc := project.NewService(db)
	assetSvc := asset.NewService(db, t.TempDir())

	proj, err := projSvc.Create(ctx, "Test", "", nil)
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	prov, err := provSvc.Create(ctx, provider.ProviderInput{
		Name:    "Mock Video",
		BaseURL: srv.URL,
		APIKey:  "sk-test",
		Channels: []provider.ChannelInput{
			{ProtocolType: openai.ProtocolVideos, BaseURLMode: protocol.ModeRoot},
		},
	})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}

	sched := New(db, provSvc, assetSvc, openai.NewVideoAdapter(srv.Client()))
	sched.pollInterval = 25 * time.Millisecond

	if err := sched.Start(ctx); err != nil {
		t.Fatalf("start scheduler: %v", err)
	}
	defer sched.Stop()

	task, err := sched.EnqueueVideo(ctx, EnqueueVideoInput{
		ProjectID:  proj.ID,
		NodeID:     "node-video-1",
		ProviderID: prov.ID,
		ChannelID:  prov.Channels[0].ID,
		Model:      "sora-2",
		Prompt:     "floating lantern city at dusk",
	})
	if err != nil {
		t.Fatalf("enqueue: %v", err)
	}

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		got, err := sched.Get(ctx, task.ID)
		if err != nil {
			t.Fatalf("get task: %v", err)
		}
		if got.Status == StatusSucceeded {
			if got.OutputAssetID == "" || got.Progress != 100 {
				t.Fatalf("expected persisted asset and 100 progress, got %+v", got)
			}
			return
		}
		time.Sleep(30 * time.Millisecond)
	}
	t.Fatal("timed out waiting for async video task to succeed")
}

func TestSchedulerSubmitTimeoutBecomesUnknownAndBlocksUnsafeRetry(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// Simulate an upstream server that hangs past the channel timeout during POST.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(300 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	creds, _ := credential.NewStore(db, "", "test-key")
	provSvc := provider.NewService(db, creds)
	projSvc := project.NewService(db)
	assetSvc := asset.NewService(db, t.TempDir())

	proj, _ := projSvc.Create(ctx, "Test", "", nil)
	prov, _ := provSvc.Create(ctx, provider.ProviderInput{
		Name:    "Slow Video",
		BaseURL: srv.URL,
		APIKey:  "sk-test",
		Channels: []provider.ChannelInput{
			{ProtocolType: openai.ProtocolVideos, BaseURLMode: protocol.ModeRoot, TimeoutMs: 50},
		},
	})

	sched := New(db, provSvc, assetSvc, openai.NewVideoAdapter(srv.Client()))
	sched.pollInterval = 25 * time.Millisecond
	if err := sched.Start(ctx); err != nil {
		t.Fatalf("start: %v", err)
	}
	defer sched.Stop()

	task, err := sched.EnqueueVideo(ctx, EnqueueVideoInput{
		ProjectID:  proj.ID,
		NodeID:     "node-video-1",
		ProviderID: prov.ID,
		ChannelID:  prov.Channels[0].ID,
		Model:      "sora-2",
		Prompt:     "test timeout",
	})
	if err != nil {
		t.Fatalf("enqueue: %v", err)
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		got, _ := sched.Get(ctx, task.ID)
		if got.Status == StatusUnknown {
			// Non-force retry MUST be rejected to prevent double billing.
			if _, retryErr := sched.Retry(ctx, task.ID, false); !errors.Is(retryErr, ErrForceRetryRequired) {
				t.Fatalf("expected ErrForceRetryRequired, got %v", retryErr)
			}
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal("expected task to enter unknown state after submit timeout")
}
