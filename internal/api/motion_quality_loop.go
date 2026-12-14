package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	motionagent "github.com/apizeno/Canvloom/internal/motion/agent"
	"github.com/apizeno/Canvloom/internal/motion/critic"
	motionruntime "github.com/apizeno/Canvloom/internal/motion/runtime"
	"github.com/apizeno/Canvloom/internal/protocol"
	"github.com/apizeno/Canvloom/internal/router"
	"github.com/apizeno/Canvloom/internal/usage"
	"github.com/gin-gonic/gin"
)

type critiqueRouteReq struct {
	RouteMode                string   `json:"routeMode,omitempty"`
	ProviderID               string   `json:"providerId,omitempty"`
	ChannelID                string   `json:"channelId,omitempty"`
	Model                    string   `json:"model,omitempty"`
	VisionEnabled            *bool    `json:"visionEnabled,omitempty"`
	InputPricePerMillionUSD  *float64 `json:"inputPricePerMillionUsd,omitempty"`
	OutputPricePerMillionUSD *float64 `json:"outputPricePerMillionUsd,omitempty"`
}

type motionRunCritiqueReq struct {
	RevisionID     string                      `json:"revisionId"`
	HTMLSHA256     string                      `json:"htmlSha256"`
	IdempotencyKey string                      `json:"idempotencyKey,omitempty"`
	Capture        *critic.RenderCaptureResult `json:"capture"`
	CritiqueRoute  *critiqueRouteReq           `json:"critiqueRoute,omitempty"`
}

type motionRunRepairReq struct {
	ParentRevisionID string `json:"parentRevisionId"`
	IdempotencyKey   string `json:"idempotencyKey,omitempty"`
}

type motionRunFinalizeReq struct {
	Action string `json:"action,omitempty"` // finalize | accept_draft | cancel
}

func (h *Handlers) lookupModelPricing(ctx context.Context, providerID, channelID, providerModelID string) (*float64, *float64) {
	if h.models == nil {
		return nil, nil
	}
	items, err := h.models.List(ctx, "text")
	if err != nil {
		return nil, nil
	}
	for _, m := range items {
		if m.ProviderID == providerID && m.ChannelID == channelID && m.ProviderModelID == providerModelID {
			if m.PriceInputPer1M > 0 || m.PriceOutputPer1M > 0 {
				in := m.PriceInputPer1M
				out := m.PriceOutputPer1M
				return &in, &out
			}
			return nil, nil
		}
	}
	return nil, nil
}

func buildRunCallContext(parent context.Context, deadline time.Time) (context.Context, context.CancelFunc) {
	if deadline.IsZero() {
		return parent, func() {}
	}
	return context.WithDeadline(parent, deadline)
}

func writeCachedOrStore(c *gin.Context, run *motionagent.QualityRun, cacheKey string, statusCode int, payload any) {
	b, err := json.Marshal(payload)
	if err == nil && cacheKey != "" {
		run.IdempotencyCache[cacheKey] = b
	}
	c.Data(statusCode, "application/json; charset=utf-8", b)
}

func recordStageUsage(
	stage string,
	attempt int,
	planned int,
	status string,
	u *protocol.Usage,
	elapsedMs int64,
	finishReason string,
	truncated bool,
	note string,
) motionagent.StageExecutionReport {
	rep := motionagent.StageExecutionReport{
		Stage:               stage,
		Attempt:             attempt,
		Status:              status,
		PlannedOutputTokens: planned,
		DurationMs:          elapsedMs,
		FinishReason:        finishReason,
		Truncated:           truncated,
		Note:                note,
	}
	if u != nil {
		in := u.PromptTokens
		out := u.CompletionTokens
		tot := u.TotalTokens
		if tot == 0 && (in > 0 || out > 0) {
			tot = in + out
		}
		rep.InputTokens = &in
		rep.OutputTokens = &out
		rep.TotalTokens = &tot
		if u.ReasoningTokens > 0 {
			rt := u.ReasoningTokens
			rep.ReasoningTokens = &rt
		}
	}
	return rep
}

