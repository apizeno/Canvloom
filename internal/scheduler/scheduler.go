package scheduler

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/protocol"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/fal"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/openai"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/google/uuid"
)

var (
	ErrNotFound           = errors.New("task not found")
	ErrForceRetryRequired = errors.New("task submission outcome is unknown; explicit force retry is required to avoid duplicate billing")
	ErrCannotRetry        = errors.New("task cannot be retried in its current status")
)

const (
	StatusQueued          = "queued"
	StatusSubmitting      = "submitting"
	StatusPolling         = "polling"
	StatusSucceeded       = "succeeded"
	StatusFailed          = "failed"
	StatusUnknown         = "unknown"
	StatusCancelRequested = "cancel_requested"
	StatusCanceled        = "canceled"
)

// Task represents a persistent async job stored in SQLite.
type Task struct {
	ID             string          `json:"id"`
	ProjectID      string          `json:"projectId"`
	NodeID         string          `json:"nodeId"`
	ProviderID     string          `json:"providerId"`
	ChannelID      string          `json:"channelId"`
	ModelID        string          `json:"modelId"`
	Kind           string          `json:"kind"`
	Status         string          `json:"status"`
	Progress       int             `json:"progress"`
	UpstreamTaskID string          `json:"upstreamTaskId"`
	OutputAssetID  string          `json:"outputAssetId,omitempty"`
	OutputAssetURL string          `json:"outputAssetUrl,omitempty"`
	Request        json.RawMessage `json:"request"`
	ErrorCode      string          `json:"errorCode,omitempty"`
	ErrorMessage   string          `json:"errorMessage,omitempty"`
	Attempt        int             `json:"attempt"`
	CreatedAt      string          `json:"createdAt"`
	UpdatedAt      string          `json:"updatedAt"`
}

// EnqueueVideoInput specifies parameters for submitting an async video generation job.
type EnqueueVideoInput struct {
	ProjectID         string
	NodeID            string
	ProviderID        string
	ChannelID         string
	Model             string
	Prompt            string
	AspectRatio       string
	DurationSec       int
	Resolution        string
	FPS               int
	CameraMotion      string
	InputImageAssetID string
	LastFrameAssetID  string
	ReferenceAssetIDs []string
}

// Scheduler runs persistent SQLite-backed async tasks with crash recovery and SSE broadcasts.
type Scheduler struct {
	db           *sql.DB
	providers    *provider.Service
	assets       *asset.Service
	video        *openai.VideoAdapter
	fal          *fal.QueueAdapter
	hub          *Hub
	pollInterval time.Duration

	wakeCh chan struct{}
	cancel context.CancelFunc
	wg     sync.WaitGroup
}

func New(
	db *sql.DB,
	providers *provider.Service,
	assets *asset.Service,
	video *openai.VideoAdapter,
) *Scheduler {
	if video == nil {
		video = openai.NewVideoAdapter(nil)
	}
	return &Scheduler{
		db:           db,
		providers:    providers,
		assets:       assets,
		video:        video,
		fal:          fal.NewQueueAdapter(nil),
		hub:          NewHub(),
		pollInterval: 2 * time.Second,
		wakeCh:       make(chan struct{}, 1),
	}
}

func (s *Scheduler) Hub() *Hub {
	return s.hub
}

