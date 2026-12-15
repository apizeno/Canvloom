package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	motionagent "github.com/apizeno/Canvloom/internal/motion/agent"
	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/motion/resources"
	motionruntime "github.com/apizeno/Canvloom/internal/motion/runtime"
	"github.com/apizeno/Canvloom/internal/motion/skills"
	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/openai"
	"github.com/apizeno/Canvloom/internal/router"
	"github.com/apizeno/Canvloom/internal/usage"
	"github.com/gin-gonic/gin"
)

type motionDesignCreateReq struct {
	Prompt                   string           `json:"prompt"`
	StylePreset              string           `json:"stylePreset,omitempty"`
	AspectRatio              string           `json:"aspectRatio,omitempty"`
	DurationSec              int              `json:"durationSec,omitempty"`
	LogoURL                  string           `json:"logoUrl,omitempty"`
	Language                 string           `json:"language,omitempty"`
	Mode                     string           `json:"mode,omitempty"` // fast | standard | pro
	RouteMode                string           `json:"routeMode,omitempty"`
	ProviderID               string           `json:"providerId,omitempty"`
	ChannelID                string           `json:"channelId,omitempty"`
	Model                    string           `json:"model,omitempty"`
	VisionEnabled            *bool            `json:"visionEnabled,omitempty"`
	DisableQualityLoop       bool             `json:"disableQualityLoop,omitempty"`
	EnableTaskRouting        bool             `json:"enableTaskRouting,omitempty"`
	DisableTaskRouting       bool             `json:"disableTaskRouting,omitempty"`
	EnableCreativeDesign     bool             `json:"enableCreativeDesign,omitempty"`
	DisableCreativeDesign    bool             `json:"disableCreativeDesign,omitempty"`
	InteractiveConceptSelect bool             `json:"interactiveConceptSelect,omitempty"`
	IdempotencyKey           string           `json:"idempotencyKey,omitempty"`
	Budget                   *motionBudgetReq `json:"budget,omitempty"`
}

type motionSelectConceptReq struct {
	CandidateID    string `json:"candidateId"`
	IdempotencyKey string `json:"idempotencyKey,omitempty"`
}

type motionStyleframeRenderReq struct {
	Version        int    `json:"version"`
	HTMLSHA256     string `json:"htmlSha256"`
	RenderStatus   string `json:"renderStatus"` // rendered | blank_rejected | render_failed
	DataURL        string `json:"dataUrl,omitempty"`
	Base64         string `json:"base64,omitempty"`
	MimeType       string `json:"mimeType,omitempty"`
	ClientIsBlank  bool   `json:"clientIsBlank,omitempty"`
	FailureReason  string `json:"failureReason,omitempty"`
	IdempotencyKey string `json:"idempotencyKey,omitempty"`
}

type motionImplementReq struct {
	IdempotencyKey string `json:"idempotencyKey,omitempty"`
}

type fusedPlanningJSON struct {
	CreativeBrief *motionagent.CreativeBrief `json:"creativeBrief"`
	Spec          *spec.MotionSpec           `json:"spec"`
}

