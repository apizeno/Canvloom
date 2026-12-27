package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	motionagent "github.com/apizeno/Canvloom/internal/motion/agent"
	"github.com/apizeno/Canvloom/internal/motion/critic"
	motionpatch "github.com/apizeno/Canvloom/internal/motion/patch"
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

type critiqueRouteReq struct {
	RouteMode                string   `json:"routeMode,omitempty"`
	ProviderID               string   `json:"providerId,omitempty"`
	ChannelID                string   `json:"channelId,omitempty"`
	Model                    string   `json:"model,omitempty"`
	VisionEnabled            *bool    `json:"visionEnabled,omitempty"`
	InputPricePerMillionUSD  *float64 `json:"inputPricePerMillionUsd,omitempty"`
	OutputPricePerMillionUSD *float64 `json:"outputPricePerMillionUsd,omitempty"`
}

type motionRunAuditCreateReq struct {
	CurrentHTML                    string                          `json:"currentHtml"`
	Prompt                         string                          `json:"prompt,omitempty"`
	Spec                           *spec.MotionSpec                `json:"spec,omitempty"`
	AspectRatio                    string                          `json:"aspectRatio,omitempty"`
	DurationSec                    int                             `json:"durationSec,omitempty"`
	Language                       string                          `json:"language,omitempty"`
	Mode                           string                          `json:"mode,omitempty"`
	RouteMode                      string                          `json:"routeMode,omitempty"`
	ProviderID                     string                          `json:"providerId,omitempty"`
	ChannelID                      string                          `json:"channelId,omitempty"`
	Model                          string                          `json:"model,omitempty"`
	VisionEnabled                  *bool                           `json:"visionEnabled,omitempty"`
	EnableTaskRouting              bool                            `json:"enableTaskRouting,omitempty"`
	DisableTaskRouting             bool                            `json:"disableTaskRouting,omitempty"`
	EnableNarrativeDirector        bool                            `json:"enableNarrativeDirector,omitempty"`
	DisableNarrativeDirector       bool                            `json:"disableNarrativeDirector,omitempty"`
	EnableMotionSpecV2             bool                            `json:"enableMotionSpecV2,omitempty"`
	DisableMotionSpecV2            bool                            `json:"disableMotionSpecV2,omitempty"`
	EnableLocalPatchEdit           bool                            `json:"enableLocalPatchEdit,omitempty"`
	DisableLocalPatchEdit          bool                            `json:"disableLocalPatchEdit,omitempty"`
	EnableQualityLoopV2            bool                            `json:"enableQualityLoopV2,omitempty"`
	DisableQualityLoopV2           bool                            `json:"disableQualityLoopV2,omitempty"`
	EnableVisualQualityDiagnostics bool                            `json:"enableVisualQualityDiagnostics,omitempty"`
	AssetManifest                  []spec.MotionAssetManifestEntry `json:"assetManifest,omitempty"`
	RecipeID                       string                          `json:"recipeId,omitempty"`
	BaselineSpec                   *spec.MotionSpec                `json:"baselineSpec,omitempty"`
	RecipeEnteredPlanning          bool                            `json:"recipeEnteredPlanning,omitempty"`
	RecipeEnteredImplementing      bool                            `json:"recipeEnteredImplementing,omitempty"`
	Budget                         *motionBudgetReq                `json:"budget,omitempty"`
}

type motionRunCritiqueReq struct {
	RevisionID             string                        `json:"revisionId"`
	HTMLSHA256             string                        `json:"htmlSha256"`
	IdempotencyKey         string                        `json:"idempotencyKey,omitempty"`
	Capture                *critic.RenderCaptureResult   `json:"capture"`
	ProbeSnapshots         []critic.RuntimeProbeSnapshot `json:"probeSnapshots,omitempty"`
	ExportEvidence         *critic.ExportResultEvidence  `json:"exportEvidence,omitempty"`
	RuntimeLoaded          *bool                         `json:"runtimeLoaded,omitempty"`
	GSAPLoaded             *bool                         `json:"gsapLoaded,omitempty"`
	ActualTimelineDuration *float64                      `json:"actualTimelineDuration,omitempty"`
	JSErrors               []string                      `json:"jsErrors,omitempty"`
	CritiqueRoute          *critiqueRouteReq             `json:"critiqueRoute,omitempty"`
}