// RecoverOnStartup reconciles tasks interrupted by a process crash or restart.
func (s *Scheduler) RecoverOnStartup(ctx context.Context) error {
	now := time.Now().UTC().Format(time.RFC3339)

	// 1. Tasks interrupted mid-POST without an upstream ID cannot be safely auto-resubmitted.
	if _, err := s.db.ExecContext(ctx, `
		UPDATE tasks
		SET status = ?, error_code = 'restart_uncertain',
		    error_message = 'Server restarted during submission; upstream acceptance is uncertain.',
		    lease_owner = '', lease_expires_at = '', updated_at = ?
		WHERE status = ? AND upstream_task_id = ''
	`, StatusUnknown, now, StatusSubmitting); err != nil {
		return fmt.Errorf("recover submitting tasks without upstream id: %w", err)
	}

	// 2. Tasks that already saved an upstream ID before restart can safely resume polling.
	if _, err := s.db.ExecContext(ctx, `
		UPDATE tasks
		SET status = ?, lease_owner = '', lease_expires_at = '', updated_at = ?
		WHERE status = ? AND upstream_task_id != ''
	`, StatusPolling, now, StatusSubmitting); err != nil {
		return fmt.Errorf("recover submitting tasks with upstream id: %w", err)
	}

	// 3. Clear any stale leases on active tasks so workers resume immediately.
	if _, err := s.db.ExecContext(ctx, `
		UPDATE tasks SET lease_owner = '', lease_expires_at = ''
		WHERE status IN (?, ?, ?)
	`, StatusQueued, StatusPolling, StatusCancelRequested); err != nil {
		return fmt.Errorf("clear stale leases: %w", err)
	}

	return nil
}

// Start recovers interrupted tasks and launches the background worker loop.
func (s *Scheduler) Start(ctx context.Context) error {
	if err := s.RecoverOnStartup(ctx); err != nil {
		return err
	}
	workerCtx, cancel := context.WithCancel(ctx)
	s.cancel = cancel

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.loop(workerCtx)
	}()
	s.wake()
	return nil
}

// Stop halts the background worker cleanly.
func (s *Scheduler) Stop() {
	if s.cancel != nil {
		s.cancel()
	}
	s.wg.Wait()
}

func (s *Scheduler) wake() {
	select {
	case s.wakeCh <- struct{}{}:
	default:
	}
}

func (s *Scheduler) loop(ctx context.Context) {
	ticker := time.NewTicker(s.pollInterval)
	defer ticker.Stop()

	for {
		s.tick(ctx)
		select {
		case <-ctx.Done():
			return
		case <-s.wakeCh:
		case <-ticker.C:
		}
	}
}

func (s *Scheduler) tick(ctx context.Context) {
	// Process cancel requests first.
	cancelTasks, err := s.listByStatus(ctx, StatusCancelRequested, 10)
	if err == nil {
		for _, task := range cancelTasks {
			s.processCancel(ctx, task)
		}
	}

	// Submit queued tasks.
	queuedTasks, err := s.listByStatus(ctx, StatusQueued, 4)
	if err == nil {
		for _, task := range queuedTasks {
			s.processQueued(ctx, task)
		}
	}

	// Poll active async tasks.
	pollingTasks, err := s.listByStatus(ctx, StatusPolling, 10)
	if err == nil {
		for _, task := range pollingTasks {
			s.processPolling(ctx, task)
		}
	}
}