// CreateMotionDesignRun initiates a Q4 two-phase QualityRun:
// Creative Explorer (Pro medium/high) / Fused Planning (Standard) -> CreativeBrief + AssetPlan + MotionSpec
// -> Styleframe HTML generation (when complexity & budget permit).
// Shares the exact same QualityRunStore, BudgetTracker, Deadline, and cancel lifecycle as Q2 QualityLoop.
func (h *Handlers) CreateMotionDesignRun(c *gin.Context) {
	var body motionDesignCreateReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "error": "invalid request body"})
		return
	}
	prompt := strings.TrimSpace(body.Prompt)
	if prompt == "" {
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "error": "prompt is required"})
		return
	}

	// Idempotent design run creation: reuse existing run if identical idempotencyKey + payload.
	reqHash := hashRequestPayload(body)
	if key := strings.TrimSpace(body.IdempotencyKey); key != "" {
		if existing, err := h.qualityRuns.Get("design-idem-" + key); err == nil {
			existing.Lock()
			defer existing.Unlock()
			if checkIdempotencyReplay(c, existing, "create:"+key, reqHash) {
				return
			}
		}
	}

	dur := clampMotionDuration(body.DurationSec)
	ratio := strings.TrimSpace(body.AspectRatio)
	if ratio == "" {
		ratio = "16:9"
	}
	lang := strings.ToLower(strings.TrimSpace(body.Language))
	if lang != "en" {
		lang = "zh"
	}
	mode := strings.ToLower(strings.TrimSpace(body.Mode))
	if mode != "fast" && mode != "pro" {
		mode = "standard"
	}

	creativeEnabled := motionagent.ResolveCreativeDesignEnabled(body.EnableCreativeDesign, body.DisableCreativeDesign)
	if !creativeEnabled {
		c.JSON(http.StatusConflict, gin.H{
			"status": motionagent.RunStatusFailed,
			"error":  "Q4 creative design workflow is disabled; set enableCreativeDesign=true or CANVLOOM_MOTION_ENABLE_CREATIVE_DESIGN=1",
		})
		return
	}

	h.syncApprovedMotionKnowledge(c)

	decision, err := h.routing.Resolve(c.Request.Context(), router.Request{
		Modality:   "text",
		RouteMode:  body.RouteMode,
		ProviderID: body.ProviderID,
		ChannelID:  body.ChannelID,
		ModelID:    body.Model,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "error": err.Error()})
		return
	}

	genIn := motionagent.GenerateInput{
		Prompt:               prompt,
		StylePreset:          strings.TrimSpace(body.StylePreset),
		AspectRatio:          ratio,
		DurationSec:          dur,
		LogoURL:              strings.TrimSpace(body.LogoURL),
		Language:             lang,
		Mode:                 mode,
		ModelID:              decision.ProviderModelID,
		ProtocolType:         decision.ProtocolType,
		EnableCreativeDesign: true,
		EnableTaskRouting:    body.EnableTaskRouting,
		DisableTaskRouting:   body.DisableTaskRouting,
		DisableQualityLoop:   body.DisableQualityLoop,
	}

	analysis := motionagent.AnalyzeTask(genIn)
	ensureMotionTimeoutForTask(decision, mode, analysis.Complexity)

	genInPrice, genOutPrice := h.lookupModelPricing(c.Request.Context(), decision.ProviderID, decision.ChannelID, decision.ProviderModelID)
	disableQL := body.DisableQualityLoop || motionagent.IsQualityLoopDisabledEnv()
	budReq := motionagent.BudgetRequest{
		Mode:                     mode,
		Complexity:               analysis.Complexity,
		DurationSeconds:          dur,
		SceneCount:               analysis.EstimatedScenes,
		DisableQualityLoop:       disableQL,
		InputPricePerMillionUSD:  genInPrice,
		OutputPricePerMillionUSD: genOutPrice,
	}
	if body.Budget != nil {
		if body.Budget.DisableQualityLoop {
			disableQL = true
			budReq.DisableQualityLoop = true
		}
		budReq.MaxTotalTokens = body.Budget.MaxTotalTokens
		budReq.MaxCalls = body.Budget.MaxCalls
		budReq.MaxWallTimeSeconds = body.Budget.MaxWallTimeSeconds
		budReq.MaxCostUSD = body.Budget.MaxCostUSD
		budReq.DisableDynamicBudget = body.Budget.DisableDynamicBudget
		if body.Budget.InputPricePerMillionUSD != nil {
			budReq.InputPricePerMillionUSD = body.Budget.InputPricePerMillionUSD
			genInPrice = body.Budget.InputPricePerMillionUSD
		}
		if body.Budget.OutputPricePerMillionUSD != nil {
			budReq.OutputPricePerMillionUSD = body.Budget.OutputPricePerMillionUSD
			genOutPrice = body.Budget.OutputPricePerMillionUSD
		}
	}

	var capOverride *motionagent.ModelCapabilities
	if body.VisionEnabled != nil {
		capOverride = &motionagent.ModelCapabilities{VisionEnabled: body.VisionEnabled}
	}
	caps := motionagent.ResolveModelCapabilities(decision.ProviderModelID, decision.ProtocolType, capOverride)
	plan := (motionagent.BudgetPlanner{}).Resolve(budReq, caps)
	tracker := motionagent.NewBudgetTracker(plan)

	var deadline time.Time
	if plan.MaxWallTimeSeconds > 0 {
		deadline = time.Now().Add(time.Duration(plan.MaxWallTimeSeconds) * time.Second)
	}

	maxRepairRounds := motionagent.MaxRepairRoundsForMode(mode, disableQL)
	qlEnabled := maxRepairRounds > 0
	qlStatus := "disabled"
	if qlEnabled {
		qlStatus = "pending"
	}

	taskRoutingEnabled := motionagent.ResolveTaskRoutingEnabled(body.EnableTaskRouting, body.DisableTaskRouting)

	run := &motionagent.QualityRun{
		Source:                   "q4_design",
		Deadline:                 deadline,
		Prompt:                   prompt,
		StylePreset:              strings.TrimSpace(body.StylePreset),
		AspectRatio:              ratio,
		DurationSec:              dur,
		LogoURL:                  strings.TrimSpace(body.LogoURL),
		Language:                 lang,
		Mode:                     mode,
		DisableTaskRouting:       !taskRoutingEnabled,
		GenProviderID:            decision.ProviderID,
		GenChannelID:             decision.ChannelID,
		GenModelID:               decision.ProviderModelID,
		GenProtocolType:          decision.ProtocolType,
		GenRouteMode:             decision.RouteMode,
		GenCapabilities:          caps,
		GenInputPrice:            genInPrice,
		GenOutputPrice:           genOutPrice,
		MaxRepairRounds:          maxRepairRounds,
		Enabled:                  qlEnabled,
		Tracker:                  tracker,
		QualityLoopStatus:        qlStatus,
		CreativeDesignEnabled:    true,
		InteractiveConceptSelect: body.InteractiveConceptSelect,
		DesignPhase:              "exploring",
		BaseReport: motionagent.RunReport{
			SchemaVersion:         "1.0",
			DynamicBudgetEnabled:  plan.DynamicEnabled,
			TaskAnalysis:          analysis,
			Capabilities:          caps,
			BudgetPlan:            plan,
			CostEnforcementStatus: plan.CostEnforcementStatus,
			CreativeDesignEnabled: true,
		},
	}
	if key := strings.TrimSpace(body.IdempotencyKey); key != "" {
		run.RunID = "design-idem-" + key
	}
	runID := h.qualityRuns.Create(run)

	run.Lock()
	defer run.Unlock()

	cacheKey := ""
	if key := strings.TrimSpace(body.IdempotencyKey); key != "" {
		cacheKey = "create:" + key
	}

	// Fast mode: skip multi-candidate exploration and styleframes completely (0 extra calls).
	if mode == "fast" {
		run.Exploration = &motionagent.CreativeExplorationRecord{
			SchemaVersion:      "1.0",
			Version:            1,
			Status:             "skipped_fast",
			SelectionMode:      "auto",
			SelectionRationale: "Fast mode skips Creative Explorer and Styleframe to preserve 1-call low-latency path",
		}
		run.BaseReport.PlanningStatus = "skipped_fast"
		run.DesignPhase = "ready_to_implement"
		h.persistDesignEvidenceLocked(c.Request.Context(), run)
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, buildDesignRunResponse(run, rep, "implement"))
		return
	}

	// Determine whether to run Pro multi-candidate exploration or Standard fused planning.
	if motionagent.ShouldRunMultiCandidateExplorer(mode, analysis, run.Tracker.RemainingCalls()) {
		candCount := 2
		if analysis.Complexity == "high" {
			candCount = 3
		}
		expRec, expErr := h.runCreativeExplorationLocked(c.Request.Context(), run, decision, genIn, analysis, candCount)
		if expErr != nil {
			run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, "creative exploration fallback: "+expErr.Error())
			run.DesignRevisions = append(run.DesignRevisions, motionagent.DesignRevisionEvent{
				Version:   len(run.DesignRevisions) + 1,
				Timestamp: time.Now().UTC().Format(time.RFC3339),
				Stage:     "exploration",
				Reason:    "exploration_error_fallback_to_fused",
				ToStatus:  "degraded_fallback",
				Detail:    expErr.Error(),
			})
		} else {
			run.Exploration = expRec
			if expRec.Status == "failed_hard_constraints" {
				run.DesignPhase = "failed"
				run.BaseReport.PlanningStatus = "planning_failed"
				run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, expRec.SelectionRationale)
				h.persistDesignEvidenceLocked(c.Request.Context(), run)
				rep := run.BuildRunReportLocked()
				writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusUnprocessableEntity, gin.H{
					"runId":       runID,
					"status":      motionagent.RunStatusFailed,
					"designPhase": run.DesignPhase,
					"exploration": run.Exploration,
					"error":       expRec.SelectionRationale,
					"runReport":   rep,
				})
				return
			}
			if expRec.Status == "awaiting_user_selection" {
				run.DesignPhase = "awaiting_user_selection"
				h.persistDesignEvidenceLocked(c.Request.Context(), run)
				rep := run.BuildRunReportLocked()
				writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, buildDesignRunResponse(run, rep, "select_concept"))
				return
			}
		}
	} else {
		st := "fused_single_pass"
		rat := "Standard mode uses fused Creative Brief + AssetPlan + MotionSpec planning (0 extra exploration calls)"
		if analysis.Complexity == "low" {
			st = "skipped_low_complexity"
			rat = "Low-complexity task skips multi-candidate exploration"
		}
		run.Exploration = &motionagent.CreativeExplorationRecord{
			SchemaVersion:       "1.0",
			Version:             1,
			Status:              st,
			SelectionMode:       "auto",
			SelectedCandidateID: "concept-a",
			SelectionRationale:  rat,
		}
	}

	// Proceed directly to Fused Planning (Brief + AssetPlan + MotionSpec) and optional Styleframe HTML generation.
	nextAction, code, errMsg := h.runPlanningAndStyleframesLocked(c.Request.Context(), run, decision, genIn, analysis)
	h.persistDesignEvidenceLocked(c.Request.Context(), run)
	rep := run.BuildRunReportLocked()
	if code != http.StatusOK {
		writeCachedOrStore(c, run, cacheKey, reqHash, code, gin.H{
			"runId":       runID,
			"status":      motionagent.RunStatusFailed,
			"designPhase": run.DesignPhase,
			"error":       errMsg,
			"runReport":   rep,
		})
		return
	}
	writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, buildDesignRunResponse(run, rep, nextAction))
}