// CritiqueMotionRun executes authoritative Q2 visual critique for a specific revision of a QualityRun,
// sharing the run's BudgetTracker, wall-time deadline, idempotency cache, and CandidateSelector.
func (h *Handlers) CritiqueMotionRun(c *gin.Context) {
	runID := strings.TrimSpace(c.Param("runId"))
	run, err := h.qualityRuns.Get(runID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": motionagent.RunStatusFailed, "error": err.Error()})
		return
	}

	var body motionRunCritiqueReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "error": "invalid request body"})
		return
	}

	run.Lock()
	defer run.Unlock()

	if body.IdempotencyKey != "" {
		cacheKey := fmt.Sprintf("critique:%s:%s", strings.TrimSpace(body.RevisionID), strings.TrimSpace(body.IdempotencyKey))
		if cached, ok := run.IdempotencyCache[cacheKey]; ok {
			c.Data(http.StatusOK, "application/json; charset=utf-8", cached)
			return
		}
	}

	if run.Canceled {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrRunCanceled.Error(), "runReport": run.BuildRunReportLocked()})
		return
	}
	if run.Finalized {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrRunFinalized.Error(), "runReport": run.BuildRunReportLocked()})
		return
	}

	revID := strings.TrimSpace(body.RevisionID)
	if revID == "" {
		revID = run.ActiveRevisionID
	}
	rev := run.FindRevision(revID)
	if rev == nil {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrRevisionMismatch.Error()})
		return
	}
	if strings.TrimSpace(body.HTMLSHA256) != "" && strings.TrimSpace(body.HTMLSHA256) != rev.HTMLSHA256 {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrRevisionMismatch.Error()})
		return
	}

	cacheKey := ""
	if body.IdempotencyKey != "" {
		cacheKey = fmt.Sprintf("critique:%s:%s", rev.RevisionID, strings.TrimSpace(body.IdempotencyKey))
	}

	if body.Capture == nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "error": "capture result is required"})
		return
	}

	capStatus := strings.ToLower(strings.TrimSpace(body.Capture.Status))
	if capStatus == "" {
		capStatus = "succeeded"
	}
	rev.RenderStatus = capStatus
	rev.Capture = body.Capture

	// Distinguish actual browser render failure (ineligible) from screenshot capture failure (degraded draft).
	if capStatus == "render_failed" {
		rev.Eligible = false
		promoted, selReason := run.RefreshSelectionLocked(rev.RevisionID)
		run.StopReason = critic.SanitizeDiagnosticText(body.Capture.FailureReason)
		if run.StopReason == "" {
			run.StopReason = "browser render failed for candidate revision"
		}
		if run.SelectedRevision() == nil {
			run.QualityLoopStatus = "failed"
		} else {
			run.QualityLoopStatus = "best_effort_draft"
		}
		rep := run.BuildRunReportLocked()
		code := http.StatusOK
		if rep.Status == motionagent.RunStatusFailed {
			code = http.StatusBadGateway
		}
		writeCachedOrStore(c, run, cacheKey, code, gin.H{
			"runId":              run.RunID,
			"revisionId":         rev.RevisionID,
			"status":             rep.Status,
			"promoted":           promoted,
			"shouldRepair":       false,
			"selectedRevisionId": run.SelectedRevisionID,
			"rolledBack":         run.RolledBack,
			"selectionReason":    selReason,
			"stopReason":         run.StopReason,
			"runReport":          rep,
		})
		return
	}

	if capStatus == "capture_failed" || capStatus == "timeout" || len(body.Capture.Frames) == 0 {
		run.QualityLoopStatus = "degraded_capture"
		run.StopReason = critic.SanitizeDiagnosticText(body.Capture.FailureReason)
		if run.StopReason == "" {
			run.StopReason = fmt.Sprintf("screenshot capture incomplete (%s); visual critique skipped", capStatus)
		}
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, run.StopReason)
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, http.StatusOK, gin.H{
			"runId":              run.RunID,
			"revisionId":         rev.RevisionID,
			"status":             rep.Status,
			"promoted":           false,
			"shouldRepair":       false,
			"selectedRevisionId": run.SelectedRevisionID,
			"rolledBack":         run.RolledBack,
			"selectionReason":    run.SelectionReason,
			"stopReason":         run.StopReason,
			"runReport":          rep,
		})
		return
	}

	images, valErr := critic.ValidateAndDecodeCapture(body.Capture, run.Mode)
	if valErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "error": valErr.Error()})
		return
	}

	// Resolve critic model route (explicit critiqueRoute or fallback to run's generation route).
	critRoute := router.Request{
		Modality:   "text",
		RouteMode:  run.GenRouteMode,
		ProviderID: run.GenProviderID,
		ChannelID:  run.GenChannelID,
		ModelID:    run.GenModelID,
	}
	var critCapOverride *motionagent.ModelCapabilities
	var critInPrice, critOutPrice *float64
	sameAsGen := true

	if body.CritiqueRoute != nil && (body.CritiqueRoute.Model != "" || body.CritiqueRoute.ProviderID != "" || body.CritiqueRoute.RouteMode != "" || body.CritiqueRoute.VisionEnabled != nil) {
		if body.CritiqueRoute.RouteMode != "" {
			critRoute.RouteMode = body.CritiqueRoute.RouteMode
		}
		if body.CritiqueRoute.ProviderID != "" {
			critRoute.ProviderID = body.CritiqueRoute.ProviderID
			sameAsGen = false
		}
		if body.CritiqueRoute.ChannelID != "" {
			critRoute.ChannelID = body.CritiqueRoute.ChannelID
			sameAsGen = false
		}
		if body.CritiqueRoute.Model != "" {
			critRoute.ModelID = body.CritiqueRoute.Model
			sameAsGen = body.CritiqueRoute.Model == run.GenModelID && critRoute.ProviderID == run.GenProviderID && critRoute.ChannelID == run.GenChannelID
		}
		if body.CritiqueRoute.VisionEnabled != nil {
			critCapOverride = &motionagent.ModelCapabilities{VisionEnabled: body.CritiqueRoute.VisionEnabled}
		}
		critInPrice = body.CritiqueRoute.InputPricePerMillionUSD
		critOutPrice = body.CritiqueRoute.OutputPricePerMillionUSD
	} else if !run.GenCapabilities.SupportsVision {
		// Propagate explicit vision-disabled setting from GenerateMotion.
		dis := false
		critCapOverride = &motionagent.ModelCapabilities{VisionEnabled: &dis}
	}

	decision, err := h.routing.Resolve(c.Request.Context(), critRoute)
	if err != nil {
		run.QualityLoopStatus = "degraded_critique_error"
		run.StopReason = "unable to resolve visual critique model route"
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, run.StopReason)
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, http.StatusOK, gin.H{
			"runId": run.RunID, "revisionId": rev.RevisionID, "status": rep.Status,
			"shouldRepair": false, "selectedRevisionId": run.SelectedRevisionID,
			"stopReason": run.StopReason, "runReport": rep,
		})
		return
	}
	ensureMotionTimeout(decision)

	// Multi-model pricing isolation (P0): NEVER apply generator pricing to a different critic model!
	if critInPrice == nil || critOutPrice == nil {
		dbIn, dbOut := h.lookupModelPricing(c.Request.Context(), decision.ProviderID, decision.ChannelID, decision.ProviderModelID)
		if critInPrice == nil {
			critInPrice = dbIn
		}
		if critOutPrice == nil {
			critOutPrice = dbOut
		}
	}
	if sameAsGen && decision.ProviderModelID == run.GenModelID && decision.ProviderID == run.GenProviderID && decision.ChannelID == run.GenChannelID {
		if critInPrice == nil {
			critInPrice = run.GenInputPrice
		}
		if critOutPrice == nil {
			critOutPrice = run.GenOutputPrice
		}
	}

	// Vision capability gate: never send images to non-vision model or silently switch models.
	criticCaps := motionagent.ResolveModelCapabilities(decision.ProviderModelID, decision.ProtocolType, critCapOverride)
	if !criticCaps.SupportsVision {
		noVisReport := &critic.VisualCritiqueReport{
			SchemaVersion:     critic.VisualCritiqueSchemaVersion,
			EvaluationStatus:  "not_evaluated",
			Technical:         rev.Technical,
			Coverage:          []string{},
			ArtisticScore:     nil,
			Passed:            false,
			Defects:           []critic.VisualDefect{},
			Summary:           "Selected model does not support vision input; artistic quality was not evaluated.",
			ReviewLimitations: []string{"No vision-capable model configured or vision input explicitly disabled."},
			Model:             decision.ProviderModelID,
			RouteMode:         decision.RouteMode,
			SampledFrameCount: len(body.Capture.Frames),
		}
		rev.Critique = noVisReport
		run.QualityLoopStatus = "degraded_no_vision"
		run.StopReason = "selected model does not support vision input"
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, run.StopReason)
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, http.StatusOK, gin.H{
			"runId":              run.RunID,
			"revisionId":         rev.RevisionID,
			"status":             rep.Status,
			"critique":           noVisReport,
			"shouldRepair":       false,
			"selectedRevisionId": run.SelectedRevisionID,
			"rolledBack":         run.RolledBack,
			"selectionReason":    run.SelectionReason,
			"stopReason":         run.StopReason,
			"runReport":          rep,
		})
		return
	}

	// Reserve on the SHARED cross-request BudgetTracker.
	critTokens := run.Tracker.Plan().Critique.MaxOutputTokens
	if critTokens <= 0 {
		critTokens = 3072
	}
	if criticCaps.MaxOutputTokens > 0 && critTokens > criticCaps.MaxOutputTokens {
		critTokens = criticCaps.MaxOutputTokens
	}
	resv, budErr := run.Tracker.Reserve("visual-critique", critTokens)
	if budErr != nil {
		run.QualityLoopStatus = "degraded_budget"
		run.StopReason = budErr.Error()
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, budErr.Error())
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, http.StatusOK, gin.H{
			"runId":              run.RunID,
			"revisionId":         rev.RevisionID,
			"status":             rep.Status,
			"shouldRepair":       false,
			"selectedRevisionId": run.SelectedRevisionID,
			"rolledBack":         run.RolledBack,
			"selectionReason":    run.SelectionReason,
			"stopReason":         run.StopReason,
			"runReport":          rep,
		})
		return
	}

	var priorDefects []critic.VisualDefect
	if rev.ParentID != "" {
		if parent := run.FindRevision(rev.ParentID); parent != nil && parent.Critique != nil {
			priorDefects = parent.Critique.Defects
		}
	}

	sysPrompt, userPrompt := critic.BuildVisualCritiquePrompts(
		run.Language, run.Prompt, run.AspectRatio, run.DurationSec,
		run.Spec, rev.Technical, body.Capture, priorDefects,
	)

	callCtx, cancelCall := buildRunCallContext(c.Request.Context(), run.Deadline)
	defer cancelCall()

	maxTok := resv.GrantedOutputTokens
	start := time.Now()
	res, invokeErr := h.invokeTextProtocol(callCtx, decision, protocol.ChatRequest{
		Model:     decision.ProviderModelID,
		MaxTokens: &maxTok,
		Messages: []protocol.ChatMessage{
			{Role: "system", Content: sysPrompt},
			{Role: "user", Content: userPrompt, Images: images},
		},
	}, nil)
	elapsedMs := time.Since(start).Milliseconds()

	if invokeErr != nil || res == nil {
		run.Tracker.ReconcileWithPricing(resv, nil, critInPrice, critOutPrice, nil)
		run.StageReports = append(run.StageReports, recordStageUsage("visual-critique", rev.Round+1, maxTok, "failed", nil, elapsedMs, "", false, "upstream visual critique error"))
		h.usage.Log(c.Request.Context(), usage.Input{
			ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
			ModelID: decision.ProviderModelID, Modality: "text", RouteMode: decision.RouteMode,
			Status: motionagent.RunStatusFailed, DurationMs: elapsedMs,
		})
		run.QualityLoopStatus = "degraded_critique_error"
		run.StopReason = "visual critique upstream error"
		if errors.Is(invokeErr, context.DeadlineExceeded) {
			run.QualityLoopStatus = "degraded_budget"
			run.StopReason = "visual critique hit run wall-time deadline"
		}
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, run.StopReason)
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, http.StatusOK, gin.H{
			"runId": run.RunID, "revisionId": rev.RevisionID, "status": rep.Status,
			"shouldRepair": false, "selectedRevisionId": run.SelectedRevisionID,
			"rolledBack": run.RolledBack, "stopReason": run.StopReason, "runReport": rep,
		})
		return
	}

	run.Tracker.ReconcileWithPricing(resv, res.Usage, critInPrice, critOutPrice, nil)
	var pt, ct, tt int
	if res.Usage != nil {
		pt, ct, tt = res.Usage.PromptTokens, res.Usage.CompletionTokens, res.Usage.TotalTokens
	}
	truncated := protocol.IsTruncatedFinishReason(res.FinishReason)
	timestamps := make([]float64, 0, len(body.Capture.Frames))
	for _, f := range body.Capture.Frames {
		timestamps = append(timestamps, f.TimeSec)
	}

	visReport, parseErr := critic.ParseVisualCritique(res.Text, rev.Technical, run.Language, critic.DefaultVisualPassThreshold, truncated, timestamps)
	if parseErr != nil {
		run.StageReports = append(run.StageReports, recordStageUsage("visual-critique", rev.Round+1, maxTok, "failed", res.Usage, elapsedMs, res.FinishReason, truncated, parseErr.Error()))
		h.usage.Log(c.Request.Context(), usage.Input{
			ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
			ModelID: decision.ProviderModelID, Modality: "text", RouteMode: decision.RouteMode,
			Status: motionagent.RunStatusFailed, DurationMs: elapsedMs,
			PromptTokens: pt, CompletionTokens: ct, TotalTokens: tt,
		})
		if visReport != nil {
			visReport.Model = decision.ProviderModelID
			visReport.RouteMode = decision.RouteMode
			rev.Critique = visReport
		}
		run.QualityLoopStatus = "degraded_critique_error"
		run.StopReason = critic.SanitizeDiagnosticText(parseErr.Error())
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, run.StopReason)
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, http.StatusOK, gin.H{
			"runId": run.RunID, "revisionId": rev.RevisionID, "status": rep.Status,
			"critique": visReport, "shouldRepair": false, "selectedRevisionId": run.SelectedRevisionID,
			"rolledBack": run.RolledBack, "stopReason": run.StopReason, "runReport": rep,
		})
		return
	}

	visReport.Model = decision.ProviderModelID
	visReport.RouteMode = decision.RouteMode
	visReport.Usage = res.Usage
	rev.Critique = visReport

	usageStatus := motionagent.RunStatusSucceeded
	if visReport.EvaluationStatus != "evaluated" {
		usageStatus = motionagent.RunStatusDegraded
	}
	run.StageReports = append(run.StageReports, recordStageUsage("visual-critique", rev.Round+1, maxTok, visReport.EvaluationStatus, res.Usage, elapsedMs, res.FinishReason, false, ""))
	h.usage.Log(c.Request.Context(), usage.Input{
		ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
		ModelID: decision.ProviderModelID, Modality: "text", RouteMode: decision.RouteMode,
		Status: usageStatus, DurationMs: elapsedMs,
		PromptTokens: pt, CompletionTokens: ct, TotalTokens: tt,
	})

	promoted, selReason := run.RefreshSelectionLocked(rev.RevisionID)
	repairPlan := (motionagent.RepairPlanner{}).BuildPlan(visReport)
	rev.RepairPlan = &repairPlan

	snap := run.Tracker.Snapshot()
	canRepair := promoted &&
		repairPlan.ShouldRepair &&
		run.RoundsCompleted < run.MaxRepairRounds &&
		!snap.Exhausted &&
		(run.Deadline.IsZero() || time.Now().Before(run.Deadline))

	switch {
	case visReport.Passed && promoted:
		run.QualityLoopStatus = "passed"
		run.StopReason = "visual critique passed quality threshold"
	case canRepair:
		run.QualityLoopStatus = "pending"
		run.StopReason = ""
	case !promoted && rev.Round > 0:
		run.QualityLoopStatus = "best_effort_draft"
		run.StopReason = selReason
	case snap.Exhausted:
		run.QualityLoopStatus = "degraded_budget"
		run.StopReason = snap.ExhaustedReason
	case run.RoundsCompleted >= run.MaxRepairRounds:
		run.QualityLoopStatus = "best_effort_draft"
		run.StopReason = "reached maximum repair rounds without full visual pass"
	default:
		run.QualityLoopStatus = "best_effort_draft"
		run.StopReason = repairPlan.SkipReason
	}

	rep := run.BuildRunReportLocked()
	writeCachedOrStore(c, run, cacheKey, http.StatusOK, gin.H{
		"runId":              run.RunID,
		"revisionId":         rev.RevisionID,
		"status":             rep.Status,
		"critique":           visReport,
		"repairPlan":         repairPlan,
		"promoted":           promoted,
		"shouldRepair":       canRepair,
		"selectedRevisionId": run.SelectedRevisionID,
		"rolledBack":         run.RolledBack,
		"selectionReason":    selReason,
		"stopReason":         run.StopReason,
		"runReport":          rep,
	})
}