func (s *Scheduler) processQueued(ctx context.Context, task Task) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx, `
		UPDATE tasks SET status = ?, attempt = attempt + 1, updated_at = ?
		WHERE id = ? AND status = ?
	`, StatusSubmitting, now, task.ID, StatusQueued)
	if err != nil {
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return
	}
	s.broadcastByID(ctx, task.ID)

	var req protocol.VideoSubmitRequest
	if err := json.Unmarshal(task.Request, &req); err != nil {
		s.failTask(ctx, task.ID, "invalid_request", err.Error())
		return
	}

	if strings.TrimSpace(req.InputImageAssetID) != "" && s.assets != nil {
		raw, meta, assetErr := s.assets.ReadBytes(ctx, strings.TrimSpace(req.InputImageAssetID))
		if assetErr != nil {
			s.failTask(ctx, task.ID, "input_asset_error", "failed to load input reference image: "+assetErr.Error())
			return
		}
		if !strings.HasPrefix(strings.ToLower(meta.MimeType), "image/") {
			s.failTask(ctx, task.ID, "input_asset_error", "input reference asset is not an image")
			return
		}
		req.InputImage = &protocol.ImageInput{
			MimeType: meta.MimeType,
			Base64:   base64.StdEncoding.EncodeToString(raw),
			FileName: meta.FileName,
		}
	}
	if strings.TrimSpace(req.LastFrameAssetID) != "" && s.assets != nil {
		raw, meta, assetErr := s.assets.ReadBytes(ctx, strings.TrimSpace(req.LastFrameAssetID))
		if assetErr != nil {
			s.failTask(ctx, task.ID, "input_asset_error", "failed to load last frame image: "+assetErr.Error())
			return
		}
		if !strings.HasPrefix(strings.ToLower(meta.MimeType), "image/") {
			s.failTask(ctx, task.ID, "input_asset_error", "last frame asset is not an image")
			return
		}
		req.LastFrameImage = &protocol.ImageInput{
			MimeType: meta.MimeType,
			Base64:   base64.StdEncoding.EncodeToString(raw),
			FileName: meta.FileName,
		}
	}
	if len(req.ReferenceAssetIDs) > 0 && s.assets != nil {
		for idx, refID := range req.ReferenceAssetIDs {
			if idx >= 12 {
				break
			}
			id := strings.TrimSpace(refID)
			if id == "" {
				continue
			}
			raw, meta, assetErr := s.assets.ReadBytes(ctx, id)
			if assetErr != nil {
				continue
			}
			item := protocol.ImageInput{
				MimeType: meta.MimeType,
				Base64:   base64.StdEncoding.EncodeToString(raw),
				FileName: meta.FileName,
			}
			mLower := strings.ToLower(meta.MimeType)
			switch {
			case strings.HasPrefix(mLower, "image/"):
				req.ReferenceImages = append(req.ReferenceImages, item)
				if req.InputImage == nil {
					cp := item
					req.InputImage = &cp
				}
			case strings.HasPrefix(mLower, "video/"):
				req.ReferenceVideos = append(req.ReferenceVideos, item)
			case strings.HasPrefix(mLower, "audio/"):
				req.ReferenceAudios = append(req.ReferenceAudios, item)
			}
		}
	}

	cfg, protoType, err := s.providers.ResolveChannelByProtocol(ctx, task.ProviderID, task.ChannelID, openai.ProtocolVideos)
	if err != nil {
		s.failTask(ctx, task.ID, "provider_error", err.Error())
		return
	}

	var submitRes *protocol.VideoSubmitResult
	if protoType == fal.ProtocolQueue {
		submitRes, err = s.fal.SubmitVideo(ctx, cfg, req)
	} else {
		submitRes, err = s.video.Submit(ctx, cfg, req)
	}
	if err != nil {
		var uncertain *protocol.UncertainSubmissionError
		if errors.As(err, &uncertain) {
			s.markUnknown(ctx, task.ID, "submit_uncertain", err.Error())
			return
		}
		var upErr *protocol.UpstreamError
		if errors.As(err, &upErr) {
			s.failTask(ctx, task.ID, upErr.Code, upErr.Message)
			return
		}
		s.failTask(ctx, task.ID, "submit_error", err.Error())
		return
	}

	updatedAt := time.Now().UTC().Format(time.RFC3339)
	_, _ = s.db.ExecContext(ctx, `
		UPDATE tasks
		SET status = ?, upstream_task_id = ?, progress = 5, error_code = '', error_message = '', updated_at = ?
		WHERE id = ?
	`, StatusPolling, submitRes.UpstreamTaskID, updatedAt, task.ID)
	s.broadcastByID(ctx, task.ID)
}