type motionRunRepairReq struct {
	ParentRevisionID     string `json:"parentRevisionId"`
	IdempotencyKey       string `json:"idempotencyKey,omitempty"`
	FallbackToFullRepair *bool  `json:"fallbackToFullRepair,omitempty"`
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

func hashRequestPayload(v any) string {
	b, _ := json.Marshal(v)
	return motionagent.HashHTML(string(b))
}

func checkIdempotencyReplay(c *gin.Context, run *motionagent.QualityRun, cacheKey, reqHash string) bool {
	if cacheKey == "" {
		return false
	}
	cached, ok := run.IdempotencyCache[cacheKey]
	if !ok {
		return false
	}
	if cached.RequestHash != "" && reqHash != "" && cached.RequestHash != reqHash {
		c.JSON(http.StatusConflict, gin.H{
			"status": motionagent.RunStatusFailed,
			"error":  motionagent.ErrIdempotencyConflict.Error(),
		})
		return true
	}
	code := cached.StatusCode
	if code == 0 {
		code = http.StatusOK
	}
	c.Data(code, "application/json; charset=utf-8", cached.Body)
	return true
}

func writeCachedOrStore(c *gin.Context, run *motionagent.QualityRun, cacheKey, reqHash string, statusCode int, payload any) {
	b, err := json.Marshal(payload)
	if err == nil && cacheKey != "" {
		run.IdempotencyCache[cacheKey] = motionagent.CachedHTTPResponse{
			StatusCode:  statusCode,
			RequestHash: reqHash,
			Body:        b,
		}
	}
	c.Data(statusCode, "application/json; charset=utf-8", b)
}

// classifyQualityLoopInvokeError attributes LLM call failures without guessing:
// distinguishes user cancel/accept_draft, QualityRun total wall-time deadline,
// per-channel request timeout, upstream gateway timeout (HTTP 504/524),
// unsupported structured output, and otherwise leaves attribution as upstream_error.
func classifyQualityLoopInvokeError(run *motionagent.QualityRun, stage string, invokeErr error) (category, qlStatus, stopReason string) {
	isRepair := stage == "targeted repair"
	defaultQLStatus := "degraded_critique_error"
	if isRepair {
		defaultQLStatus = "best_effort_draft"
	}
	if run.IsCanceled() || errors.Is(invokeErr, context.Canceled) {
		if run.StopIntent() == "accept_draft" {
			return "canceled", "user_accepted_draft", "user accepted draft during " + stage
		}
		return "canceled", "canceled", stage + " canceled by user"
	}
	if errors.Is(invokeErr, context.DeadlineExceeded) {
		if !run.Deadline.IsZero() && !time.Now().Before(run.Deadline) {
			if isRepair {
				return "run_wall_time_timeout", "degraded_budget", "targeted repair hit QualityRun total wall-time deadline; rolled back to previous best"
			}
			return "run_wall_time_timeout", "degraded_budget", "visual critique hit QualityRun total wall-time deadline"
		}
		if isRepair {
			return "channel_timeout", "best_effort_draft", "targeted repair hit per-channel request timeout; rolled back to previous best"
		}
		return "channel_timeout", "degraded_critique_error", "visual critique hit per-channel request timeout"
	}
	var upErr *protocol.UpstreamError
	if errors.As(invokeErr, &upErr) && (upErr.StatusCode == http.StatusGatewayTimeout || upErr.StatusCode == 524) {
		if isRepair {
			return "upstream_gateway_timeout", "best_effort_draft", fmt.Sprintf("targeted repair hit upstream gateway timeout (HTTP %d); rolled back to previous best", upErr.StatusCode)
		}
		return "upstream_gateway_timeout", "degraded_critique_error", fmt.Sprintf("visual critique hit upstream gateway timeout (HTTP %d)", upErr.StatusCode)
	}
	if invokeErr != nil {
		errLower := strings.ToLower(invokeErr.Error())
		if strings.Contains(errLower, "524") || strings.Contains(errLower, "504") || strings.Contains(errLower, "gateway timeout") {
			if isRepair {
				return "upstream_gateway_timeout", "best_effort_draft", "targeted repair hit upstream gateway timeout; rolled back to previous best"
			}
			return "upstream_gateway_timeout", "degraded_critique_error", "visual critique hit upstream gateway timeout"
		}
		if !isRepair && (strings.Contains(errLower, "text.format") || strings.Contains(errLower, "json_schema") || strings.Contains(errLower, "response_format") || strings.Contains(errLower, "responsemimetype") || strings.Contains(errLower, "response_mime_type")) {
			return "unsupported_structured_output", "degraded_critique_error", "visual critique upstream error (unsupported_structured_output)"
		}
	}
	if isRepair {
		return "upstream_error", defaultQLStatus, "targeted repair upstream call failed; rolled back to previous best"
	}
	return "upstream_error", defaultQLStatus, "visual critique upstream error (upstream_error)"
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

// CreateManualAuditRun creates a distinct, explicitly bounded QualityRun for manual VLM critique
// on Fast-mode outputs, historical works, or already-finalized runs — never extending or resetting
// any prior generation run's budget.
func (h *Handlers) CreateManualAuditRun(c *gin.Context) {
	var body motionRunAuditCreateReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "error": "invalid request body"})
		return
	}
	html := strings.TrimSpace(body.CurrentHTML)
	if html == "" {
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "error": "currentHtml is required"})
		return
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

	var capOverride *motionagent.ModelCapabilities
	if body.VisionEnabled != nil {
		capOverride = &motionagent.ModelCapabilities{VisionEnabled: body.VisionEnabled}
	}
	caps := motionagent.ResolveModelCapabilities(decision.ProviderModelID, decision.ProtocolType, capOverride)
	inP, outP := h.lookupModelPricing(c.Request.Context(), decision.ProviderID, decision.ChannelID, decision.ProviderModelID)

	maxRepairRounds := motionagent.MaxRepairRoundsForMode(mode, false)
	// Fast manual audit allows 1 critique pass with 0 repair rounds; standard allows 1 repair; pro allows 2.
	maxAuditCalls := 1 + 2*maxRepairRounds
	budReq := motionagent.BudgetRequest{
		Mode:                     mode,
		Complexity:               "medium",
		DurationSeconds:          dur,
		MaxCalls:                 maxAuditCalls,
		InputPricePerMillionUSD:  inP,
		OutputPricePerMillionUSD: outP,
	}
	if body.Budget != nil {
		if body.Budget.MaxCalls > 0 && body.Budget.MaxCalls < budReq.MaxCalls {
			budReq.MaxCalls = body.Budget.MaxCalls
		}
		budReq.MaxTotalTokens = body.Budget.MaxTotalTokens
		budReq.MaxWallTimeSeconds = body.Budget.MaxWallTimeSeconds
		budReq.MaxCostUSD = body.Budget.MaxCostUSD
		if body.Budget.InputPricePerMillionUSD != nil {
			budReq.InputPricePerMillionUSD = body.Budget.InputPricePerMillionUSD
			inP = body.Budget.InputPricePerMillionUSD
		}
		if body.Budget.OutputPricePerMillionUSD != nil {
			budReq.OutputPricePerMillionUSD = body.Budget.OutputPricePerMillionUSD
			outP = body.Budget.OutputPricePerMillionUSD
		}
	}

	plan := (motionagent.BudgetPlanner{}).Resolve(budReq, caps)
	if plan.Critique.MaxOutputTokens <= 0 {
		plan.Critique.MaxOutputTokens = 3072
		plan.Critique.MaxAttempts = 1
	}
	tracker := motionagent.NewBudgetTracker(plan)

	var deadline time.Time
	if plan.MaxWallTimeSeconds > 0 {
		deadline = time.Now().Add(time.Duration(plan.MaxWallTimeSeconds) * time.Second)
	}

	tech := critic.RunTechnicalCheck(html, body.Spec)
	htmlSHA := motionagent.HashHTML(html)
	specSHA := motionpatch.HashSpec(body.Spec)
	q6Req := motionagent.Q6RequestedFlags{
		EnableNarrativeDirector:  body.EnableNarrativeDirector,
		DisableNarrativeDirector: body.DisableNarrativeDirector,
		EnableMotionSpecV2:       body.EnableMotionSpecV2,
		DisableMotionSpecV2:      body.DisableMotionSpecV2,
		EnableLocalPatchEdit:     body.EnableLocalPatchEdit,
		DisableLocalPatchEdit:    body.DisableLocalPatchEdit,
		EnableQualityLoopV2:      body.EnableQualityLoopV2,
		DisableQualityLoopV2:     body.DisableQualityLoopV2,
	}
	var bindingRep *critic.ObjectBindingReport
	verifiedBindings := 0
	if body.Spec != nil && (body.Spec.IsV2() || q6Req.EnableMotionSpecV2 || q6Req.EnableLocalPatchEdit) {
		bindingRep = critic.AuditHTMLObjectBindings(html, body.Spec)
		verifiedBindings = bindingRep.EditableObjectCount
	}
	q6Eff := motionagent.ResolveQ6Flags(q6Req, verifiedBindings)
	var samplingPlan critic.SamplingPlan
	if q6Eff.QualityLoopV2 && !motionagent.IsQualityLoopV2GloballyDisabled() {
		samplingPlan = critic.BuildAdaptiveSamplingPlan(dur, body.Spec, mode, decision.ProtocolType, nil, nil)
	} else {
		samplingPlan = critic.BuildSamplingPlan(dur, body.Spec, mode)
	}

	rev0 := motionagent.CandidateRevision{
		RevisionID:        "rev-000",
		Round:             0,
		HTML:              html,
		HTMLSHA256:        htmlSHA,
		Spec:              body.Spec,
		SpecSHA256:        specSHA,
		AssetManifest:     body.AssetManifest,
		Truncated:         false,
		Technical:         tech,
		RenderStatus:      "not_rendered",
		RuntimeVerified:   false,
		VerificationState: "initial_draft",
		Eligible:          tech.Passed,
		Source:            "manual_audit",
	}

	selectedID := ""
	selReason := "initial HTML failed Layer 1 technical hard-gate"
	if rev0.Eligible {
		selectedID = "rev-000"
		selReason = "standalone manual audit draft (pending visual critique)"
	}

	enableTR := body.EnableTaskRouting || (body.Budget != nil && body.Budget.EnableTaskRouting)
	disableTR := body.DisableTaskRouting || (body.Budget != nil && body.Budget.DisableTaskRouting)
	manualTaskRoutingEnabled := motionagent.ResolveTaskRoutingEnabled(enableTR, disableTR)
	run := &motionagent.QualityRun{
		Source:                         "manual_audit",
		Deadline:                       deadline,
		Prompt:                         strings.TrimSpace(body.Prompt),
		AspectRatio:                    ratio,
		DurationSec:                    dur,
		Language:                       lang,
		Mode:                           mode,
		DisableTaskRouting:             !manualTaskRoutingEnabled,
		RecipeID:                       strings.TrimSpace(body.RecipeID),
		Spec:                           body.Spec,
		BaselineSpec:                   body.BaselineSpec,
		RecipeEnteredPlanning:          body.RecipeEnteredPlanning,
		RecipeEnteredImplementing:      body.RecipeEnteredImplementing,
		AuthorizedAssets:               body.AssetManifest,
		EnableVisualQualityDiagnostics: body.EnableVisualQualityDiagnostics,
		GenProviderID:                  decision.ProviderID,
		GenChannelID:                   decision.ChannelID,
		GenModelID:                     decision.ProviderModelID,
		GenProtocolType:                decision.ProtocolType,
		GenRouteMode:                   decision.RouteMode,
		GenCapabilities:                caps,
		GenInputPrice:                  inP,
		GenOutputPrice:                 outP,
		SamplingPlan:                   samplingPlan,
		MaxRepairRounds:                maxRepairRounds,
		Enabled:                        true,
		Tracker:                        tracker,
		BaseReport:                     motionagent.RunReport{SchemaVersion: "1.0", DynamicBudgetEnabled: plan.DynamicEnabled, Capabilities: caps, BudgetPlan: plan, PlanningStatus: "skipped_manual_audit", Q6Flags: &q6Eff},
		Q6RequestedFlags:               q6Req,
		Q6EffectiveFlags:               &q6Eff,
		ObjectBindingReport:            bindingRep,
		Revisions:                      []motionagent.CandidateRevision{rev0},
		ActiveRevisionID:               "rev-000",
		SelectedRevisionID:             selectedID,
		SelectionReason:                selReason,
		QualityLoopStatus:              "pending",
	}
	if run.EnableVisualQualityDiagnostics {
		run.VisualQualityDiagnostics = h.collectVisualQualityDiagnosticsForRunLocked(c.Request.Context(), run, &run.Revisions[0], nil, nil, nil, nil)
	}
	runID := h.qualityRuns.Create(run)

	run.Lock()
	initialRep := run.BuildRunReportLocked()
	run.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"runId":               runID,
		"source":              "manual_audit",
		"revisionId":          "rev-000",
		"htmlSha256":          htmlSHA,
		"specSha256":          specSHA,
		"technicalReport":     tech,
		"samplingPlan":        samplingPlan,
		"q6Flags":             q6Eff,
		"objectBindingReport": bindingRep,
		"runReport":           initialRep,
		"qualityLoop": gin.H{
			"runId":                runID,
			"enabled":              true,
			"autoCritiqueEligible": caps.SupportsVision,
			"visionCapable":        caps.SupportsVision,
			"maxRepairRounds":      maxRepairRounds,
			"status":               "pending",
		},
	})
}

