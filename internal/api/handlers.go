package api

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/imagegen"
	"github.com/apizeno/Canvloom/internal/model"
	motionagent "github.com/apizeno/Canvloom/internal/motion/agent"
	motionblender "github.com/apizeno/Canvloom/internal/motion/blender"
	"github.com/apizeno/Canvloom/internal/motion/knowledge"
	"github.com/apizeno/Canvloom/internal/project"
	"github.com/apizeno/Canvloom/internal/protocol"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/anthropic"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/fal"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/gemini"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/openai"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/apizeno/Canvloom/internal/router"
	"github.com/apizeno/Canvloom/internal/scheduler"
	"github.com/apizeno/Canvloom/internal/subject"
	"github.com/apizeno/Canvloom/internal/usage"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handlers struct {
	db               *sql.DB
	projects         *project.Service
	providers        *provider.Service
	models           *model.Service
	routing          *router.Engine
	usage            *usage.Service
	assets           *asset.Service
	subjects         *subject.Service
	scheduler        *scheduler.Scheduler
	knowledge        *knowledge.Store
	knowledgeSyncMu  sync.Mutex
	knowledgeSyncGen atomic.Uint64
	aiParamMu        sync.Mutex
	aiParamInFlight  map[string]bool
	qualityRuns      *motionagent.QualityRunStore
	blenderWorker    *motionblender.Worker
	chat             *openai.ChatAdapter
	responses        *openai.ResponsesAdapter
	anthropic        *anthropic.MessagesAdapter
	gemini           *gemini.GenerateAdapter
	fal              *fal.QueueAdapter
	images           *openai.ImageAdapter
	imageGen         *imagegen.Service
	audio            *openai.AudioAdapter
}

func NewHandlers(
	db *sql.DB,
	projects *project.Service,
	providers *provider.Service,
	models *model.Service,
	routing *router.Engine,
	usageSvc *usage.Service,
	assets *asset.Service,
	subjects *subject.Service,
	sched *scheduler.Scheduler,
	knowledgeStore *knowledge.Store,
) *Handlers {
	falAdapter := fal.NewQueueAdapter(nil)
	imgAdapter := openai.NewImageAdapter(nil)
	return &Handlers{
		db:              db,
		projects:        projects,
		providers:       providers,
		models:          models,
		routing:         routing,
		usage:           usageSvc,
		assets:          assets,
		subjects:        subjects,
		scheduler:       sched,
		knowledge:       knowledgeStore,
		aiParamInFlight: map[string]bool{},
		qualityRuns:     motionagent.NewQualityRunStore(0, 0),
		blenderWorker:   motionblender.NewWorker(),
		chat:            openai.NewChatAdapter(nil),
		responses:       openai.NewResponsesAdapter(nil),
		anthropic:       anthropic.NewMessagesAdapter(nil),
		gemini:          gemini.NewGenerateAdapter(nil),
		fal:             falAdapter,
		images:          imgAdapter,
		imageGen:        imagegen.NewService(routing, imgAdapter, falAdapter, assets, usageSvc),
		audio:           openai.NewAudioAdapter(nil),
	}
}

// --- Projects ---

func (h *Handlers) ListProjects(c *gin.Context) {
	items, err := h.projects.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"projects": items})
}