func (s *Scheduler) processPolling(ctx context.Context, task Task) {
	cfg, protoType, err := s.providers.ResolveChannelByProtocol(ctx, task.ProviderID, task.ChannelID, openai.ProtocolVideos)
	if err != nil {
		s.failTask(ctx, task.ID, "provider_error", err.Error())
		return
	}

	var statusRes *protocol.VideoStatusResult
	if protoType == fal.ProtocolQueue {
		statusRes, err = s.fal.PollVideo(ctx, cfg, task.UpstreamTaskID)
	} else {
		statusRes, err = s.video.Poll(ctx, cfg, task.UpstreamTaskID)
	}
	if err != nil {
		// Transient poll network failure keeps task in polling or logs error without losing upstream ID.
		return
	}

	now := time.Now().UTC().Format(time.RFC3339)
	switch statusRes.Status {
	case "queued", "running":
		progress := statusRes.Progress
		if progress < task.Progress {
			progress = task.Progress
		}
		if progress >= 100 {
			progress = 99
		}
		_, _ = s.db.ExecContext(ctx, `
			UPDATE tasks SET progress = ?, updated_at = ? WHERE id = ? AND status = ?
		`, progress, now, task.ID, StatusPolling)
		s.broadcastByID(ctx, task.ID)

	case "succeeded":
		if strings.TrimSpace(statusRes.OutputURL) == "" {
			s.failTask(ctx, task.ID, "missing_output", "upstream marked task succeeded without an output URL")
			return
		}
		dlHeaders := map[string]string{}
		if cfg.APIKey != "" && strings.HasPrefix(strings.ToLower(statusRes.OutputURL), strings.ToLower(strings.TrimRight(cfg.BaseURL, "/"))) {
			dlHeaders["Authorization"] = "Bearer " + cfg.APIKey
		}
		savedAsset, err := s.assets.SaveFromURLForProvider(ctx, statusRes.OutputURL, cfg.BaseURL, ".mp4", "generated", dlHeaders)
		if err != nil {
			s.failTask(ctx, task.ID, "asset_persist_error", "failed to download video asset: "+err.Error())
			return
		}

		_, _ = s.db.ExecContext(ctx, `
			UPDATE tasks
			SET status = ?, progress = 100, output_asset_id = ?, error_code = '', error_message = '', updated_at = ?
			WHERE id = ?
		`, StatusSucceeded, savedAsset.ID, now, task.ID)

		// Also record in node_runs so node history shows completed video runs.
		_, _ = s.db.ExecContext(ctx, `
			INSERT INTO node_runs (
				id, project_id, node_id, provider_id, channel_id, model_id, status,
				input_json, output_text, usage_json, error_message, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, 'succeeded', ?, ?, '{}', '', ?, ?)
		`, "run_"+uuid.NewString(), task.ProjectID, task.NodeID, task.ProviderID, task.ChannelID, task.ModelID, string(task.Request), savedAsset.ID, now, now)

		s.broadcastByID(ctx, task.ID)

	case "canceled":
		_, _ = s.db.ExecContext(ctx, `
			UPDATE tasks SET status = ?, updated_at = ? WHERE id = ?
		`, StatusCanceled, now, task.ID)
		s.broadcastByID(ctx, task.ID)

	case "failed":
		msg := statusRes.ErrorMessage
		if msg == "" {
			msg = "upstream video generation failed"
		}
		s.failTask(ctx, task.ID, "upstream_failed", msg)
	}
}