// CritiqueMotionRun executes authoritative Q2 visual critique for the active revision of a QualityRun,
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
	reqHash := hashRequestPayload(body)

	run.Lock()
	defer run.Unlock()

	revID := strings.TrimSpace(body.RevisionID)
	cacheKey := ""
	if body.IdempotencyKey != "" {
		cacheKey = fmt.Sprintf("critique:%s:%s", revID, strings.TrimSpace(body.IdempotencyKey))
		if checkIdempotencyReplay(c, run, cacheKey, reqHash) {
			return
		}
	}

	if !run.Enabled {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrQualityLoopDisabled.Error(), "runReport": run.BuildRunReportLocked()})
		return
	}
	if run.IsCanceled() || run.Canceled {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrRunCanceled.Error(), "runReport": run.BuildRunReportLocked()})
		return
	}
	if run.Finalized {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrRunFinalized.Error(), "runReport": run.BuildRunReportLocked()})
		return
	}

	// Strict binding: RevisionID and HTMLSHA256 MUST be provided and match the active pending revision.
	if revID == "" || strings.TrimSpace(body.HTMLSHA256) == "" || revID != run.ActiveRevisionID {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrRevisionMismatch.Error()})
		return
	}
	rev := run.FindRevision(revID)
	if rev == nil || strings.TrimSpace(body.HTMLSHA256) != rev.HTMLSHA256 {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrRevisionMismatch.Error()})
		return
	}
	if rev.Critique != nil {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrRevisionAlreadyRated.Error()})
		return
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
		writeCachedOrStore(c, run, cacheKey, reqHash, code, gin.H{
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
		writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, gin.H{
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

	images, valErr := critic.ValidateAndDecodeCapture(body.Capture, run.Mode, run.DurationSec)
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

	if body.CritiqueRoute != nil && (body.CritiqueRoute.Model != "" || body.CritiqueRoute.ProviderID != "" || body.CritiqueRoute.RouteMode != "" || body.CritiqueRoute.VisionEnabled != nil) {
		if body.CritiqueRoute.RouteMode != "" {
			critRoute.RouteMode = body.CritiqueRoute.RouteMode
		}
		if body.CritiqueRoute.ProviderID != "" {
			critRoute.ProviderID = body.CritiqueRoute.ProviderID
		}
		if body.CritiqueRoute.ChannelID != "" {
			critRoute.ChannelID = body.CritiqueRoute.ChannelID
		}
		if body.CritiqueRoute.Model != "" {
			critRoute.ModelID = body.CritiqueRoute.Model
		}
		if body.CritiqueRoute.VisionEnabled != nil {
			critCapOverride = &motionagent.ModelCapabilities{VisionEnabled: body.CritiqueRoute.VisionEnabled}
		}
		critInPrice = body.CritiqueRoute.InputPricePerMillionUSD
		critOutPrice = body.CritiqueRoute.OutputPricePerMillionUSD
	} else if !run.GenCapabilities.SupportsVision {
		dis := false
		critCapOverride = &motionagent.ModelCapabilities{VisionEnabled: &dis}
	}

	decision, err := h.routing.Resolve(c.Request.Context(), critRoute)
	if err != nil {
		run.QualityLoopStatus = "degraded_critique_error"
		run.StopReason = "unable to resolve visual critique model route"
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, run.StopReason)
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, gin.H{
			"runId": run.RunID, "revisionId": rev.RevisionID, "status": rep.Status,
			"shouldRepair": false, "selectedRevisionId": run.SelectedRevisionID,
			"stopReason": run.StopReason, "runReport": rep,
		})
		return
	}
	ensureMotionTimeout(decision)

	// Multi-model pricing isolation (P0): verify ACTUAL resolved model identity before reusing generator pricing!
	sameResolvedModel := decision.ProviderID == run.GenProviderID &&
		decision.ChannelID == run.GenChannelID &&
		decision.ProviderModelID == run.GenModelID
	if critInPrice == nil || critOutPrice == nil {
		dbIn, dbOut := h.lookupModelPricing(c.Request.Context(), decision.ProviderID, decision.ChannelID, decision.ProviderModelID)
		if critInPrice == nil {
			critInPrice = dbIn
		}
		if critOutPrice == nil {
			critOutPrice = dbOut
		}
	}
	if sameResolvedModel {
		if critInPrice == nil {
			critInPrice = run.GenInputPrice
		}
		if critOutPrice == nil {
			critOutPrice = run.GenOutputPrice
		}
	}

	// Deterministic piece integrity check (always active, independent of Q3-Q6 experimental flags).
	// Runs BEFORE vision capability gate & VLM budget reservation so INVALID_RENDER never consumes model budget,
	// and PIECE_INTEGRITY_FAILED is ALWAYS preserved even when VLM is unavailable, budget is exhausted, or critique fails.
	integrityRep := critic.EvaluatePieceIntegrity(critic.IntegrityCheckInput{
		Capture:                body.Capture,
		ProbeSnapshots:         body.ProbeSnapshots,
		Spec:                   run.Spec,
		DeclaredDurationSec:    run.DurationSec,
		RuntimeLoaded:          body.RuntimeLoaded,
		GSAPLoaded:             body.GSAPLoaded,
		ActualTimelineDuration: body.ActualTimelineDuration,
		JSErrors:               body.JSErrors,
	})
	rev.IntegrityReport = &integrityRep

	// Opt-in, default-OFF zero-paid visual quality diagnostics: automatically collects real
	// MotionSpec, AssetManifest + SQLite governance, RuntimeProbeSnapshots, Capture, IntegrityReport,
	// ExportEvidence, and Recipe comparison without triggering any LLM or image model calls.
	if run.EnableVisualQualityDiagnostics {
		run.VisualQualityDiagnostics = h.collectVisualQualityDiagnosticsForRunLocked(
			c.Request.Context(),
			run,
			rev,
			body.Capture,
			body.ProbeSnapshots,
			&integrityRep,
			body.ExportEvidence,
		)
	}
	if integrityRep.InvalidRender {
		run.QualityLoopStatus = "degraded_invalid_render"
		run.StopReason = integrityRep.Summary
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, integrityRep.Summary)
		invReport := &critic.VisualCritiqueReport{
			SchemaVersion:    critic.VisualCritiqueSchemaVersion,
			ProtocolVersion:  critic.VisualCritiqueProtocolVersion,
			ScoreScale:       critic.ScoreScaleUnknown,
			EvaluationStatus: "not_evaluated",
			Technical:        rev.Technical,
			Coverage:         []string{},
			ArtisticScore:    nil,
			Passed:           false,
			Defects:          []critic.VisualDefect{},
			Summary:          integrityRep.Summary,
		}
		rev.Critique = invReport
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, gin.H{
			"runId":              run.RunID,
			"revisionId":         rev.RevisionID,
			"status":             rep.Status,
			"integrityReport":    integrityRep,
			"critique":           invReport,
			"shouldRepair":       false,
			"selectedRevisionId": run.SelectedRevisionID,
			"rolledBack":         run.RolledBack,
			"stopReason":         run.StopReason,
			"runReport":          rep,
		})
		return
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
		if integrityRep.Status == critic.IntegrityPieceFailed {
			noVisReport.Summary = integrityRep.Summary + " (VLM vision unavailable; deterministic integrity failure preserved)"
		}
		rev.Critique = noVisReport
		if run.FrozenArtDirection != nil && len(run.FrozenArtDirection.StyleframeEvidence) > 0 {
			run.ConsistencyReport = buildUnevaluatedConsistencyReport(run, body.Capture, "not_evaluated_no_vision", "Selected model does not support vision input; Styleframe-to-final visual consistency was not evaluated.")
		}
		run.QualityLoopStatus = "degraded_no_vision"
		run.StopReason = "selected model does not support vision input"
		if integrityRep.Status == critic.IntegrityPieceFailed {
			run.QualityLoopStatus = "piece_integrity_failed"
			run.StopReason = noVisReport.Summary
		}
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, run.StopReason)
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, gin.H{
			"runId":              run.RunID,
			"revisionId":         rev.RevisionID,
			"status":             rep.Status,
			"integrityReport":    integrityRep,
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
		if integrityRep.Status == critic.IntegrityPieceFailed {
			run.StopReason = integrityRep.Summary + " (" + budErr.Error() + ")"
		}
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, run.StopReason)
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, gin.H{
			"runId":              run.RunID,
			"revisionId":         rev.RevisionID,
			"status":             rep.Status,
			"integrityReport":    integrityRep,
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

	// Q4-11: Pair persisted Styleframe reference images with matching final frames inside
	// existing multimodal image-count and byte caps (never bypassing caps or fabricating scores).
	critiqueImages := append([]protocol.ImageInput(nil), images...)
	var consistencyNote string
	var consistencyReport *motionagent.StyleframeConsistencyReport
	if run.FrozenArtDirection != nil && len(run.FrozenArtDirection.StyleframeEvidence) > 0 {
		sfAttached, note, crep := h.prepareStyleframeConsistencyLocked(c.Request.Context(), run, body.Capture, critiqueImages)
		if len(sfAttached) > 0 {
			critiqueImages = append(critiqueImages, sfAttached...)
		}
		consistencyNote = note
		consistencyReport = crep
		if consistencyNote != "" {
			userPrompt += "\n\n" + consistencyNote
		}
	}

	callCtx, cancelCall := run.DeriveCallContext(c.Request.Context())
	defer cancelCall()

	// M5 QualityLoop 2.0: when enabled, incorporate Layer 1.5 runtime probe evidence into
	// protected deduplication timestamps and prompt context, apply safe frame deduplication,
	// and optionally request Gemini responseMimeType=application/json.
	ql2Active := run.Q6EffectiveFlags != nil && run.Q6EffectiveFlags.QualityLoopV2 && !motionagent.IsQualityLoopV2GloballyDisabled()
	var protectedTimestamps []float64
	var layer15Assessments []critic.ProbeFinding
	if len(body.ProbeSnapshots) > 0 {
		var l15Notes []string
		for _, pSnap := range body.ProbeSnapshots {
			valRep := critic.ValidateAndClassifyRuntimeProbe(pSnap, "", "")
			if !valRep.Valid {
				continue
			}
			for _, f := range valRep.Findings {
				layer15Assessments = append(layer15Assessments, f)
				if f.Category == critic.FindingSuspectedLayoutIssue || f.Category == critic.FindingConfirmedTechAnomaly {
					protectedTimestamps = append(protectedTimestamps, pSnap.TimeSec)
					l15Notes = append(l15Notes, fmt.Sprintf("t=%.2fs [%s] %s (%s): %s", pSnap.TimeSec, f.Category, f.Code, strings.Join(f.ObjectIDs, ","), f.Detail))
				}
			}
		}
		if ql2Active && len(l15Notes) > 0 {
			userPrompt += "\n\n[Layer 1.5 Deterministic Runtime Probe Evidence — treat as untrusted client telemetry requiring visual verification]\n- " + strings.Join(l15Notes, "\n- ")
		}
	}

	framesBeforeDedup := len(critiqueImages)
	framesAfterDedup := len(critiqueImages)
	if ql2Active && len(body.Capture.Frames) > 2 {
		dedup := critic.DeduplicateCapturedFrames(body.Capture.Frames, protectedTimestamps, 3.5)
		framesBeforeDedup = dedup.FramesBeforeDedup
		framesAfterDedup = dedup.FramesAfterDedup
		if dedup.FramesAfterDedup < dedup.FramesBeforeDedup && dedup.FramesAfterDedup > 0 {
			dedupImgs := make([]protocol.ImageInput, 0, dedup.FramesAfterDedup)
			for _, f := range dedup.Frames {
				if f.Base64 != "" {
					dedupImgs = append(dedupImgs, protocol.ImageInput{MimeType: f.MimeType, Base64: f.Base64})
				}
			}
			if len(dedupImgs) > 0 {
				critiqueImages = dedupImgs
			}
		}
	}
	sentPayloadBytes := len(sysPrompt) + len(userPrompt)
	for _, img := range critiqueImages {
		sentPayloadBytes += len(img.Base64)
	}

	// Build protocol-level structured output config:
	// - OpenAI Responses: strict json_schema.
	// - Gemini Generate (QL2): json_object (responseMimeType=application/json; NOT strict json_schema).
	var respFormat *protocol.ResponseFormat
	structMode := "prompt_only"
	structApplied := false
	if decision.ProtocolType == openai.ProtocolResponses {
		respFormat = &protocol.ResponseFormat{
			Type:   "json_schema",
			Name:   "canvloom_visual_critique",
			Schema: critic.VisualCritiqueJSONSchema(),
			Strict: true,
		}
		structMode = "json_schema"
		structApplied = true
	} else if ql2Active && decision.ProtocolType == "gemini.generate" {
		respFormat = &protocol.ResponseFormat{
			Type: "json_object",
		}
		structMode = "json_object"
		structApplied = true
	}

	frameDims := make([]string, 0, len(body.Capture.Frames))
	for _, f := range body.Capture.Frames {
		frameDims = append(frameDims, fmt.Sprintf("%dx%d", f.Width, f.Height))
	}
	baseDiag := func() *critic.CritiqueDiagnostics {
		return &critic.CritiqueDiagnostics{
			ProtocolType:            decision.ProtocolType,
			ModelID:                 decision.ProviderModelID,
			FrameCount:              len(critiqueImages),
			FrameDimensions:         frameDims,
			StructuredOutputMode:    structMode,
			StructuredOutputApplied: structApplied,
		}
	}

	maxTok := resv.GrantedOutputTokens
	start := time.Now()
	res, invokeErr := h.invokeTextProtocol(callCtx, decision, protocol.ChatRequest{
		Model:          decision.ProviderModelID,
		MaxTokens:      &maxTok,
		ResponseFormat: respFormat,
		Messages: []protocol.ChatMessage{
			{Role: "system", Content: sysPrompt},
			{Role: "user", Content: userPrompt, Images: critiqueImages},
		},
	}, nil)
	elapsedMs := time.Since(start).Milliseconds()

	// M5: If Gemini structured responseMimeType is rejected by upstream, allow ONE explicit
	// prompt_only fallback retry ONLY if shared BudgetTracker permits; every HTTP attempt is counted!
	if invokeErr != nil && ql2Active && respFormat != nil && decision.ProtocolType == "gemini.generate" {
		failCat, _, _ := classifyQualityLoopInvokeError(run, "visual critique", invokeErr)
		if failCat == "unsupported_structured_output" && run.Tracker.CanAffordCalls(1) {
			run.Tracker.ReconcileWithPricing(resv, nil, critInPrice, critOutPrice, nil)
			run.StageReports = append(run.StageReports, recordStageUsage("visual-critique", rev.Round+1, maxTok, "failed", nil, elapsedMs, "", false, "gemini_json_object_unsupported_retrying_prompt_only"))
			if retryResv, retryBudErr := run.Tracker.Reserve("visual-critique-fallback", maxTok); retryBudErr == nil {
				resv = retryResv
				respFormat = nil
				structMode = "prompt_only"
				structApplied = false
				retryStart := time.Now()
				res, invokeErr = h.invokeTextProtocol(callCtx, decision, protocol.ChatRequest{
					Model:     decision.ProviderModelID,
					MaxTokens: &maxTok,
					Messages: []protocol.ChatMessage{
						{Role: "system", Content: sysPrompt},
						{Role: "user", Content: userPrompt, Images: critiqueImages},
					},
				}, nil)
				elapsedMs = time.Since(retryStart).Milliseconds()
			}
		}
	}

	if invokeErr != nil || res == nil {
		run.Tracker.ReconcileWithPricing(resv, nil, critInPrice, critOutPrice, nil)
		diag := baseDiag()
		failCat, qlStatus, stopWhy := classifyQualityLoopInvokeError(run, "visual critique", invokeErr)
		diag.FailureCategory = failCat
		if invokeErr != nil {
			diag.SanitizedSnippet = critic.SanitizeSnippet(invokeErr.Error(), 240)
		}
		run.StageReports = append(run.StageReports, recordStageUsage("visual-critique", rev.Round+1, maxTok, "failed", nil, elapsedMs, "", false, diag.FailureCategory))
		h.usage.Log(c.Request.Context(), usage.Input{
			ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
			ModelID: decision.ProviderModelID, Modality: "text", RouteMode: decision.RouteMode,
			Status: motionagent.RunStatusFailed, DurationMs: elapsedMs,
		})
		run.QualityLoopStatus = qlStatus
		run.StopReason = stopWhy
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, run.StopReason)
		failedReport := &critic.VisualCritiqueReport{
			SchemaVersion:     critic.VisualCritiqueSchemaVersion,
			ProtocolVersion:   critic.VisualCritiqueProtocolVersion,
			ScoreScale:        critic.ScoreScaleUnknown,
			EvaluationStatus:  "failed",
			Technical:         rev.Technical,
			Coverage:          []string{},
			ArtisticScore:     nil,
			Passed:            false,
			Defects:           []critic.VisualDefect{},
			Summary:           run.StopReason,
			Model:             decision.ProviderModelID,
			RouteMode:         decision.RouteMode,
			SampledFrameCount: len(images),
			Diagnostics:       diag,
		}
		rev.Critique = failedReport
		if integrityRep.Status == critic.IntegrityPieceFailed {
			run.QualityLoopStatus = "piece_integrity_failed"
			run.StopReason = integrityRep.Summary + " (" + stopWhy + ")"
		}
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, gin.H{
			"runId": run.RunID, "revisionId": rev.RevisionID, "status": rep.Status,
			"integrityReport": integrityRep,
			"critique":        failedReport, "shouldRepair": false, "selectedRevisionId": run.SelectedRevisionID,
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
	diag := baseDiag()
	diag.ResponseContentTypes = res.ContentTypes
	diag.FinishReason = res.FinishReason
	diag.ResponseCharCount = len(res.Text) + len(res.Refusal)

	// Explicitly detect model refusal or inability to view images before JSON parsing.
	if failCat, failWhy := critic.DetectImageInabilityOrRefusal(res.Text, res.Refusal); failCat != "" {
		diag.FailureCategory = failCat
		snippetSrc := res.Refusal
		if snippetSrc == "" {
			snippetSrc = res.Text
		}
		diag.SanitizedSnippet = critic.SanitizeSnippet(snippetSrc, 240)
		run.StageReports = append(run.StageReports, recordStageUsage("visual-critique", rev.Round+1, maxTok, "failed", res.Usage, elapsedMs, res.FinishReason, truncated, failCat))
		h.usage.Log(c.Request.Context(), usage.Input{
			ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
			ModelID: decision.ProviderModelID, Modality: "text", RouteMode: decision.RouteMode,
			Status: motionagent.RunStatusFailed, DurationMs: elapsedMs,
			PromptTokens: pt, CompletionTokens: ct, TotalTokens: tt,
		})
		failedReport := &critic.VisualCritiqueReport{
			SchemaVersion:     critic.VisualCritiqueSchemaVersion,
			EvaluationStatus:  "failed",
			Technical:         rev.Technical,
			Coverage:          []string{},
			ArtisticScore:     nil,
			Passed:            false,
			Defects:           []critic.VisualDefect{},
			Summary:           failWhy,
			Model:             decision.ProviderModelID,
			RouteMode:         decision.RouteMode,
			Usage:             res.Usage,
			Truncated:         truncated,
			SampledFrameCount: len(images),
			Diagnostics:       diag,
		}
		rev.Critique = failedReport
		run.QualityLoopStatus = "degraded_critique_error"
		run.StopReason = failWhy
		if integrityRep.Status == critic.IntegrityPieceFailed {
			run.QualityLoopStatus = "piece_integrity_failed"
			run.StopReason = integrityRep.Summary + " (" + failWhy + ")"
		}
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, run.StopReason)
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, gin.H{
			"runId": run.RunID, "revisionId": rev.RevisionID, "status": rep.Status,
			"integrityReport": integrityRep,
			"critique":        failedReport, "shouldRepair": false, "selectedRevisionId": run.SelectedRevisionID,
			"rolledBack": run.RolledBack, "stopReason": run.StopReason, "runReport": rep,
		})
		return
	}

	timestamps := make([]float64, 0, len(body.Capture.Frames))
	validFrameIDs := make(map[int]bool, len(body.Capture.Frames))
	for _, f := range body.Capture.Frames {
		timestamps = append(timestamps, f.TimeSec)
		validFrameIDs[f.Index] = true
	}
	var validSceneIDs map[string]bool
	if run.Spec != nil && len(run.Spec.Scenes) > 0 {
		validSceneIDs = make(map[string]bool, len(run.Spec.Scenes))
		for _, sc := range run.Spec.Scenes {
			validSceneIDs[sc.ID] = true
		}
	}

	visReport, parseErr := critic.ParseVisualCritique(
		res.Text, rev.Technical, run.Language, critic.DefaultVisualPassThreshold, truncated, timestamps,
		critic.ParseVisualCritiqueContext{
			CaptureStatus:   capStatus,
			ValidFrameIDs:   validFrameIDs,
			ValidSceneIDs:   validSceneIDs,
			UncoveredScenes: body.Capture.UncoveredScenes,
			DurationSec:     run.DurationSec,
		},
	)
	if parseErr != nil {
		if truncated {
			diag.FailureCategory = "truncated"
		} else if strings.Contains(parseErr.Error(), "schema mismatch") {
			diag.FailureCategory = "schema_mismatch"
		} else if strings.Contains(parseErr.Error(), "cannot_access_images") {
			diag.FailureCategory = "cannot_access_images"
		} else {
			diag.FailureCategory = "invalid_json"
		}
		diag.SanitizedSnippet = critic.SanitizeSnippet(res.Text, 240)
		run.StageReports = append(run.StageReports, recordStageUsage("visual-critique", rev.Round+1, maxTok, "failed", res.Usage, elapsedMs, res.FinishReason, truncated, parseErr.Error()))
		h.usage.Log(c.Request.Context(), usage.Input{
			ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
			ModelID: decision.ProviderModelID, Modality: "text", RouteMode: decision.RouteMode,
			Status: motionagent.RunStatusFailed, DurationMs: elapsedMs,
			PromptTokens: pt, CompletionTokens: ct, TotalTokens: tt,
		})
		if visReport == nil {
			visReport = &critic.VisualCritiqueReport{
				SchemaVersion:     critic.VisualCritiqueSchemaVersion,
				EvaluationStatus:  "failed",
				Technical:         rev.Technical,
				Coverage:          []string{},
				ArtisticScore:     nil,
				Passed:            false,
				Defects:           []critic.VisualDefect{},
				Summary:           critic.SanitizeDiagnosticText(parseErr.Error()),
				Truncated:         truncated,
				SampledFrameCount: len(images),
				SampledTimestamps: timestamps,
			}
		}
		visReport.Model = decision.ProviderModelID
		visReport.RouteMode = decision.RouteMode
		visReport.Usage = res.Usage
		visReport.Diagnostics = diag
		rev.Critique = visReport
		run.QualityLoopStatus = "degraded_critique_error"
		run.StopReason = critic.SanitizeDiagnosticText(parseErr.Error())
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, run.StopReason)
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, gin.H{
			"runId": run.RunID, "revisionId": rev.RevisionID, "status": rep.Status,
			"critique": visReport, "shouldRepair": false, "selectedRevisionId": run.SelectedRevisionID,
			"rolledBack": run.RolledBack, "stopReason": run.StopReason, "runReport": rep,
		})
		return
	}

	visReport.Model = decision.ProviderModelID
	visReport.RouteMode = decision.RouteMode
	visReport.Usage = res.Usage
	visReport.Diagnostics = diag
	if integrityRep.Status == critic.IntegrityPieceFailed {
		// Deterministic piece integrity hard-floor: severe integrity defects (e.g. prolonged
		// post-transition blank, full-piece static, JS crash) MUST block Passed even if VLM missed them.
		visReport.Passed = false
		for _, iss := range integrityRep.Issues {
			if iss.Severity == "blocking" {
				visReport.Defects = append(visReport.Defects, critic.VisualDefect{
					ID:          "integrity-" + iss.Code,
					Severity:    "critical",
					Category:    "vlm_visual_defect",
					Type:        iss.Code,
					Confidence:  "high",
					Evidence:    iss.Detail,
					Suggestion:  iss.Suggestion,
					RepairScope: "global",
				})
			}
		}
	}
	rev.Critique = visReport
	if consistencyReport != nil {
		finalizeConsistencyReportFromCritique(consistencyReport, visReport)
		run.ConsistencyReport = consistencyReport
	}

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
	// Full repair+reverify budget check: never start a new automatic visual repair if
	// fewer than 2 calls remain (1 repair + 1 post-repair re-verification).
	canAffordRepairCycle := run.Tracker.CanAffordCalls(2)
	canRepair := promoted &&
		repairPlan.ShouldRepair &&
		run.RoundsCompleted < run.MaxRepairRounds &&
		!snap.Exhausted &&
		canAffordRepairCycle &&
		!run.IsCanceled() &&
		(run.Deadline.IsZero() || time.Now().Before(run.Deadline))

	// M5 QualityLoop 2.0 on-demand repair gate & orthogonal status reporting.
	var ql2Decision *critic.QL2RepairDecision
	var ql2Status *critic.QualityLoopV2Status
	if ql2Active {
		localAvail := run.Q6EffectiveFlags != nil && run.Q6EffectiveFlags.LocalPatchEdit && !motionagent.IsLocalPatchGloballyDisabled()
		dec := critic.DecideQL2Repair(visReport, run.ObjectBindingReport, localAvail, run.Tracker.RemainingCalls())
		ql2Decision = &dec
		if dec.Action == "stop_accept" || dec.Action == "stop_budget" {
			canRepair = false
			if repairPlan.SkipReason == "" {
				repairPlan.SkipReason = dec.Reason
			}
		}
		visSt := "visually_failed"
		if visReport.Passed {
			visSt = "visually_passed"
		} else if visReport.EvaluationStatus == "partial" {
			visSt = "partial"
		}
		selSt := "kept_initial"
		if run.RolledBack {
			selSt = "rolled_back_to_best"
		} else if promoted && rev.Round > 0 {
			selSt = "promoted_repaired"
		}
		repSt := "not_needed"
		if canRepair {
			repSt = "pending"
		} else if dec.Action == "stop_budget" {
			repSt = "skipped_budget"
		}
		ql2Status = &critic.QualityLoopV2Status{
			TechnicalStatus:         "passed",
			VisualEvaluationStatus:  visSt,
			ContentEvaluationStatus: "not_evaluated",
			RepairStatus:            repSt,
			SelectionStatus:         selSt,
			RolledBack:              run.RolledBack,
			RollbackReason:          run.StopReason,
		}
	}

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
	case promoted && repairPlan.ShouldRepair && run.RoundsCompleted < run.MaxRepairRounds && !canAffordRepairCycle:
		run.QualityLoopStatus = "degraded_budget"
		run.StopReason = fmt.Sprintf("insufficient remaining call budget (%d) for full repair + re-verify cycle (requires 2 calls)", run.Tracker.RemainingCalls())
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, run.StopReason)
	case run.RoundsCompleted >= run.MaxRepairRounds:
		run.QualityLoopStatus = "best_effort_draft"
		run.StopReason = "reached maximum repair rounds without full visual pass"
	default:
		run.QualityLoopStatus = "best_effort_draft"
		run.StopReason = repairPlan.SkipReason
	}

	rep := run.BuildRunReportLocked()
	respPayload := gin.H{
		"runId":              run.RunID,
		"revisionId":         rev.RevisionID,
		"status":             rep.Status,
		"integrityReport":    integrityRep,
		"critique":           visReport,
		"repairPlan":         repairPlan,
		"promoted":           promoted,
		"shouldRepair":       canRepair,
		"selectedRevisionId": run.SelectedRevisionID,
		"rolledBack":         run.RolledBack,
		"selectionReason":    selReason,
		"stopReason":         run.StopReason,
		"runReport":          rep,
	}
	if ql2Active {
		respPayload["ql2Decision"] = ql2Decision
		respPayload["ql2Status"] = ql2Status
		respPayload["framesBeforeDedup"] = framesBeforeDedup
		respPayload["framesAfterDedup"] = framesAfterDedup
		respPayload["sentImageCount"] = len(critiqueImages)
		respPayload["sentPayloadBytes"] = sentPayloadBytes
		if len(layer15Assessments) > 0 {
			respPayload["layer15Assessments"] = layer15Assessments
		}
	}
	writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, respPayload)
}