// SelectMotionConcept allows an advanced user to confirm or switch the selected
// Creative Explorer candidate before planning & Styleframe generation (Q4-04).
func (h *Handlers) SelectMotionConcept(c *gin.Context) {
	runID := strings.TrimSpace(c.Param("runId"))
	run, err := h.qualityRuns.Get(runID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": motionagent.RunStatusFailed, "error": err.Error()})
		return
	}
	var body motionSelectConceptReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "error": "invalid request body"})
		return
	}
	reqHash := hashRequestPayload(body)

	run.Lock()
	defer run.Unlock()

	cacheKey := ""
	if key := strings.TrimSpace(body.IdempotencyKey); key != "" {
		cacheKey = "select-concept:" + key
		if checkIdempotencyReplay(c, run, cacheKey, reqHash) {
			return
		}
	}
	if run.Finalized {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrRunFinalized.Error()})
		return
	}
	if run.IsCanceled() || run.Canceled {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrRunCanceled.Error()})
		return
	}
	if run.DesignPhase != "awaiting_user_selection" || run.Exploration == nil {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": "run is not awaiting concept selection"})
		return
	}

	candID := strings.TrimSpace(body.CandidateID)
	var chosen *motionagent.CreativeConcept
	for i := range run.Exploration.Candidates {
		if strings.EqualFold(run.Exploration.Candidates[i].CandidateID, candID) {
			chosen = &run.Exploration.Candidates[i]
			break
		}
	}
	if chosen == nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "error": "candidateId not found in exploration record"})
		return
	}
	if chosen.Feasibility.Status == "infeasible" {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status": motionagent.RunStatusFailed,
			"error":  "selected candidate failed deterministic hard-constraint checks: " + strings.Join(chosen.Feasibility.Notes, "; "),
		})
		return
	}

	run.Exploration.SelectedCandidateID = chosen.CandidateID
	run.Exploration.SelectionMode = "user"
	run.Exploration.Status = "succeeded"
	run.Exploration.SelectionRationale = fmt.Sprintf("user selected %s (feasibility=%s)", chosen.CandidateID, chosen.Feasibility.Status)
	run.DesignRevisions = append(run.DesignRevisions, motionagent.DesignRevisionEvent{
		Version:    len(run.DesignRevisions) + 1,
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
		Stage:      "exploration",
		Reason:     "user_selected_concept",
		FromStatus: "awaiting_user_selection",
		ToStatus:   "selected:" + chosen.CandidateID,
	})

	decision, routeErr := h.routing.Resolve(c.Request.Context(), router.Request{
		Modality:   "text",
		RouteMode:  run.GenRouteMode,
		ProviderID: run.GenProviderID,
		ChannelID:  run.GenChannelID,
		ModelID:    run.GenModelID,
	})
	if routeErr != nil {
		c.JSON(http.StatusBadGateway, gin.H{"status": motionagent.RunStatusFailed, "error": routeErr.Error()})
		return
	}
	ensureMotionTimeoutForTask(decision, run.Mode, run.BaseReport.TaskAnalysis.Complexity)

	genIn := motionagent.GenerateInput{
		Prompt:      run.Prompt,
		StylePreset: run.StylePreset,
		AspectRatio: run.AspectRatio,
		DurationSec: run.DurationSec,
		LogoURL:     run.LogoURL,
		Language:    run.Language,
		Mode:        run.Mode,
		ModelID:     decision.ProviderModelID,
	}
	nextAction, code, errMsg := h.runPlanningAndStyleframesLocked(c.Request.Context(), run, decision, genIn, run.BaseReport.TaskAnalysis)
	h.persistDesignEvidenceLocked(c.Request.Context(), run)
	rep := run.BuildRunReportLocked()
	if code != http.StatusOK {
		writeCachedOrStore(c, run, cacheKey, reqHash, code, gin.H{
			"runId": run.RunID, "status": motionagent.RunStatusFailed, "error": errMsg, "runReport": rep,
		})
		return
	}
	writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, buildDesignRunResponse(run, rep, nextAction))
}

// SubmitStyleframeRender accepts a client-rendered isolated sandbox screenshot for a
// planned Styleframe, independently validates format/dimensions/server-side non-blank
// luminance variance, persists it to local asset.Service with SHA-256, runs VLM review
// (when available) or marks not_evaluated_no_vision, and triggers bounded revision (max 1)
// if blocking visual defects exist and budget allows (Q4-06/Q4-08).
func (h *Handlers) SubmitStyleframeRender(c *gin.Context) {
	runID := strings.TrimSpace(c.Param("runId"))
	sfID := strings.TrimSpace(c.Param("sfId"))
	run, err := h.qualityRuns.Get(runID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": motionagent.RunStatusFailed, "error": err.Error()})
		return
	}

	var body motionStyleframeRenderReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "error": "invalid request body"})
		return
	}
	reqHash := hashRequestPayload(body)

	run.Lock()
	defer run.Unlock()

	cacheKey := ""
	if key := strings.TrimSpace(body.IdempotencyKey); key != "" {
		cacheKey = fmt.Sprintf("sf-render:%s:v%d:%s", sfID, body.Version, key)
		if checkIdempotencyReplay(c, run, cacheKey, reqHash) {
			return
		}
	}
	if run.Finalized {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrRunFinalized.Error()})
		return
	}
	if run.IsCanceled() || run.Canceled {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrRunCanceled.Error()})
		return
	}

	sf := run.FindStyleframeLocked(sfID)
	if sf == nil {
		c.JSON(http.StatusNotFound, gin.H{"status": motionagent.RunStatusFailed, "error": "styleframe not found"})
		return
	}
	if body.Version != sf.Version || strings.TrimSpace(body.HTMLSHA256) != sf.HTMLSHA256 {
		c.JSON(http.StatusConflict, gin.H{
			"status": motionagent.RunStatusFailed,
			"error":  fmt.Sprintf("styleframe version/htmlSha256 mismatch (expected v%d / %s)", sf.Version, sf.HTMLSHA256),
		})
		return
	}

	clientStatus := strings.ToLower(strings.TrimSpace(body.RenderStatus))
	if clientStatus == "render_failed" || clientStatus == "blank_rejected" {
		sf.RenderStatus = clientStatus
		sf.ReviewStatus = "failed"
		reason := critic.SanitizeDiagnosticText(body.FailureReason)
		if reason == "" {
			reason = "client sandbox reported " + clientStatus
		}
		run.DesignRevisions = append(run.DesignRevisions, motionagent.DesignRevisionEvent{
			Version:   len(run.DesignRevisions) + 1,
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			Stage:     "styleframe",
			Reason:    "styleframe_" + clientStatus,
			ToStatus:  "degraded_fallback",
			Detail:    reason,
		})
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, fmt.Sprintf("styleframe %s %s: %s", sfID, clientStatus, reason))
		nextAct := resolveNextActionAfterStyleframesLocked(run)
		h.persistDesignEvidenceLocked(c.Request.Context(), run)
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, gin.H{
			"runId":         run.RunID,
			"styleframe":    *sf,
			"needsRevision": false,
			"nextAction":    nextAct,
			"designPhase":   run.DesignPhase,
			"runReport":     rep,
		})
		return
	}

	// Independently decode image bytes, check MIME/dimensions, and run SERVER-SIDE blank detection.
	decoded, decErr := critic.ValidateAndDecodeStyleframeImage(body.DataURL, body.Base64, body.MimeType)
	if decErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "error": decErr.Error()})
		return
	}

	sf.CaptureSource = "client_isolated_sandbox_evidence"
	sf.ServerBlankChk = true
	sf.ImageWidth = decoded.Width
	sf.ImageHeight = decoded.Height
	sf.ImageBytes = len(decoded.Bytes)

	// Reject blank / flat solid-color screenshots on the server (never trust clientIsBlank=false alone).
	if decoded.IsBlank || body.ClientIsBlank {
		sf.RenderStatus = "blank_rejected"
		sf.ReviewStatus = "failed"
		detail := fmt.Sprintf("styleframe %s rejected as blank/solid frame (server luma variance=%.2f, clientIsBlank=%v)", sfID, decoded.LumaVariance, body.ClientIsBlank)
		run.DesignRevisions = append(run.DesignRevisions, motionagent.DesignRevisionEvent{
			Version:   len(run.DesignRevisions) + 1,
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			Stage:     "styleframe",
			Reason:    "styleframe_blank_rejected",
			ToStatus:  "blank_rejected",
			Detail:    detail,
		})
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, detail)
		nextAct := resolveNextActionAfterStyleframesLocked(run)
		h.persistDesignEvidenceLocked(c.Request.Context(), run)
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, gin.H{
			"runId":         run.RunID,
			"styleframe":    *sf,
			"needsRevision": false,
			"nextAction":    nextAct,
			"designPhase":   run.DesignPhase,
			"runReport":     rep,
		})
		return
	}

	// Persist real rendered Styleframe image via local asset.Service.
	ext := ".jpg"
	if decoded.MimeType == "image/png" {
		ext = ".png"
	} else if decoded.MimeType == "image/webp" {
		ext = ".webp"
	}
	if h.assets != nil {
		saved, saveErr := h.assets.SaveFromBytes(c.Request.Context(), decoded.Bytes, fmt.Sprintf("%s-v%d%s", sfID, sf.Version, ext), decoded.MimeType, "motion_styleframe")
		if saveErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": motionagent.RunStatusFailed, "error": "persist styleframe asset: " + saveErr.Error()})
			return
		}
		sf.AssetID = saved.ID
		sf.AssetURL = saved.URL
		sf.ImageSHA256 = saved.SHA256
	} else {
		sf.ImageSHA256 = motionagent.HashHTML(string(decoded.Bytes))
	}
	sf.RenderStatus = "rendered"

	// Run VLM Styleframe review when model supports vision & budget reserves implementing headroom (>=2 calls left: 1 critique + 1 mandatory implement).
	needsRevision := false
	revisedHTML := ""
	if !run.GenCapabilities.SupportsVision {
		sf.ReviewStatus = "not_evaluated_no_vision"
		sf.Critique = &motionagent.StyleframeCritiqueReport{
			SchemaVersion:    "1.0",
			EvaluationStatus: "not_evaluated_no_vision",
			Passed:           false,
			Summary:          "Model does not support vision input; Styleframe verified via Layer 1 technical check and server-side non-blank image decoding only.",
		}
	} else if !run.Tracker.CanAffordCalls(2) {
		sf.ReviewStatus = "not_evaluated_budget"
		sf.Critique = &motionagent.StyleframeCritiqueReport{
			SchemaVersion:    "1.0",
			EvaluationStatus: "not_evaluated_budget",
			Passed:           false,
			Summary:          "Skipped Styleframe VLM critique to preserve mandatory Implementing call budget.",
		}
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, "styleframe critique skipped to reserve implementing budget")
	} else {
		critReport, critErr := h.runStyleframeCritiqueLocked(c.Request.Context(), run, sf, decoded)
		if critErr != nil {
			sf.ReviewStatus = "failed"
			sf.Critique = &motionagent.StyleframeCritiqueReport{
				SchemaVersion:    "1.0",
				EvaluationStatus: "failed",
				Passed:           false,
				Summary:          critic.SanitizeDiagnosticText(critErr.Error()),
			}
			run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, "styleframe critique failed: "+sf.Critique.Summary)
		} else {
			sf.Critique = critReport
			if critReport.Passed && !critReport.HasBlockingDefects {
				if sf.Version > 1 {
					sf.ReviewStatus = "revised_passed"
				} else {
					sf.ReviewStatus = "passed"
				}
			} else if critReport.HasBlockingDefects && sf.Version == 1 && run.Tracker.CanAffordCalls(3) {
				// Bounded 1-round revision only if >=3 calls remain (1 sf revision + 1 sf re-critique + 1 mandatory implement).
				defectsText := make([]string, 0, len(critReport.Defects))
				for _, d := range critReport.Defects {
					if critic.IsBlockingVisualDefect(d) {
						defectsText = append(defectsText, fmt.Sprintf("[%s/%s] %s -> %s", d.Severity, d.Type, d.Evidence, d.Suggestion))
					}
				}
				if newHTML, revErr := h.generateStyleframeHTMLLocked(c.Request.Context(), run, sf.Spec, defectsText, sf.Version+1); revErr == nil && newHTML != "" {
					sf.Version++
					sf.HTML = newHTML
					sf.HTMLSHA256 = motionagent.HashHTML(newHTML)
					sf.Technical = critic.RunStyleframeTechnicalCheck(newHTML)
					if h.assets != nil {
						if htmlAst, err := h.assets.SaveFromBytes(c.Request.Context(), []byte(newHTML), fmt.Sprintf("%s-v%d.html", sfID, sf.Version), "text/html", "motion_styleframe_html"); err == nil {
							sf.HTMLAssetID = htmlAst.ID
						}
					}
					sf.RenderStatus = "pending"
					sf.ReviewStatus = "needs_revision"
					needsRevision = true
					revisedHTML = newHTML
					run.DesignRevisions = append(run.DesignRevisions, motionagent.DesignRevisionEvent{
						Version:    len(run.DesignRevisions) + 1,
						Timestamp:  time.Now().UTC().Format(time.RFC3339),
						Stage:      "styleframe",
						Reason:     "styleframe_blocking_defects_revised",
						FromStatus: "v1",
						ToStatus:   fmt.Sprintf("v%d", sf.Version),
						Detail:     strings.Join(defectsText, "; "),
					})
				} else {
					sf.ReviewStatus = "failed"
					run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, "styleframe had blocking defects and revision could not complete")
				}
			} else {
				// Never disguise blocking defects as passed!
				sf.ReviewStatus = "failed"
				if critReport.HasBlockingDefects {
					run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, fmt.Sprintf("styleframe %s retained blocking visual defects (not marked passed)", sfID))
				}
			}
		}
	}

	nextAct := resolveNextActionAfterStyleframesLocked(run)
	h.persistDesignEvidenceLocked(c.Request.Context(), run)
	rep := run.BuildRunReportLocked()

	resp := gin.H{
		"runId":         run.RunID,
		"styleframe":    *sf,
		"needsRevision": needsRevision,
		"nextAction":    nextAct,
		"designPhase":   run.DesignPhase,
		"runReport":     rep,
	}
	if needsRevision {
		resp["revisedHtml"] = revisedHTML
	}
	writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, resp)
}