// RepairMotionRun executes a bounded, targeted Q2 visual repair pass against a previously critiqued revision,
// sharing the run's BudgetTracker, enforcing Layer 1 technical hard-gates, and storing an immutable revision.
func (h *Handlers) RepairMotionRun(c *gin.Context) {
	runID := strings.TrimSpace(c.Param("runId"))
	run, err := h.qualityRuns.Get(runID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": motionagent.RunStatusFailed, "error": err.Error()})
		return
	}

	var body motionRunRepairReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "error": "invalid request body"})
		return
	}

	run.Lock()
	defer run.Unlock()

	parentID := strings.TrimSpace(body.ParentRevisionID)
	if parentID == "" {
		parentID = run.SelectedRevisionID
	}
	cacheKey := ""
	if body.IdempotencyKey != "" {
		cacheKey = fmt.Sprintf("repair:%s:%s", parentID, strings.TrimSpace(body.IdempotencyKey))
		if cached, ok := run.IdempotencyCache[cacheKey]; ok {
			c.Data(http.StatusOK, "application/json; charset=utf-8", cached)
			return
		}
	}

	if run.Canceled {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrRunCanceled.Error(), "runReport": run.BuildRunReportLocked()})
		return
	}
	if run.Finalized {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrRunFinalized.Error(), "runReport": run.BuildRunReportLocked()})
		return
	}

	parent := run.FindRevision(parentID)
	if parent == nil {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrRevisionMismatch.Error()})
		return
	}
	if run.RoundsCompleted >= run.MaxRepairRounds {
		run.QualityLoopStatus = "best_effort_draft"
		run.StopReason = motionagent.ErrRepairRoundLimitHit.Error()
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, http.StatusOK, gin.H{
			"runId": run.RunID, "eligible": false, "shouldRecapture": false,
			"selectedRevisionId": run.SelectedRevisionID, "rolledBack": run.RolledBack,
			"stopReason": run.StopReason, "status": rep.Status, "runReport": rep,
		})
		return
	}
	if parent.RepairPlan == nil || !parent.RepairPlan.ShouldRepair {
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, http.StatusOK, gin.H{
			"runId": run.RunID, "eligible": false, "shouldRecapture": false,
			"selectedRevisionId": run.SelectedRevisionID, "rolledBack": run.RolledBack,
			"stopReason": "parent revision has no actionable repair plan", "status": rep.Status, "runReport": rep,
		})
		return
	}

	repairTokens := run.Tracker.Plan().Repair.MaxOutputTokens
	if repairTokens <= 0 {
		repairTokens = 14336
	}
	resv, budErr := run.Tracker.Reserve("visual-repair", repairTokens)
	if budErr != nil {
		run.QualityLoopStatus = "degraded_budget"
		run.StopReason = budErr.Error()
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, budErr.Error())
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, http.StatusOK, gin.H{
			"runId": run.RunID, "eligible": false, "shouldRecapture": false,
			"selectedRevisionId": run.SelectedRevisionID, "rolledBack": run.RolledBack,
			"stopReason": run.StopReason, "status": rep.Status, "runReport": rep,
		})
		return
	}

	decision, err := h.routing.Resolve(c.Request.Context(), router.Request{
		Modality:   "text",
		RouteMode:  run.GenRouteMode,
		ProviderID: run.GenProviderID,
		ChannelID:  run.GenChannelID,
		ModelID:    run.GenModelID,
	})
	if err != nil {
		run.Tracker.ReconcileWithPricing(resv, nil, run.GenInputPrice, run.GenOutputPrice, nil)
		run.QualityLoopStatus = "best_effort_draft"
		run.StopReason = "unable to resolve repair model route"
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, http.StatusOK, gin.H{
			"runId": run.RunID, "eligible": false, "shouldRecapture": false,
			"selectedRevisionId": run.SelectedRevisionID, "rolledBack": run.RolledBack,
			"stopReason": run.StopReason, "status": rep.Status, "runReport": rep,
		})
		return
	}
	ensureMotionTimeoutForTask(decision, run.Mode, run.BaseReport.TaskAnalysis.Complexity)

	sysPrompt, userPrompt := (motionagent.RepairPlanner{}).BuildTargetedRepairPrompts(
		run.Language, run.Prompt, run.AspectRatio, run.DurationSec,
		parent.HTML, run.Spec, *parent.RepairPlan,
	)

	callCtx, cancelCall := buildRunCallContext(c.Request.Context(), run.Deadline)
	defer cancelCall()

	maxTok := resv.GrantedOutputTokens
	start := time.Now()
	res, invokeErr := h.invokeTextProtocol(callCtx, decision, protocol.ChatRequest{
		Model:     decision.ProviderModelID,
		MaxTokens: &maxTok,
		Messages: []protocol.ChatMessage{
			{Role: "system", Content: sysPrompt},
			{Role: "user", Content: userPrompt},
		},
	}, nil)
	elapsedMs := time.Since(start).Milliseconds()

	nextRound := run.RoundsCompleted + 1
	revID := fmt.Sprintf("rev-%03d", len(run.Revisions))

	if invokeErr != nil || res == nil {
		run.Tracker.ReconcileWithPricing(resv, nil, run.GenInputPrice, run.GenOutputPrice, nil)
		run.RoundsCompleted = nextRound
		run.RolledBack = true
		run.QualityLoopStatus = "best_effort_draft"
		run.StopReason = "targeted repair upstream call failed; rolled back to previous best"
		if errors.Is(invokeErr, context.DeadlineExceeded) {
			run.QualityLoopStatus = "degraded_budget"
			run.StopReason = "targeted repair hit run wall-time deadline; rolled back to previous best"
		}
		run.StageReports = append(run.StageReports, recordStageUsage("visual-repair", nextRound, maxTok, "failed", nil, elapsedMs, "", false, run.StopReason))
		h.usage.Log(c.Request.Context(), usage.Input{
			ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
			ModelID: decision.ProviderModelID, Modality: "text", RouteMode: decision.RouteMode,
			Status: motionagent.RunStatusFailed, DurationMs: elapsedMs,
		})
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, http.StatusOK, gin.H{
			"runId": run.RunID, "revisionId": revID, "eligible": false, "shouldRecapture": false,
			"selectedRevisionId": run.SelectedRevisionID, "rolledBack": run.RolledBack,
			"stopReason": run.StopReason, "status": rep.Status, "runReport": rep,
		})
		return
	}

	run.Tracker.ReconcileWithPricing(resv, res.Usage, run.GenInputPrice, run.GenOutputPrice, nil)
	var pt, ct, tt int
	if res.Usage != nil {
		pt, ct, tt = res.Usage.PromptTokens, res.Usage.CompletionTokens, res.Usage.TotalTokens
	}
	truncated := protocol.IsTruncatedFinishReason(res.FinishReason)
	repairedHTML := motionruntime.SanitizeAndWrapHTML(res.Text)
	tech := critic.RunTechnicalCheck(repairedHTML, run.Spec)
	eligible := repairedHTML != "" && !truncated && tech.Passed

	newRev := motionagent.CandidateRevision{
		RevisionID:   revID,
		ParentID:     parent.RevisionID,
		Round:        nextRound,
		HTML:         repairedHTML,
		HTMLSHA256:   motionagent.HashHTML(repairedHTML),
		Truncated:    truncated,
		Technical:    tech,
		RenderStatus: "not_rendered",
		Eligible:     eligible,
	}
	run.Revisions = append(run.Revisions, newRev)
	run.RoundsCompleted = nextRound
	run.ActiveRevisionID = revID

	stageStatus := "succeeded"
	usageStatus := motionagent.RunStatusSucceeded
	stageNote := ""
	if !eligible {
		stageStatus = "failed"
		usageStatus = motionagent.RunStatusFailed
		if truncated {
			stageStatus = "truncated"
			stageNote = fmt.Sprintf("repair output truncated (finish_reason=%s); rolled back to %s", res.FinishReason, run.SelectedRevisionID)
		} else {
			stageNote = fmt.Sprintf("repair output failed Layer 1 technical hard-gate (score=%.0f); rolled back to %s", tech.Score, run.SelectedRevisionID)
		}
		run.RolledBack = true
		run.QualityLoopStatus = "best_effort_draft"
		run.StopReason = stageNote
	}

	run.StageReports = append(run.StageReports, recordStageUsage("visual-repair", nextRound, maxTok, stageStatus, res.Usage, elapsedMs, res.FinishReason, truncated, stageNote))
	h.usage.Log(c.Request.Context(), usage.Input{
		ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
		ModelID: decision.ProviderModelID, Modality: "text", RouteMode: decision.RouteMode,
		Status: usageStatus, DurationMs: elapsedMs,
		PromptTokens: pt, CompletionTokens: ct, TotalTokens: tt,
	})

	rep := run.BuildRunReportLocked()
	resp := gin.H{
		"runId":              run.RunID,
		"revisionId":         revID,
		"parentRevisionId":   parent.RevisionID,
		"eligible":           eligible,
		"shouldRecapture":    eligible,
		"truncated":          truncated,
		"technicalReport":    tech,
		"selectedRevisionId": run.SelectedRevisionID,
		"rolledBack":         run.RolledBack,
		"stopReason":         run.StopReason,
		"samplingPlan":       run.SamplingPlan,
		"status":             rep.Status,
		"runReport":          rep,
	}
	if eligible {
		resp["html"] = repairedHTML
		resp["htmlSha256"] = newRev.HTMLSHA256
	}
	writeCachedOrStore(c, run, cacheKey, http.StatusOK, resp)
}