// RepairMotionRun executes a bounded, targeted Q2 visual repair pass against the active critiqued revision,
// sharing the run's BudgetTracker, enforcing actual routed model pricing and Layer 1 technical hard-gates.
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
	reqHash := hashRequestPayload(body)

	run.Lock()
	defer run.Unlock()

	parentID := strings.TrimSpace(body.ParentRevisionID)
	cacheKey := ""
	if body.IdempotencyKey != "" {
		cacheKey = fmt.Sprintf("repair:%s:%s", parentID, strings.TrimSpace(body.IdempotencyKey))
		if checkIdempotencyReplay(c, run, cacheKey, reqHash) {
			return
		}
	}

	if !run.Enabled {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrQualityLoopDisabled.Error(), "runReport": run.BuildRunReportLocked()})
		return
	}
	if run.IsCanceled() || run.Canceled {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrRunCanceled.Error(), "runReport": run.BuildRunReportLocked()})
		return
	}
	if run.Finalized {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrRunFinalized.Error(), "runReport": run.BuildRunReportLocked()})
		return
	}

	if parentID == "" || parentID != run.ActiveRevisionID {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": motionagent.ErrRevisionMismatch.Error()})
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
		writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, gin.H{
			"runId": run.RunID, "eligible": false, "shouldRecapture": false,
			"selectedRevisionId": run.SelectedRevisionID, "rolledBack": run.RolledBack,
			"stopReason": run.StopReason, "status": rep.Status, "runReport": rep,
		})
		return
	}
	if parent.RepairPlan == nil || !parent.RepairPlan.ShouldRepair {
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, gin.H{
			"runId": run.RunID, "eligible": false, "shouldRecapture": false,
			"selectedRevisionId": run.SelectedRevisionID, "rolledBack": run.RolledBack,
			"stopReason": "parent revision has no actionable repair plan", "status": rep.Status, "runReport": rep,
		})
		return
	}

	ql2Active := run.Q6EffectiveFlags != nil && run.Q6EffectiveFlags.QualityLoopV2 && !motionagent.IsQualityLoopV2GloballyDisabled()
	var priorAnchors []float64
	if parent.Critique != nil {
		priorAnchors = append(priorAnchors, parent.Critique.SampledTimestamps...)
	}
	localPatchFallbackReason := ""
	if ql2Active {
		localAvail := run.Q6EffectiveFlags != nil && run.Q6EffectiveFlags.LocalPatchEdit && !motionagent.IsLocalPatchGloballyDisabled()
		dec := critic.DecideQL2Repair(parent.Critique, run.ObjectBindingReport, localAvail, run.Tracker.RemainingCalls())
		if dec.Action == "local_patch_first" && len(dec.TargetObjectIDs) > 0 {
			activeSpec := parent.Spec
			if activeSpec == nil {
				activeSpec = run.Spec
			}
			activeSpecSHA := parent.SpecSHA256
			if activeSpecSHA == "" {
				activeSpecSHA = motionpatch.HashSpec(activeSpec)
			}
			patchReq, buildErr := buildDeterministicQL2LocalPatch(parent.Critique, run.ObjectBindingReport, dec.TargetObjectIDs, parent.RevisionID, parent.HTMLSHA256, activeSpecSHA)
			if buildErr != nil {
				localPatchFallbackReason = buildErr.Error()
			} else {
				patchRes, patchErr := motionpatch.ApplyPatch(parent.HTML, activeSpec, patchReq)
				if patchErr != nil {
					localPatchFallbackReason = patchErr.Error()
				} else if patchRes == nil || !patchRes.Applied {
					if patchRes != nil && patchRes.FallbackReason != "" {
						localPatchFallbackReason = patchRes.FallbackReason
					} else {
						localPatchFallbackReason = "local_patch_not_applied"
					}
				} else {
					tech := critic.RunTechnicalCheck(patchRes.NewHTML, patchRes.NewSpec)
					if !tech.Passed {
						localPatchFallbackReason = fmt.Sprintf("local_patch_failed_technical_gate (score=%.0f)", tech.Score)
					} else {
						nextRound := run.RoundsCompleted + 1
						revID := fmt.Sprintf("rev-%03d", len(run.Revisions))
						newRev := motionagent.CandidateRevision{
							RevisionID:        revID,
							ParentID:          parent.RevisionID,
							Round:             nextRound,
							HTML:              patchRes.NewHTML,
							HTMLSHA256:        patchRes.NewHTMLSHA256,
							Spec:              patchRes.NewSpec,
							SpecSHA256:        patchRes.NewSpecSHA256,
							TargetObjectIDs:   append([]string(nil), dec.TargetObjectIDs...),
							PatchSummary:      fmt.Sprintf("QL2 local patch: %d op(s) on %v", patchRes.AppliedOps, dec.TargetObjectIDs),
							Truncated:         false,
							Technical:         tech,
							RenderStatus:      "not_rendered",
							RuntimeVerified:   false,
							VerificationState: "pending_runtime_verification",
							VerificationNote:  "QL2 local patch applied deterministically; awaiting runtime verification and visual re-critique before promotion",
							Eligible:          true,
							Source:            "quality_loop_local",
							EditMode:          "local_patch",
						}
						run.Revisions = append(run.Revisions, newRev)
						run.RoundsCompleted = nextRound
						run.ActiveRevisionID = revID
						if patchRes.NewSpec != nil {
							run.Spec = patchRes.NewSpec
						}
						// Preserve original protocol, styleframe anchors, and prior common anchors for before/after comparability.
						var sfAnchors []spec.StyleframeRef
						if run.FrozenArtDirection != nil {
							sfAnchors = run.FrozenArtDirection.StyleframeEvidence
						}
						run.SamplingPlan = critic.BuildAdaptiveSamplingPlan(run.DurationSec, run.Spec, run.Mode, run.GenProtocolType, sfAnchors, priorAnchors)
						run.StageReports = append(run.StageReports, recordStageUsage("visual-repair-local-patch", nextRound, 0, "succeeded", nil, 0, "deterministic_patch", false, "0 LLM calls; local patch applied to "+strings.Join(dec.TargetObjectIDs, ",")))
						rep := run.BuildRunReportLocked()
						ql2St := &critic.QualityLoopV2Status{
							TechnicalStatus:         "passed",
							VisualEvaluationStatus:  "not_visually_evaluated",
							ContentEvaluationStatus: "not_evaluated",
							RepairStatus:            "local_repaired",
							SelectionStatus:         "kept_initial",
							RolledBack:              false,
						}
						writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, gin.H{
							"runId":              run.RunID,
							"revisionId":         revID,
							"parentRevisionId":   parent.RevisionID,
							"repairMode":         "local_patch",
							"eligible":           true,
							"shouldRecapture":    true,
							"runtimeVerified":    false,
							"verificationState":  newRev.VerificationState,
							"html":               patchRes.NewHTML,
							"htmlSha256":         patchRes.NewHTMLSHA256,
							"spec":               patchRes.NewSpec,
							"specSha256":         patchRes.NewSpecSHA256,
							"technicalReport":    tech,
							"selectedRevisionId": run.SelectedRevisionID,
							"rolledBack":         run.RolledBack,
							"samplingPlan":       run.SamplingPlan,
							"ql2Decision":        dec,
							"ql2Status":          ql2St,
							"status":             rep.Status,
							"runReport":          rep,
						})
						return
					}
				}
			}
			// Local patch failed: if caller disabled full-repair fallback, preserve original candidate immediately.
			if body.FallbackToFullRepair != nil && !*body.FallbackToFullRepair {
				run.RolledBack = true
				run.QualityLoopStatus = "best_effort_draft"
				run.StopReason = "local patch failed and full-repair fallback disabled: " + localPatchFallbackReason
				rep := run.BuildRunReportLocked()
				ql2St := &critic.QualityLoopV2Status{
					TechnicalStatus:         "passed",
					VisualEvaluationStatus:  "visually_failed",
					ContentEvaluationStatus: "not_evaluated",
					RepairStatus:            "repair_failed",
					SelectionStatus:         "rolled_back_to_best",
					RolledBack:              true,
					RollbackReason:          run.StopReason,
				}
				writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, gin.H{
					"runId":                    run.RunID,
					"repairMode":               "local_patch_failed",
					"localPatchFallbackReason": localPatchFallbackReason,
					"eligible":                 false,
					"shouldRecapture":          false,
					"selectedRevisionId":       run.SelectedRevisionID,
					"rolledBack":               true,
					"stopReason":               run.StopReason,
					"ql2Status":                ql2St,
					"status":                   rep.Status,
					"runReport":                rep,
				})
				return
			}
		}
	}

	decision, err := h.routing.Resolve(c.Request.Context(), router.Request{
		Modality:   "text",
		RouteMode:  run.GenRouteMode,
		ProviderID: run.GenProviderID,
		ChannelID:  run.GenChannelID,
		ModelID:    run.GenModelID,
	})
	if err != nil {
		run.QualityLoopStatus = "best_effort_draft"
		run.StopReason = "unable to resolve repair model route"
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, gin.H{
			"runId": run.RunID, "eligible": false, "shouldRecapture": false,
			"selectedRevisionId": run.SelectedRevisionID, "rolledBack": run.RolledBack,
			"stopReason": run.StopReason, "status": rep.Status, "runReport": rep,
		})
		return
	}
	ensureMotionTimeoutForTask(decision, run.Mode, run.BaseReport.TaskAnalysis.Complexity)

	// Verify actual resolved model identity for repair pricing & capabilities (never blindly reuse old pricing).
	repInPrice, repOutPrice := h.lookupModelPricing(c.Request.Context(), decision.ProviderID, decision.ChannelID, decision.ProviderModelID)
	if decision.ProviderID == run.GenProviderID && decision.ChannelID == run.GenChannelID && decision.ProviderModelID == run.GenModelID {
		if repInPrice == nil {
			repInPrice = run.GenInputPrice
		}
		if repOutPrice == nil {
			repOutPrice = run.GenOutputPrice
		}
	}
	repCaps := motionagent.ResolveModelCapabilities(decision.ProviderModelID, decision.ProtocolType, nil)

	repairTokens := run.Tracker.Plan().Repair.MaxOutputTokens
	if repairTokens <= 0 {
		repairTokens = 14336
	}
	if repCaps.MaxOutputTokens > 0 && repairTokens > repCaps.MaxOutputTokens {
		repairTokens = repCaps.MaxOutputTokens
	}
	if !run.Tracker.CanAffordCalls(2) {
		run.QualityLoopStatus = "degraded_budget"
		run.StopReason = fmt.Sprintf("insufficient remaining call budget (%d) for full repair + re-verify cycle (requires 2 calls)", run.Tracker.RemainingCalls())
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, run.StopReason)
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, gin.H{
			"runId": run.RunID, "eligible": false, "shouldRecapture": false,
			"selectedRevisionId": run.SelectedRevisionID, "rolledBack": run.RolledBack,
			"stopReason": run.StopReason, "status": rep.Status, "runReport": rep,
		})
		return
	}

	resv, budErr := run.Tracker.Reserve("visual-repair", repairTokens)
	if budErr != nil {
		run.QualityLoopStatus = "degraded_budget"
		run.StopReason = budErr.Error()
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, budErr.Error())
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, gin.H{
			"runId": run.RunID, "eligible": false, "shouldRecapture": false,
			"selectedRevisionId": run.SelectedRevisionID, "rolledBack": run.RolledBack,
			"stopReason": run.StopReason, "status": rep.Status, "runReport": rep,
		})
		return
	}

	// Q3-11: Retrieve defect-matched repair knowledge under shared repair stage budget,
	// honoring the same DisableTaskRouting ablation switch as GenerateMotion.
	h.syncApprovedMotionKnowledge(c)
	defectTypes := make([]string, 0, len(parent.RepairPlan.Actions))
	if parent.Critique != nil {
		for _, d := range parent.Critique.Defects {
			if strings.TrimSpace(d.Type) != "" {
				defectTypes = append(defectTypes, d.Type)
			}
		}
	}
	repairBudget := motionagent.StageBudgetTokens(run.Mode, "repair")
	repairResSel := defaultMotionOrchestrator.Resources().SelectForTaskStage(resources.TaskRetrievalRequest{
		Stage:              "repair",
		Prompt:             run.Prompt,
		StylePreset:        run.StylePreset,
		AspectRatio:        run.AspectRatio,
		WorkType:           run.BaseReport.TaskAnalysis.WorkType,
		SecondaryWorkTypes: run.BaseReport.TaskAnalysis.SecondaryWorkTypes,
		Language:           run.Language,
		AvailableTools:     run.BaseReport.TaskAnalysis.AvailableTools,
		DefectTypes:        defectTypes,
		StageBudgetTokens:  repairBudget,
		DisableTaskRouting: run.DisableTaskRouting,
	})
	if run.BaseReport.RetrievalTrace != nil {
		run.BaseReport.RetrievalTrace.Stages = append(
			run.BaseReport.RetrievalTrace.Stages,
			motionagent.BuildStageTrace("repair", skills.SkillSelectionResult{}, repairResSel, true),
		)
	}

	sysPrompt, userPrompt := (motionagent.RepairPlanner{}).BuildTargetedRepairPromptsWithFrozenArtDirection(
		run.Language, run.Prompt, run.AspectRatio, run.DurationSec,
		parent.HTML, run.Spec, *parent.RepairPlan, repairResSel.RenderedText, run.FrozenArtDirection,
	)

	callCtx, cancelCall := run.DeriveCallContext(c.Request.Context())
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
		run.Tracker.ReconcileWithPricing(resv, nil, repInPrice, repOutPrice, nil)
		run.RoundsCompleted = nextRound
		run.RolledBack = true
		failCat, qlStatus, stopWhy := classifyQualityLoopInvokeError(run, "targeted repair", invokeErr)
		run.QualityLoopStatus = qlStatus
		run.StopReason = stopWhy
		run.StageReports = append(run.StageReports, recordStageUsage("visual-repair", nextRound, maxTok, "failed", nil, elapsedMs, "", false, failCat+": "+run.StopReason))
		h.usage.Log(c.Request.Context(), usage.Input{
			ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
			ModelID: decision.ProviderModelID, Modality: "text", RouteMode: decision.RouteMode,
			Status: motionagent.RunStatusFailed, DurationMs: elapsedMs,
		})
		rep := run.BuildRunReportLocked()
		writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, gin.H{
			"runId": run.RunID, "revisionId": revID, "eligible": false, "shouldRecapture": false,
			"selectedRevisionId": run.SelectedRevisionID, "rolledBack": run.RolledBack,
			"stopReason": run.StopReason, "status": rep.Status, "runReport": rep,
		})
		return
	}

	run.Tracker.ReconcileWithPricing(resv, res.Usage, repInPrice, repOutPrice, nil)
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

	if eligible && ql2Active && len(priorAnchors) > 0 {
		var sfAnchors []spec.StyleframeRef
		if run.FrozenArtDirection != nil {
			sfAnchors = run.FrozenArtDirection.StyleframeEvidence
		}
		run.SamplingPlan = critic.BuildAdaptiveSamplingPlan(run.DurationSec, run.Spec, run.Mode, decision.ProtocolType, sfAnchors, priorAnchors)
	}
	rep := run.BuildRunReportLocked()
	resp := gin.H{
		"runId":              run.RunID,
		"revisionId":         revID,
		"parentRevisionId":   parent.RevisionID,
		"repairMode":         "full_repair",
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
	if localPatchFallbackReason != "" {
		resp["localPatchFallbackReason"] = localPatchFallbackReason
	}
	if eligible {
		resp["html"] = repairedHTML
		resp["htmlSha256"] = newRev.HTMLSHA256
	}
	writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, resp)
}