// ImplementMotionRun freezes FrozenArtDirection (with canonical SHA-256), propagates it
// to MotionSpec & PromptBuilder, attaches real Styleframe image(s) for vision-capable
// models (when within limits), generates the final GSAP 3 HTML5 motion piece, runs Layer 1
// technical check (+ bounded tech-repair), creates rev-000 with styleframe_anchor sampling,
// and seamlessly hands off to existing Q2 QualityLoop endpoints (/critique, /repair, /finalize).
func (h *Handlers) ImplementMotionRun(c *gin.Context) {
	runID := strings.TrimSpace(c.Param("runId"))
	run, err := h.qualityRuns.Get(runID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": motionagent.RunStatusFailed, "error": err.Error()})
		return
	}
	var body motionImplementReq
	_ = c.ShouldBindJSON(&body)
	reqHash := hashRequestPayload(body)

	run.Lock()
	defer run.Unlock()

	cacheKey := ""
	if key := strings.TrimSpace(body.IdempotencyKey); key != "" {
		cacheKey = "implement:" + key
		if checkIdempotencyReplay(c, run, cacheKey, reqHash) {
			return
		}
	}
	if run.Finalized {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrRunFinalized.Error()})
		return
	}
	if run.IsCanceled() || run.Canceled {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrRunCanceled.Error()})
		return
	}
	if run.DesignPhase == "awaiting_user_selection" {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": "cannot implement while awaiting user concept selection"})
		return
	}
	if run.HasImplementedMotionLocked() {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": "motion implementation has already been executed for this run"})
		return
	}

	decision, routeErr := h.routing.Resolve(c.Request.Context(), router.Request{
		Modality:   "text",
		RouteMode:  run.GenRouteMode,
		ProviderID: run.GenProviderID,
		ChannelID:  run.GenChannelID,
		ModelID:    run.GenModelID,
	})
	if routeErr != nil {
		c.JSON(http.StatusBadGateway, gin.H{"status": motionagent.RunStatusFailed, "error": routeErr.Error()})
		return
	}
	ensureMotionTimeoutForTask(decision, run.Mode, run.BaseReport.TaskAnalysis.Complexity)

	// Freeze ArtDirection from selected CreativeBrief + actual rendered Styleframes.
	degradedReason := ""
	if len(run.Styleframes) == 0 && run.Mode != "fast" {
		degradedReason = "brief-only mode (no styleframes planned or budget-constrained)"
	}
	adVersion := 1
	if run.FrozenArtDirection != nil {
		adVersion = run.FrozenArtDirection.Version + 1
	}
	frozen := motionagent.FreezeArtDirection(adVersion, run.CreativeBrief, run.Spec, run.Styleframes, degradedReason)
	run.FrozenArtDirection = frozen
	briefVer := 1
	if run.CreativeBrief != nil {
		briefVer = run.CreativeBrief.Version
	}
	motionagent.ApplyFrozenArtDirectionToSpec(run.Spec, frozen, briefVer)

	// Load real Styleframe image(s) for vision-capable Implementer (Standard & Pro) under strict byte/count caps.
	var sfImages []protocol.ImageInput
	attachedBytes := 0
	if run.GenCapabilities.SupportsVision && h.assets != nil && len(frozen.StyleframeEvidence) > 0 {
		for _, ref := range frozen.StyleframeEvidence {
			if len(sfImages) >= 2 {
				break
			}
			raw, ast, readErr := h.assets.ReadBytes(c.Request.Context(), ref.AssetID)
			if readErr != nil || len(raw) == 0 {
				continue
			}
			if attachedBytes+len(raw) > critic.MaxTotalDecodedBytes/2 {
				break
			}
			b64 := base64.StdEncoding.EncodeToString(raw)
			sfImages = append(sfImages, protocol.ImageInput{
				MimeType: ast.MimeType,
				Base64:   b64,
				FileName: ast.FileName,
			})
			attachedBytes += len(raw)
		}
	}
	run.StyleframeImagesAttached = len(sfImages)

	// Select ONLY core engineering skill + compact primitives for Implementer (never re-injecting Q3 heavy raw text).
	coreEngSkills := defaultMotionOrchestrator.Skills().SelectForStage("implementing")
	engSkillCtx, engSkillIDs := skills.RenderContext(coreEngSkills)
	primCtx := defaultMotionOrchestrator.Resources().SelectForTaskStage(resources.TaskRetrievalRequest{
		Stage:              "implementing",
		Prompt:             run.Prompt,
		StylePreset:        run.StylePreset,
		AspectRatio:        run.AspectRatio,
		WorkType:           run.BaseReport.TaskAnalysis.WorkType,
		Language:           run.Language,
		AvailableTools:     run.BaseReport.TaskAnalysis.AvailableTools,
		StageBudgetTokens:  motionagent.TargetImplementingResourceTokens,
		DisableTaskRouting: true, // Q4 rule: never restore Q3 heavy text dump in Implementer
	}).RenderedText

	genIn := motionagent.GenerateInput{
		Prompt:      run.Prompt,
		StylePreset: run.StylePreset,
		AspectRatio: run.AspectRatio,
		DurationSec: run.DurationSec,
		LogoURL:     run.LogoURL,
		Language:    run.Language,
		Mode:        run.Mode,
		ModelID:     decision.ProviderModelID,
	}

	sysPrompt, userPrompt, fp := (motionagent.PromptBuilder{}).BuildImplementingPrompts(
		genIn, run.BaseReport.TaskAnalysis, engSkillCtx, primCtx,
		run.CreativeBrief, frozen, run.Spec, run.Styleframes,
		len(sfImages) > 0, len(sfImages), attachedBytes,
	)
	run.PromptFootprints = append(run.PromptFootprints, fp)

	implTokens := run.Tracker.Plan().Implementing.MaxOutputTokens
	if implTokens <= 0 {
		implTokens = 14336
	}
	resv, budErr := run.Tracker.Reserve("implementing", implTokens)
	if budErr != nil {
		run.DesignPhase = "failed"
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, budErr.Error())
		h.persistDesignEvidenceLocked(c.Request.Context(), run)
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusBadGateway, gin.H{
			"runId": run.RunID, "status": motionagent.RunStatusFailed, "error": budErr.Error(), "runReport": rep,
		})
		return
	}

	callCtx, cancelCall := run.DeriveCallContext(c.Request.Context())
	defer cancelCall()

	maxTok := resv.GrantedOutputTokens
	start := time.Now()
	implRes, invokeErr := h.invokeTextProtocol(callCtx, decision, protocol.ChatRequest{
		Model:     decision.ProviderModelID,
		MaxTokens: &maxTok,
		Messages: []protocol.ChatMessage{
			{Role: "system", Content: sysPrompt},
			{Role: "user", Content: userPrompt, Images: sfImages},
		},
	}, nil)
	elapsedMs := time.Since(start).Milliseconds()

	if invokeErr != nil || implRes == nil {
		run.Tracker.ReconcileWithPricing(resv, nil, run.GenInputPrice, run.GenOutputPrice, nil)
		run.DesignPhase = "failed"
		run.StageReports = append(run.StageReports, recordStageUsage("implementing", 1, maxTok, "failed", nil, elapsedMs, "", false, "upstream error"))
		h.persistDesignEvidenceLocked(c.Request.Context(), run)
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusBadGateway, gin.H{
			"runId": run.RunID, "status": motionagent.RunStatusFailed, "error": fmt.Sprintf("implementing failed: %v", invokeErr), "runReport": rep,
		})
		return
	}

	run.Tracker.ReconcileWithPricing(resv, implRes.Usage, run.GenInputPrice, run.GenOutputPrice, nil)
	var pt, ct, tt int
	if implRes.Usage != nil {
		pt, ct, tt = implRes.Usage.PromptTokens, implRes.Usage.CompletionTokens, implRes.Usage.TotalTokens
	}
	truncated := protocol.IsTruncatedFinishReason(implRes.FinishReason)
	html := motionruntime.SanitizeAndWrapHTML(implRes.Text)
	tech := critic.RunTechnicalCheck(html, run.Spec)

	stageStatus := "succeeded"
	if truncated {
		stageStatus = "truncated"
	} else if !tech.Passed {
		stageStatus = "failed"
	}
	run.StageReports = append(run.StageReports, recordStageUsage("implementing", 1, maxTok, stageStatus, implRes.Usage, elapsedMs, implRes.FinishReason, truncated, ""))
	h.usage.Log(c.Request.Context(), usage.Input{
		ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
		ModelID: decision.ProviderModelID, Modality: "text", RouteMode: decision.RouteMode,
		Status: stageStatus, DurationMs: elapsedMs,
		PromptTokens: pt, CompletionTokens: ct, TotalTokens: tt,
	})

	if html == "" || truncated || !tech.Passed {
		run.DesignPhase = "failed"
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, "implemented HTML failed technical hard-gate or was truncated")
		h.persistDesignEvidenceLocked(c.Request.Context(), run)
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusBadGateway, gin.H{
			"runId": run.RunID, "status": motionagent.RunStatusFailed, "technicalReport": tech,
			"error": "motion HTML failed technical hard-gate or was truncated", "runReport": rep,
		})
		return
	}

	htmlSHA := motionagent.HashHTML(html)
	samplingPlan := critic.BuildSamplingPlanWithAnchors(run.DurationSec, run.Spec, run.Mode, frozen.StyleframeEvidence)
	run.SamplingPlan = samplingPlan
	run.DesignPhase = "implemented"

	rev0 := motionagent.CandidateRevision{
		RevisionID:   "rev-000",
		Round:        0,
		HTML:         html,
		HTMLSHA256:   htmlSHA,
		Truncated:    false,
		Technical:    tech,
		RenderStatus: "not_rendered",
		Eligible:     true,
	}
	run.Revisions = []motionagent.CandidateRevision{rev0}
	run.MarkImplementedMotion()
	run.ActiveRevisionID = "rev-000"
	run.SelectedRevisionID = "rev-000"
	run.SelectionReason = "initial Q4-guided technically verified draft (pending visual critique & consistency check)"

	h.persistDesignEvidenceLocked(c.Request.Context(), run)
	rep := run.BuildRunReportLocked()

	writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, gin.H{
		"status":                   rep.Status,
		"runId":                    run.RunID,
		"revisionId":               "rev-000",
		"htmlSha256":               htmlSHA,
		"html":                     html,
		"spec":                     run.Spec,
		"skillRefs":                engSkillIDs,
		"technicalReport":          tech,
		"mode":                     run.Mode,
		"durationSec":              run.DurationSec,
		"aspectRatio":              run.AspectRatio,
		"model":                    decision.ProviderModelID,
		"routeMode":                decision.RouteMode,
		"sourceKind":               "ai",
		"durationMs":               elapsedMs,
		"samplingPlan":             samplingPlan,
		"frozenArtDirection":       frozen,
		"styleframeImagesAttached": run.StyleframeImagesAttached,
		"designEvidenceAssetId":    run.DesignEvidenceAssetID,
		"runReport":                rep,
		"qualityLoop": gin.H{
			"runId":                run.RunID,
			"enabled":              run.Enabled,
			"autoCritiqueEligible": run.Enabled && run.GenCapabilities.SupportsVision,
			"visionCapable":        run.GenCapabilities.SupportsVision,
			"maxRepairRounds":      run.MaxRepairRounds,
			"status":               run.QualityLoopStatus,
		},
	})
}