func (s *Scheduler) processCancel(ctx context.Context, task Task) {
	if task.UpstreamTaskID != "" {
		if cfg, protoType, err := s.providers.ResolveChannelByProtocol(ctx, task.ProviderID, task.ChannelID, openai.ProtocolVideos); err == nil {
			if protoType == fal.ProtocolQueue {
				_ = s.fal.CancelVideo(ctx, cfg, task.UpstreamTaskID)
			} else {
				_ = s.video.Cancel(ctx, cfg, task.UpstreamTaskID)
			}
		}
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, _ = s.db.ExecContext(ctx, `
		UPDATE tasks SET status = ?, updated_at = ? WHERE id = ?
	`, StatusCanceled, now, task.ID)
	s.broadcastByID(ctx, task.ID)
}

func (s *Scheduler) failTask(ctx context.Context, id, code, message string) {
	now := time.Now().UTC().Format(time.RFC3339)
	_, _ = s.db.ExecContext(ctx, `
		UPDATE tasks SET status = ?, error_code = ?, error_message = ?, updated_at = ?
		WHERE id = ?
	`, StatusFailed, code, message, now, id)
	s.broadcastByID(ctx, id)
}

func (s *Scheduler) markUnknown(ctx context.Context, id, code, message string) {
	now := time.Now().UTC().Format(time.RFC3339)
	_, _ = s.db.ExecContext(ctx, `
		UPDATE tasks SET status = ?, error_code = ?, error_message = ?, updated_at = ?
		WHERE id = ?
	`, StatusUnknown, code, message, now, id)
	s.broadcastByID(ctx, id)
}

func (s *Scheduler) broadcastByID(ctx context.Context, id string) {
	if t, err := s.Get(ctx, id); err == nil {
		s.hub.Publish(Event{Type: "task.updated", Task: t})
	}
}

// EnqueueVideo persists a new queued async video task and wakes the worker.
func (s *Scheduler) EnqueueVideo(ctx context.Context, in EnqueueVideoInput) (*Task, error) {
	if strings.TrimSpace(in.ProviderID) == "" || strings.TrimSpace(in.Model) == "" || strings.TrimSpace(in.Prompt) == "" {
		return nil, errors.New("providerId, model, and prompt are required")
	}

	refs := in.ReferenceAssetIDs
	if len(refs) > 12 {
		refs = refs[:12]
	}
	reqBytes, err := json.Marshal(protocol.VideoSubmitRequest{
		Model:             strings.TrimSpace(in.Model),
		Prompt:            strings.TrimSpace(in.Prompt),
		AspectRatio:       strings.TrimSpace(in.AspectRatio),
		DurationSec:       in.DurationSec,
		Resolution:        strings.TrimSpace(in.Resolution),
		FPS:               in.FPS,
		CameraMotion:      strings.TrimSpace(in.CameraMotion),
		InputImageAssetID: strings.TrimSpace(in.InputImageAssetID),
		LastFrameAssetID:  strings.TrimSpace(in.LastFrameAssetID),
		ReferenceAssetIDs: refs,
	})
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC().Format(time.RFC3339)
	id := "task_" + uuid.NewString()

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO tasks (
			id, project_id, node_id, provider_id, channel_id, model_id, kind, status,
			progress, upstream_task_id, output_asset_id, request_json, result_json,
			error_code, error_message, attempt, lease_owner, lease_expires_at,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, 'video', ?, 0, '', '', ?, '{}', '', '', 0, '', '', ?, ?)
	`, id, in.ProjectID, in.NodeID, in.ProviderID, in.ChannelID, strings.TrimSpace(in.Model), StatusQueued, string(reqBytes), now, now)
	if err != nil {
		return nil, fmt.Errorf("enqueue task: %w", err)
	}

	task, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	s.hub.Publish(Event{Type: "task.updated", Task: task})
	s.wake()
	return task, nil
}

// Get fetches a single task by ID.
func (s *Scheduler) Get(ctx context.Context, id string) (*Task, error) {
	var t Task
	var reqStr string
	err := s.db.QueryRowContext(ctx, `
		SELECT id, project_id, node_id, provider_id, channel_id, model_id, kind, status,
		       progress, upstream_task_id, output_asset_id, request_json,
		       error_code, error_message, attempt, created_at, updated_at
		FROM tasks WHERE id = ?
	`, id).Scan(
		&t.ID, &t.ProjectID, &t.NodeID, &t.ProviderID, &t.ChannelID, &t.ModelID, &t.Kind, &t.Status,
		&t.Progress, &t.UpstreamTaskID, &t.OutputAssetID, &reqStr,
		&t.ErrorCode, &t.ErrorMessage, &t.Attempt, &t.CreatedAt, &t.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	t.Request = json.RawMessage(reqStr)
	if t.OutputAssetID != "" {
		t.OutputAssetURL = "/api/v1/assets/" + t.OutputAssetID + "/content"
	}
	return &t, nil
}

// List returns recent tasks (optionally filtered by projectID).
func (s *Scheduler) List(ctx context.Context, projectID string, limit int) ([]Task, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var rows *sql.Rows
	var err error
	if strings.TrimSpace(projectID) != "" {
		rows, err = s.db.QueryContext(ctx, `
			SELECT id, project_id, node_id, provider_id, channel_id, model_id, kind, status,
			       progress, upstream_task_id, output_asset_id, request_json,
			       error_code, error_message, attempt, created_at, updated_at
			FROM tasks WHERE project_id = ?
			ORDER BY created_at DESC LIMIT ?
		`, projectID, limit)
	} else {
		rows, err = s.db.QueryContext(ctx, `
			SELECT id, project_id, node_id, provider_id, channel_id, model_id, kind, status,
			       progress, upstream_task_id, output_asset_id, request_json,
			       error_code, error_message, attempt, created_at, updated_at
			FROM tasks
			ORDER BY created_at DESC LIMIT ?
		`, limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanTasks(rows)
}

func (s *Scheduler) listByStatus(ctx context.Context, status string, limit int) ([]Task, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, project_id, node_id, provider_id, channel_id, model_id, kind, status,
		       progress, upstream_task_id, output_asset_id, request_json,
		       error_code, error_message, attempt, created_at, updated_at
		FROM tasks WHERE status = ?
		ORDER BY updated_at ASC LIMIT ?
	`, status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTasks(rows)
}

func scanTasks(rows *sql.Rows) ([]Task, error) {
	items := make([]Task, 0)
	for rows.Next() {
		var t Task
		var reqStr string
		if err := rows.Scan(
			&t.ID, &t.ProjectID, &t.NodeID, &t.ProviderID, &t.ChannelID, &t.ModelID, &t.Kind, &t.Status,
			&t.Progress, &t.UpstreamTaskID, &t.OutputAssetID, &reqStr,
			&t.ErrorCode, &t.ErrorMessage, &t.Attempt, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, err
		}
		t.Request = json.RawMessage(reqStr)
		if t.OutputAssetID != "" {
			t.OutputAssetURL = "/api/v1/assets/" + t.OutputAssetID + "/content"
		}
		items = append(items, t)
	}
	return items, rows.Err()
}

// Cancel cancels a queued task immediately or requests cancellation for a polling task.
func (s *Scheduler) Cancel(ctx context.Context, id string) (*Task, error) {
	task, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)

	switch task.Status {
	case StatusQueued, StatusUnknown:
		_, _ = s.db.ExecContext(ctx, `UPDATE tasks SET status = ?, updated_at = ? WHERE id = ?`, StatusCanceled, now, id)
	case StatusPolling, StatusSubmitting:
		_, _ = s.db.ExecContext(ctx, `UPDATE tasks SET status = ?, updated_at = ? WHERE id = ?`, StatusCancelRequested, now, id)
		s.wake()
	}

	updated, err := s.Get(ctx, id)
	if err == nil {
		s.hub.Publish(Event{Type: "task.updated", Task: updated})
	}
	return updated, err
}