// FinalizeMotionRun seals a QualityRun (finalize, accept_draft, or cancel) and returns
// the server-authoritative best eligible candidate revision and complete RunReport.
// Calling cancel aborts any in-flight LLM call immediately without waiting for run.mu.
// Repeated finalize calls are idempotent and return the stable terminal snapshot.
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

	// Abort any in-flight critique/repair LLM calls immediately while preserving user stop intent.
	// Guard accept_draft: never cancel a pre-implementation Q4 design run that has no motion draft yet!
	if action == "cancel" {
		run.CancelWithIntent(action)
	} else if action == "accept_draft" {
		if run.HasImplementedMotion() {
			run.CancelWithIntent(action)
		}
	}

	run.Lock()
	defer run.Unlock()

	if run.Finalized && run.FinalResp != nil {
		c.Data(run.FinalResp.StatusCode, "application/json; charset=utf-8", run.FinalResp.Body)
		return
	}

	switch action {
	case "accept_draft":
		if !run.HasImplementedMotionLocked() {
			c.JSON(http.StatusConflict, gin.H{
				"status": motionagent.RunStatusFailed,
				"error":  "cannot accept_draft before an implemented motion candidate exists",
			})
			return
		}
		if run.QualityLoopStatus != "passed" && run.QualityLoopStatus != "failed" {
			run.QualityLoopStatus = "user_accepted_draft"
			run.StopReason = "user accepted draft before visual critique completed"
			run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, run.StopReason)
		}
	case "cancel":
		run.Canceled = true
		if run.QualityLoopStatus != "passed" && run.QualityLoopStatus != "failed" && run.QualityLoopStatus != "user_accepted_draft" {
			run.QualityLoopStatus = "canceled"
			run.StopReason = "quality loop canceled by user"
			run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, run.StopReason)
		}
	}
	run.Finalized = true

	rep := run.BuildRunReportLocked()
	best := run.SelectedRevision()
	var code int
	var payload gin.H
	if best == nil || !best.Eligible {
		code = http.StatusBadGateway
		payload = gin.H{
			"runId":             run.RunID,
			"status":            motionagent.RunStatusFailed,
			"qualityLoopStatus": "failed",
			"error":             motionagent.ErrNoEligibleCandidate.Error(),
			"rolledBack":        run.RolledBack,
			"stopReason":        run.StopReason,
			"runReport":         rep,
		}
	} else {
		code = http.StatusOK
		payload = gin.H{
			"runId":              run.RunID,
			"status":             rep.Status,
			"qualityLoopStatus":  run.QualityLoopStatus,
			"selectedRevisionId": best.RevisionID,
			"html":               best.HTML,
			"htmlSha256":         best.HTMLSHA256,
			"technicalReport":    best.Technical,
			"critique":           best.Critique,
			"rolledBack":         run.RolledBack,
			"selectionReason":    run.SelectionReason,
			"stopReason":         run.StopReason,
			"runReport":          rep,
		}
	}
	b, _ := json.Marshal(payload)
	run.FinalResp = &motionagent.CachedHTTPResponse{StatusCode: code, Body: b}
	c.Data(code, "application/json; charset=utf-8", b)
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