func (h *Handlers) CreateProject(c *gin.Context) {
	var body struct {
		Name        string          `json:"name"`
		Description string          `json:"description"`
		Canvas      json.RawMessage `json:"canvas"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	item, err := h.projects.Create(c.Request.Context(), body.Name, body.Description, body.Canvas)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handlers) GetProject(c *gin.Context) {
	item, err := h.projects.Get(c.Request.Context(), c.Param("id"))
	if errors.Is(err, project.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handlers) UpdateProject(c *gin.Context) {
	var body struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	item, err := h.projects.Rename(c.Request.Context(), c.Param("id"), body.Name, body.Description)
	if errors.Is(err, project.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handlers) SaveCanvas(c *gin.Context) {
	var body struct {
		CanvasVersion int             `json:"canvasVersion"`
		Canvas        json.RawMessage `json:"canvas"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	item, err := h.projects.SaveCanvas(c.Request.Context(), c.Param("id"), body.CanvasVersion, body.Canvas)
	if errors.Is(err, project.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	if errors.Is(err, project.ErrVersionConflict) {
		c.JSON(http.StatusConflict, gin.H{"error": "canvas version conflict"})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handlers) DeleteProject(c *gin.Context) {
	err := h.projects.Delete(c.Request.Context(), c.Param("id"))
	if errors.Is(err, project.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handlers) ExportProject(c *gin.Context) {
	proj, err := h.projects.Get(c.Request.Context(), c.Param("id"))
	if errors.Is(err, project.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	safeName := strings.NewReplacer("/", "_", "\\", "_", " ", "_").Replace(proj.Name)
	if safeName == "" {
		safeName = "canvloom_project"
	}
	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="%s.canvloom.zip"`, safeName))
	if err := h.projects.ExportZip(c.Request.Context(), proj.ID, h.assets, c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
}

func (h *Handlers) ImportProject(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file form field is required"})
		return
	}
	f, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to open uploaded archive"})
		return
	}
	defer f.Close()

	raw, err := io.ReadAll(io.LimitReader(f, project.MaxImportZipBytes+1))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	imported, err := h.projects.ImportZip(c.Request.Context(), raw, h.assets)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, imported)
}

// --- Providers ---

func (h *Handlers) ListProviders(c *gin.Context) {
	items, err := h.providers.List(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"providers": items})
}

func (h *Handlers) CreateProvider(c *gin.Context) {
	var in provider.ProviderInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	item, err := h.providers.Create(c.Request.Context(), in)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handlers) UpdateProvider(c *gin.Context) {
	var in provider.ProviderInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	item, err := h.providers.Update(c.Request.Context(), c.Param("id"), in)
	if errors.Is(err, provider.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "provider not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handlers) DeleteProvider(c *gin.Context) {
	err := h.providers.Delete(c.Request.Context(), c.Param("id"))
	if errors.Is(err, provider.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "provider not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handlers) TestProviderChannel(c *gin.Context) {
	cfg, protoType, err := h.providers.ResolveChannelConfig(c.Request.Context(), c.Param("id"), c.Param("channelId"))
	if errors.Is(err, provider.ErrNotFound) || errors.Is(err, provider.ErrChannelNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.testByProtocol(c, cfg, protoType)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}

func (h *Handlers) ListProviderModels(c *gin.Context) {
	channelID := strings.TrimSpace(c.Query("channelId"))
	cfg, protoType, err := h.providers.ResolveChannelConfig(c.Request.Context(), c.Param("id"), channelID)
	if errors.Is(err, provider.ErrNotFound) || errors.Is(err, provider.ErrChannelNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := h.testByProtocol(c, cfg, protoType)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !res.OK {
		c.JSON(http.StatusBadGateway, gin.H{"error": res.Message, "finalUrl": res.FinalURL})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"models":    res.Models,
		"finalUrl":  res.FinalURL,
		"latencyMs": res.LatencyMs,
	})
}

func (h *Handlers) testByProtocol(c *gin.Context, cfg protocol.ChannelConfig, protoType string) (*protocol.TestResult, error) {
	switch protoType {
	case anthropic.ProtocolMessages:
		return h.anthropic.TestConnection(c.Request.Context(), cfg)
	case gemini.ProtocolGenerate:
		return h.gemini.TestConnection(c.Request.Context(), cfg)
	case fal.ProtocolQueue:
		return h.fal.TestConnection(c.Request.Context(), cfg)
	default:
		return h.chat.TestConnection(c.Request.Context(), cfg)
	}
}

// --- Node Runs & SSE Text Streaming ---

type NodeRun struct {
	ID           string          `json:"id"`
	ProjectID    string          `json:"projectId"`
	NodeID       string          `json:"nodeId"`
	ProviderID   string          `json:"providerId"`
	ChannelID    string          `json:"channelId"`
	ModelID      string          `json:"modelId"`
	Status       string          `json:"status"`
	Input        json.RawMessage `json:"input"`
	OutputText   string          `json:"outputText"`
	Usage        json.RawMessage `json:"usage"`
	ErrorMessage string          `json:"errorMessage"`
	CreatedAt    string          `json:"createdAt"`
	UpdatedAt    string          `json:"updatedAt"`
}

func (h *Handlers) ListNodeRuns(c *gin.Context) {
	rows, err := h.db.QueryContext(c.Request.Context(), `
		SELECT id, project_id, node_id, provider_id, channel_id, model_id, status,
		       input_json, output_text, usage_json, error_message, created_at, updated_at
		FROM node_runs
		WHERE project_id = ? AND node_id = ?
		ORDER BY created_at DESC
		LIMIT 20
	`, c.Param("id"), c.Param("nodeId"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	runs := make([]NodeRun, 0)
	for rows.Next() {
		var r NodeRun
		var inputStr, usageStr string
		if err := rows.Scan(
			&r.ID, &r.ProjectID, &r.NodeID, &r.ProviderID, &r.ChannelID, &r.ModelID, &r.Status,
			&inputStr, &r.OutputText, &usageStr, &r.ErrorMessage, &r.CreatedAt, &r.UpdatedAt,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		r.Input = json.RawMessage(inputStr)
		r.Usage = json.RawMessage(usageStr)
		runs = append(runs, r)
	}
	c.JSON(http.StatusOK, gin.H{"runs": runs})
}

// resolveImageInputs loads up to 4 local image assets by ID and encodes them for multimodal adapters.
func (h *Handlers) resolveImageInputs(ctx context.Context, assetIDs []string) ([]protocol.ImageInput, error) {
	if len(assetIDs) == 0 {
		return nil, nil
	}
	seen := make(map[string]struct{}, len(assetIDs))
	out := make([]protocol.ImageInput, 0, len(assetIDs))
	for _, rawID := range assetIDs {
		id := strings.TrimSpace(rawID)
		if id == "" {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		if len(out) >= 4 {
			break
		}
		data, meta, err := h.assets.ReadBytes(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("load input asset %s: %w", id, err)
		}
		if !strings.HasPrefix(strings.ToLower(meta.MimeType), "image/") {
			continue
		}
		out = append(out, protocol.ImageInput{
			MimeType: meta.MimeType,
			Base64:   base64.StdEncoding.EncodeToString(data),
			FileName: meta.FileName,
		})
	}
	return out, nil
}

func (h *Handlers) StreamTextNode(c *gin.Context) {
	projectID := c.Param("id")
	nodeID := c.Param("nodeId")

	var body struct {
		RouteMode     string   `json:"routeMode"`
		ProviderID    string   `json:"providerId"`
		ChannelID     string   `json:"channelId"`
		Model         string   `json:"model"`
		SystemPrompt  string   `json:"systemPrompt"`
		Prompt        string   `json:"prompt"`
		InputAssetIDs []string `json:"inputAssetIds"`
		Temperature   *float64 `json:"temperature"`
		MaxTokens     *int     `json:"maxTokens"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if strings.TrimSpace(body.Prompt) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "prompt is required"})
		return
	}

	inputImages, err := h.resolveImageInputs(c.Request.Context(), body.InputAssetIDs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	decision, err := h.routing.Resolve(c.Request.Context(), router.Request{
		Modality:   "text",
		RouteMode:  body.RouteMode,
		ProviderID: body.ProviderID,
		ChannelID:  body.ChannelID,
		ModelID:    body.Model,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	runID := "run_" + uuid.NewString()
	now := time.Now().UTC().Format(time.RFC3339)
	start := time.Now()
	inputJSON, _ := json.Marshal(map[string]any{
		"systemPrompt": body.SystemPrompt,
		"prompt":       body.Prompt,
		"temperature":  body.Temperature,
		"maxTokens":    body.MaxTokens,
		"routeMode":    decision.RouteMode,
	})

	if _, err := h.db.ExecContext(c.Request.Context(), `
		INSERT INTO node_runs (
			id, project_id, node_id, provider_id, channel_id, model_id, status,
			input_json, output_text, usage_json, error_message, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, 'running', ?, '', '{}', '', ?, ?)
	`, runID, projectID, nodeID, decision.ProviderID, decision.ChannelID, decision.ProviderModelID, string(inputJSON), now, now); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create run record"})
		return
	}

	messages := make([]protocol.ChatMessage, 0, 2)
	if strings.TrimSpace(body.SystemPrompt) != "" {
		messages = append(messages, protocol.ChatMessage{Role: "system", Content: body.SystemPrompt})
	}
	messages = append(messages, protocol.ChatMessage{Role: "user", Content: body.Prompt, Images: inputImages})

	// Set SSE headers.
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)

	flusher, _ := c.Writer.(http.Flusher)
	writeSSE := func(event string, payload any) {
		b, _ := json.Marshal(payload)
		fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", event, string(b))
		if flusher != nil {
			flusher.Flush()
		}
	}

	writeSSE("start", gin.H{"runId": runID, "model": decision.ProviderModelID, "routeMode": decision.RouteMode, "protocol": decision.ProtocolType})

	chatReq := protocol.ChatRequest{
		Model:       decision.ProviderModelID,
		Messages:    messages,
		Temperature: body.Temperature,
		MaxTokens:   body.MaxTokens,
	}
	deltaFn := func(delta string) error {
		writeSSE("delta", gin.H{"runId": runID, "delta": delta})
		return nil
	}

	var res *protocol.ChatResult
	switch decision.ProtocolType {
	case openai.ProtocolResponses:
		res, err = h.responses.StreamChat(c.Request.Context(), decision.ChannelConfig, chatReq, deltaFn)
	case anthropic.ProtocolMessages:
		res, err = h.anthropic.StreamChat(c.Request.Context(), decision.ChannelConfig, chatReq, deltaFn)
	case gemini.ProtocolGenerate:
		res, err = h.gemini.StreamChat(c.Request.Context(), decision.ChannelConfig, chatReq, deltaFn)
	default:
		res, err = h.chat.StreamChat(c.Request.Context(), decision.ChannelConfig, chatReq, deltaFn)
	}

	durationMs := time.Since(start).Milliseconds()
	finishedAt := time.Now().UTC().Format(time.RFC3339)
	if err != nil {
		_, _ = h.db.Exec(`
			UPDATE node_runs SET status = 'failed', error_message = ?, updated_at = ? WHERE id = ?
		`, err.Error(), finishedAt, runID)
		h.usage.Log(c.Request.Context(), usage.Input{
			ProjectID:  projectID,
			NodeID:     nodeID,
			ProviderID: decision.ProviderID,
			ChannelID:  decision.ChannelID,
			ModelID:    decision.ProviderModelID,
			Modality:   "text",
			RouteMode:  decision.RouteMode,
			Status:     "failed",
			DurationMs: durationMs,
		})
		writeSSE("error", gin.H{"runId": runID, "error": err.Error()})
		return
	}

	usageBytes := []byte("{}")
	var pt, ct, tt int
	if res.Usage != nil {
		usageBytes, _ = json.Marshal(res.Usage)
		pt = res.Usage.PromptTokens
		ct = res.Usage.CompletionTokens
		tt = res.Usage.TotalTokens
	}
	_, _ = h.db.Exec(`
		UPDATE node_runs SET status = 'succeeded', output_text = ?, usage_json = ?, updated_at = ? WHERE id = ?
	`, res.Text, string(usageBytes), finishedAt, runID)
	h.usage.Log(c.Request.Context(), usage.Input{
		ProjectID:        projectID,
		NodeID:           nodeID,
		ProviderID:       decision.ProviderID,
		ChannelID:        decision.ChannelID,
		ModelID:          decision.ProviderModelID,
		Modality:         "text",
		RouteMode:        decision.RouteMode,
		Status:           "succeeded",
		DurationMs:       durationMs,
		PromptTokens:     pt,
		CompletionTokens: ct,
		TotalTokens:      tt,
	})

	writeSSE("done", gin.H{
		"runId":        runID,
		"text":         res.Text,
		"model":        res.Model,
		"finishReason": res.FinishReason,
		"usage":        res.Usage,
	})
}

// --- Assets ---

func (h *Handlers) UploadAsset(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file form field is required"})
		return
	}
	f, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to open uploaded file"})
		return
	}
	defer f.Close()

	mimeType := fileHeader.Header.Get("Content-Type")
	// Atomically persist user upload with explicit private-use license boundary (distinct from
	// unknown licenses and public redistribution). Never swallows governance errors and never
	// launders pre-existing restricted SHA-256 assets.
	a, err := h.assets.SaveFromReaderWithGovernance(c.Request.Context(), f, fileHeader.Filename, mimeType, "upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload,
		UsageClass: asset.UsageProductionAsset,
		License:    "user_private_use",
		Verified:   true,
	})
	if errors.Is(err, asset.ErrFileTooLarge) {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": err.Error()})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, a)
}

// ImportAsset imports a reference image from an HTTPS URL (SSRF-guarded) or a Base64 / data URI string.
func (h *Handlers) ImportAsset(c *gin.Context) {
	var body struct {
		Source   string `json:"source"`
		FileName string `json:"fileName"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	raw := strings.TrimSpace(body.Source)
	if raw == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "source (https URL or base64 image) is required"})
		return
	}

	lower := strings.ToLower(raw)
	if strings.HasPrefix(lower, "https://") || strings.HasPrefix(lower, "http://") {
		if err := protocol.ValidateOutboundURL(raw, false); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		client := protocol.NewSafeAssetHTTPClient(false, 30*time.Second)

		req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, raw, nil)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid URL: " + err.Error()})
			return
		}
		req.Header.Set("Accept", "image/*,*/*;q=0.8")
		resp, err := client.Do(req)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "failed to fetch image URL: " + err.Error()})
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			c.JSON(http.StatusBadGateway, gin.H{"error": fmt.Sprintf("image URL returned HTTP %d", resp.StatusCode)})
			return
		}

		data, err := io.ReadAll(io.LimitReader(resp.Body, asset.MaxAssetBytes+1))
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": "failed to read image body: " + err.Error()})
			return
		}
		if int64(len(data)) > asset.MaxAssetBytes {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": asset.ErrFileTooLarge.Error()})
			return
		}
		if len(data) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "remote URL returned empty body"})
			return
		}

		mimeType := strings.TrimSpace(strings.Split(resp.Header.Get("Content-Type"), ";")[0])
		detected := http.DetectContentType(data)
		if !strings.HasPrefix(strings.ToLower(mimeType), "image/") {
			mimeType = detected
		}
		if !strings.HasPrefix(strings.ToLower(mimeType), "image/") {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("URL did not return an image (got %s)", mimeType)})
			return
		}

		fileName := strings.TrimSpace(body.FileName)
		if fileName == "" {
			if u, uErr := url.Parse(raw); uErr == nil {
				base := path.Base(u.Path)
				if base != "" && base != "/" && base != "." {
					fileName = base
				}
			}
		}
		if fileName == "" {
			fileName = "reference.png"
		}

		saved, err := h.assets.SaveFromBytes(c.Request.Context(), data, fileName, mimeType, "import_url")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, saved)
		return
	}

	// Base64 or Data URI import
	var mimeType string
	b64Payload := raw
	if strings.HasPrefix(lower, "data:") {
		comma := strings.IndexByte(raw, ',')
		if comma < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid data URI format"})
			return
		}
		meta := raw[5:comma]
		if !strings.Contains(strings.ToLower(meta), ";base64") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "data URI must be base64-encoded"})
			return
		}
		mimeType = strings.TrimSpace(strings.Split(meta, ";")[0])
		b64Payload = raw[comma+1:]
	}

	// Strip whitespace/newlines from pasted base64 strings.
	b64Payload = strings.Map(func(r rune) rune {
		if r == ' ' || r == '\n' || r == '\r' || r == '\t' {
			return -1
		}
		return r
	}, b64Payload)

	decoded, err := base64.StdEncoding.DecodeString(b64Payload)
	if err != nil {
		decoded, err = base64.RawStdEncoding.DecodeString(b64Payload)
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid base64 image data"})
		return
	}
	if len(decoded) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "empty base64 image"})
		return
	}
	if int64(len(decoded)) > asset.MaxAssetBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": asset.ErrFileTooLarge.Error()})
		return
	}

	detected := http.DetectContentType(decoded)
	if !strings.HasPrefix(strings.ToLower(mimeType), "image/") {
		mimeType = detected
	}
	if !strings.HasPrefix(strings.ToLower(mimeType), "image/") {
		c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("decoded data is not a supported image (got %s)", mimeType)})
		return
	}

	fileName := strings.TrimSpace(body.FileName)
	if fileName == "" {
		fileName = "reference.png"
	}
	saved, err := h.assets.SaveFromBytes(c.Request.Context(), decoded, fileName, mimeType, "import_base64")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, saved)
}

func (h *Handlers) ListAssets(c *gin.Context) {
	items, err := h.assets.List(c.Request.Context(), 100)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"assets": items})
}

func (h *Handlers) GetAssetContent(c *gin.Context) {
	a, err := h.assets.Get(c.Request.Context(), c.Param("id"))
	if errors.Is(err, asset.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "asset not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	path, err := h.assets.FilePath(a)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Type", a.MimeType)
	c.Header("Cache-Control", "public, max-age=31536000, immutable")
	lowerMime := strings.ToLower(strings.TrimSpace(strings.Split(a.MimeType, ";")[0]))
	if lowerMime == "image/svg+xml" || lowerMime == "text/html" || lowerMime == "application/xhtml+xml" || strings.Contains(lowerMime, "javascript") || strings.Contains(lowerMime, "xml") {
		c.Header("Content-Security-Policy", "default-src 'none'; sandbox")
		c.Header("Content-Disposition", "attachment")
	}
	c.File(path)
}

func (h *Handlers) DeleteAsset(c *gin.Context) {
	err := h.assets.Delete(c.Request.Context(), c.Param("id"))
	if errors.Is(err, asset.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "asset not found"})
		return
	}
	if errors.Is(err, asset.ErrAssetInUse) {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error(), "code": "asset_in_use"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// --- Image & Audio Node Execution ---

func (h *Handlers) RunImageNode(c *gin.Context) {
	projectID := c.Param("id")
	nodeID := c.Param("nodeId")

	var body struct {
		RouteMode     string   `json:"routeMode"`
		ProviderID    string   `json:"providerId"`
		ChannelID     string   `json:"channelId"`
		Model         string   `json:"model"`
		Prompt        string   `json:"prompt"`
		Size          string   `json:"size"`
		Quality       string   `json:"quality"`
		Count         int      `json:"count"`
		Background    string   `json:"background"`
		InputAssetIDs []string `json:"inputAssetIds"`
		MaskAssetID   string   `json:"maskAssetId"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if strings.TrimSpace(body.Prompt) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "prompt is required"})
		return
	}

	inputImages, err := h.resolveImageInputs(c.Request.Context(), body.InputAssetIDs)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var maskImage *protocol.ImageInput
	if strings.TrimSpace(body.MaskAssetID) != "" {
		masks, maskErr := h.resolveImageInputs(c.Request.Context(), []string{body.MaskAssetID})
		if maskErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": maskErr.Error()})
			return
		}
		if len(masks) > 0 {
			maskImage = &masks[0]
		}
	}

	runID := "run_" + uuid.NewString()
	now := time.Now().UTC().Format(time.RFC3339)
	inputJSON, _ := json.Marshal(map[string]any{
		"prompt":    body.Prompt,
		"size":      body.Size,
		"quality":   body.Quality,
		"routeMode": body.RouteMode,
	})

	genOut, genErr := h.imageGen.Generate(c.Request.Context(), imagegen.GenerateInput{
		ProjectID:   projectID,
		NodeID:      nodeID,
		OwnerType:   "project_node",
		OwnerID:     projectID,
		UsageClass:  asset.UsageProductionAsset,
		Source:      "generated",
		RouteMode:   body.RouteMode,
		ProviderID:  body.ProviderID,
		ChannelID:   body.ChannelID,
		Model:       body.Model,
		Prompt:      body.Prompt,
		Size:        body.Size,
		Quality:     body.Quality,
		Count:       body.Count,
		Background:  body.Background,
		InputImages: inputImages,
		MaskImage:   maskImage,
	})
	finishedAt := time.Now().UTC().Format(time.RFC3339)
	if genErr != nil {
		if genOut == nil || genOut.Decision == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": genErr.Error()})
			return
		}
		_, _ = h.db.ExecContext(c.Request.Context(), `
			INSERT INTO node_runs (
				id, project_id, node_id, provider_id, channel_id, model_id, status,
				input_json, output_text, usage_json, error_message, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, ?, 'failed', ?, '', '{}', ?, ?, ?)
		`, runID, projectID, nodeID, genOut.Decision.ProviderID, genOut.Decision.ChannelID, genOut.Decision.ProviderModelID, string(inputJSON), genErr.Error(), now, finishedAt)
		statusCode := http.StatusBadGateway
		if genOut.LedgerStatus == "rejected_by_gate" {
			statusCode = http.StatusInternalServerError
		}
		c.JSON(statusCode, gin.H{"runId": runID, "error": genErr.Error(), "ledgerStatus": genOut.LedgerStatus})
		return
	}

	usageJSON, _ := json.Marshal(genOut.Usage)
	_, _ = h.db.ExecContext(c.Request.Context(), `
		INSERT INTO node_runs (
			id, project_id, node_id, provider_id, channel_id, model_id, status,
			input_json, output_text, usage_json, error_message, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, 'succeeded', ?, ?, ?, '', ?, ?)
	`, runID, projectID, nodeID, genOut.Decision.ProviderID, genOut.Decision.ChannelID, genOut.Decision.ProviderModelID, string(inputJSON), genOut.Asset.ID, string(usageJSON), now, finishedAt)

	c.JSON(http.StatusOK, gin.H{
		"runId":         runID,
		"asset":         genOut.Asset,
		"assets":        genOut.Assets,
		"revisedPrompt": genOut.RevisedPrompt,
		"model":         genOut.ModelRequested,
		"modelReturned": genOut.ModelReturned,
		"usage":         genOut.Usage,
		"ledgerStatus":  genOut.LedgerStatus,
	})
}