func (h *Handlers) runCreativeExplorationLocked(
	ctx context.Context,
	run *motionagent.QualityRun,
	decision *router.Decision,
	genIn motionagent.GenerateInput,
	analysis motionagent.TaskAnalysis,
	candCount int,
) (*motionagent.CreativeExplorationRecord, error) {
	planBudget := motionagent.StageBudgetTokens(run.Mode, "planning")
	skRes := defaultMotionOrchestrator.Skills().SelectForTask(skills.TaskContext{
		Stage: "planning", Intent: run.Prompt, WorkType: analysis.WorkType,
		SecondaryWorkTypes: analysis.SecondaryWorkTypes, Style: run.StylePreset,
		Language: run.Language, NegatedConcepts: analysis.NegatedConcepts,
		AvailableTools: analysis.AvailableTools, ContextBudgetTokens: planBudget,
		DisableTaskRouting: run.DisableTaskRouting,
	})
	topics, lines := motionagent.ExtractSkillDedupContext(skRes.Selected)
	resSel := defaultMotionOrchestrator.Resources().SelectForTaskStage(resources.TaskRetrievalRequest{
		Stage: "planning", Prompt: run.Prompt, StylePreset: run.StylePreset,
		AspectRatio: run.AspectRatio, WorkType: analysis.WorkType,
		SecondaryWorkTypes: analysis.SecondaryWorkTypes, Language: run.Language,
		AvailableTools: analysis.AvailableTools, StageBudgetTokens: planBudget,
		SkillsUsedTokens: skRes.BudgetUsed, InjectedSkillTopics: topics,
		InjectedSkillRuleLines: lines, DisableTaskRouting: run.DisableTaskRouting,
	})

	sysP, userP, fp := (motionagent.PromptBuilder{}).BuildExplorationPrompts(genIn, analysis, skRes.RenderedText, resSel.RenderedText, candCount)
	run.PromptFootprints = append(run.PromptFootprints, fp)

	expTok := minIntLocal(4096, run.Tracker.Plan().Planning.MaxOutputTokens)
	if expTok < 2048 {
		expTok = 2048
	}
	resv, budErr := run.Tracker.Reserve("exploration", expTok)
	if budErr != nil {
		return nil, budErr
	}

	callCtx, cancelCall := run.DeriveCallContext(ctx)
	defer cancelCall()

	maxTok := resv.GrantedOutputTokens
	start := time.Now()
	res, err := h.invokeTextProtocol(callCtx, decision, protocol.ChatRequest{
		Model:     decision.ProviderModelID,
		MaxTokens: &maxTok,
		Messages: []protocol.ChatMessage{
			{Role: "system", Content: sysP},
			{Role: "user", Content: userP},
		},
	}, nil)
	elapsedMs := time.Since(start).Milliseconds()
	if err != nil || res == nil {
		run.Tracker.ReconcileWithPricing(resv, nil, run.GenInputPrice, run.GenOutputPrice, nil)
		run.StageReports = append(run.StageReports, recordStageUsage("exploration", 1, maxTok, "failed", nil, elapsedMs, "", false, "upstream error"))
		return nil, fmt.Errorf("exploration call failed: %w", err)
	}
	run.Tracker.ReconcileWithPricing(resv, res.Usage, run.GenInputPrice, run.GenOutputPrice, nil)
	truncated := protocol.IsTruncatedFinishReason(res.FinishReason)
	if truncated {
		run.StageReports = append(run.StageReports, recordStageUsage("exploration", 1, maxTok, "truncated", res.Usage, elapsedMs, res.FinishReason, true, "truncated"))
		return nil, fmt.Errorf("exploration output truncated")
	}
	parsed, parseErr := motionagent.ParseExplorationJSON(res.Text)
	if parseErr != nil {
		run.StageReports = append(run.StageReports, recordStageUsage("exploration", 1, maxTok, "failed", res.Usage, elapsedMs, res.FinishReason, false, parseErr.Error()))
		return nil, parseErr
	}
	run.StageReports = append(run.StageReports, recordStageUsage("exploration", 1, maxTok, "succeeded", res.Usage, elapsedMs, res.FinishReason, false, ""))

	rec := motionagent.EvaluateAndSelectCandidate(
		parsed.Candidates, parsed.RecommendedCandidateID, parsed.RecommendationReason,
		genIn, analysis, run.Tracker.RemainingCalls(), run.InteractiveConceptSelect,
	)
	return &rec, nil
}