// FinalizeMotionRun seals a QualityRun (finalize, accept_draft, or cancel) and returns
// the server-authoritative best eligible candidate revision and complete RunReport.
func (h *Handlers) FinalizeMotionRun(c *gin.Context) {
	runID := strings.TrimSpace(c.Param("runId"))
	run, err := h.qualityRuns.Get(runID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": motionagent.RunStatusFailed, "error": err.Error()})
		return
	}

	var body motionRunFinalizeReq
	_ = c.ShouldBindJSON(&body)
	action := strings.ToLower(strings.TrimSpace(body.Action))
	if action == "" {
		action = "finalize"
	}

	run.Lock()
	defer run.Unlock()

	switch action {
	case "accept_draft":
		if run.QualityLoopStatus == "pending" || run.QualityLoopStatus == "" {
			run.QualityLoopStatus = "user_accepted_draft"
			run.StopReason = "user accepted draft before visual critique completed"
			run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, run.StopReason)
		}
	case "cancel":
		run.Canceled = true
		if run.QualityLoopStatus == "pending" || run.QualityLoopStatus == "" {
			run.QualityLoopStatus = "canceled"
			run.StopReason = "quality loop canceled by user"
			run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, run.StopReason)
		}
	}
	run.Finalized = true

	rep := run.BuildRunReportLocked()
	best := run.SelectedRevision()
	if best == nil || !best.Eligible {
		c.JSON(http.StatusBadGateway, gin.H{
			"runId":      run.RunID,
			"status":     motionagent.RunStatusFailed,
			"error":      motionagent.ErrNoEligibleCandidate.Error(),
			"rolledBack": run.RolledBack,
			"stopReason": run.StopReason,
			"runReport":  rep,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"runId":              run.RunID,
		"status":             rep.Status,
		"selectedRevisionId": best.RevisionID,
		"html":               best.HTML,
		"htmlSha256":         best.HTMLSHA256,
		"technicalReport":    best.Technical,
		"critique":           best.Critique,
		"rolledBack":         run.RolledBack,
		"selectionReason":    run.SelectionReason,
		"stopReason":         run.StopReason,
		"runReport":          rep,
	})
}

func appendUniqueReason(dst []string, item string) []string {
	item = strings.TrimSpace(item)
	if item == "" {
		return dst
	}
	for _, s := range dst {
		if s == item {
			return dst
		}
	}
	return append(dst, item)
}
