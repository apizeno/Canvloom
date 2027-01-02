package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/apizeno/Canvloom/internal/motion/templates"
	"github.com/apizeno/Canvloom/internal/protocol"
	"github.com/apizeno/Canvloom/internal/router"
	"github.com/gin-gonic/gin"
)

func isAIParameterizationGloballyDisabled() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("CANVLOOM_DISABLE_AI_TEMPLATE_PARAM")))
	return v == "1" || v == "true" || v == "yes"
}

func isLoopbackBaseURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "127.0.0.1" || host == "localhost" || host == "::1"
}

func estimateTokenCount(text string) int {
	if text == "" {
		return 0
	}
	asciiCount := 0
	nonASCIICount := 0
	for _, r := range text {
		if r < 128 {
			asciiCount++
		} else {
			nonASCIICount++
		}
	}
	// Conservative upper-bound token estimate: ~3 ASCII chars/token, ~1 non-ASCII char/token + framing overhead.
	return (asciiCount+2)/3 + nonASCIICount + 64
}

// ParameterizeMotionTemplate runs the opt-in, single-call real AI template parameterization
// pipeline using Canvloom's existing BYOK model router and text protocol adapters.
//
// Hard guarantees:
//   - Default OFF: requires explicit enableAiParameterization=true AND confirmModelCall=true.
//   - Explicit template selection only (first phase supports tpl-product-launch-showcase).
//   - Explicit user model selection only (manual routeMode, no silent provider/model switching).
//   - Hard cap of 1 text model call, 0 retries, 0 image/video/audio calls, 0 auto-repair calls.
//   - Strict JSON parsing, user-field authority, commercial-claim guard, and SQLite asset governance.
//   - Never auto-instantiates or claims runtimeVerified=true / artisticQuality=PASS.
func (h *Handlers) ParameterizeMotionTemplate(c *gin.Context) {
	started := time.Now()
	var req templates.AIParameterizationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "invalid_request", "error": "invalid parameterization request body"})
		return
	}

	// 1. Default-OFF experimental gate & explicit user confirmation gate (0 upstream calls).
	if isAIParameterizationGloballyDisabled() || !req.EnableAIParameterization {
		c.JSON(http.StatusForbidden, gin.H{
			"code":  "ai_parameterization_disabled",
			"error": "AI template parameterization is disabled by default; explicitly enable the experimental option to use it",
		})
		return
	}
	if !req.ConfirmModelCall {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":  "ai_call_confirmation_required",
			"error": "explicit user confirmation (confirmModelCall=true) is required before invoking a text model",
		})
		return
	}

	// 2. Prompt & explicit template validation.
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": "missing_prompt", "error": "prompt is required for AI parameterization"})
		return
	}
	if utf8.RuneCountInString(prompt) > templates.AIParamMaxPromptRunes {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":  "prompt_too_long",
			"error": fmt.Sprintf("prompt exceeds maximum length of %d characters", templates.AIParamMaxPromptRunes),
		})
		return
	}

	templateID := strings.TrimSpace(req.TemplateID)
	if templateID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":  "explicit_template_required",
			"error": "templateId must be explicitly selected by the user before AI parameterization",
		})
		return
	}
	ts, exists := templates.DefaultRegistry().Get(templateID)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"code":  "unknown_template_id",
			"error": fmt.Sprintf("templateId %q is not registered", templateID),
		})
		return
	}
	if templateID != templates.TemplateIDProductLaunchShowcase {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"code":  "template_ai_parameterization_unsupported",
			"error": fmt.Sprintf("AI parameterization is currently scoped to %q only", templates.TemplateIDProductLaunchShowcase),
		})
		return
	}
	if reqVer := strings.TrimSpace(req.TemplateVersion); reqVer != "" && reqVer != ts.Version {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"code":  "incompatible_template_version",
			"error": fmt.Sprintf("requested templateVersion %q does not match registered %q", reqVer, ts.Version),
		})
		return
	}

	// 3. Duplicate in-flight requestId guard.
	reqID := strings.TrimSpace(req.RequestID)
	if reqID != "" {
		h.aiParamMu.Lock()
		if h.aiParamInFlight == nil {
			h.aiParamInFlight = map[string]bool{}
		}
		if h.aiParamInFlight[reqID] {
			h.aiParamMu.Unlock()
			c.JSON(http.StatusConflict, gin.H{
				"code":  "duplicate_in_flight_request",
				"error": fmt.Sprintf("parameterization request %q is already in flight", reqID),
			})
			return
		}
		h.aiParamInFlight[reqID] = true
		h.aiParamMu.Unlock()
		defer func() {
			h.aiParamMu.Lock()
			delete(h.aiParamInFlight, reqID)
			h.aiParamMu.Unlock()
		}()
	}

	// 4. Strict explicit model selection (no silent auto fallback or provider switching).
	if rm := strings.ToLower(strings.TrimSpace(req.RouteMode)); rm != "" && rm != "manual" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":  "explicit_model_selection_required",
			"error": "AI template parameterization requires explicit manual model selection (providerId + model); silent auto routing is disabled",
		})
		return
	}
	if strings.TrimSpace(req.ProviderID) == "" || strings.TrimSpace(req.Model) == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":  "missing_model_configuration",
			"error": "providerId and model must be explicitly selected before calling AI parameterization",
		})
		return
	}

	ctx := c.Request.Context()

	// 5. Fail-closed asset governance check BEFORE any upstream model call.
	//    AI can only reference assets the user explicitly authorized for this request and
	//    that pass full SQLite governance, MIME decode, SHA-256, and license allowlist checks.
	verifiedAssets := map[string]string{}
	declaredAssetSlots := map[string]bool{}
	for _, s := range ts.Slots {
		if s.Kind == "image_asset" {
			declaredAssetSlots[s.SlotID] = true
		}
	}
	resolvedAssetMode := templates.ProductLaunchAssetModeSingleImage
	if st, ok := req.FieldStates["assetMode"]; ok && strings.TrimSpace(st.Value) != "" {
		v := strings.TrimSpace(st.Value)
		if v == templates.ProductLaunchAssetModeSingleImage || v == templates.ProductLaunchAssetModeLayeredHardware {
			resolvedAssetMode = v
		}
	}
	for slotID, rawURL := range req.AuthorizedAssetBindings {
		rawURL = strings.TrimSpace(rawURL)
		if rawURL == "" {
			continue
		}
		if !declaredAssetSlots[slotID] {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"code":  "unknown_asset_slot",
				"field": "authorizedAssetBindings." + slotID,
				"error": fmt.Sprintf("asset slot %q is not declared on template %s", slotID, ts.TemplateID),
			})
			return
		}
		if resolvedAssetMode == templates.ProductLaunchAssetModeLayeredHardware && slotID == "productImageUrl" {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"code":  "layered_mode_incompatible_single_image",
				"field": "authorizedAssetBindings.productImageUrl",
				"error": "layered_hardware demo mode does not accept arbitrary single-image product bindings",
			})
			return
		}
		low := strings.ToLower(rawURL)
		if strings.HasPrefix(low, "data:") {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"code":  "inline_asset_forbidden",
				"field": "authorizedAssetBindings." + slotID,
				"error": "base64 data URLs are forbidden in template asset slots",
			})
			return
		}
		if strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") || strings.HasPrefix(low, "//") {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"code":  "external_asset_forbidden",
				"field": "authorizedAssetBindings." + slotID,
				"error": "external network URLs are forbidden in template asset slots",
			})
			return
		}
		assetID, ok := extractTemplateLocalAssetID(rawURL)
		if !ok {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"code":  "invalid_asset_url",
				"field": "authorizedAssetBindings." + slotID,
				"error": fmt.Sprintf("asset binding %q is not a valid /api/v1/assets/<id>/content path", rawURL),
			})
			return
		}
		ev, vErr := h.verifyTemplateImageAssetGovernance(ctx, slotID, assetID)
		if vErr != nil {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"code":  "asset_governance_rejected",
				"field": "authorizedAssetBindings." + slotID,
				"error": vErr.Error(),
			})
			return
		}
		verifiedAssets[slotID] = ev.URL
	}

	// 6. Resolve existing BYOK text model route (never bypasses provider/channel/model checks).
	decision, err := h.routing.Resolve(ctx, router.Request{
		Modality:   "text",
		RouteMode:  "manual",
		ProviderID: strings.TrimSpace(req.ProviderID),
		ChannelID:  strings.TrimSpace(req.ChannelID),
		ModelID:    strings.TrimSpace(req.Model),
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":  "model_route_resolution_failed",
			"error": err.Error(),
		})
		return
	}

	// 7. Build schema-derived prompts & enforce hard token/cost/timeout budgets BEFORE calling provider.
	sysPrompt, userPrompt := templates.BuildProductLaunchParameterizationPrompts(ts, req)
	maxOut := templates.AIParamMaxOutputTokens
	if req.MaxOutputTokens > 0 && req.MaxOutputTokens < maxOut {
		maxOut = req.MaxOutputTokens
	}
	maxTotal := templates.AIParamDefaultTotalTokens
	if req.MaxTotalTokens > 0 && req.MaxTotalTokens < maxTotal {
		maxTotal = req.MaxTotalTokens
	}
	estInputTokens := estimateTokenCount(sysPrompt) + estimateTokenCount(userPrompt)
	if estInputTokens+maxOut > maxTotal {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"code":  "budget_token_limit_exceeded",
			"error": fmt.Sprintf("estimated prompt+output tokens (%d+%d) exceed maxTotalTokens (%d)", estInputTokens, maxOut, maxTotal),
		})
		return
	}

	inPrice, outPrice := h.lookupModelPricing(ctx, decision.ProviderID, decision.ChannelID, decision.ProviderModelID)
	var preCallEstCost *float64
	costStatus := "unknown"
	if inPrice != nil && outPrice != nil {
		worst := (float64(estInputTokens)/1_000_000.0)*(*inPrice) + (float64(maxOut)/1_000_000.0)*(*outPrice)
		preCallEstCost = &worst
		costStatus = "estimated"
	} else {
		costStatus = "pricing_unavailable"
	}

	if req.MaxCostUSD != nil {
		if *req.MaxCostUSD < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"code": "invalid_budget", "error": "maxCostUsd must be non-negative"})
			return
		}
		if preCallEstCost == nil {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"code":  "unknown_model_pricing_cannot_enforce_cost_cap",
				"error": "cannot enforce maxCostUsd budget cap because pricing for this model is unknown; refusing call",
			})
			return
		}
		if *preCallEstCost > *req.MaxCostUSD {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"code":             "budget_cost_cap_exceeded",
				"error":            fmt.Sprintf("estimated worst-case cost ($%.6f) exceeds maxCostUsd ($%.6f)", *preCallEstCost, *req.MaxCostUSD),
				"estimatedCostUsd": *preCallEstCost,
			})
			return
		}
	}

	timeoutSec := templates.AIParamDefaultTimeoutSec
	if req.TimeoutSeconds > 0 {
		if req.TimeoutSeconds < timeoutSec {
			timeoutSec = req.TimeoutSeconds
		} else if req.TimeoutSeconds <= templates.AIParamMaxTimeoutSec {
			timeoutSec = req.TimeoutSeconds
		} else {
			timeoutSec = templates.AIParamMaxTimeoutSec
		}
	}
	decision.ChannelConfig.TimeoutMs = timeoutSec * 1000

	isLoopback := isLoopbackBaseURL(decision.ChannelConfig.BaseURL)
	ledger := templates.AIParameterizationLedger{
		ExecutionMode:   "real_provider_protocol",
		ProviderID:      decision.ProviderID,
		ChannelID:       decision.ChannelID,
		ProtocolType:    decision.ProtocolType,
		RequestedModel:  strings.TrimSpace(req.Model),
		ResolvedModel:   decision.ProviderModelID,
		MaxOutputTokens: maxOut,
		MaxTotalTokens:  maxTotal,
		CostStatus:      costStatus,
	}
	if isLoopback {
		ledger.ExecutionMode = "local_http_mock_provider"
		ledger.SimulatedProviderRequests = 1
		ledger.RealTextCalls = 0
	} else {
		ledger.SimulatedProviderRequests = 0
		ledger.RealTextCalls = 1
	}

	// 8. Invoke existing text protocol adapter EXACTLY ONCE (0 retries, 0 auto-repair).
	callCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSec)*time.Second)
	defer cancel()

	temp := 0.2
	chatReq := protocol.ChatRequest{
		Model: decision.ProviderModelID,
		Messages: []protocol.ChatMessage{
			{Role: "system", Content: sysPrompt},
			{Role: "user", Content: userPrompt},
		},
		Temperature: &temp,
		MaxTokens:   &maxOut,
	}

	chatRes, invokeErr := h.invokeTextProtocol(callCtx, decision, chatReq, nil)
	ledger.DurationMs = time.Since(started).Milliseconds()

	if invokeErr != nil {
		status := http.StatusBadGateway
		code := "upstream_model_error"
		if errors.Is(invokeErr, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
			status = 499
			code = "request_canceled"
		} else if errors.Is(invokeErr, context.DeadlineExceeded) || errors.Is(callCtx.Err(), context.DeadlineExceeded) {
			status = http.StatusGatewayTimeout
			code = "upstream_timeout"
		} else {
			var upErr *protocol.UpstreamError
			if errors.As(invokeErr, &upErr) {
				switch upErr.StatusCode {
				case http.StatusUnauthorized, http.StatusForbidden:
					status = http.StatusBadGateway
					code = "upstream_auth_failed"
				case http.StatusTooManyRequests:
					status = http.StatusTooManyRequests
					code = "upstream_rate_limited"
				default:
					if upErr.StatusCode >= 500 {
						status = http.StatusBadGateway
						code = "upstream_server_error"
					}
				}
			}
		}
		c.JSON(status, gin.H{
			"accepted":       false,
			"code":           code,
			"error":          invokeErr.Error(),
			"fallbackReason": code,
			"ledger":         ledger,
		})
		return
	}

	// Populate token & cost facts honestly (never coerce unknown cost to 0; never mix loopback mock into real billing).
	if chatRes != nil {
		ledger.ReturnedModel = strings.TrimSpace(chatRes.Model)
		if ledger.ReturnedModel != "" && !strings.EqualFold(ledger.ReturnedModel, decision.ProviderModelID) {
			ledger.ModelMismatch = true
		}
		if chatRes.Usage != nil {
			ledger.PromptTokens = chatRes.Usage.PromptTokens
			ledger.CompletionTokens = chatRes.Usage.EffectiveBillableOutputTokens()
			ledger.TotalTokens = chatRes.Usage.TotalTokens
			if ledger.TotalTokens == 0 {
				ledger.TotalTokens = ledger.PromptTokens + ledger.CompletionTokens
			}
			if !isLoopback && inPrice != nil && outPrice != nil {
				est := (float64(ledger.PromptTokens)/1_000_000.0)*(*inPrice) + (float64(ledger.CompletionTokens)/1_000_000.0)*(*outPrice)
				ledger.EstimatedCostUSD = &est
				ledger.CostStatus = "estimated"
			}
		}
	}
	if isLoopback {
		ledger.EstimatedCostUSD = nil
		ledger.ActualCostUSD = nil
		ledger.CostStatus = "unknown"
	}

	// 9. Check refusal, truncation, and model mismatch before parsing JSON.
	if chatRes == nil {
		c.JSON(http.StatusBadGateway, gin.H{
			"accepted":       false,
			"code":           "empty_upstream_response",
			"error":          "upstream model returned an empty response",
			"fallbackReason": "empty_upstream_response",
			"ledger":         ledger,
		})
		return
	}
	if strings.TrimSpace(chatRes.Refusal) != "" {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"accepted":       false,
			"code":           "model_refusal",
			"error":          "model refused the parameterization request: " + strings.TrimSpace(chatRes.Refusal),
			"fallbackReason": "model_refusal",
			"ledger":         ledger,
		})
		return
	}
	if protocol.IsTruncatedFinishReason(chatRes.FinishReason) {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"accepted":       false,
			"code":           "model_output_truncated",
			"error":          fmt.Sprintf("model output was truncated (finishReason=%q); refusing partial JSON without retry", chatRes.FinishReason),
			"fallbackReason": "model_output_truncated",
			"ledger":         ledger,
		})
		return
	}
	if req.StrictModelMatch && ledger.ModelMismatch {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"accepted":       false,
			"code":           "returned_model_mismatch",
			"error":          fmt.Sprintf("upstream returned model %q instead of explicitly requested %q", ledger.ReturnedModel, decision.ProviderModelID),
			"fallbackReason": "returned_model_mismatch",
			"ledger":         ledger,
		})
		return
	}

	// 10. Strict JSON parsing & security validation (0 automatic repair retries).
	prop, parseIssues, parseErr := templates.ParseStrictAIParameterProposal(chatRes.Text)
	if parseErr != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"accepted":         false,
			"code":             parseIssues[0].Code,
			"error":            parseErr.Error(),
			"fallbackUsed":     true,
			"fallbackReason":   parseIssues[0].Code,
			"validationIssues": parseIssues,
			"ledger":           ledger,
		})
		return
	}

	// 11. Reconcile proposal with TemplateSpec, user authority, commercial fact guard, and verified assets.
	result := templates.ReconcileAIParameterProposal(ts, req, prop, verifiedAssets)
	if ledger.ModelMismatch {
		result.ValidationIssues = append(result.ValidationIssues, templates.TemplateValidationIssue{
			Code:     "returned_model_mismatch",
			Field:    "model",
			Severity: "warning",
			Message:  fmt.Sprintf("upstream reported model %q while user requested %q", ledger.ReturnedModel, decision.ProviderModelID),
			Action:   "fallback_default",
		})
	}
	result.Ledger = ledger

	status := http.StatusOK
	if !result.Accepted {
		status = http.StatusUnprocessableEntity
	}
	c.JSON(status, result)
}