func (h *Handlers) runPlanningAndStyleframesLocked(
	ctx context.Context,
	run *motionagent.QualityRun,
	decision *router.Decision,
	genIn motionagent.GenerateInput,
	analysis motionagent.TaskAnalysis,
) (nextAction string, httpCode int, errMsg string) {
	var selectedConcept *motionagent.CreativeConcept
	if run.Exploration != nil {
		for i := range run.Exploration.Candidates {
			if run.Exploration.Candidates[i].CandidateID == run.Exploration.SelectedCandidateID {
				selectedConcept = &run.Exploration.Candidates[i]
				break
			}
		}
	}

	planBudget := motionagent.StageBudgetTokens(run.Mode, "planning")
	skRes := defaultMotionOrchestrator.Skills().SelectForTask(skills.TaskContext{
		Stage: "planning", Intent: run.Prompt, WorkType: analysis.WorkType,
		SecondaryWorkTypes: analysis.SecondaryWorkTypes, Style: run.StylePreset,
		Language: run.Language, NegatedConcepts: analysis.NegatedConcepts,
		AvailableTools: analysis.AvailableTools, ContextBudgetTokens: planBudget,
		DisableTaskRouting: run.DisableTaskRouting,
	})
	topics, lines := motionagent.ExtractSkillDedupContext(skRes.Selected)
	resSel := defaultMotionOrchestrator.Resources().SelectForTaskStage(resources.TaskRetrievalRequest{
		Stage: "planning", Prompt: run.Prompt, StylePreset: run.StylePreset,
		AspectRatio: run.AspectRatio, WorkType: analysis.WorkType,
		SecondaryWorkTypes: analysis.SecondaryWorkTypes, Language: run.Language,
		AvailableTools: analysis.AvailableTools, StageBudgetTokens: planBudget,
		SkillsUsedTokens: skRes.BudgetUsed, InjectedSkillTopics: topics,
		InjectedSkillRuleLines: lines, DisableTaskRouting: run.DisableTaskRouting,
	})

	sysP, userP, fp := (motionagent.PromptBuilder{}).BuildFusedPlanningPrompts(genIn, analysis, skRes.RenderedText, resSel.RenderedText, selectedConcept)
	run.PromptFootprints = append(run.PromptFootprints, fp)

	planTok := run.Tracker.Plan().Planning.MaxOutputTokens
	if planTok < 4096 {
		planTok = 4096
	}
	resv, budErr := run.Tracker.Reserve("fused_planning", planTok)
	if budErr != nil {
		run.DesignPhase = "failed"
		run.BaseReport.PlanningStatus = "planning_failed"
		return "", http.StatusBadGateway, budErr.Error()
	}

	callCtx, cancelCall := run.DeriveCallContext(ctx)
	defer cancelCall()

	maxTok := resv.GrantedOutputTokens
	start := time.Now()
	res, err := h.invokeTextProtocol(callCtx, decision, protocol.ChatRequest{
		Model:     decision.ProviderModelID,
		MaxTokens: &maxTok,
		Messages: []protocol.ChatMessage{
			{Role: "system", Content: sysP},
			{Role: "user", Content: userP},
		},
	}, nil)
	elapsedMs := time.Since(start).Milliseconds()
	if err != nil || res == nil {
		run.Tracker.ReconcileWithPricing(resv, nil, run.GenInputPrice, run.GenOutputPrice, nil)
		run.DesignPhase = "failed"
		run.BaseReport.PlanningStatus = "planning_failed"
		run.StageReports = append(run.StageReports, recordStageUsage("fused_planning", 1, maxTok, "failed", nil, elapsedMs, "", false, "upstream error"))
		return "", http.StatusBadGateway, fmt.Sprintf("fused planning failed: %v", err)
	}
	run.Tracker.ReconcileWithPricing(resv, res.Usage, run.GenInputPrice, run.GenOutputPrice, nil)

	truncated := protocol.IsTruncatedFinishReason(res.FinishReason)
	if truncated {
		run.DesignPhase = "failed"
		run.BaseReport.PlanningStatus = "planning_failed"
		run.StageReports = append(run.StageReports, recordStageUsage("fused_planning", 1, maxTok, "truncated", res.Usage, elapsedMs, res.FinishReason, true, "truncated"))
		return "", http.StatusBadGateway, "fused planning output truncated"
	}

	parsedBrief, parsedSpec, parseErr := parseFusedPlanningOutput(res.Text, run.DurationSec, run.AspectRatio, genIn, analysis)
	if parseErr != nil {
		run.DesignPhase = "failed"
		run.BaseReport.PlanningStatus = "planning_failed"
		run.StageReports = append(run.StageReports, recordStageUsage("fused_planning", 1, maxTok, "failed", res.Usage, elapsedMs, res.FinishReason, false, parseErr.Error()))
		return "", http.StatusBadGateway, parseErr.Error()
	}

	run.CreativeBrief = parsedBrief
	run.Spec = parsedSpec
	run.BaseReport.PlanningStatus = "planning_succeeded"
	run.StageReports = append(run.StageReports, recordStageUsage("fused_planning", 1, maxTok, "planning_succeeded", res.Usage, elapsedMs, res.FinishReason, false, ""))

	// Determine adaptive Styleframe count while reserving mandatory Implementing headroom.
	sfCount := motionagent.TargetStyleframeCount(run.Mode, analysis, run.Tracker.RemainingCalls(), run.GenCapabilities.SupportsVision)
	if sfCount == 0 {
		run.DesignPhase = "ready_to_implement"
		if run.Mode != "fast" {
			run.DesignRevisions = append(run.DesignRevisions, motionagent.DesignRevisionEvent{
				Version:   len(run.DesignRevisions) + 1,
				Timestamp: time.Now().UTC().Format(time.RFC3339),
				Stage:     "styleframe",
				Reason:    "styleframe_skipped_complexity_or_budget",
				ToStatus:  "brief_only",
				Detail:    fmt.Sprintf("remainingCalls=%d complexity=%s", run.Tracker.RemainingCalls(), analysis.Complexity),
			})
		}
		return "implement", http.StatusOK, ""
	}

	candID := "concept-a"
	if run.Exploration != nil && run.Exploration.SelectedCandidateID != "" {
		candID = run.Exploration.SelectedCandidateID
	}
	sfSpecs := motionagent.PlanStyleframeSpecs(sfCount, candID, run.AspectRatio, run.CreativeBrief, run.Spec, analysis)
	artifacts := make([]motionagent.StyleframeArtifact, 0, len(sfSpecs))
	for _, sfSpec := range sfSpecs {
		// Always guarantee at least 2 calls remain before generating a Styleframe (1 sf gen + 1 mandatory implement).
		if !run.Tracker.CanAffordCalls(2) {
			run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, "skipped remaining styleframe to reserve implementing budget")
			break
		}
		html, sfErr := h.generateStyleframeHTMLLocked(ctx, run, sfSpec, nil, 1)
		if sfErr != nil || html == "" {
			run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, fmt.Sprintf("styleframe %s generation failed: %v", sfSpec.StyleframeID, sfErr))
			continue
		}
		tech := critic.RunStyleframeTechnicalCheck(html)
		art := motionagent.StyleframeArtifact{
			Spec:         sfSpec,
			Version:      1,
			HTML:         html,
			HTMLSHA256:   motionagent.HashHTML(html),
			RenderStatus: "pending",
			Technical:    tech,
			ReviewStatus: "pending",
		}
		if h.assets != nil {
			if htmlAst, err := h.assets.SaveFromBytes(ctx, []byte(html), fmt.Sprintf("%s-v1.html", sfSpec.StyleframeID), "text/html", "motion_styleframe_html"); err == nil {
				art.HTMLAssetID = htmlAst.ID
			}
		}
		if !tech.Passed {
			art.RenderStatus = "render_failed"
			art.ReviewStatus = "failed"
			run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, fmt.Sprintf("styleframe %s failed Layer 1 technical check", sfSpec.StyleframeID))
		}
		artifacts = append(artifacts, art)
	}
	run.Styleframes = artifacts

	nextAct := resolveNextActionAfterStyleframesLocked(run)
	return nextAct, http.StatusOK, ""
}