func (h *Handlers) RunAudioNode(c *gin.Context) {
	projectID := c.Param("id")
	nodeID := c.Param("nodeId")

	var body struct {
		RouteMode      string   `json:"routeMode"`
		ProviderID     string   `json:"providerId"`
		ChannelID      string   `json:"channelId"`
		Model          string   `json:"model"`
		Input          string   `json:"input"`
		Voice          string   `json:"voice"`
		ResponseFormat string   `json:"responseFormat"`
		Speed          *float64 `json:"speed"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if strings.TrimSpace(body.Input) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "input is required"})
		return
	}

	decision, err := h.routing.Resolve(c.Request.Context(), router.Request{
		Modality:   "audio",
		RouteMode:  body.RouteMode,
		ProviderID: body.ProviderID,
		ChannelID:  body.ChannelID,
		ModelID:    body.Model,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	runID := "run_" + uuid.NewString()
	now := time.Now().UTC().Format(time.RFC3339)
	start := time.Now()
	inputJSON, _ := json.Marshal(map[string]any{
		"input":          body.Input,
		"voice":          body.Voice,
		"responseFormat": body.ResponseFormat,
		"routeMode":      decision.RouteMode,
	})
	_, _ = h.db.ExecContext(c.Request.Context(), `
		INSERT INTO node_runs (
			id, project_id, node_id, provider_id, channel_id, model_id, status,
			input_json, output_text, usage_json, error_message, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, 'running', ?, '', '{}', '', ?, ?)
	`, runID, projectID, nodeID, decision.ProviderID, decision.ChannelID, decision.ProviderModelID, string(inputJSON), now, now)

	audioRes, err := h.audio.Speech(c.Request.Context(), decision.ChannelConfig, protocol.AudioSpeechRequest{
		Model:          decision.ProviderModelID,
		Input:          body.Input,
		Voice:          body.Voice,
		ResponseFormat: body.ResponseFormat,
		Speed:          body.Speed,
	})
	durationMs := time.Since(start).Milliseconds()
	finishedAt := time.Now().UTC().Format(time.RFC3339)
	if err != nil {
		_, _ = h.db.Exec(`UPDATE node_runs SET status = 'failed', error_message = ?, updated_at = ? WHERE id = ?`, err.Error(), finishedAt, runID)
		h.usage.Log(c.Request.Context(), usage.Input{
			ProjectID: projectID, NodeID: nodeID, ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
			ModelID: decision.ProviderModelID, Modality: "audio", RouteMode: decision.RouteMode, Status: "failed", DurationMs: durationMs,
		})
		c.JSON(http.StatusBadGateway, gin.H{"runId": runID, "error": err.Error()})
		return
	}

	savedAsset, err := h.assets.SaveFromBytes(c.Request.Context(), audioRes.Bytes, "speech"+audioRes.Ext, audioRes.MimeType, "generated")
	if err != nil {
		_, _ = h.db.Exec(`UPDATE node_runs SET status = 'failed', error_message = ?, updated_at = ? WHERE id = ?`, err.Error(), finishedAt, runID)
		c.JSON(http.StatusInternalServerError, gin.H{"runId": runID, "error": "failed to persist generated audio: " + err.Error()})
		return
	}

	_, _ = h.db.Exec(`UPDATE node_runs SET status = 'succeeded', output_text = ?, updated_at = ? WHERE id = ?`, savedAsset.ID, finishedAt, runID)
	h.usage.Log(c.Request.Context(), usage.Input{
		ProjectID: projectID, NodeID: nodeID, ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
		ModelID: decision.ProviderModelID, Modality: "audio", RouteMode: decision.RouteMode, Status: "succeeded", DurationMs: durationMs,
	})
	c.JSON(http.StatusOK, gin.H{
		"runId": runID,
		"asset": savedAsset,
		"model": decision.ProviderModelID,
	})
}

// --- Persistent Async Video & Task Management ---

func (h *Handlers) SubmitVideoNode(c *gin.Context) {
	var body struct {
		RouteMode         string   `json:"routeMode"`
		ProviderID        string   `json:"providerId"`
		ChannelID         string   `json:"channelId"`
		Model             string   `json:"model"`
		Prompt            string   `json:"prompt"`
		AspectRatio       string   `json:"aspectRatio"`
		DurationSec       int      `json:"durationSec"`
		Resolution        string   `json:"resolution"`
		FPS               int      `json:"fps"`
		CameraMotion      string   `json:"cameraMotion"`
		InputAssetID      string   `json:"inputAssetId"`
		LastFrameAssetID  string   `json:"lastFrameAssetId"`
		ReferenceAssetIDs []string `json:"referenceAssetIds"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	decision, err := h.routing.Resolve(c.Request.Context(), router.Request{
		Modality:   "video",
		RouteMode:  body.RouteMode,
		ProviderID: body.ProviderID,
		ChannelID:  body.ChannelID,
		ModelID:    body.Model,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task, err := h.scheduler.EnqueueVideo(c.Request.Context(), scheduler.EnqueueVideoInput{
		ProjectID:         c.Param("id"),
		NodeID:            c.Param("nodeId"),
		ProviderID:        decision.ProviderID,
		ChannelID:         decision.ChannelID,
		Model:             decision.ProviderModelID,
		Prompt:            body.Prompt,
		AspectRatio:       body.AspectRatio,
		DurationSec:       body.DurationSec,
		Resolution:        body.Resolution,
		FPS:               body.FPS,
		CameraMotion:      body.CameraMotion,
		InputImageAssetID: body.InputAssetID,
		LastFrameAssetID:  body.LastFrameAssetID,
		ReferenceAssetIDs: body.ReferenceAssetIDs,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.usage.Log(c.Request.Context(), usage.Input{
		ProjectID:  c.Param("id"),
		NodeID:     c.Param("nodeId"),
		ProviderID: decision.ProviderID,
		ChannelID:  decision.ChannelID,
		ModelID:    decision.ProviderModelID,
		Modality:   "video",
		RouteMode:  decision.RouteMode,
		Status:     "queued",
	})
	c.JSON(http.StatusAccepted, task)
}

func (h *Handlers) ListTasks(c *gin.Context) {
	items, err := h.scheduler.List(c.Request.Context(), c.Query("projectId"), 50)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"tasks": items})
}

func (h *Handlers) GetTask(c *gin.Context) {
	task, err := h.scheduler.Get(c.Request.Context(), c.Param("id"))
	if errors.Is(err, scheduler.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, task)
}

func (h *Handlers) CancelTask(c *gin.Context) {
	task, err := h.scheduler.Cancel(c.Request.Context(), c.Param("id"))
	if errors.Is(err, scheduler.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, task)
}

func (h *Handlers) RetryTask(c *gin.Context) {
	var body struct {
		Force bool `json:"force"`
	}
	_ = c.ShouldBindJSON(&body)

	task, err := h.scheduler.Retry(c.Request.Context(), c.Param("id"), body.Force)
	if errors.Is(err, scheduler.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}
	if errors.Is(err, scheduler.ErrForceRetryRequired) {
		c.JSON(http.StatusConflict, gin.H{
			"error":         err.Error(),
			"forceRequired": true,
		})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, task)
}

// StreamEvents pushes real-time persistent task state updates over SSE.
func (h *Handlers) StreamEvents(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)

	flusher, _ := c.Writer.(http.Flusher)
	eventsCh, unsubscribe := h.scheduler.Hub().Subscribe()
	defer unsubscribe()

	// Send initial connected frame.
	fmt.Fprint(c.Writer, "event: ready\ndata: {\"status\":\"connected\"}\n\n")
	if flusher != nil {
		flusher.Flush()
	}

	heartbeat := time.NewTicker(20 * time.Second)
	defer heartbeat.Stop()

	ctx := c.Request.Context()
	for {
		select {
		case <-ctx.Done():
			return
		case <-heartbeat.C:
			fmt.Fprint(c.Writer, ": heartbeat\n\n")
			if flusher != nil {
				flusher.Flush()
			}
		case ev, ok := <-eventsCh:
			if !ok {
				return
			}
			b, err := json.Marshal(ev)
			if err != nil {
				continue
			}
			fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", ev.Type, string(b))
			if flusher != nil {
				flusher.Flush()
			}
		}
	}
}

// --- Model Registry & Usage ---

func (h *Handlers) ListModels(c *gin.Context) {
	items, err := h.models.List(c.Request.Context(), c.Query("modality"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"models": items})
}

func (h *Handlers) CreateModel(c *gin.Context) {
	var in model.ModelInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	item, err := h.models.Create(c.Request.Context(), in)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *Handlers) UpdateModel(c *gin.Context) {
	var in model.ModelInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	item, err := h.models.Update(c.Request.Context(), c.Param("id"), in)
	if errors.Is(err, model.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "model not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *Handlers) DeleteModel(c *gin.Context) {
	err := h.models.Delete(c.Request.Context(), c.Param("id"))
	if errors.Is(err, model.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "model not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handlers) GetUsage(c *gin.Context) {
	summary, records, err := h.usage.ListAndSummarize(c.Request.Context(), 80)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"summary": summary,
		"records": records,
	})
}
