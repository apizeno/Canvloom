package api

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/imagegen"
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

type motionDesignCreateReq struct {
	Prompt                   string                         `json:"prompt"`
	StylePreset              string                         `json:"stylePreset,omitempty"`
	AspectRatio              string                         `json:"aspectRatio,omitempty"`
	DurationSec              int                            `json:"durationSec,omitempty"`
	LogoURL                  string                         `json:"logoUrl,omitempty"`
	Language                 string                         `json:"language,omitempty"`
	Mode                     string                         `json:"mode,omitempty"`      // fast | standard | pro
	EntryMode                string                         `json:"entryMode,omitempty"` // free | template | pro
	RecipeID                 string                         `json:"recipeId,omitempty"`  // explicit trusted Motion Recipe ID
	RouteMode                string                         `json:"routeMode,omitempty"`
	ProviderID               string                         `json:"providerId,omitempty"`
	ChannelID                string                         `json:"channelId,omitempty"`
	Model                    string                         `json:"model,omitempty"`
	VisionEnabled            *bool                          `json:"visionEnabled,omitempty"`
	DisableQualityLoop       bool                           `json:"disableQualityLoop,omitempty"`
	EnableTaskRouting        bool                           `json:"enableTaskRouting,omitempty"`
	DisableTaskRouting       bool                           `json:"disableTaskRouting,omitempty"`
	EnableCreativeDesign     bool                           `json:"enableCreativeDesign,omitempty"`
	DisableCreativeDesign    bool                           `json:"disableCreativeDesign,omitempty"`
	EnableVisualReferences   bool                           `json:"enableVisualReferences,omitempty"`
	DisableVisualReferences  bool                           `json:"disableVisualReferences,omitempty"`
	EnableQ5Primitives       bool                           `json:"enableQ5Primitives,omitempty"`
	DisableQ5Primitives      bool                           `json:"disableQ5Primitives,omitempty"`
	EnableNarrativeDirector  bool                           `json:"enableNarrativeDirector,omitempty"`
	DisableNarrativeDirector bool                           `json:"disableNarrativeDirector,omitempty"`
	EnableMotionSpecV2       bool                           `json:"enableMotionSpecV2,omitempty"`
	DisableMotionSpecV2      bool                           `json:"disableMotionSpecV2,omitempty"`
	EnableLocalPatchEdit     bool                           `json:"enableLocalPatchEdit,omitempty"`
	DisableLocalPatchEdit    bool                           `json:"disableLocalPatchEdit,omitempty"`
	EnableQualityLoopV2      bool                           `json:"enableQualityLoopV2,omitempty"`
	DisableQualityLoopV2     bool                           `json:"disableQualityLoopV2,omitempty"`
	NarrativeOverride        *motionagent.NarrativeOverride `json:"narrativeOverride,omitempty"`
	ReferenceIDs             []string                       `json:"referenceIds,omitempty"`
	EnableNativeStyleframe   bool                           `json:"enableNativeStyleframe,omitempty"`
	DisableNativeStyleframe  bool                           `json:"disableNativeStyleframe,omitempty"`
	EnableMultimodalAssets   bool                           `json:"enableMultimodalAssets,omitempty"`
	DisableMultimodalAssets  bool                           `json:"disableMultimodalAssets,omitempty"`
	EnableThreeHybrid        bool                           `json:"enableThreeHybrid,omitempty"`
	DisableThreeHybrid       bool                           `json:"disableThreeHybrid,omitempty"`
	AuthorizeImageGeneration bool                           `json:"authorizeImageGeneration,omitempty"`
	MaxImageCalls            *int                           `json:"maxImageCalls,omitempty"`
	ImageRouteMode           string                         `json:"imageRouteMode,omitempty"`
	ImageProviderID          string                         `json:"imageProviderId,omitempty"`
	ImageChannelID           string                         `json:"imageChannelId,omitempty"`
	ImageModel               string                         `json:"imageModel,omitempty"`
	ImageSize                string                         `json:"imageSize,omitempty"`
	ImagePrompt              string                         `json:"imagePrompt,omitempty"`
	StyleframeAssetID        string                         `json:"styleframeAssetId,omitempty"`
	StrictStyleframeReuse    bool                           `json:"strictStyleframeReuse,omitempty"`
	AuthorizedAssetIDs       []string                       `json:"authorizedAssetIds,omitempty"`
	InteractiveConceptSelect bool                           `json:"interactiveConceptSelect,omitempty"`
	IdempotencyKey           string                         `json:"idempotencyKey,omitempty"`
	Budget                   *motionBudgetReq               `json:"budget,omitempty"`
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

	// Atomic create idempotency (P0 #4): eliminates check-then-create concurrency window,
	// blocks duplicate LLM calls on concurrent identical requests, and returns 409 on payload conflict.
	reqHash := hashRequestPayload(body)
	idemKey := strings.TrimSpace(body.IdempotencyKey)
	if idemKey != "" {
		owner, cached, idemErr := h.qualityRuns.AcquireCreateIdempotency(c.Request.Context(), idemKey, reqHash)
		if idemErr != nil {
			if errors.Is(idemErr, motionagent.ErrIdempotencyConflict) {
				c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": idemErr.Error()})
				return
			}
			c.JSON(http.StatusRequestTimeout, gin.H{"status": motionagent.RunStatusFailed, "error": idemErr.Error()})
			return
		}
		if !owner && cached != nil {
			code := cached.StatusCode
			if code == 0 {
				code = http.StatusOK
			}
			c.Data(code, "application/json; charset=utf-8", cached.Body)
			return
		}
	}
	idemCompleted := false
	defer func() {
		if idemKey != "" && !idemCompleted {
			h.qualityRuns.AbortCreateIdempotency(idemKey)
		}
	}()
	replyDesign := func(run *motionagent.QualityRun, cacheKey string, statusCode int, payload any) {
		b, err := json.Marshal(payload)
		if err == nil {
			cached := motionagent.CachedHTTPResponse{StatusCode: statusCode, RequestHash: reqHash, Body: b}
			if run != nil && cacheKey != "" {
				run.IdempotencyCache[cacheKey] = cached
			}
			if idemKey != "" {
				h.qualityRuns.CompleteCreateIdempotency(idemKey, cached)
				idemCompleted = true
			}
		}
		c.Data(statusCode, "application/json; charset=utf-8", b)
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
		replyDesign(nil, "", http.StatusConflict, gin.H{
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
		Q6Flags: motionagent.Q6RequestedFlags{
			EnableNarrativeDirector:  body.EnableNarrativeDirector,
			DisableNarrativeDirector: body.DisableNarrativeDirector,
			EnableMotionSpecV2:       body.EnableMotionSpecV2,
			DisableMotionSpecV2:      body.DisableMotionSpecV2,
			EnableLocalPatchEdit:     body.EnableLocalPatchEdit,
			DisableLocalPatchEdit:    body.DisableLocalPatchEdit,
			EnableQualityLoopV2:      body.EnableQualityLoopV2,
			DisableQualityLoopV2:     body.DisableQualityLoopV2,
		},
		NarrativeOverride: body.NarrativeOverride,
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
		AuthorizeImageGeneration: body.AuthorizeImageGeneration,
		MaxImageCalls:            body.MaxImageCalls,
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
	visualRefsEnabled := motionagent.ResolveVisualReferencesEnabled(body.EnableVisualReferences, body.DisableVisualReferences)
	q5PrimsEnabled := motionagent.ResolveQ5PrimitivesEnabled(body.EnableQ5Primitives, body.DisableQ5Primitives)

	resolvedRecipeID := ""
	var recipeDegraded string
	if reqRec := strings.TrimSpace(body.RecipeID); reqRec != "" {
		if rec, ok := defaultMotionOrchestrator.Resources().GetRecipe(reqRec); ok {
			resolvedRecipeID = rec.ID
		} else {
			recipeDegraded = fmt.Sprintf("requested recipeId %q not found in trusted recipe registry", reqRec)
		}
	}
	q6InitFlags := motionagent.ResolveQ6Flags(genIn.Q6Flags, 0)
	q7ReqFlags := motionagent.Q7RequestedFlags{
		EnableNativeStyleframe:  body.EnableNativeStyleframe,
		DisableNativeStyleframe: body.DisableNativeStyleframe,
		EnableMultimodalAssets:  body.EnableMultimodalAssets,
		DisableMultimodalAssets: body.DisableMultimodalAssets,
		EnableThreeHybrid:       body.EnableThreeHybrid,
		DisableThreeHybrid:      body.DisableThreeHybrid,
	}
	imageSvcAvail := (h.imageGen != nil && (strings.TrimSpace(body.ImageProviderID) != "" || strings.EqualFold(strings.TrimSpace(body.ImageRouteMode), "auto"))) ||
		(strings.TrimSpace(body.StyleframeAssetID) != "" && h.assets != nil) ||
		(len(body.AuthorizedAssetIDs) > 0 && h.assets != nil)
	q7EffFlags := motionagent.ResolveQ7Flags(q7ReqFlags, imageSvcAvail)
	if mode == "fast" {
		if q7EffFlags.Configured["nativeStyleframe"] || q7EffFlags.Configured["multimodalAssets"] || q7EffFlags.Configured["threeHybrid"] {
			q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, "fast mode disables Q4 multi-stage design and Q7 styleframe/multimodal/3D execution (imageCallsCap=0)")
		}
		q7EffFlags.NativeStyleframe = false
		q7EffFlags.MultimodalAssets = false
		q7EffFlags.ThreeHybrid = false
		q7EffFlags.Available["nativeStyleframe"] = false
		q7EffFlags.Available["multimodalAssets"] = false
		q7EffFlags.Available["threeHybrid"] = false
	}

	var authorizedManifest []spec.MotionAssetManifestEntry
	var nativeStyleframeImages []protocol.ImageInput
	var q7Report *motionagent.Q7MultimodalReport
	var priorDegradedReasons []string

	if mode != "fast" && body.StrictStyleframeReuse && !q7EffFlags.NativeStyleframe {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":         motionagent.RunStatusFailed,
			"error":          "strictStyleframeReuse=true requires enableNativeStyleframe to be enabled and available",
			"textCallsUsed":  0,
			"imageCallsUsed": 0,
		})
		return
	}

	if mode != "fast" && (q7EffFlags.NativeStyleframe || q7EffFlags.MultimodalAssets || len(body.AuthorizedAssetIDs) > 0) {
		q7Report = &motionagent.Q7MultimodalReport{}
		if q7EffFlags.NativeStyleframe {
			sfEv := &motionagent.Q7AStyleframeEvidence{
				Planned:              true,
				UsageClass:           asset.UsageReferenceOnly,
				TargetAspectRatio:    ratio,
				HumanQualityImproved: "not_evaluated",
			}
			q7Report.StyleframeEvidence = sfEv
			if reuseID := strings.TrimSpace(body.StyleframeAssetID); reuseID != "" {
				reuseOK := false
				if h.assets == nil {
					sfEv.DegradedReason = "asset service unavailable for styleframeAssetId reuse"
				} else if existingAsset, gErr := h.assets.Get(c.Request.Context(), reuseID); gErr != nil || existingAsset == nil {
					sfEv.DegradedReason = fmt.Sprintf("reused styleframeAssetId %q not found", reuseID)
				} else if gov, govErr := h.assets.GetGovernance(c.Request.Context(), reuseID); govErr != nil || gov == nil || gov.UsageClass != asset.UsageReferenceOnly || !gov.Verified {
					sfEv.DegradedReason = fmt.Sprintf("reused styleframeAssetId %q is not a verified reference_only asset", reuseID)
				} else if diskPath, pErr := h.assets.FilePath(existingAsset); pErr != nil {
					sfEv.DegradedReason = "failed to resolve styleframe file path: " + pErr.Error()
				} else if rawBytes, rErr := os.ReadFile(diskPath); rErr != nil || len(rawBytes) == 0 {
					sfEv.DegradedReason = "failed to read persisted styleframe bytes"
				} else {
					diskSum := sha256.Sum256(rawBytes)
					diskSHA := hex.EncodeToString(diskSum[:])
					if strings.TrimSpace(existingAsset.SHA256) == "" || !strings.EqualFold(diskSHA, strings.TrimSpace(existingAsset.SHA256)) {
						sfEv.DegradedReason = "styleframe sha256 integrity mismatch"
					} else if attBytes, attMime, _, _, _, _, attErr := motionagent.PrepareStyleframeAttachment(rawBytes, existingAsset.MimeType); attErr != nil {
						sfEv.DegradedReason = "styleframe attachment rejected: " + attErr.Error()
					} else {
						sfEv.GatePassed = true
						sfEv.ReusedExistingStyleframe = true
						sfEv.ReusedFromAssetID = existingAsset.ID
						sfEv.AssetID = existingAsset.ID
						sfEv.AssetSHA256 = diskSHA
						sfEv.ImageAPICalled = false
						sfEv.ImageGenerated = false
						authorizedManifest = append(authorizedManifest, spec.MotionAssetManifestEntry{
							AssetID:                 existingAsset.ID,
							URL:                     existingAsset.URL,
							MimeType:                existingAsset.MimeType,
							Width:                   existingAsset.Width,
							Height:                  existingAsset.Height,
							SHA256:                  diskSHA,
							HasAlpha:                existingAsset.HasAlpha,
							UsageClass:              asset.UsageReferenceOnly,
							OriginKind:              asset.OriginUserUpload,
							AuthorizedForProduction: false,
							Label:                   "Q4+Q7 Verified Reference Styleframe (reference_only)",
						})
						nativeStyleframeImages = append(nativeStyleframeImages, protocol.ImageInput{
							MimeType: attMime,
							Base64:   base64.StdEncoding.EncodeToString(attBytes),
							FileName: existingAsset.FileName,
						})
						q7EffFlags.ActiveInRun["nativeStyleframe"] = true
						reuseOK = true
					}
				}
				if !reuseOK {
					q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, sfEv.DegradedReason)
					priorDegradedReasons = appendUniqueReason(priorDegradedReasons, sfEv.DegradedReason)
					if body.StrictStyleframeReuse {
						c.JSON(http.StatusUnprocessableEntity, gin.H{
							"status":         motionagent.RunStatusFailed,
							"error":          "strict styleframe reuse failed before design generation: " + sfEv.DegradedReason,
							"q7Report":       q7Report,
							"textCallsUsed":  0,
							"imageCallsUsed": 0,
						})
						return
					}
				}
			} else if body.StrictStyleframeReuse {
				c.JSON(http.StatusUnprocessableEntity, gin.H{
					"status":         motionagent.RunStatusFailed,
					"error":          "strictStyleframeReuse=true requires a non-empty styleframeAssetId",
					"textCallsUsed":  0,
					"imageCallsUsed": 0,
				})
				return
			} else if !body.AuthorizeImageGeneration {
				sfEv.DegradedReason = "explicit authorizeImageGeneration=true is required for Q4+Q7 styleframe image generation"
				q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, sfEv.DegradedReason)
				priorDegradedReasons = appendUniqueReason(priorDegradedReasons, sfEv.DegradedReason)
			} else if resErr := tracker.ReserveImageCall(); resErr != nil {
				sfEv.DegradedReason = "Q4+Q7 styleframe image generation blocked by budget: " + resErr.Error()
				q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, sfEv.DegradedReason)
				priorDegradedReasons = appendUniqueReason(priorDegradedReasons, sfEv.DegradedReason)
			} else if h.imageGen != nil {
				sfEv.ImageAPICalled = true
				sfReqSize, _ := motionagent.ResolveStyleframeImageSize(ratio)
				if s := strings.TrimSpace(body.ImageSize); s != "" {
					sfReqSize = s
				}
				sfPrompt := strings.TrimSpace(body.ImagePrompt)
				if sfPrompt == "" {
					sfPrompt = "Clean cinematic visual styleframe reference (palette, lighting, composition, no text labels, aspect ratio " + ratio + ") for: " + prompt
				}
				sfOut, sfErr := h.imageGen.Generate(c.Request.Context(), imagegen.GenerateInput{
					OwnerType:  "motion_run",
					OwnerID:    "q4_design_pending",
					UsageClass: asset.UsageReferenceOnly,
					Source:     "motion_q4_q7_styleframe",
					RouteMode:  body.ImageRouteMode,
					ProviderID: body.ImageProviderID,
					ChannelID:  body.ImageChannelID,
					Model:      body.ImageModel,
					Prompt:     sfPrompt,
					Size:       sfReqSize,
					Count:      1,
				})
				if sfErr != nil || sfOut == nil || sfOut.Asset == nil {
					errText := "image generation failed"
					if sfErr != nil {
						errText = sfErr.Error()
					}
					tracker.ReconcileImageCall(motionagent.ImageCallLedgerEntry{
						Status:          "failed",
						ModelRequested:  body.ImageModel,
						ImagesRequested: 1,
						ImagesReturned:  0,
						BillingStatus:   "unknown",
						Error:           errText,
					})
					sfEv.DegradedReason = "Q4+Q7 styleframe image generation failed: " + errText
					q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, sfEv.DegradedReason)
					priorDegradedReasons = appendUniqueReason(priorDegradedReasons, sfEv.DegradedReason)
				} else {
					a := sfOut.Asset
					tracker.ReconcileImageCall(motionagent.ImageCallLedgerEntry{
						Status:          "succeeded",
						AssetID:         a.ID,
						ModelRequested:  sfOut.ModelRequested,
						ModelReturned:   sfOut.ModelReturned,
						ImagesRequested: 1,
						ImagesReturned:  1,
						BillingStatus:   "unknown",
						DurationMs:      sfOut.DurationMs,
					})
					sfEv.ImageGenerated = true
					sfEv.GatePassed = true
					sfEv.AssetID = a.ID
					sfEv.AssetSHA256 = a.SHA256
					authorizedManifest = append(authorizedManifest, spec.MotionAssetManifestEntry{
						AssetID:                 a.ID,
						URL:                     a.URL,
						MimeType:                a.MimeType,
						Width:                   a.Width,
						Height:                  a.Height,
						SHA256:                  a.SHA256,
						HasAlpha:                a.HasAlpha,
						UsageClass:              asset.UsageReferenceOnly,
						OriginKind:              asset.OriginAIGenerated,
						AuthorizedForProduction: false,
						Label:                   "Q4+Q7 Generated Visual Styleframe (reference_only)",
					})
					if diskPath, pErr := h.assets.FilePath(a); pErr == nil {
						if rawBytes, rErr := os.ReadFile(diskPath); rErr == nil && len(rawBytes) > 0 {
							if attBytes, attMime, _, _, _, _, attErr := motionagent.PrepareStyleframeAttachment(rawBytes, a.MimeType); attErr == nil {
								nativeStyleframeImages = append(nativeStyleframeImages, protocol.ImageInput{
									MimeType: attMime,
									Base64:   base64.StdEncoding.EncodeToString(attBytes),
									FileName: a.FileName,
								})
								q7EffFlags.ActiveInRun["nativeStyleframe"] = true
							}
						}
					}
				}
			}
		}

		// Q7-B strict fail-closed production_asset governance check:
		// Every requested asset MUST exist, have a readable governance record with
		// usageClass == production_asset and verified == true, and pass disk path + SHA-256 integrity checks.
		// Missing governance, unverified, empty/unknown usageClass, reference_only, subject_anchor, or missing/corrupted files
		// MUST NEVER be authorized for production.
		if len(body.AuthorizedAssetIDs) > 0 {
			prodEv := &motionagent.Q7BProductionAssetEvidence{
				Planned:              true,
				HumanQualityImproved: "not_evaluated",
			}
			q7Report.ProductionAssetEvidence = prodEv
			var rejectedReasons []string
			recordRejected := func(reason string) {
				rejectedReasons = append(rejectedReasons, reason)
				q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, reason)
				priorDegradedReasons = appendUniqueReason(priorDegradedReasons, reason)
			}
			if h.assets == nil {
				recordRejected("asset service unavailable for fail-closed production_asset governance")
			} else {
				for idx, rawID := range body.AuthorizedAssetIDs {
					aid := strings.TrimSpace(rawID)
					if aid == "" {
						continue
					}
					a, aErr := h.assets.Get(c.Request.Context(), aid)
					if aErr != nil || a == nil {
						recordRejected(fmt.Sprintf("asset %s not found and rejected for production binding (fail-closed)", aid))
						continue
					}
					gov, gErr := h.assets.GetGovernance(c.Request.Context(), aid)
					if gErr != nil || gov == nil {
						recordRejected(fmt.Sprintf("asset %s lacks readable governance record and cannot be authorized as production_asset (re-governance required)", aid))
						continue
					}
					usageClass := strings.TrimSpace(gov.UsageClass)
					if usageClass == "" {
						recordRejected(fmt.Sprintf("asset %s has empty usageClass and cannot be authorized as production_asset", aid))
						continue
					}
					if usageClass != asset.UsageProductionAsset {
						recordRejected(fmt.Sprintf("asset %s has usageClass=%s and cannot be bound as production_asset", aid, usageClass))
						continue
					}
					if !gov.Verified {
						recordRejected(fmt.Sprintf("asset %s is unverified (verified=false) and cannot be authorized as production_asset", aid))
						continue
					}
					diskPath, pErr := h.assets.FilePath(a)
					if pErr != nil {
						recordRejected(fmt.Sprintf("asset %s file path resolution failed: %v", aid, pErr))
						continue
					}
					rawBytes, rErr := os.ReadFile(diskPath)
					if rErr != nil || len(rawBytes) == 0 {
						recordRejected(fmt.Sprintf("asset %s persisted content unreadable or empty", aid))
						continue
					}
					diskSum := sha256.Sum256(rawBytes)
					diskSHA := hex.EncodeToString(diskSum[:])
					if strings.TrimSpace(a.SHA256) == "" || !strings.EqualFold(diskSHA, strings.TrimSpace(a.SHA256)) {
						recordRejected(fmt.Sprintf("asset %s sha256 integrity mismatch and rejected", aid))
						continue
					}
					originKind := strings.TrimSpace(gov.OriginKind)
					if originKind == "" {
						originKind = asset.OriginUserUpload
					}
					authorizedManifest = append(authorizedManifest, spec.MotionAssetManifestEntry{
						AssetID:                 a.ID,
						URL:                     a.URL,
						MimeType:                a.MimeType,
						Width:                   a.Width,
						Height:                  a.Height,
						SHA256:                  diskSHA,
						HasAlpha:                a.HasAlpha,
						UsageClass:              asset.UsageProductionAsset,
						OriginKind:              originKind,
						SemanticRole:            "hero_subject",
						AuthorizedForProduction: true,
						ObjectID:                fmt.Sprintf("obj-user-asset-%d", idx+1),
						Label:                   a.FileName,
					})
					prodEv.AssetIDs = append(prodEv.AssetIDs, a.ID)
					prodEv.AuthorizedInAssetManifest = true
					q7EffFlags.ActiveInRun["multimodalAssets"] = true
				}
			}
			if len(rejectedReasons) > 0 {
				prodEv.DegradedReason = strings.Join(rejectedReasons, "; ")
			}
		} else if q7EffFlags.MultimodalAssets && !body.AuthorizeImageGeneration {
			prodEv := &motionagent.Q7BProductionAssetEvidence{
				Planned:              true,
				DegradedReason:       "multimodalAssets requested without local authorizedAssetIds or explicit authorizeImageGeneration=true",
				HumanQualityImproved: "not_evaluated",
			}
			q7Report.ProductionAssetEvidence = prodEv
			q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, prodEv.DegradedReason)
			priorDegradedReasons = appendUniqueReason(priorDegradedReasons, prodEv.DegradedReason)
		}
	}

	modePolicy := motionagent.ResolveModePolicy(motionagent.ModePolicyInput{
		Mode:                  mode,
		EntryMode:             body.EntryMode,
		Complexity:            analysis.Complexity,
		BudgetPlan:            plan,
		Capabilities:          caps,
		DisableQualityLoop:    disableQL,
		CreativeDesignEnabled: true,
		Q6Flags:               q6InitFlags,
		Q7Flags:               &q7EffFlags,
		AuthorizedAssetCount:  len(authorizedManifest),
	})
	if recipeDegraded != "" {
		modePolicy.Degraded = true
		modePolicy.CapabilityDegradations = append(modePolicy.CapabilityDegradations, motionagent.CapabilityDegradation{
			Capability:     "recipe_template",
			Status:         "degraded",
			Reason:         recipeDegraded,
			FallbackAction: "fallback_to_default_routing_preserving_user_prompt",
		})
	}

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
		RecipeID:                 resolvedRecipeID,
		VisualReferencesEnabled:  visualRefsEnabled,
		Q5PrimitivesEnabled:      q5PrimsEnabled,
		ReferenceIDs:             append([]string(nil), body.ReferenceIDs...),
		Q6RequestedFlags:         genIn.Q6Flags,
		NarrativeOverride:        body.NarrativeOverride,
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
		PriorDegradedReasons:     priorDegradedReasons,
		CreativeDesignEnabled:    true,
		InteractiveConceptSelect: body.InteractiveConceptSelect,
		DesignPhase:              "exploring",
		Q7EffectiveFlags:         &q7EffFlags,
		Q7Report:                 q7Report,
		AuthorizedAssets:         authorizedManifest,
		NativeStyleframeImages:   nativeStyleframeImages,
		BaseReport: motionagent.RunReport{
			SchemaVersion:         "1.0",
			DynamicBudgetEnabled:  plan.DynamicEnabled,
			TaskAnalysis:          analysis,
			Capabilities:          caps,
			ModePolicy:            &modePolicy,
			BudgetPlan:            plan,
			CostEnforcementStatus: plan.CostEnforcementStatus,
			CreativeDesignEnabled: true,
			Q7Flags:               &q7EffFlags,
			Q7Report:              q7Report,
			AssetManifest:         authorizedManifest,
		},
	}
	q6Init := motionagent.ResolveQ6Flags(genIn.Q6Flags, 0)
	run.Q6EffectiveFlags = &q6Init
	run.BaseReport.Q6Flags = &q6Init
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
		replyDesign(run, cacheKey, http.StatusOK, buildDesignRunResponse(run, rep, "implement"))
		return
	}

	// Determine whether to run Pro multi-candidate exploration or Standard fused planning.
	if motionagent.ShouldRunMultiCandidateExplorer(mode, analysis, run.Tracker.RemainingCalls(), run.Enabled, run.GenCapabilities.SupportsVision) {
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
				replyDesign(run, cacheKey, http.StatusUnprocessableEntity, gin.H{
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
				replyDesign(run, cacheKey, http.StatusOK, buildDesignRunResponse(run, rep, "select_concept"))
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
		replyDesign(run, cacheKey, code, gin.H{
			"runId":       runID,
			"status":      motionagent.RunStatusFailed,
			"designPhase": run.DesignPhase,
			"error":       errMsg,
			"runReport":   rep,
		})
		return
	}
	replyDesign(run, cacheKey, http.StatusOK, buildDesignRunResponse(run, rep, nextAction))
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
		Prompt:            run.Prompt,
		StylePreset:       run.StylePreset,
		AspectRatio:       run.AspectRatio,
		DurationSec:       run.DurationSec,
		LogoURL:           run.LogoURL,
		Language:          run.Language,
		Mode:              run.Mode,
		ModelID:           decision.ProviderModelID,
		Q6Flags:           run.Q6RequestedFlags,
		NarrativeOverride: run.NarrativeOverride,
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
	// Hard gate (P0 #3): once ArtDirection is frozen, reject all late styleframe render callbacks!
	if run.FrozenArtDirection != nil {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": "art direction already frozen; late styleframe render rejected"})
		return
	}

	sf := run.FindStyleframeVersionLocked(sfID, body.Version)
	if sf == nil {
		latest := run.FindStyleframeLocked(sfID)
		if latest == nil {
			c.JSON(http.StatusNotFound, gin.H{"status": motionagent.RunStatusFailed, "error": "styleframe not found"})
			return
		}
		c.JSON(http.StatusConflict, gin.H{
			"status": motionagent.RunStatusFailed,
			"error":  fmt.Sprintf("styleframe version mismatch (requested v%d, active v%d)", body.Version, latest.Version),
		})
		return
	}
	if strings.TrimSpace(body.HTMLSHA256) != sf.HTMLSHA256 {
		c.JSON(http.StatusConflict, gin.H{
			"status": motionagent.RunStatusFailed,
			"error":  fmt.Sprintf("styleframe htmlSha256 mismatch for v%d (expected %s)", sf.Version, sf.HTMLSHA256),
		})
		return
	}
	// Hard gate (P0 #4): already-processed Styleframe version cannot be re-submitted or re-critiqued
	// even by supplying a different idempotencyKey!
	if sf.RenderStatus != "pending" {
		c.JSON(http.StatusConflict, gin.H{
			"status": motionagent.RunStatusFailed,
			"error":  fmt.Sprintf("styleframe %s v%d already processed (renderStatus=%s)", sfID, sf.Version, sf.RenderStatus),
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

	// Verify decoded image aspect ratio matches planned Styleframe dimensions (within 10% tolerance).
	if sf.Spec.Width > 0 && sf.Spec.Height > 0 {
		plannedAR := float64(sf.Spec.Width) / float64(sf.Spec.Height)
		actualAR := float64(decoded.Width) / float64(decoded.Height)
		if math.Abs(actualAR-plannedAR)/plannedAR > 0.12 {
			c.JSON(http.StatusBadRequest, gin.H{
				"status": motionagent.RunStatusFailed,
				"error":  fmt.Sprintf("styleframe image aspect ratio (%dx%d) does not match planned dimensions (%dx%d)", decoded.Width, decoded.Height, sf.Spec.Width, sf.Spec.Height),
			})
			return
		}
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
		sf.PersistenceStatus = "not_configured"
		detail := fmt.Sprintf("styleframe %s v%d rejected as blank/solid frame (server luma variance=%.2f, clientIsBlank=%v)", sfID, sf.Version, decoded.LumaVariance, body.ClientIsBlank)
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

	// Persist real rendered Styleframe image via local asset.Service; NEVER silently claim persisted on error!
	ext := ".jpg"
	if decoded.MimeType == "image/png" {
		ext = ".png"
	} else if decoded.MimeType == "image/webp" {
		ext = ".webp"
	}
	if h.assets != nil {
		saved, saveErr := h.assets.SaveFromBytes(c.Request.Context(), decoded.Bytes, fmt.Sprintf("%s-v%d%s", sfID, sf.Version, ext), decoded.MimeType, "motion_styleframe")
		if saveErr != nil {
			sf.PersistenceStatus = "failed"
			sf.RenderStatus = "render_failed"
			sf.ReviewStatus = "failed"
			run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, "styleframe asset persistence failed: "+saveErr.Error())
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":            motionagent.RunStatusFailed,
				"persistenceStatus": "failed",
				"error":             "persist styleframe asset: " + saveErr.Error(),
			})
			return
		}
		sf.AssetID = saved.ID
		sf.AssetURL = saved.URL
		sf.ImageSHA256 = saved.SHA256
		sf.PersistenceStatus = "persisted"
	} else {
		sum := sha256.Sum256(decoded.Bytes)
		sf.ImageSHA256 = hex.EncodeToString(sum[:])
		sf.PersistenceStatus = "not_configured"
	}
	sf.RenderStatus = "rendered"

	// P1 #5: Reserve mandatory downstream calls (Implementing + initial final critique when QL & vision enabled).
	downstreamMin := motionagent.MandatoryDownstreamCalls(run.Enabled, run.GenCapabilities.SupportsVision)
	needsRevision := false
	revisedHTML := ""
	var revisedSF *motionagent.StyleframeArtifact
	if !run.GenCapabilities.SupportsVision {
		sf.ReviewStatus = "not_evaluated_no_vision"
		sf.Critique = &motionagent.StyleframeCritiqueReport{
			SchemaVersion:    "1.0",
			EvaluationStatus: "not_evaluated_no_vision",
			Passed:           false,
			Summary:          "Model does not support vision input; Styleframe verified via Layer 1 technical check and server-side non-blank image decoding only.",
		}
	} else if !run.Tracker.CanAffordCalls(1 + downstreamMin) {
		sf.ReviewStatus = "not_evaluated_budget"
		sf.Critique = &motionagent.StyleframeCritiqueReport{
			SchemaVersion:    "1.0",
			EvaluationStatus: "not_evaluated_budget",
			Passed:           false,
			Summary:          fmt.Sprintf("Skipped Styleframe VLM critique to preserve mandatory downstream calls (need %d, remaining %d).", 1+downstreamMin, run.Tracker.RemainingCalls()),
		}
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, "styleframe critique skipped to reserve mandatory implementing & final critique budget")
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
			// Count other active styleframes still pending VLM critique so parallel styleframes
			// never steal each other's reserved critique budget when deciding on optional V2 revision.
			otherPendingCritiques := 0
			for _, other := range run.ActiveStyleframesLocked() {
				if other.Spec.StyleframeID == sfID {
					continue
				}
				if other.RenderStatus == "pending" || other.ReviewStatus == "pending" {
					otherPendingCritiques++
				}
			}
			revisionNeededCalls := 2 + otherPendingCritiques + downstreamMin
			if critReport.Passed && !critReport.HasBlockingDefects {
				if sf.Version > 1 {
					sf.ReviewStatus = "revised_passed"
				} else {
					sf.ReviewStatus = "passed"
				}
			} else if critReport.HasBlockingDefects && sf.Version == 1 && run.Tracker.CanAffordCalls(revisionNeededCalls) {
				// P0 #2 & P1 #5: Append a BRAND-NEW immutable V2 artifact (NEVER mutating V1's HTML/asset/critique!),
				// and only revise if budget covers V2 gen + V2 critique + mandatory downstream calls!
				defectsText := make([]string, 0, len(critReport.Defects))
				for _, d := range critReport.Defects {
					if critic.IsBlockingVisualDefect(d) {
						defectsText = append(defectsText, fmt.Sprintf("[%s/%s] %s -> %s", d.Severity, d.Type, d.Evidence, d.Suggestion))
					}
				}
				v1Spec := sf.Spec
				v2Ver := sf.Version + 1
				if newHTML, revErr := h.generateStyleframeHTMLLocked(c.Request.Context(), run, v1Spec, defectsText, v2Ver); revErr == nil && newHTML != "" {
					// Mark V1 as superseded/needs_revision while preserving ALL of V1's evidence immutably!
					sf.ReviewStatus = "needs_revision"
					v2 := motionagent.StyleframeArtifact{
						Spec:              v1Spec,
						Version:           v2Ver,
						HTML:              newHTML,
						HTMLSHA256:        motionagent.HashHTML(newHTML),
						RenderStatus:      "pending",
						PersistenceStatus: "pending",
						Technical:         critic.RunStyleframeTechnicalCheck(newHTML),
						ReviewStatus:      "pending",
					}
					if h.assets != nil {
						if htmlAst, err := h.assets.SaveFromBytes(c.Request.Context(), []byte(newHTML), fmt.Sprintf("%s-v%d.html", sfID, v2Ver), "text/html", "motion_styleframe_html"); err == nil {
							v2.HTMLAssetID = htmlAst.ID
						} else {
							v2.PersistenceStatus = "failed"
							run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, "styleframe v2 html persist failed: "+err.Error())
						}
					}
					if !v2.Technical.Passed {
						v2.RenderStatus = "render_failed"
						v2.ReviewStatus = "failed"
						run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, fmt.Sprintf("styleframe %s v%d failed Layer 1 technical check", sfID, v2Ver))
					} else {
						needsRevision = true
						revisedHTML = newHTML
					}
					run.Styleframes = append(run.Styleframes, v2)
					revisedSF = &run.Styleframes[len(run.Styleframes)-1]
					run.DesignRevisions = append(run.DesignRevisions, motionagent.DesignRevisionEvent{
						Version:    len(run.DesignRevisions) + 1,
						Timestamp:  time.Now().UTC().Format(time.RFC3339),
						Stage:      "styleframe",
						Reason:     "styleframe_blocking_defects_revised",
						FromStatus: "v1",
						ToStatus:   fmt.Sprintf("v%d", v2Ver),
						Detail:     strings.Join(defectsText, "; "),
					})
				} else {
					sf.ReviewStatus = "failed"
					run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, "styleframe had blocking defects and revision could not complete")
				}
			} else {
				// Never disguise blocking defects as passed! Also record explicit budget pruning when V2 skipped.
				sf.ReviewStatus = "failed"
				if critReport.HasBlockingDefects {
					if sf.Version == 1 && !run.Tracker.CanAffordCalls(2+downstreamMin) {
						run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, fmt.Sprintf("styleframe %s v1 had blocking defects; skipped optional v2 revision to protect mandatory implementing & final critique budget", sfID))
					} else {
						run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, fmt.Sprintf("styleframe %s v%d retained blocking visual defects (not marked passed)", sfID, sf.Version))
					}
				}
			}
		}
	}

	nextAct := resolveNextActionAfterStyleframesLocked(run)
	h.persistDesignEvidenceLocked(c.Request.Context(), run)
	rep := run.BuildRunReportLocked()

	returnedSF := *run.FindStyleframeVersionLocked(sfID, body.Version)
	if revisedSF != nil {
		returnedSF = *revisedSF
	}
	resp := gin.H{
		"runId":          run.RunID,
		"styleframe":     returnedSF,
		"allStyleframes": run.Styleframes,
		"needsRevision":  needsRevision,
		"nextAction":     nextAct,
		"designPhase":    run.DesignPhase,
		"runReport":      rep,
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
	// Hard gate (P0 #3): forbid freezing & implementing while ANY styleframe (including V2 revision) is still pending render!
	if run.HasPendingStyleframeLocked() {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": "cannot freeze ArtDirection and implement while styleframe(s) are still pending render"})
		return
	}
	if run.FrozenArtDirection != nil || run.HasImplementedMotionLocked() {
		c.JSON(http.StatusConflict, gin.H{"status": motionagent.RunStatusFailed, "error": "art direction already frozen or motion implementation already executed for this run"})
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

	// Freeze ArtDirection strictly from active (latest) styleframe versions;
	// FreezeArtDirection automatically excludes any styleframe with blocking defects or failed review!
	activeSFs := run.ActiveStyleframesLocked()
	degradedReason := ""
	if len(activeSFs) == 0 && run.Mode != "fast" {
		degradedReason = "brief-only mode (no styleframes planned or budget-constrained)"
	}
	adVersion := 1
	frozen := motionagent.FreezeArtDirection(adVersion, run.CreativeBrief, run.Spec, activeSFs, degradedReason)
	if frozen.DegradedWithoutVisual && len(activeSFs) > 0 {
		run.DesignRevisions = append(run.DesignRevisions, motionagent.DesignRevisionEvent{
			Version:   len(run.DesignRevisions) + 1,
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			Stage:     "freeze",
			Reason:    "frozen_without_approved_styleframe",
			ToStatus:  "brief_only_degraded",
			Detail:    frozen.DegradationReason,
		})
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, frozen.DegradationReason)
	}
	run.FrozenArtDirection = frozen
	briefVer := 1
	if run.CreativeBrief != nil {
		briefVer = run.CreativeBrief.Version
	}
	motionagent.ApplyFrozenArtDirectionToSpec(run.Spec, frozen, briefVer)

	// Load real Styleframe image(s) for vision-capable Implementer (Standard & Pro) under strict byte/count caps,
	// verifying actual stored asset bytes against ref.ImageSHA256 (P0 #3).
	var sfImages []protocol.ImageInput
	var attachedRefs []motionagent.AttachedStyleframeRef
	attachedBytes := 0
	if run.GenCapabilities.SupportsVision && h.assets != nil && len(frozen.StyleframeEvidence) > 0 {
		for _, ref := range frozen.StyleframeEvidence {
			if len(sfImages) >= 2 {
				break
			}
			raw, ast, readErr := h.assets.ReadBytes(c.Request.Context(), ref.AssetID)
			if readErr != nil || len(raw) == 0 {
				run.FrozenArtDirection = nil // rollback freeze so run is not falsely marked frozen on corrupted asset
				c.JSON(http.StatusConflict, gin.H{
					"status": motionagent.RunStatusFailed,
					"error":  fmt.Sprintf("frozen styleframe %s v%d asset %s is missing or unreadable", ref.StyleframeID, ref.Version, ref.AssetID),
				})
				return
			}
			actualSum := sha256.Sum256(raw)
			actualHex := hex.EncodeToString(actualSum[:])
			if ref.ImageSHA256 != "" && actualHex != ref.ImageSHA256 {
				run.FrozenArtDirection = nil
				c.JSON(http.StatusConflict, gin.H{
					"status": motionagent.RunStatusFailed,
					"error":  fmt.Sprintf("frozen styleframe %s v%d asset hash mismatch (expected %s, actual %s)", ref.StyleframeID, ref.Version, ref.ImageSHA256, actualHex),
				})
				return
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
			attachedRefs = append(attachedRefs, motionagent.AttachedStyleframeRef{
				StyleframeID: ref.StyleframeID,
				Version:      ref.Version,
				AssetID:      ref.AssetID,
				ImageSHA256:  actualHex,
			})
			attachedBytes += len(raw)
		}
	}
	run.StyleframeImagesAttached = len(sfImages)
	run.AttachedStyleframes = attachedRefs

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
		EnableQ5Primitives: run.Q5PrimitivesEnabled,
	}).RenderedText

	q5PrimBlock, q5PrimIDs, _ := motionagent.BuildQ5PrimitivesPromptBlock(
		defaultMotionOrchestrator.Resources(),
		run.Q5PrimitivesEnabled,
		run.BaseReport.TaskAnalysis.WorkType,
		run.Prompt,
	)
	if q5PrimBlock != "" {
		if primCtx != "" {
			primCtx += "\n\n"
		}
		primCtx += q5PrimBlock
	}

	// Unified multimodal image budget: Styleframes + Q5 Visual References share a strict cap of 2 images
	const maxCombinedImplImages = 2
	remainingImgSlots := maxCombinedImplImages - len(sfImages)
	if remainingImgSlots < 0 {
		remainingImgSlots = 0
	}
	q5VisSel := motionagent.SelectVisualReferences(
		defaultMotionOrchestrator.Resources(),
		run.VisualReferencesEnabled,
		run.GenCapabilities.SupportsVision,
		"implementing",
		run.BaseReport.TaskAnalysis.WorkType,
		run.Prompt,
		run.ReferenceIDs,
		remainingImgSlots,
	)
	if q5VisSel.PromptText != "" {
		if primCtx != "" {
			primCtx += "\n\n"
		}
		primCtx += q5VisSel.PromptText
	}
	combinedImages := append([]protocol.ImageInput(nil), sfImages...)
	if run.GenCapabilities.SupportsVision && len(run.NativeStyleframeImages) > 0 {
		for _, img := range run.NativeStyleframeImages {
			if len(combinedImages) >= maxCombinedImplImages {
				break
			}
			combinedImages = append(combinedImages, img)
		}
	}
	attachedVisRefs := make([]motionagent.AttachedVisualReference, 0, len(q5VisSel.AttachedImages))
	for i, img := range q5VisSel.ProtocolImages {
		if i < len(q5VisSel.AttachedImages) {
			if attachedBytes+q5VisSel.AttachedImages[i].Bytes > critic.MaxTotalDecodedBytes/2 {
				break
			}
			attachedBytes += q5VisSel.AttachedImages[i].Bytes
			attachedVisRefs = append(attachedVisRefs, q5VisSel.AttachedImages[i])
		}
		combinedImages = append(combinedImages, img)
	}
	run.AttachedVisualReferences = attachedVisRefs

	genIn := motionagent.GenerateInput{
		Prompt:                 run.Prompt,
		StylePreset:            run.StylePreset,
		AspectRatio:            run.AspectRatio,
		DurationSec:            run.DurationSec,
		LogoURL:                run.LogoURL,
		Language:               run.Language,
		Mode:                   run.Mode,
		ModelID:                decision.ProviderModelID,
		EnableVisualReferences: run.VisualReferencesEnabled,
		EnableQ5Primitives:     run.Q5PrimitivesEnabled,
		ReferenceIDs:           run.ReferenceIDs,
		Q6Flags:                run.Q6RequestedFlags,
		NarrativeOverride:      run.NarrativeOverride,
	}

	sysPrompt, userPrompt, fp := (motionagent.PromptBuilder{}).BuildImplementingPrompts(
		genIn, run.BaseReport.TaskAnalysis, engSkillCtx, primCtx,
		run.CreativeBrief, frozen, run.Spec, activeSFs,
		len(combinedImages) > 0, len(sfImages), attachedBytes,
	)
	if run.RecipeID != "" {
		if rec, ok := defaultMotionOrchestrator.Resources().GetRecipe(run.RecipeID); ok {
			userPrompt += "\n\n" + resources.FormatRecipeGuidance(rec)
		}
	}
	if assetBlock := motionagent.BuildAuthorizedAssetManifestPromptBlock(run.AuthorizedAssets); assetBlock != "" {
		userPrompt += "\n\n" + assetBlock
	}
	fp.AttachedStyleframes = attachedRefs
	fp.VisualRefImagesAttached = len(attachedVisRefs)
	fp.AttachedVisualReferences = attachedVisRefs
	fp.InjectedQ5Primitives = q5PrimIDs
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
			{Role: "user", Content: userPrompt, Images: combinedImages},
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
	specSHA := motionpatch.HashSpec(run.Spec)
	if (run.Q6EffectiveFlags != nil && run.Q6EffectiveFlags.MotionSpecV2) || (run.Spec != nil && run.Spec.IsV2()) {
		bindingRep := critic.AuditHTMLObjectBindings(html, run.Spec)
		run.ObjectBindingReport = bindingRep
		updatedQ6 := motionagent.ResolveQ6Flags(run.Q6RequestedFlags, bindingRep.EditableObjectCount)
		run.Q6EffectiveFlags = &updatedQ6
	}
	var samplingPlan critic.SamplingPlan
	if run.Q6EffectiveFlags != nil && run.Q6EffectiveFlags.QualityLoopV2 && !motionagent.IsQualityLoopV2GloballyDisabled() {
		samplingPlan = critic.BuildAdaptiveSamplingPlan(run.DurationSec, run.Spec, run.Mode, decision.ProtocolType, frozen.StyleframeEvidence, nil)
	} else {
		samplingPlan = critic.BuildSamplingPlanWithAnchors(run.DurationSec, run.Spec, run.Mode, frozen.StyleframeEvidence)
	}
	run.SamplingPlan = samplingPlan
	run.DesignPhase = "implemented"

	var assetAudit *critic.AssetManifestAuditReport
	if len(run.AuthorizedAssets) > 0 {
		audit := critic.AuditHTMLAssetManifest(html, run.AuthorizedAssets)
		assetAudit = audit
		run.AssetManifestAudit = assetAudit
		if !audit.Passed {
			run.DesignPhase = "failed"
			for _, v := range audit.Violations {
				run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, fmt.Sprintf("asset manifest violation (%s): %s", v.Code, v.Detail))
			}
			h.persistDesignEvidenceLocked(c.Request.Context(), run)
			rep := run.BuildRunReportLocked()
			writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusBadGateway, gin.H{
				"runId": run.RunID, "status": motionagent.RunStatusFailed, "assetManifestAudit": assetAudit,
				"error": fmt.Sprintf("motion HTML violated server-authoritative AssetManifest (%d violation(s))", len(audit.Violations)), "runReport": rep,
			})
			return
		}
	}

	rev0 := motionagent.CandidateRevision{
		RevisionID:        "rev-000",
		Round:             0,
		HTML:              html,
		HTMLSHA256:        htmlSHA,
		Spec:              run.Spec,
		SpecSHA256:        specSHA,
		AssetManifest:     append([]spec.MotionAssetManifestEntry(nil), run.AuthorizedAssets...),
		Truncated:         false,
		Technical:         tech,
		RenderStatus:      "not_rendered",
		RuntimeVerified:   false,
		VerificationState: "initial_draft",
		Eligible:          true,
		Source:            "initial_gen",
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
		"specSha256":               specSHA,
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
		"attachedStyleframes":      run.AttachedStyleframes,
		"designEvidenceAssetId":    run.DesignEvidenceAssetID,
		"recipeId":                 run.RecipeID,
		"modePolicy":               rep.ModePolicy,
		"q7Flags":                  rep.Q7Flags,
		"q7Report":                 rep.Q7Report,
		"assetManifest":            rep.AssetManifest,
		"assetManifestAudit":       rep.AssetManifestAudit,
		"imageLedger":              rep.ImageLedger,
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
	if q6Eff := motionagent.ResolveQ6Flags(genIn.Q6Flags, 0); q6Eff.NarrativeDirector || q6Eff.MotionSpecV2 {
		nProf := motionagent.BuildNarrativeProfile(genIn, analysis)
		motionagent.ApplyNarrativeProfileToSpec(parsedSpec, nProf, q6Eff.NarrativeDirector, q6Eff.MotionSpecV2)
	}
	run.Spec = parsedSpec
	run.BaseReport.PlanningStatus = "planning_succeeded"
	run.StageReports = append(run.StageReports, recordStageUsage("fused_planning", 1, maxTok, "planning_succeeded", res.Usage, elapsedMs, res.FinishReason, false, ""))

	// Determine adaptive Styleframe count while ALWAYS reserving mandatory downstream calls (Implementing + final critique).
	sfCount := motionagent.TargetStyleframeCount(run.Mode, analysis, run.Tracker.RemainingCalls(), run.GenCapabilities.SupportsVision, run.Enabled)
	if sfCount == 0 {
		run.DesignPhase = "ready_to_implement"
		if run.Mode != "fast" {
			run.DesignRevisions = append(run.DesignRevisions, motionagent.DesignRevisionEvent{
				Version:   len(run.DesignRevisions) + 1,
				Timestamp: time.Now().UTC().Format(time.RFC3339),
				Stage:     "styleframe",
				Reason:    "styleframe_skipped_complexity_or_budget",
				ToStatus:  "brief_only",
				Detail:    fmt.Sprintf("remainingCalls=%d mandatoryDownstream=%d complexity=%s", run.Tracker.RemainingCalls(), motionagent.MandatoryDownstreamCalls(run.Enabled, run.GenCapabilities.SupportsVision), analysis.Complexity),
			})
		}
		return "implement", http.StatusOK, ""
	}

	candID := "concept-a"
	if run.Exploration != nil && run.Exploration.SelectedCandidateID != "" {
		candID = run.Exploration.SelectedCandidateID
	}
	sfSpecs := motionagent.PlanStyleframeSpecs(sfCount, candID, run.AspectRatio, run.CreativeBrief, run.Spec, analysis)
	downstreamMin := motionagent.MandatoryDownstreamCalls(run.Enabled, run.GenCapabilities.SupportsVision)
	artifacts := make([]motionagent.StyleframeArtifact, 0, len(sfSpecs))
	for _, sfSpec := range sfSpecs {
		// Always guarantee mandatory downstream calls remain after this Styleframe gen (+ critique if vision).
		neededForThisSF := 1 + downstreamMin
		if run.GenCapabilities.SupportsVision {
			neededForThisSF = 2 + downstreamMin
		}
		if !run.Tracker.CanAffordCalls(neededForThisSF) {
			run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, "skipped remaining styleframe to reserve mandatory implementing & final critique budget")
			break
		}
		html, sfErr := h.generateStyleframeHTMLLocked(ctx, run, sfSpec, nil, 1)
		if sfErr != nil || html == "" {
			run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, fmt.Sprintf("styleframe %s generation failed: %v", sfSpec.StyleframeID, sfErr))
			continue
		}
		tech := critic.RunStyleframeTechnicalCheck(html)
		art := motionagent.StyleframeArtifact{
			Spec:              sfSpec,
			Version:           1,
			HTML:              html,
			HTMLSHA256:        motionagent.HashHTML(html),
			RenderStatus:      "pending",
			PersistenceStatus: "pending",
			Technical:         tech,
			ReviewStatus:      "pending",
		}
		if h.assets != nil {
			if htmlAst, err := h.assets.SaveFromBytes(ctx, []byte(html), fmt.Sprintf("%s-v1.html", sfSpec.StyleframeID), "text/html", "motion_styleframe_html"); err == nil {
				art.HTMLAssetID = htmlAst.ID
			} else {
				art.PersistenceStatus = "failed"
				run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, "styleframe v1 html persist failed: "+err.Error())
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
		run.DesignEvidencePersistState = "persisted"
	} else {
		run.DesignEvidencePersistState = "failed"
		run.PriorDegradedReasons = appendUniqueReason(run.PriorDegradedReasons, "design evidence persistence failed: "+saveErr.Error())
	}
}

func resolveNextActionAfterStyleframesLocked(run *motionagent.QualityRun) string {
	if run.HasPendingStyleframeLocked() {
		run.DesignPhase = "awaiting_styleframes"
		return "render_styleframes"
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