func (h *Handlers) generateStyleframeHTMLLocked(
	ctx context.Context,
	run *motionagent.QualityRun,
	sfSpec motionagent.StyleframeSpec,
	priorDefects []string,
	version int,
) (string, error) {
	decision, err := h.routing.Resolve(ctx, router.Request{
		Modality:   "text",
		RouteMode:  run.GenRouteMode,
		ProviderID: run.GenProviderID,
		ChannelID:  run.GenChannelID,
		ModelID:    run.GenModelID,
	})
	if err != nil {
		return "", err
	}
	ensureMotionTimeoutForTask(decision, run.Mode, run.BaseReport.TaskAnalysis.Complexity)

	sysP, userP, fp := (motionagent.PromptBuilder{}).BuildStyleframePrompts(run.Language, sfSpec, run.CreativeBrief, run.Spec, run.LogoURL, priorDefects)
	run.PromptFootprints = append(run.PromptFootprints, fp)

	sfTok := 6144
	if run.Tracker.Plan().Implementing.MaxOutputTokens > 0 && run.Tracker.Plan().Implementing.MaxOutputTokens < sfTok {
		sfTok = run.Tracker.Plan().Implementing.MaxOutputTokens
	}
	resv, budErr := run.Tracker.Reserve("styleframe_gen", sfTok)
	if budErr != nil {
		return "", budErr
	}

	callCtx, cancelCall := run.DeriveCallContext(ctx)
	defer cancelCall()

	maxTok := resv.GrantedOutputTokens
	start := time.Now()
	res, invErr := h.invokeTextProtocol(callCtx, decision, protocol.ChatRequest{
		Model:     decision.ProviderModelID,
		MaxTokens: &maxTok,
		Messages: []protocol.ChatMessage{
			{Role: "system", Content: sysP},
			{Role: "user", Content: userP},
		},
	}, nil)
	elapsedMs := time.Since(start).Milliseconds()
	if invErr != nil || res == nil {
		run.Tracker.ReconcileWithPricing(resv, nil, run.GenInputPrice, run.GenOutputPrice, nil)
		run.StageReports = append(run.StageReports, recordStageUsage("styleframe_gen", version, maxTok, "failed", nil, elapsedMs, "", false, "upstream error"))
		return "", fmt.Errorf("styleframe generation call failed: %w", invErr)
	}
	run.Tracker.ReconcileWithPricing(resv, res.Usage, run.GenInputPrice, run.GenOutputPrice, nil)
	truncated := protocol.IsTruncatedFinishReason(res.FinishReason)
	html := motionruntime.SanitizeAndWrapHTML(res.Text)
	st := "succeeded"
	if truncated || html == "" {
		st = "failed"
	}
	run.StageReports = append(run.StageReports, recordStageUsage("styleframe_gen", version, maxTok, st, res.Usage, elapsedMs, res.FinishReason, truncated, ""))
	if truncated || html == "" {
		return "", fmt.Errorf("styleframe HTML empty or truncated (finish_reason=%s)", res.FinishReason)
	}
	return html, nil
}