// Retry safely retries a failed/canceled task, recovers polling for an unknown task with upstream ID,
// or requires explicit force=true when resubmitting an unknown task without an upstream ID.
func (s *Scheduler) Retry(ctx context.Context, id string, force bool) (*Task, error) {
	task, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Format(time.RFC3339)

	switch task.Status {
	case StatusFailed, StatusCanceled:
		_, err = s.db.ExecContext(ctx, `
			UPDATE tasks SET status = ?, progress = 0, error_code = '', error_message = '', updated_at = ?
			WHERE id = ?
		`, StatusQueued, now, id)
	case StatusUnknown:
		if task.UpstreamTaskID != "" {
			// Safe recovery: resume polling instead of double-submitting.
			_, err = s.db.ExecContext(ctx, `
				UPDATE tasks SET status = ?, error_code = '', error_message = '', updated_at = ?
				WHERE id = ?
			`, StatusPolling, now, id)
		} else if !force {
			return nil, ErrForceRetryRequired
		} else {
			_, err = s.db.ExecContext(ctx, `
				UPDATE tasks SET status = ?, progress = 0, error_code = '', error_message = '', updated_at = ?
				WHERE id = ?
			`, StatusQueued, now, id)
		}
	default:
		return nil, ErrCannotRetry
	}

	if err != nil {
		return nil, err
	}
	s.wake()
	updated, err := s.Get(ctx, id)
	if err == nil {
		s.hub.Publish(Event{Type: "task.updated", Task: updated})
	}
	return updated, err
}