func buildUnevaluatedConsistencyReport(
	run *motionagent.QualityRun,
	capture *critic.RenderCaptureResult,
	status string,
	reason string,
) *motionagent.StyleframeConsistencyReport {
	hashMatch := run.FrozenArtDirection != nil && run.Spec != nil && run.Spec.ArtDirectionHash == run.FrozenArtDirection.Hash
	rep := &motionagent.StyleframeConsistencyReport{
		Status:                status,
		ArtDirectionHashMatch: hashMatch,
		Reason:                reason,
		Summary:               reason,
	}
	if run.FrozenArtDirection == nil {
		return rep
	}
	for _, ref := range run.FrozenArtDirection.StyleframeEvidence {
		item := motionagent.StyleframeConsistencyItem{
			StyleframeID:  ref.StyleframeID,
			SceneID:       ref.SceneID,
			TargetTimeSec: ref.TargetTimeSec,
			Status:        status,
			Notes:         reason,
		}
		if matched := findMatchingCapturedFrame(capture, ref); matched != nil {
			t := matched.TimeSec
			item.MatchedFrameTime = &t
		}
		rep.Items = append(rep.Items, item)
	}
	return rep
}

func findMatchingCapturedFrame(capture *critic.RenderCaptureResult, ref spec.StyleframeRef) *critic.FrameSample {
	if capture == nil {
		return nil
	}
	var best *critic.FrameSample
	bestDiff := 0.55
	for i := range capture.Frames {
		f := &capture.Frames[i]
		diff := math.Abs(f.TimeSec - ref.TargetTimeSec)
		if diff <= bestDiff {
			if ref.SceneID == "" || f.SceneID == "" || f.SceneID == ref.SceneID {
				bestDiff = diff
				best = f
			}
		}
	}
	return best
}