func (h *Handlers) runStyleframeCritiqueLocked(
	ctx context.Context,
	run *motionagent.QualityRun,
	sf *motionagent.StyleframeArtifact,
	decoded *critic.DecodedStyleframeImage,
) (*motionagent.StyleframeCritiqueReport, error) {
	decision, err := h.routing.Resolve(ctx, router.Request{
		Modality:   "text",
		RouteMode:  run.GenRouteMode,
		ProviderID: run.GenProviderID,
		ChannelID:  run.GenChannelID,
		ModelID:    run.GenModelID,
	})
	if err != nil {
		return nil, err
	}
	ensureMotionTimeout(decision)

	resv, budErr := run.Tracker.Reserve("styleframe_critique", 1536)
	if budErr != nil {
		return nil, budErr
	}

	sysP, userP := (motionagent.PromptBuilder{}).BuildStyleframeCritiquePrompts(run.Language, sf.Spec, run.CreativeBrief)
	callCtx, cancelCall := run.DeriveCallContext(ctx)
	defer cancelCall()

	maxTok := resv.GrantedOutputTokens
	chatReq := protocol.ChatRequest{
		Model:     decision.ProviderModelID,
		MaxTokens: &maxTok,
		Messages: []protocol.ChatMessage{
			{Role: "system", Content: sysP},
			{
				Role:    "user",
				Content: userP,
				Images: []protocol.ImageInput{{
					MimeType: decoded.MimeType,
					Base64:   decoded.Base64,
					FileName: sf.Spec.StyleframeID + ".jpg",
				}},
			},
		},
	}
	if strings.EqualFold(decision.ProtocolType, openai.ProtocolResponses) {
		chatReq.ResponseFormat = &protocol.ResponseFormat{
			Type:   "json_schema",
			Name:   "canvloom_styleframe_critique",
			Strict: true,
			Schema: motionagent.StyleframeCritiqueJSONSchema(),
		}
	}

	start := time.Now()
	res, invErr := h.invokeTextProtocol(callCtx, decision, chatReq, nil)
	elapsedMs := time.Since(start).Milliseconds()
	if invErr != nil || res == nil {
		run.Tracker.ReconcileWithPricing(resv, nil, run.GenInputPrice, run.GenOutputPrice, nil)
		run.StageReports = append(run.StageReports, recordStageUsage("styleframe_critique", sf.Version, maxTok, "failed", nil, elapsedMs, "", false, "upstream error"))
		return nil, fmt.Errorf("styleframe critique call failed: %w", invErr)
	}
	run.Tracker.ReconcileWithPricing(resv, res.Usage, run.GenInputPrice, run.GenOutputPrice, nil)
	parsed, parseErr := motionagent.ParseStyleframeCritique(res.Text, res.Refusal, decision.ProviderModelID)
	if parseErr != nil {
		run.StageReports = append(run.StageReports, recordStageUsage("styleframe_critique", sf.Version, maxTok, "failed", res.Usage, elapsedMs, res.FinishReason, false, parseErr.Error()))
		return nil, parseErr
	}
	parsed.Usage = res.Usage
	run.StageReports = append(run.StageReports, recordStageUsage("styleframe_critique", sf.Version, maxTok, parsed.EvaluationStatus, res.Usage, elapsedMs, res.FinishReason, false, ""))
	return parsed, nil
}

func (h *Handlers) persistDesignEvidenceLocked(ctx context.Context, run *motionagent.QualityRun) {
	if h.assets == nil || !run.CreativeDesignEnabled {
		return
	}
	snapshot := map[string]any{
		"runId":                    run.RunID,
		"mode":                     run.Mode,
		"designPhase":              run.DesignPhase,
		"exploration":              run.Exploration,
		"creativeBrief":            run.CreativeBrief,
		"frozenArtDirection":       run.FrozenArtDirection,
		"styleframes":              run.Styleframes,
		"designRevisions":          run.DesignRevisions,
		"consistencyReport":        run.ConsistencyReport,
		"promptFootprints":         run.PromptFootprints,
		"styleframeImagesAttached": run.StyleframeImagesAttached,
	}
	b, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return
	}
	if ast, saveErr := h.assets.SaveFromBytes(ctx, b, fmt.Sprintf("design-evidence-%s.json", run.RunID), "application/json", "motion_design_evidence"); saveErr == nil {
		run.DesignEvidenceAssetID = ast.ID
	}
}

func resolveNextActionAfterStyleframesLocked(run *motionagent.QualityRun) string {
	for _, sf := range run.Styleframes {
		if sf.RenderStatus == "pending" {
			run.DesignPhase = "awaiting_styleframes"
			return "render_styleframes"
		}
	}
	run.DesignPhase = "ready_to_implement"
	return "implement"
}

func buildDesignRunResponse(run *motionagent.QualityRun, rep *motionagent.RunReport, nextAction string) gin.H {
	pendingHTML := make([]gin.H, 0, len(run.Styleframes))
	for _, sf := range run.Styleframes {
		item := gin.H{
			"styleframeId": sf.Spec.StyleframeID,
			"version":      sf.Version,
			"htmlSha256":   sf.HTMLSHA256,
			"renderStatus": sf.RenderStatus,
			"spec":         sf.Spec,
		}
		if sf.RenderStatus == "pending" {
			item["html"] = sf.HTML
		}
		pendingHTML = append(pendingHTML, item)
	}
	return gin.H{
		"runId":                 run.RunID,
		"status":                rep.Status,
		"designPhase":           run.DesignPhase,
		"nextAction":            nextAction,
		"exploration":           run.Exploration,
		"creativeBrief":         run.CreativeBrief,
		"spec":                  run.Spec,
		"styleframes":           run.Styleframes,
		"styleframePayloads":    pendingHTML,
		"frozenArtDirection":    run.FrozenArtDirection,
		"designEvidenceAssetId": run.DesignEvidenceAssetID,
		"runReport":             rep,
	}
}

func parseFusedPlanningOutput(raw string, dur int, ratio string, in motionagent.GenerateInput, analysis motionagent.TaskAnalysis) (*motionagent.CreativeBrief, *spec.MotionSpec, error) {
	s := strings.TrimSpace(raw)
	if start := strings.Index(s, "{"); start >= 0 {
		if end := strings.LastIndex(s, "}"); end > start {
			s = s[start : end+1]
		}
	}
	var fused fusedPlanningJSON
	if err := json.Unmarshal([]byte(s), &fused); err != nil {
		return nil, nil, fmt.Errorf("parse fused planning JSON: %w", err)
	}
	if fused.Spec == nil {
		// Fallback: maybe the model returned a raw MotionSpec JSON directly.
		sp, spErr := spec.ParseSpecJSON(raw, dur, ratio)
		if spErr != nil {
			return nil, nil, fmt.Errorf("fused planning missing spec: %w", spErr)
		}
		fused.Spec = sp
	} else {
		fused.Spec.Normalize(dur, ratio)
		fused.Spec.SanitizeReferences(nil)
		if err := fused.Spec.Validate(); err != nil {
			return nil, nil, fmt.Errorf("fused planning invalid spec: %w", err)
		}
	}
	if fused.CreativeBrief == nil {
		fused.CreativeBrief = &motionagent.CreativeBrief{
			SchemaVersion: "1.0",
			Version:       1,
			CandidateID:   "concept-a",
			Objective:     fused.Spec.Intent.Objective,
			CoreConcept:   fused.Spec.ArtDirection.Concept,
			Subjects:      []motionagent.SubjectContract{{Name: fused.Spec.Title, Structure: fused.Spec.ArtDirection.Concept, AppearanceAnchor: fused.Spec.ArtDirection.Concept}},
		}
		for idx, hexC := range fused.Spec.ArtDirection.Palette {
			role := "accent"
			if idx == 0 {
				role = "background"
			} else if idx == 1 {
				role = "primary"
			}
			fused.CreativeBrief.ArtDirection.Palette = append(fused.CreativeBrief.ArtDirection.Palette, motionagent.PaletteRole{Role: role, Hex: hexC})
		}
	}
	if errs := fused.CreativeBrief.NormalizeAndValidate(in, analysis); len(errs) > 0 {
		return nil, nil, fmt.Errorf("fused planning invalid creativeBrief: %s", strings.Join(errs, "; "))
	}
	return fused.CreativeBrief, fused.Spec, nil
}

func minIntLocal(a, b int) int {
	if a < b {
		return a
	}
	return b
}