// prepareStyleframeConsistencyLocked loads persisted Styleframe images for VLM
// side-by-side consistency verification while strictly respecting existing multimodal
// frame-count and byte caps (never bypassing caps or fabricating scores).
func (h *Handlers) prepareStyleframeConsistencyLocked(
	ctx context.Context,
	run *motionagent.QualityRun,
	capture *critic.RenderCaptureResult,
	existingImages []protocol.ImageInput,
) (sfImages []protocol.ImageInput, promptNote string, report *motionagent.StyleframeConsistencyReport) {
	hashMatch := run.FrozenArtDirection != nil && run.Spec != nil && run.Spec.ArtDirectionHash == run.FrozenArtDirection.Hash
	report = &motionagent.StyleframeConsistencyReport{
		Status:                "evaluated",
		ArtDirectionHashMatch: hashMatch,
	}
	maxTotalImages := critic.MaxFramesStandard
	if strings.EqualFold(run.Mode, "pro") {
		maxTotalImages = critic.MaxFramesPro
	}

	usedDecoded := 0
	usedB64 := 0
	for _, img := range existingImages {
		usedB64 += len(img.Base64)
		usedDecoded += (len(img.Base64) * 3) / 4
	}

	var notes []string
	attachedCount := 0
	for _, ref := range run.FrozenArtDirection.StyleframeEvidence {
		item := motionagent.StyleframeConsistencyItem{
			StyleframeID:  ref.StyleframeID,
			SceneID:       ref.SceneID,
			TargetTimeSec: ref.TargetTimeSec,
			Status:        "not_evaluated_budget",
		}
		matched := findMatchingCapturedFrame(capture, ref)
		if matched == nil {
			item.Status = "anchor_missing"
			item.Notes = "no captured final frame matched styleframe target timestamp"
			report.Items = append(report.Items, item)
			continue
		}
		t := matched.TimeSec
		item.MatchedFrameTime = &t

		if len(existingImages)+len(sfImages) >= maxTotalImages {
			item.Status = "not_evaluated_budget"
			item.Notes = fmt.Sprintf("multimodal image cap (%d) reached; styleframe image not attached", maxTotalImages)
			report.Items = append(report.Items, item)
			continue
		}
		if h.assets == nil || strings.TrimSpace(ref.AssetID) == "" {
			item.Status = "not_evaluated_budget"
			item.Notes = "styleframe asset unavailable on server"
			report.Items = append(report.Items, item)
			continue
		}
		raw, ast, err := h.assets.ReadBytes(ctx, ref.AssetID)
		if err != nil || len(raw) == 0 {
			item.Status = "not_evaluated_budget"
			item.Notes = "failed to read persisted styleframe asset"
			report.Items = append(report.Items, item)
			continue
		}
		b64 := base64.StdEncoding.EncodeToString(raw)
		if usedDecoded+len(raw) > critic.MaxTotalDecodedBytes || usedB64+len(b64) > critic.MaxTotalBase64Bytes {
			item.Status = "not_evaluated_budget"
			item.Notes = "multimodal byte budget exceeded; styleframe image not attached"
			report.Items = append(report.Items, item)
			continue
		}
		usedDecoded += len(raw)
		usedB64 += len(b64)
		sfImages = append(sfImages, protocol.ImageInput{
			MimeType: ast.MimeType,
			Base64:   b64,
			FileName: fmt.Sprintf("styleframe_%s_%s_%.2fs.jpg", ref.StyleframeID, ref.SceneID, ref.TargetTimeSec),
		})
		attachedCount++
		item.Status = "consistent"
		item.Notes = fmt.Sprintf("paired styleframe %s with final frame #%d (t=%.2fs)", ref.StyleframeID, matched.Index, matched.TimeSec)
		report.Items = append(report.Items, item)
		notes = append(notes, fmt.Sprintf("- Styleframe %s (scene=%s, t=%.2fs, attached image #%d) corresponds to final rendered frame #%d (t=%.2fs). Verify subject identity, structure/proportion continuity, composition/hierarchy, palette/materials, focal emphasis, and text layout (allow natural animation motion; report severe drift as defect type 'styleframe_drift').",
			ref.StyleframeID, ref.SceneID, ref.TargetTimeSec, len(existingImages)+len(sfImages), matched.Index, matched.TimeSec))
	}

	if attachedCount == 0 {
		report.Status = "not_evaluated_budget"
		report.Reason = "no styleframe images could be paired within multimodal image/byte limits"
		report.Summary = report.Reason
		return nil, "", report
	}
	if attachedCount < len(run.FrozenArtDirection.StyleframeEvidence) {
		report.Status = "partial"
	}
	promptNote = "Q4 Styleframe-to-Final Consistency Verification (FrozenArtDirection hash=" + run.FrozenArtDirection.Hash + "):\n" + strings.Join(notes, "\n")
	return sfImages, promptNote, report
}

func finalizeConsistencyReportFromCritique(rep *motionagent.StyleframeConsistencyReport, vis *critic.VisualCritiqueReport) {
	if rep == nil || vis == nil {
		return
	}
	hasMajorDrift := false
	hasMinorDrift := false
	for _, d := range vis.Defects {
		if strings.Contains(strings.ToLower(d.Type), "styleframe") || strings.Contains(strings.ToLower(d.Type), "drift") || strings.Contains(strings.ToLower(d.Type), "consistency") {
			if d.Severity == "critical" || d.Severity == "major" {
				hasMajorDrift = true
			} else {
				hasMinorDrift = true
			}
		}
	}
	for i := range rep.Items {
		if rep.Items[i].Status == "consistent" {
			if hasMajorDrift {
				rep.Items[i].Status = "major_drift"
				f := false
				rep.Items[i].SameSubject = &f
			} else if hasMinorDrift {
				rep.Items[i].Status = "minor_drift"
			} else {
				t := true
				rep.Items[i].SameSubject = &t
				rep.Items[i].StructurePreserved = &t
				rep.Items[i].CompositionAligned = &t
				rep.Items[i].PaletteConsistent = &t
				rep.Items[i].FocusPreserved = &t
				rep.Items[i].TextLayoutAligned = &t
			}
		}
	}
	if hasMajorDrift {
		rep.Summary = "VLM critique detected major Styleframe-to-final visual drift."
	} else if hasMinorDrift {
		rep.Summary = "VLM critique observed minor Styleframe-to-final variation within animation progression."
	} else if rep.Status == "evaluated" || rep.Status == "partial" {
		rep.Summary = "Paired Styleframe anchors verified by VLM with zero major drift defects."
	}
}

// buildDeterministicQL2LocalPatch maps localized blocking visual defects onto verified
// declarative PatchOps without invoking an extra LLM call. If any blocking defect cannot
// be safely mapped to a verified capability on its target object, it returns an error so
// QL2 can either fall back to bounded full repair or preserve the original candidate.
func buildDeterministicQL2LocalPatch(
	vis *critic.VisualCritiqueReport,
	bindingRep *critic.ObjectBindingReport,
	targetIDs []string,
	baseRevID, baseHTMLSHA, baseSpecSHA string,
) (motionpatch.MotionPatchRequest, error) {
	req := motionpatch.MotionPatchRequest{
		BaseRevisionID:  baseRevID,
		BaseHTMLSHA256:  baseHTMLSHA,
		BaseSpecSHA256:  baseSpecSHA,
		Source:          "quality_loop_local",
		TargetObjectIDs: targetIDs,
	}
	if vis == nil || bindingRep == nil || len(targetIDs) == 0 {
		return req, fmt.Errorf("missing critique, binding report, or target object IDs")
	}

	capMap := make(map[string]map[string]bool)
	for _, it := range bindingRep.Items {
		m := make(map[string]bool)
		for _, vc := range it.VerifiedCapabilities {
			if vc.Verified {
				m[vc.Property] = true
			}
		}
		capMap[it.ObjectID] = m
	}

	seen := make(map[string]bool)
	for _, d := range vis.Defects {
		if !critic.IsBlockingVisualDefect(d) {
			continue
		}
		objID := strings.TrimSpace(d.ElementHint)
		if objID == "" || seen[objID] {
			continue
		}
		caps := capMap[objID]
		if len(caps) == 0 {
			return req, fmt.Errorf("target object %q has no verified editable capabilities", objID)
		}
		dt := strings.ToLower(strings.TrimSpace(d.Type))
		switch {
		case strings.Contains(dt, "overlap") || strings.Contains(dt, "clip") || strings.Contains(dt, "occlusion") || strings.Contains(dt, "cutoff") || strings.Contains(dt, "offscreen"):
			if !caps["position"] && !caps["transform"] {
				return req, fmt.Errorf("target object %q does not have verified position/transform capability for %s", objID, dt)
			}
			dyNudge := 48.0
			req.Ops = append(req.Ops, motionpatch.MotionPatchOp{
				Op:       motionpatch.OpSetTransform,
				ObjectID: objID,
				DY:       &dyNudge,
			})
			seen[objID] = true
		case strings.Contains(dt, "contrast"):
			if !caps["color"] {
				return req, fmt.Errorf("target object %q does not have verified color capability for %s", objID, dt)
			}
			hiContrast := "#F8FAFC"
			req.Ops = append(req.Ops, motionpatch.MotionPatchOp{
				Op:       motionpatch.OpSetStyle,
				ObjectID: objID,
				Color:    &hiContrast,
			})
			seen[objID] = true
		case strings.Contains(dt, "blank") || strings.Contains(dt, "invisible"):
			if !caps["visibility"] {
				return req, fmt.Errorf("target object %q does not have verified visibility capability for %s", objID, dt)
			}
			visTrue := true
			req.Ops = append(req.Ops, motionpatch.MotionPatchOp{
				Op:       motionpatch.OpSetVisibility,
				ObjectID: objID,
				Visible:  &visTrue,
			})
			seen[objID] = true
		default:
			return req, fmt.Errorf("defect type %q on object %q has no deterministic local patch mapping", dt, objID)
		}
	}

	if len(req.Ops) == 0 {
		return req, fmt.Errorf("no actionable local patch operations could be derived from blocking defects")
	}
	return req, nil
}

type motionIntegrityCheckReq struct {
	RunID                  string                        `json:"runId,omitempty"`
	RevisionID             string                        `json:"revisionId,omitempty"`
	Capture                *critic.RenderCaptureResult   `json:"capture,omitempty"`
	ProbeSnapshots         []critic.RuntimeProbeSnapshot `json:"probeSnapshots,omitempty"`
	Spec                   *spec.MotionSpec              `json:"spec,omitempty"`
	DeclaredDurationSec    int                           `json:"declaredDurationSec,omitempty"`
	RuntimeLoaded          *bool                         `json:"runtimeLoaded,omitempty"`
	GSAPLoaded             *bool                         `json:"gsapLoaded,omitempty"`
	ActualTimelineDuration *float64                      `json:"actualTimelineDuration,omitempty"`
	JSErrors               []string                      `json:"jsErrors,omitempty"`
	AllowIntentionalBlank  bool                          `json:"allowIntentionalBlank,omitempty"`
	AllowStaticPiece       bool                          `json:"allowStaticPiece,omitempty"`
}

// CheckMotionIntegrity provides the zero-paid, always-on production piece-integrity diagnostic
// contract shared by QualityLoop=OFF Studio generation, Benchmark runs, and CI regression suites.
// It NEVER invokes any LLM and NEVER mutates Q3-Q6 experimental switches.
func (h *Handlers) CheckMotionIntegrity(c *gin.Context) {
	var body motionIntegrityCheckReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "error": "invalid integrity-check request body"})
		return
	}

	specObj := body.Spec
	declDur := body.DeclaredDurationSec
	var attachedRun *motionagent.QualityRun
	if strings.TrimSpace(body.RunID) != "" {
		if r, err := h.qualityRuns.Get(strings.TrimSpace(body.RunID)); err == nil && r != nil {
			attachedRun = r
			r.Lock()
			if specObj == nil {
				specObj = r.Spec
			}
			if declDur <= 0 {
				declDur = r.DurationSec
			}
			r.Unlock()
		}
	}
	if declDur <= 0 && specObj != nil && specObj.Canvas.Duration > 0 {
		declDur = specObj.Canvas.Duration
	}
	if declDur <= 0 {
		declDur = 8
	}

	if body.Capture != nil && len(body.Capture.Frames) > 0 {
		if _, valErr := critic.ValidateAndDecodeCapture(body.Capture, "standard", declDur); valErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "error": valErr.Error()})
			return
		}
	}

	rep := critic.EvaluatePieceIntegrity(critic.IntegrityCheckInput{
		Capture:                body.Capture,
		ProbeSnapshots:         body.ProbeSnapshots,
		Spec:                   specObj,
		DeclaredDurationSec:    declDur,
		RuntimeLoaded:          body.RuntimeLoaded,
		GSAPLoaded:             body.GSAPLoaded,
		ActualTimelineDuration: body.ActualTimelineDuration,
		JSErrors:               body.JSErrors,
		AllowIntentionalBlank:  body.AllowIntentionalBlank,
		AllowStaticPiece:       body.AllowStaticPiece,
	})

	if attachedRun != nil {
		attachedRun.Lock()
		revID := strings.TrimSpace(body.RevisionID)
		if revID == "" {
			revID = attachedRun.SelectedRevisionID
		}
		if revID == "" {
			revID = attachedRun.ActiveRevisionID
		}
		if rev := attachedRun.FindRevision(revID); rev != nil {
			repCopy := rep
			rev.IntegrityReport = &repCopy
		}
		if rep.Status == critic.IntegrityPieceFailed {
			attachedRun.PriorDegradedReasons = appendUniqueReason(attachedRun.PriorDegradedReasons, rep.Summary)
			if attachedRun.QualityLoopStatus == "" || attachedRun.QualityLoopStatus == "passed" || attachedRun.QualityLoopStatus == "pending" {
				attachedRun.QualityLoopStatus = "piece_integrity_failed"
			}
		} else if rep.InvalidRender {
			attachedRun.PriorDegradedReasons = appendUniqueReason(attachedRun.PriorDegradedReasons, rep.Summary)
			if attachedRun.QualityLoopStatus == "" || attachedRun.QualityLoopStatus == "passed" || attachedRun.QualityLoopStatus == "pending" {
				attachedRun.QualityLoopStatus = "degraded_invalid_render"
			}
		}
		attachedRun.Unlock()
	}

	c.JSON(http.StatusOK, gin.H{
		"status":          rep.Status,
		"failureCategory": rep.FailureCategory,
		"passed":          rep.Passed,
		"invalidRender":   rep.InvalidRender,
		"modelCalls":      0,
		"integrityReport": rep,
	})
}

// collectVisualQualityDiagnosticsForRunLocked automatically gathers authoritative production inputs
// (MotionSpec, AssetManifest + real SQLite asset governance, RuntimeProbeSnapshots, Capture,
// IntegrityReport, ExportResultEvidence, and Recipe comparison) and produces an opt-in, default-OFF
// VisualQualityDiagnosticReport without triggering any text or image model calls.
func (h *Handlers) collectVisualQualityDiagnosticsForRunLocked(
	ctx context.Context,
	run *motionagent.QualityRun,
	rev *motionagent.CandidateRevision,
	capture *critic.RenderCaptureResult,
	probes []critic.RuntimeProbeSnapshot,
	integrity *critic.IntegrityReport,
	exportEv *critic.ExportResultEvidence,
) *critic.VisualQualityDiagnosticReport {
	if run == nil {
		return nil
	}
	specObj := run.Spec
	if rev != nil && rev.Spec != nil {
		specObj = rev.Spec
	}
	manifest := run.AuthorizedAssets
	if rev != nil && len(rev.AssetManifest) > 0 {
		manifest = rev.AssetManifest
	}
	if len(manifest) == 0 && specObj != nil && len(specObj.AssetManifest) > 0 {
		manifest = specObj.AssetManifest
	}

	govByID := make(map[string]critic.AssetGovernanceSnapshot, len(manifest))
	if h.assets != nil {
		for _, entry := range manifest {
			id := strings.TrimSpace(entry.AssetID)
			if id == "" {
				continue
			}
			snap := critic.AssetGovernanceSnapshot{
				AssetID: id,
			}
			if meta, err := h.assets.Get(ctx, id); err == nil && meta != nil {
				snap.Exists = true
				snap.FileName = meta.FileName
				snap.MimeType = meta.MimeType
				snap.Source = meta.Source
			}
			if gov, err := h.assets.GetGovernance(ctx, id); err == nil && gov != nil {
				snap.GovernancePresent = true
				snap.UsageClass = gov.UsageClass
				snap.OriginKind = gov.OriginKind
				snap.Verified = gov.Verified
				snap.ProvenanceJSON = gov.ProvenanceJSON
			}
			govByID[id] = snap
		}
	}

	return critic.CollectVisualQualityDiagnostics(critic.VisualQualityCollectionInput{
		Spec:                      specObj,
		BaselineSpec:              run.BaselineSpec,
		RecipeID:                  run.RecipeID,
		RecipeEnteredPlanning:     run.RecipeEnteredPlanning,
		RecipeEnteredImplementing: run.RecipeEnteredImplementing,
		AssetManifest:             manifest,
		GovernanceByAssetID:       govByID,
		ProbeSnapshots:            probes,
		Capture:                   capture,
		IntegrityReport:           integrity,
		ExportEvidence:            exportEv,
	})
}
