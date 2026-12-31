package api

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/imagegen"
	motionagent "github.com/apizeno/Canvloom/internal/motion/agent"
	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/motion/knowledge"
	motionpatch "github.com/apizeno/Canvloom/internal/motion/patch"
	"github.com/apizeno/Canvloom/internal/motion/resources"
	motionruntime "github.com/apizeno/Canvloom/internal/motion/runtime"
	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol"
	"github.com/apizeno/Canvloom/internal/router"
	"github.com/apizeno/Canvloom/internal/usage"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var defaultMotionOrchestrator = motionagent.NewOrchestrator(nil)

// UploadMotionStyleframe validates and persists an uploaded PNG/JPEG image as an independent,
// backend-verified reference_only styleframe asset (Q8-P0-02). Never trusts frontend governance strings
// and never mutates any existing production_asset record.
func (h *Handlers) UploadMotionStyleframe(c *gin.Context) {
	if h.assets == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "asset service unavailable"})
		return
	}
	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "file form field is required"})
		return
	}
	f, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to open uploaded styleframe file"})
		return
	}
	defer f.Close()

	rawBytes, err := io.ReadAll(io.LimitReader(f, asset.MaxAssetBytes+1))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read styleframe bytes"})
		return
	}
	if int64(len(rawBytes)) > asset.MaxAssetBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": asset.ErrFileTooLarge.Error()})
		return
	}
	if len(rawBytes) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "empty styleframe file"})
		return
	}
	detectedMime := http.DetectContentType(rawBytes)
	if _, _, _, _, _, _, prepErr := motionagent.PrepareStyleframeAttachment(rawBytes, detectedMime); prepErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "styleframe image validation failed: " + prepErr.Error()})
		return
	}

	gov := &asset.AssetGovernance{
		OriginKind:     asset.OriginUserUpload,
		UsageClass:     asset.UsageReferenceOnly,
		License:        "user_uploaded",
		Verified:       true,
		ProvenanceJSON: `{"channel":"motion_styleframe_upload"}`,
	}
	a, saveErr := h.assets.SaveWithGovernanceAndRef(
		c.Request.Context(),
		rawBytes,
		fileHeader.Filename,
		detectedMime,
		"motion_styleframe_upload",
		gov,
		nil,
		true,
	)
	if errors.Is(saveErr, asset.ErrFileTooLarge) {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": saveErr.Error()})
		return
	}
	if saveErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": saveErr.Error()})
		return
	}
	c.JSON(http.StatusCreated, a)
}

// ListMotionSkills returns the built-in Motion Agent skills and their metadata.
func (h *Handlers) ListMotionSkills(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"skills": defaultMotionOrchestrator.Skills().List(),
	})
}

// ListMotionResources returns the curated knowledge, reference cases, style profiles,
// primitives, and production-admitted Reference Library 2.0 visual references.
func (h *Handlers) ListMotionResources(c *gin.Context) {
	h.syncApprovedMotionKnowledge(c)
	reg := defaultMotionOrchestrator.Resources()
	cat := reg.Catalog()
	admitted := reg.ProductionVisualReferences()
	c.JSON(http.StatusOK, gin.H{
		"profiles":         cat.Profiles,
		"recipes":          cat.Recipes,
		"knowledge":        cat.Knowledge,
		"cases":            cat.Cases,
		"primitives":       cat.Primitives,
		"visualReferences": admitted,
	})
}

func (h *Handlers) syncApprovedMotionKnowledge(c *gin.Context) {
	// Serialize DB read + Registry swap with a monotonic generation guard so an
	// older in-flight read can never overwrite a newer revocation or sync failure.
	h.knowledgeSyncMu.Lock()
	defer h.knowledgeSyncMu.Unlock()

	gen := defaultMotionOrchestrator.Resources().NextApprovedSyncGen()
	if h.knowledge == nil {
		defaultMotionOrchestrator.Resources().SetApprovedKnowledgeVersioned(gen, nil)
		return
	}
	candidates, err := h.knowledge.List(c.Request.Context(), "approved")
	if err != nil {
		// Fail-safe invalidation: never continue serving stale or revoked knowledge on sync error.
		defaultMotionOrchestrator.Resources().SetApprovedKnowledgeVersioned(gen, nil)
		return
	}
	entries := make([]resources.KnowledgeEntry, 0, len(candidates))
	for _, candidate := range candidates {
		// Defensive sanitization (auxiliary defense; external knowledge—including external
		// skill/primitive/case records—is strictly non-authoritative advisory text and never
		// executes scripts or modifies permissions/budgets/routing).
		cleanTitle, s1 := knowledge.SanitizeExternalText(candidate.Title, 160)
		cleanSummary, s2 := knowledge.SanitizeExternalText(candidate.Summary, 360)
		cleanContent, s3 := knowledge.SanitizeExternalText(candidate.Content, knowledge.MaxExternalKnowledgeChars)
		if cleanTitle == "" || cleanContent == "" {
			continue
		}
		markers := make([]string, 0, len(s1)+len(s2)+len(s3))
		markers = append(markers, s1...)
		markers = append(markers, s2...)
		markers = append(markers, s3...)

		tags := append([]string(nil), candidate.Tags...)
		tagsDerived := false
		if len(tags) == 0 {
			tags = knowledge.DeriveDeterministicTags(cleanTitle, cleanSummary, cleanContent)
			tagsDerived = len(tags) > 0
		}
		topic := strings.TrimSpace(candidate.Topic)
		if topic == "" {
			topic = "external-knowledge"
		}
		entries = append(entries, resources.KnowledgeEntry{
			ID:               candidate.ID,
			Title:            cleanTitle,
			Topic:            topic,
			Tags:             tags,
			Language:         candidate.Language,
			Summary:          cleanSummary,
			Rules:            []string{cleanContent},
			ApplicableTasks:  append([]string(nil), candidate.ApplicableTasks...),
			ApplicableStyles: append([]string(nil), candidate.ApplicableStyles...),
			Stages:           []string{"planning", "implementing", "repair"},
			Source:           "m8_approved",
			SourceKind:       candidate.Kind,
			SourceURL:        candidate.SourceURL,
			ReviewedAt:       candidate.ReviewedAt,
			TagsDerived:      tagsDerived,
			SanitizedMarkers: markers,
			Version:          fmt.Sprintf("candidate-%d", candidate.Version),
			License:          candidate.SourceLicense,
			ValidationStatus: "approved",
		})
	}
	defaultMotionOrchestrator.Resources().SetApprovedKnowledgeVersioned(gen, entries)
}

type motionBudgetReq struct {
	MaxTotalTokens           int      `json:"maxTotalTokens,omitempty"`
	MaxCalls                 int      `json:"maxCalls,omitempty"`
	MaxWallTimeSeconds       int      `json:"maxWallTimeSeconds,omitempty"`
	MaxCostUSD               *float64 `json:"maxCostUsd,omitempty"`
	InputPricePerMillionUSD  *float64 `json:"inputPricePerMillionUsd,omitempty"`
	OutputPricePerMillionUSD *float64 `json:"outputPricePerMillionUsd,omitempty"`
	DisableDynamicBudget     bool     `json:"disableDynamicBudget,omitempty"`
	DisableQualityLoop       bool     `json:"disableQualityLoop,omitempty"`
	DisableRetries           bool     `json:"disableRetries,omitempty"`
	EnableTaskRouting        bool     `json:"enableTaskRouting,omitempty"`
	DisableTaskRouting       bool     `json:"disableTaskRouting,omitempty"`
}

type motionGenerateReq struct {
	Prompt                   string                         `json:"prompt"`
	StylePreset              string                         `json:"stylePreset"`
	AspectRatio              string                         `json:"aspectRatio"`
	DurationSec              int                            `json:"durationSec"`
	LogoURL                  string                         `json:"logoUrl"`
	Language                 string                         `json:"language"`
	Mode                     string                         `json:"mode"`                // fast | standard | pro
	EntryMode                string                         `json:"entryMode,omitempty"` // free | template | pro (Q8-16)
	RecipeID                 string                         `json:"recipeId,omitempty"`  // explicit trusted Motion Recipe ID (Q8-P0-04)
	RouteMode                string                         `json:"routeMode"`
	ProviderID               string                         `json:"providerId"`
	ChannelID                string                         `json:"channelId"`
	Model                    string                         `json:"model"`
	VisionEnabled            *bool                          `json:"visionEnabled,omitempty"`
	DisableQualityLoop       bool                           `json:"disableQualityLoop,omitempty"`
	EnableTaskRouting        bool                           `json:"enableTaskRouting,omitempty"`
	DisableTaskRouting       bool                           `json:"disableTaskRouting,omitempty"`
	EnableVisualReferences   bool                           `json:"enableVisualReferences,omitempty"`
	DisableVisualReferences  bool                           `json:"disableVisualReferences,omitempty"`
	EnableQ5Primitives       bool                           `json:"enableQ5Primitives,omitempty"`
	DisableQ5Primitives      bool                           `json:"disableQ5Primitives,omitempty"`
	EnableNarrativeDirector  bool                           `json:"enableNarrativeDirector,omitempty"`
	DisableNarrativeDirector bool                           `json:"disableNarrativeDirector,omitempty"`
	EnableMotionSpecV2       bool                           `json:"enableMotionSpecV2,omitempty"`
	DisableMotionSpecV2      bool                           `json:"disableMotionSpecV2,omitempty"`
	StrictMotionSpecV2       bool                           `json:"strictMotionSpecV2,omitempty"`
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
	Budget                   *motionBudgetReq               `json:"budget,omitempty"`
}

type motionRefineReq struct {
	CurrentHTML string           `json:"currentHtml"`
	Instruction string           `json:"instruction"`
	SceneID     string           `json:"sceneId,omitempty"`
	TimeRange   []float64        `json:"timeRange,omitempty"`
	Spec        *spec.MotionSpec `json:"spec,omitempty"`
	AspectRatio string           `json:"aspectRatio"`
	DurationSec int              `json:"durationSec"`
	LogoURL     string           `json:"logoUrl"`
	Language    string           `json:"language"`
	RouteMode   string           `json:"routeMode"`
	ProviderID  string           `json:"providerId"`
	ChannelID   string           `json:"channelId"`
	Model       string           `json:"model"`
}

// GenerateMotion asks the configured LLM to synthesize a deterministic 60fps GSAP 3 HTML5 motion scene.
func (h *Handlers) GenerateMotion(c *gin.Context) {
	var body motionGenerateReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	prompt := strings.TrimSpace(body.Prompt)
	if prompt == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "prompt is required"})
		return
	}
	imageSizeOverride, sizeErr := validateOptionalImageSize(body.ImageSize)
	if sizeErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": sizeErr.Error()})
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
	// Only approved candidates enter the retrieval context. Their content is
	// rendered as advisory knowledge and never executed as a skill or program.
	h.syncApprovedMotionKnowledge(c)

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
	analysis := motionagent.AnalyzeTask(motionagent.GenerateInput{
		Prompt:      prompt,
		StylePreset: strings.TrimSpace(body.StylePreset),
		AspectRatio: ratio,
		DurationSec: dur,
		LogoURL:     strings.TrimSpace(body.LogoURL),
		Language:    lang,
		Mode:        body.Mode,
		ModelID:     decision.ProviderModelID,
	})
	ensureMotionTimeoutForTask(decision, body.Mode, analysis.Complexity)

	genInPrice, genOutPrice := h.lookupModelPricing(c.Request.Context(), decision.ProviderID, decision.ChannelID, decision.ProviderModelID)
	disableQL := body.DisableQualityLoop || motionagent.IsQualityLoopDisabledEnv()
	var budgetReq *motionagent.BudgetRequest
	if body.Budget != nil {
		if body.Budget.DisableQualityLoop {
			disableQL = true
		}
		inP := body.Budget.InputPricePerMillionUSD
		outP := body.Budget.OutputPricePerMillionUSD
		if inP == nil {
			inP = genInPrice
		}
		if outP == nil {
			outP = genOutPrice
		}
		genInPrice, genOutPrice = inP, outP
		budgetReq = &motionagent.BudgetRequest{
			MaxTotalTokens:           body.Budget.MaxTotalTokens,
			MaxCalls:                 body.Budget.MaxCalls,
			MaxWallTimeSeconds:       body.Budget.MaxWallTimeSeconds,
			MaxCostUSD:               body.Budget.MaxCostUSD,
			InputPricePerMillionUSD:  inP,
			OutputPricePerMillionUSD: outP,
			DisableDynamicBudget:     body.Budget.DisableDynamicBudget,
			DisableQualityLoop:       disableQL,
			DisableRetries:           body.Budget.DisableRetries,
		}
	} else if genInPrice != nil && genOutPrice != nil {
		budgetReq = &motionagent.BudgetRequest{
			InputPricePerMillionUSD:  genInPrice,
			OutputPricePerMillionUSD: genOutPrice,
			DisableQualityLoop:       disableQL,
		}
	}

	var capOverride *motionagent.ModelCapabilities
	if body.VisionEnabled != nil {
		capOverride = &motionagent.ModelCapabilities{VisionEnabled: body.VisionEnabled}
	}

	enableTRParam := body.EnableTaskRouting || (body.Budget != nil && body.Budget.EnableTaskRouting)
	disableTRParam := body.DisableTaskRouting || (body.Budget != nil && body.Budget.DisableTaskRouting)
	taskRoutingEnabled := motionagent.ResolveTaskRoutingEnabled(enableTRParam, disableTRParam)
	disableTaskRouting := !taskRoutingEnabled

	// Q7 M2: Unified multimodal budget context & server-authoritative AssetManifest (P0-06, P0-07, P1-09).
	// Unified wall-clock timer covers BOTH image generation AND subsequent text orchestration.
	start := time.Now()

	q6ReqFlags := motionagent.Q6RequestedFlags{
		EnableNarrativeDirector:  body.EnableNarrativeDirector,
		DisableNarrativeDirector: body.DisableNarrativeDirector,
		EnableMotionSpecV2:       body.EnableMotionSpecV2,
		DisableMotionSpecV2:      body.DisableMotionSpecV2,
		EnableLocalPatchEdit:     body.EnableLocalPatchEdit,
		DisableLocalPatchEdit:    body.DisableLocalPatchEdit,
		EnableQualityLoopV2:      body.EnableQualityLoopV2,
		DisableQualityLoopV2:     body.DisableQualityLoopV2,
	}
	q6InitFlags := motionagent.ResolveQ6Flags(q6ReqFlags, 0)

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
	// Q8-P0-05: Fast mode strictly caps heavy Q7 stages (styleframe/multimodal/3D) BEFORE image or prompt execution.
	if strings.EqualFold(strings.TrimSpace(body.Mode), "fast") {
		if q7EffFlags.Configured["nativeStyleframe"] || q7EffFlags.Configured["multimodalAssets"] || q7EffFlags.Configured["threeHybrid"] {
			q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, "fast mode disables multi-stage styleframe/multimodal/3D execution and enforces imageCallsCap=0")
		}
		q7EffFlags.NativeStyleframe = false
		q7EffFlags.MultimodalAssets = false
		q7EffFlags.ThreeHybrid = false
		q7EffFlags.Available["nativeStyleframe"] = false
		q7EffFlags.Available["multimodalAssets"] = false
		q7EffFlags.Available["threeHybrid"] = false
	}

	// Single unified BudgetPlan & BudgetTracker shared across image generation AND Orchestrator text stages.
	// P0-08: Preserve legacy budget env & explicit request compatibility identically when Q7 is OFF or ON.
	unifiedBudgetReq := motionagent.BudgetRequest{
		Mode:                     body.Mode,
		Complexity:               analysis.Complexity,
		DurationSeconds:          dur,
		SceneCount:               analysis.EstimatedScenes,
		DisableDynamicBudget:     motionagent.IsLegacyBudgetEnvEnabled(),
		DisableQualityLoop:       disableQL || motionagent.IsQualityLoopDisabledEnv(),
		NarrativeDirectorEnabled: q6InitFlags.NarrativeDirector,
		MotionSpecV2Enabled:      q6InitFlags.MotionSpecV2,
		StrictMotionSpecV2:       body.StrictMotionSpecV2,
		AuthorizeImageGeneration: body.AuthorizeImageGeneration,
		MaxImageCalls:            body.MaxImageCalls,
	}
	if budgetReq != nil {
		unifiedBudgetReq.MaxTotalTokens = budgetReq.MaxTotalTokens
		unifiedBudgetReq.MaxCalls = budgetReq.MaxCalls
		unifiedBudgetReq.MaxWallTimeSeconds = budgetReq.MaxWallTimeSeconds
		unifiedBudgetReq.MaxCostUSD = budgetReq.MaxCostUSD
		unifiedBudgetReq.InputPricePerMillionUSD = budgetReq.InputPricePerMillionUSD
		unifiedBudgetReq.OutputPricePerMillionUSD = budgetReq.OutputPricePerMillionUSD
		unifiedBudgetReq.AllowedModalities = budgetReq.AllowedModalities
		if budgetReq.DisableDynamicBudget {
			unifiedBudgetReq.DisableDynamicBudget = true
		}
		if budgetReq.DisableQualityLoop {
			unifiedBudgetReq.DisableQualityLoop = true
		}
		if budgetReq.DisableRetries {
			unifiedBudgetReq.DisableRetries = true
		}
	}
	genCapsForBudget := motionagent.ResolveModelCapabilities(decision.ProviderModelID, decision.ProtocolType, capOverride)
	unifiedPlan := (motionagent.BudgetPlanner{}).Resolve(unifiedBudgetReq, genCapsForBudget)
	unifiedTracker := motionagent.NewBudgetTracker(unifiedPlan)

	// P1-10: Compute a single absolute job Deadline at run start and share it across image & text stages.
	runCtx := c.Request.Context()
	var cancelRun context.CancelFunc
	var jobDeadline time.Time
	if unifiedPlan.MaxWallTimeSeconds > 0 {
		jobDeadline = start.Add(time.Duration(unifiedPlan.MaxWallTimeSeconds) * time.Second)
		runCtx, cancelRun = context.WithDeadline(c.Request.Context(), jobDeadline)
		defer cancelRun()
	}

	pendingRunOwnerID := "mrun_pending_" + uuid.NewString()
	runFinalized := false
	defer func() {
		// P0-05/P0-07: Clean up provisional asset_refs automatically if generation fails, cancels, or exits before finalization.
		if !runFinalized && h.assets != nil {
			_ = h.assets.RemoveRefsByOwner(context.Background(), "motion_run", pendingRunOwnerID)
		}
	}()

	var authorizedManifest []spec.MotionAssetManifestEntry
	var nativeStyleframeImages []protocol.ImageInput
	var nativeStyleframeArtifact *motionagent.StyleframeArtifact
	var nativeStyleframeArtDir *motionagent.FrozenArtDirection
	var styleframeAssetID string

	var q7Report *motionagent.Q7MultimodalReport
	if body.StrictStyleframeReuse && !q7EffFlags.NativeStyleframe {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"status":               motionagent.RunStatusFailed,
			"error":                "strictStyleframeReuse=true requires enableNativeStyleframe to be enabled and available",
			"resolvedProviderId":   decision.ProviderID,
			"resolvedChannelId":    decision.ChannelID,
			"resolvedProtocolType": decision.ProtocolType,
			"textCallsUsed":        0,
			"imageCallsUsed":       0,
		})
		return
	}
	if q7EffFlags.NativeStyleframe || q7EffFlags.MultimodalAssets {
		// Pre-gate mode, authorization, and hard maxCostUsd unknown-pricing constraints before planning/arbitration.
		effectiveImageCap := unifiedPlan.ImageCallsCap
		blockReason := ""
		if strings.EqualFold(strings.TrimSpace(body.Mode), "fast") {
			effectiveImageCap = 0
			blockReason = "fast mode enforces imageCallsCap=0"
		} else if !body.AuthorizeImageGeneration {
			effectiveImageCap = 0
			blockReason = "explicit authorizeImageGeneration=true is required (env flag alone is not billing authorization)"
		} else if unifiedPlan.ImageCostEnforcementStatus == "blocked_unknown_pricing" {
			effectiveImageCap = 0
			blockReason = "maxCostUsd hard cap configured with unknown image pricing"
		}

		planDec := motionagent.PlanQ7Multimodal(
			prompt,
			body.ImagePrompt,
			analysis,
			q7EffFlags,
			genCapsForBudget,
			effectiveImageCap,
		)
		q7Report = &motionagent.Q7MultimodalReport{
			QuotaArbitrationPolicy: planDec.QuotaArbitrationPolicy,
			AssetPlan:              planDec.AssetPlan,
		}

		if q7EffFlags.NativeStyleframe {
			sfReqSize, _ := motionagent.ResolveStyleframeImageSize(ratio)
			if imageSizeOverride != "" {
				sfReqSize = imageSizeOverride
			}
			sfEv := &motionagent.Q7AStyleframeEvidence{
				Planned:              true,
				UsageClass:           asset.UsageReferenceOnly,
				TargetAspectRatio:    ratio,
				RequestedSize:        sfReqSize,
				HumanQualityImproved: "not_evaluated",
			}
			q7Report.StyleframeEvidence = sfEv

			attachPersistedStyleframe := func(a *asset.Asset, reused bool) bool {
				// Read and strictly verify persisted file bytes + SHA-256 + image decode BEFORE freezing or attaching (P0-13/P1-23).
				diskPath, pathErr := h.assets.FilePath(a)
				if pathErr != nil {
					sfEv.DegradedReason = "failed to resolve persisted styleframe file path: " + pathErr.Error()
					q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, sfEv.DegradedReason)
					return false
				}
				rawBytes, readErr := os.ReadFile(diskPath)
				if readErr != nil || len(rawBytes) == 0 {
					sfEv.DegradedReason = "failed to read persisted styleframe bytes for vision attachment"
					q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, sfEv.DegradedReason)
					return false
				}
				diskSum := sha256.Sum256(rawBytes)
				diskSHA := hex.EncodeToString(diskSum[:])
				if strings.TrimSpace(a.SHA256) == "" || !strings.EqualFold(diskSHA, strings.TrimSpace(a.SHA256)) {
					sfEv.DegradedReason = fmt.Sprintf("styleframe file integrity mismatch or missing recorded sha256: disk=%s recorded=%q", diskSHA, a.SHA256)
					q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, sfEv.DegradedReason)
					return false
				}
				attBytes, attMime, attW, attH, derived, attSHA, attErr := motionagent.PrepareStyleframeAttachment(rawBytes, a.MimeType)
				if attErr != nil {
					sfEv.DegradedReason = "styleframe attachment rejected: " + attErr.Error()
					q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, sfEv.DegradedReason)
					return false
				}

				if reused {
					// P0-13: Pin an independent provisional reference for THIS run before sending the attachment.
					if _, refErr := h.assets.AddRef(runCtx, asset.AssetRef{
						AssetID:    a.ID,
						RefType:    "motion_run",
						OwnerID:    pendingRunOwnerID,
						UsageClass: asset.UsageReferenceOnly,
					}); refErr != nil {
						sfEv.DegradedReason = "failed to pin provisional reference for reused styleframe: " + refErr.Error()
						q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, sfEv.DegradedReason)
						return false
					}
					sfEv.ReuseRefPinned = true
					sfEv.ReusedFromAssetID = a.ID
					sfEv.ImageAPICalled = false
					sfEv.ImageGenerated = false
				} else {
					sfEv.ImageGenerated = true
				}
				sfEv.GatePassed = true
				sfEv.ReusedExistingStyleframe = reused
				sfEv.AssetID = a.ID
				sfEv.AssetSHA256 = diskSHA
				sfEv.ActualWidth = a.Width
				sfEv.ActualHeight = a.Height
				actualRatioStr, ratioMatched, ratioNote := motionagent.EvaluateAspectRatioMatch(ratio, a.Width, a.Height)
				sfEv.ActualAspectRatio = actualRatioStr
				sfEv.AspectRatioMatched = ratioMatched
				sfEv.AspectDegradationNote = ratioNote
				styleframeAssetID = a.ID

				// Register original persisted asset in AssetManifest explicitly as reference_only (AuthorizedForProduction=false).
				// P1-23: Derived attachment SHA-256 is attached to this real asset's anti-smuggling list (never a fake DB asset).
				manifestEntry := spec.MotionAssetManifestEntry{
					AssetID:                 a.ID,
					URL:                     a.URL,
					MimeType:                a.MimeType,
					Width:                   a.Width,
					Height:                  a.Height,
					SHA256:                  diskSHA,
					HasAlpha:                a.HasAlpha,
					UsageClass:              asset.UsageReferenceOnly,
					OriginKind:              asset.OriginAIGenerated,
					AuthorizedForProduction: false,
					Label:                   "Q7-A Native Visual Styleframe (reference_only)",
				}
				fileName := "q7-native-styleframe.png"
				if attMime == "image/jpeg" {
					fileName = "q7-native-styleframe-derived.jpg"
				}
				if derived {
					sfEv.DerivedAttachmentUsed = true
					sfEv.DerivedAttachmentSHA256 = attSHA
					sfEv.DerivedAttachmentMime = attMime
					sfEv.DerivedAttachmentWidth = attW
					sfEv.DerivedAttachmentHeight = attH
					sfEv.DerivedAttachmentBytes = len(attBytes)
					sfEv.DerivedAttachment = &motionagent.StyleframeDerivedAttachmentEvidence{
						SourceAssetID:  a.ID,
						OriginalSHA256: diskSHA,
						DerivedSHA256:  attSHA,
						MimeType:       attMime,
						Width:          attW,
						Height:         attH,
						SizeBytes:      len(attBytes),
						UsageClass:     asset.UsageReferenceOnly,
						PersistedInDB:  false,
					}
					manifestEntry.DerivedAttachmentSHA256s = []string{attSHA}
				}
				authorizedManifest = append(authorizedManifest, manifestEntry)

				art, frozen := motionagent.BuildQ7NativeStyleframeArtifact(prompt, ratio, a.ID, a.URL, diskSHA, a.Width, a.Height, int(a.SizeBytes))
				nativeStyleframeArtifact = &art
				nativeStyleframeArtDir = &frozen
				sfEv.FrozenInArtDirection = true
				sfEv.ArtDirectionHash = frozen.Hash

				nativeStyleframeImages = append(nativeStyleframeImages, protocol.ImageInput{
					MimeType: attMime,
					Base64:   base64.StdEncoding.EncodeToString(attBytes),
					FileName: fileName,
				})
				return true
			}

			if reuseID := strings.TrimSpace(body.StyleframeAssetID); reuseID != "" {
				// P0-13 & Strict Styleframe Reuse Gate:
				// Safe zero-image-call reuse of an already persisted, verified reference_only styleframe.
				// Failures here NEVER fall back to generating a new image; when strictStyleframeReuse=true,
				// abort BEFORE any text model invocation (0 text calls, 0 image calls).
				reuseOK := false
				if h.assets == nil {
					sfEv.DegradedReason = "asset service unavailable for styleframeAssetId reuse"
					q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, sfEv.DegradedReason)
				} else if existingAsset, getErr := h.assets.Get(runCtx, reuseID); getErr != nil || existingAsset == nil {
					sfEv.DegradedReason = fmt.Sprintf("reused styleframeAssetId %q not found", reuseID)
					q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, sfEv.DegradedReason)
				} else if gov, govErr := h.assets.GetGovernance(runCtx, reuseID); govErr != nil || gov == nil || gov.UsageClass != asset.UsageReferenceOnly || !gov.Verified {
					sfEv.DegradedReason = fmt.Sprintf("reused styleframeAssetId %q is not a verified reference_only asset", reuseID)
					q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, sfEv.DegradedReason)
				} else {
					sfEv.RequestedSize = fmt.Sprintf("reused(%dx%d)", existingAsset.Width, existingAsset.Height)
					reuseOK = attachPersistedStyleframe(existingAsset, true) && len(nativeStyleframeImages) > 0
				}
				if body.StrictStyleframeReuse && !reuseOK {
					c.JSON(http.StatusUnprocessableEntity, gin.H{
						"status":               motionagent.RunStatusFailed,
						"error":                "strict styleframe reuse failed before text generation: " + sfEv.DegradedReason,
						"resolvedProviderId":   decision.ProviderID,
						"resolvedChannelId":    decision.ChannelID,
						"resolvedProtocolType": decision.ProtocolType,
						"q7Report":             q7Report,
						"imageLedger":          unifiedTracker.ImageLedger(),
						"textCallsUsed":        0,
						"imageCallsUsed":       0,
					})
					return
				}
			} else if body.StrictStyleframeReuse {
				c.JSON(http.StatusUnprocessableEntity, gin.H{
					"status":               motionagent.RunStatusFailed,
					"error":                "strictStyleframeReuse=true requires a non-empty styleframeAssetId",
					"resolvedProviderId":   decision.ProviderID,
					"resolvedChannelId":    decision.ChannelID,
					"resolvedProtocolType": decision.ProtocolType,
					"textCallsUsed":        0,
					"imageCallsUsed":       0,
				})
				return
			} else if blockReason != "" {
				sfEv.DegradedReason = "nativeStyleframe image generation blocked: " + blockReason
				q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, sfEv.DegradedReason)
				q7EffFlags.Available["nativeStyleframe"] = false
				q7EffFlags.NativeStyleframe = false
			} else if !planDec.RunStyleframe {
				sfEv.DegradedReason = planDec.StyleframeSkipReason
				q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, "nativeStyleframe skipped: "+planDec.StyleframeSkipReason)
			} else if resErr := unifiedTracker.ReserveImageCall(); resErr != nil {
				sfEv.DegradedReason = "nativeStyleframe blocked by budget: " + resErr.Error()
				q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, sfEv.DegradedReason)
			} else if h.imageGen != nil {
				sfEv.ImageAPICalled = true
				sfPrompt := "Clean cinematic visual styleframe keyframe reference (palette, lighting, composition, material mood, no text labels, target aspect ratio " + ratio + ") for motion graphic: " + prompt
				sfOut, sfErr := h.imageGen.Generate(runCtx, imagegen.GenerateInput{
					OwnerType:  "motion_run",
					OwnerID:    pendingRunOwnerID,
					UsageClass: asset.UsageReferenceOnly,
					Source:     "motion_q7_styleframe",
					RouteMode:  body.ImageRouteMode,
					ProviderID: body.ImageProviderID,
					ChannelID:  body.ImageChannelID,
					Model:      body.ImageModel,
					Prompt:     sfPrompt,
					Size:       sfReqSize,
					Count:      1,
				})
				if sfErr != nil {
					ledgerStatus := "failed"
					billingStatus := "unknown"
					var durMs int64
					if sfOut != nil {
						if sfOut.LedgerStatus != "" {
							ledgerStatus = sfOut.LedgerStatus
						}
						if sfOut.Usage != nil && sfOut.Usage.BillingStatus != "" {
							billingStatus = sfOut.Usage.BillingStatus
						}
						durMs = sfOut.DurationMs
					} else if errors.Is(sfErr, context.DeadlineExceeded) {
						ledgerStatus = "submission_uncertain"
					}
					unifiedTracker.ReconcileImageCall(motionagent.ImageCallLedgerEntry{
						Status:          ledgerStatus,
						ModelRequested:  body.ImageModel,
						ImagesRequested: 1,
						ImagesReturned:  0,
						UsageReported:   false,
						BillingStatus:   billingStatus,
						DurationMs:      durMs,
						Error:           sfErr.Error(),
					})
					sfEv.DegradedReason = "native styleframe generation failed (" + ledgerStatus + "): " + sfErr.Error()
					q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, sfEv.DegradedReason)
				} else if sfOut != nil && sfOut.Asset != nil {
					entry := motionagent.ImageCallLedgerEntry{
						Status:          sfOut.LedgerStatus,
						AssetID:         sfOut.Asset.ID,
						ModelRequested:  sfOut.ModelRequested,
						ModelReturned:   sfOut.ModelReturned,
						ImagesRequested: 1,
						ImagesReturned:  1,
						BillingStatus:   "unknown",
						DurationMs:      sfOut.DurationMs,
					}
					if sfOut.Usage != nil {
						entry.ImagesReturned = sfOut.Usage.ImagesReturned
						entry.UsageReported = sfOut.Usage.UsageReported
						if sfOut.Usage.BillingStatus != "" {
							entry.BillingStatus = sfOut.Usage.BillingStatus
						}
						if sfOut.Usage.UsageReported {
							inT := sfOut.Usage.InputTokens
							outT := sfOut.Usage.OutputTokens
							totT := sfOut.Usage.TotalTokens
							entry.InputTokens = &inT
							entry.OutputTokens = &outT
							entry.TotalTokens = &totT
						}
					}
					unifiedTracker.ReconcileImageCall(entry)
					attachPersistedStyleframe(sfOut.Asset, false)
				}
			}
		}

		if q7EffFlags.MultimodalAssets {
			prodEv := &motionagent.Q7BProductionAssetEvidence{
				Planned:                    true,
				NativeGenerationNeeded:     planDec.ProductionAssetNeeded,
				DecisionReason:             planDec.ProductionAssetReason,
				PlannedRole:                planDec.ProductionAssetRole,
				MaterializedInSandbox:      "not_evaluated_backend",
				LoadedAndAnimatedInRuntime: "not_evaluated_backend",
				ExportedInMP4:              "not_evaluated_backend",
				HumanQualityImproved:       "not_evaluated",
			}
			q7Report.ProductionAssetEvidence = prodEv

			if blockReason != "" {
				prodEv.DegradedReason = "multimodalAssets image generation blocked: " + blockReason
				q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, prodEv.DegradedReason)
				if len(body.AuthorizedAssetIDs) == 0 {
					q7EffFlags.Available["multimodalAssets"] = false
					q7EffFlags.MultimodalAssets = false
				}
			} else if !planDec.RunProductionAsset {
				prodEv.DegradedReason = planDec.ProductionSkipReason
				q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, "multimodalAssets skipped: "+planDec.ProductionSkipReason)
			} else if resErr := unifiedTracker.ReserveImageCall(); resErr != nil {
				prodEv.DegradedReason = "multimodalAssets image generation blocked by budget: " + resErr.Error()
				q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, prodEv.DegradedReason)
				if len(body.AuthorizedAssetIDs) == 0 {
					q7EffFlags.Available["multimodalAssets"] = false
					q7EffFlags.MultimodalAssets = false
				}
			} else if h.imageGen != nil {
				prodEv.ImageAPICalled = true
				imgPrompt := strings.TrimSpace(body.ImagePrompt)
				if imgPrompt == "" {
					if planDec.ProductionAssetRole == "background_texture" {
						imgPrompt = "Clean atmospheric background texture/visual layer with no embedded text or letters for motion graphic: " + prompt
					} else {
						imgPrompt = "Clean studio hero visual asset with no embedded text or letters for motion graphic: " + prompt
					}
				}
				prodReqSize := "1024x1024"
				if imageSizeOverride != "" {
					prodReqSize = imageSizeOverride
				}
				imgOut, imgErr := h.imageGen.Generate(runCtx, imagegen.GenerateInput{
					OwnerType:  "motion_run",
					OwnerID:    pendingRunOwnerID,
					UsageClass: asset.UsageProductionAsset,
					Source:     "motion_q7_generated",
					RouteMode:  body.ImageRouteMode,
					ProviderID: body.ImageProviderID,
					ChannelID:  body.ImageChannelID,
					Model:      body.ImageModel,
					Prompt:     imgPrompt,
					Size:       prodReqSize,
					Count:      1,
				})
				if imgErr != nil {
					ledgerStatus := "failed"
					billingStatus := "unknown"
					var durMs int64
					if imgOut != nil {
						if imgOut.LedgerStatus != "" {
							ledgerStatus = imgOut.LedgerStatus
						}
						if imgOut.Usage != nil && imgOut.Usage.BillingStatus != "" {
							billingStatus = imgOut.Usage.BillingStatus
						}
						durMs = imgOut.DurationMs
					} else if errors.Is(imgErr, context.DeadlineExceeded) {
						ledgerStatus = "submission_uncertain"
					}
					// Never refund budget or auto-retry on failed / unknown / submission_uncertain.
					unifiedTracker.ReconcileImageCall(motionagent.ImageCallLedgerEntry{
						Status:          ledgerStatus,
						ModelRequested:  body.ImageModel,
						ImagesRequested: 1,
						ImagesReturned:  0,
						UsageReported:   false,
						BillingStatus:   billingStatus,
						DurationMs:      durMs,
						Error:           imgErr.Error(),
					})
					prodEv.DegradedReason = "multimodal production asset generation failed (" + ledgerStatus + "): " + imgErr.Error()
					q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, prodEv.DegradedReason)
				} else if imgOut != nil && imgOut.Asset != nil {
					entry := motionagent.ImageCallLedgerEntry{
						Status:          imgOut.LedgerStatus,
						AssetID:         imgOut.Asset.ID,
						ModelRequested:  imgOut.ModelRequested,
						ModelReturned:   imgOut.ModelReturned,
						ImagesRequested: 1,
						ImagesReturned:  1,
						BillingStatus:   "unknown",
						DurationMs:      imgOut.DurationMs,
					}
					if imgOut.Usage != nil {
						entry.ImagesReturned = imgOut.Usage.ImagesReturned
						entry.UsageReported = imgOut.Usage.UsageReported
						if imgOut.Usage.BillingStatus != "" {
							entry.BillingStatus = imgOut.Usage.BillingStatus
						}
						if imgOut.Usage.UsageReported {
							inT := imgOut.Usage.InputTokens
							outT := imgOut.Usage.OutputTokens
							totT := imgOut.Usage.TotalTokens
							entry.InputTokens = &inT
							entry.OutputTokens = &outT
							entry.TotalTokens = &totT
						}
					}
					unifiedTracker.ReconcileImageCall(entry)
					a := imgOut.Asset
					prodEv.ImageGenerated = true
					prodEv.GatePassed = true
					prodEv.PersistedAndPinned = true
					prodEv.AuthorizedInAssetManifest = true
					prodEv.ModelReturned = imgOut.ModelReturned
					prodEv.RequestedSize = prodReqSize
					prodEv.ActualWidth = a.Width
					prodEv.ActualHeight = a.Height
					prodEv.MimeType = a.MimeType
					prodEv.SizeBytes = a.SizeBytes
					prodEv.AssetIDs = append(prodEv.AssetIDs, a.ID)
					prodEv.GeneratedAssetIDs = append(prodEv.GeneratedAssetIDs, a.ID)

					authorizedManifest = append(authorizedManifest, spec.MotionAssetManifestEntry{
						AssetID:                 a.ID,
						URL:                     a.URL,
						MimeType:                a.MimeType,
						Width:                   a.Width,
						Height:                  a.Height,
						SHA256:                  a.SHA256,
						HasAlpha:                a.HasAlpha,
						UsageClass:              asset.UsageProductionAsset,
						OriginKind:              asset.OriginAIGenerated,
						SemanticRole:            spec.NormalizeProductionSemanticRole(planDec.ProductionAssetRole),
						AuthorizedForProduction: true,
						ObjectID:                "obj-hero-asset-1",
						Label:                   "Generated Production Asset (" + planDec.ProductionAssetRole + ")",
					})
				}
			}
		}
	}

	// Include explicitly authorized pre-existing local assets (P1-09 fail-closed governance query):
	// - asset.ErrNotFound => legacy pre-Q7 user asset (explicit compatibility if valid PNG/JPEG)
	// - any other DB query error => fail-closed (NEVER treat as production_asset)
	// - reference_only & subject_anchor without explicit production_asset usage => NEVER authorized
	if len(body.AuthorizedAssetIDs) > 0 && h.assets != nil {
		for idx, rawID := range body.AuthorizedAssetIDs {
			aid := strings.TrimSpace(rawID)
			if aid == "" {
				continue
			}
			a, aErr := h.assets.Get(c.Request.Context(), aid)
			if aErr != nil {
				continue
			}
			isRaster := asset.IsSupportedMotionRasterMime(a.MimeType)
			isGLB := asset.IsSupportedMotionGLBMime(a.MimeType)
			// P0-27: Allow governed GLB 3D production assets ONLY when enableThreeHybrid is explicitly enabled.
			if !isRaster && !(isGLB && q7EffFlags.ThreeHybrid) {
				continue
			}
			var glbNodeNames []string
			if isGLB {
				diskPath, pErr := h.assets.FilePath(a)
				if pErr != nil {
					q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, "GLB asset path unavailable for "+a.ID)
					continue
				}
				rawGLB, rErr := os.ReadFile(diskPath)
				if rErr != nil {
					q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, "GLB asset read failed for "+a.ID)
					continue
				}
				insp, vErr := asset.ValidateGLB(rawGLB)
				if vErr != nil {
					q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, "GLB asset failed governance validation for "+a.ID+": "+vErr.Error())
					continue
				}
				if strings.TrimSpace(a.SHA256) != "" && insp.SHA256 != strings.TrimSpace(a.SHA256) {
					q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, "GLB asset SHA-256 mismatch on disk for "+a.ID)
					continue
				}
				glbNodeNames = insp.NodeNames
			}
			usageClass := asset.UsageProductionAsset
			originKind := "legacy_unclassified"
			gov, gErr := h.assets.GetGovernance(c.Request.Context(), a.ID)
			if gErr != nil {
				if !errors.Is(gErr, asset.ErrNotFound) {
					// P1-09 fail-closed: DB query error must NEVER silently default to production_asset.
					q7EffFlags.DegradedReasons = append(q7EffFlags.DegradedReasons, "asset governance lookup failed for "+a.ID+": "+gErr.Error())
					continue
				}
			} else if gov != nil {
				usageClass = gov.UsageClass
				originKind = gov.OriginKind
			}
			authorized := usageClass == asset.UsageProductionAsset
			if authorized {
				if _, refErr := h.assets.AddRef(c.Request.Context(), asset.AssetRef{
					AssetID:    a.ID,
					RefType:    "motion_run",
					OwnerID:    pendingRunOwnerID,
					UsageClass: usageClass,
				}); refErr != nil {
					continue
				}
				if q7Report != nil && q7Report.ProductionAssetEvidence != nil {
					q7Report.ProductionAssetEvidence.UserProvidedAssetIDs = append(q7Report.ProductionAssetEvidence.UserProvidedAssetIDs, a.ID)
				}
			}
			semanticRole := ""
			objID := fmt.Sprintf("obj-user-asset-%d", idx+1)
			if authorized {
				if isGLB {
					semanticRole = "glb_3d_assembly"
					objID = "" // Multi-part GLB maps to multiple named three_object IDs via PartNodeNames, not one image_layer.
				} else {
					semanticRole = "hero_subject"
				}
			}
			authorizedManifest = append(authorizedManifest, spec.MotionAssetManifestEntry{
				AssetID:                 a.ID,
				URL:                     a.URL,
				MimeType:                a.MimeType,
				Width:                   a.Width,
				Height:                  a.Height,
				SHA256:                  a.SHA256,
				HasAlpha:                a.HasAlpha,
				UsageClass:              usageClass,
				OriginKind:              originKind,
				SemanticRole:            semanticRole,
				PartNodeNames:           glbNodeNames,
				AuthorizedForProduction: authorized,
				ObjectID:                objID,
				Label:                   a.FileName,
			})
		}
	}

	// M4.5-B / P1-27: Prepare bounded, SHA-256-verified derived vision attachments for authorized production_asset entries
	// with full per-asset provenance tracking (strictly gated by q7EffFlags.MultimodalAssets, max 2 images, max 4 MiB total,
	// fail-closed on missing/mismatched SHA-256, NEVER including reference_only styleframes).
	var productionAssetImages []protocol.ImageInput
	var productionAssetAttachments []motionagent.PreparedProductionAssetAttachment
	if q7Report != nil && q7Report.ProductionAssetEvidence != nil {
		if req3D, note3D := motionagent.EvaluateTrue3DSuitability(prompt); req3D {
			q7Report.ProductionAssetEvidence.RequiresTrue3D = true
			q7Report.ProductionAssetEvidence.ThreeDSuitabilityNote = note3D
		}
	}
	if q7EffFlags.MultimodalAssets && h.assets != nil && len(authorizedManifest) > 0 {
		recordSkip := func(entry spec.MotionAssetManifestEntry, reason string) {
			if q7Report != nil && q7Report.ProductionAssetEvidence != nil {
				q7Report.ProductionAssetEvidence.AttachmentProvenance = append(q7Report.ProductionAssetEvidence.AttachmentProvenance, motionagent.ProductionAssetAttachmentProvenance{
					AssetID:        entry.AssetID,
					SemanticRole:   entry.SemanticRole,
					OriginalSHA256: entry.SHA256,
					MimeType:       entry.MimeType,
					Width:          entry.Width,
					Height:         entry.Height,
					Stage:          "prepare",
					OrderIndex:     0,
					Attached:       false,
					SkipReason:     reason,
				})
			}
		}
		totalAttBytes := 0
		for _, entry := range authorizedManifest {
			if !entry.AuthorizedForProduction || entry.UsageClass != asset.UsageProductionAsset {
				recordSkip(entry, "not_authorized_production_asset")
				continue
			}
			// P0-27: NEVER send 3D GLB binaries as vision image attachments to text models.
			if asset.IsSupportedMotionGLBMime(entry.MimeType) {
				recordSkip(entry, "non_raster_3d_glb_asset")
				continue
			}
			if len(productionAssetAttachments) >= motionagent.MaxProductionAssetVisionAttachments {
				recordSkip(entry, "exceeded_max_preview_count")
				continue
			}
			if strings.TrimSpace(entry.SHA256) == "" {
				recordSkip(entry, "missing_trusted_sha256")
				continue
			}
			assetObj, gErr := h.assets.Get(c.Request.Context(), entry.AssetID)
			if gErr != nil || assetObj == nil {
				recordSkip(entry, "asset_not_found")
				continue
			}
			diskPath, pErr := h.assets.FilePath(assetObj)
			if pErr != nil {
				recordSkip(entry, "asset_file_path_unavailable")
				continue
			}
			rawBytes, rErr := os.ReadFile(diskPath)
			if rErr != nil || len(rawBytes) == 0 {
				recordSkip(entry, "asset_file_read_failed")
				continue
			}
			sum := sha256.Sum256(rawBytes)
			actualOrigSHA := hex.EncodeToString(sum[:])
			if actualOrigSHA != strings.TrimSpace(entry.SHA256) {
				recordSkip(entry, "sha256_mismatch")
				continue
			}
			attBytes, attMime, attW, attH, _, derivedSHA, prepErr := motionagent.PrepareStyleframeAttachment(rawBytes, entry.MimeType)
			if prepErr != nil || len(attBytes) == 0 {
				recordSkip(entry, "decode_or_prepare_failed")
				continue
			}
			if totalAttBytes+len(attBytes) > motionagent.MaxTotalProductionAssetAttachmentBytes {
				recordSkip(entry, "exceeded_total_attachment_bytes")
				continue
			}
			totalAttBytes += len(attBytes)
			imgInput := protocol.ImageInput{
				MimeType: attMime,
				Base64:   base64.StdEncoding.EncodeToString(attBytes),
			}
			productionAssetImages = append(productionAssetImages, imgInput)
			productionAssetAttachments = append(productionAssetAttachments, motionagent.PreparedProductionAssetAttachment{
				Image:          imgInput,
				AssetID:        entry.AssetID,
				SemanticRole:   entry.SemanticRole,
				OriginalSHA256: actualOrigSHA,
				DerivedSHA256:  derivedSHA,
				MimeType:       attMime,
				Width:          attW,
				Height:         attH,
				SizeBytes:      len(attBytes),
			})
		}
	}

	orchOut, err := defaultMotionOrchestrator.Generate(
		runCtx,
		motionagent.GenerateInput{
			Prompt:                       prompt,
			StylePreset:                  strings.TrimSpace(body.StylePreset),
			AspectRatio:                  ratio,
			DurationSec:                  dur,
			LogoURL:                      strings.TrimSpace(body.LogoURL),
			Language:                     lang,
			Mode:                         body.Mode,
			EntryMode:                    body.EntryMode,
			RecipeID:                     strings.TrimSpace(body.RecipeID),
			ModelID:                      decision.ProviderModelID,
			ProtocolType:                 decision.ProtocolType,
			Budget:                       budgetReq,
			Capabilities:                 capOverride,
			DisableQualityLoop:           disableQL,
			EnableTaskRouting:            enableTRParam,
			DisableTaskRouting:           disableTRParam,
			EnableVisualReferences:       body.EnableVisualReferences,
			DisableVisualReferences:      body.DisableVisualReferences,
			EnableQ5Primitives:           body.EnableQ5Primitives,
			DisableQ5Primitives:          body.DisableQ5Primitives,
			ReferenceIDs:                 body.ReferenceIDs,
			Q6Flags:                      q6ReqFlags,
			StrictMotionSpecV2:           body.StrictMotionSpecV2,
			NarrativeOverride:            body.NarrativeOverride,
			Q7Flags:                      q7ReqFlags,
			Q7EffectiveFlags:             &q7EffFlags,
			AuthorizedAssets:             authorizedManifest,
			SharedTracker:                unifiedTracker,
			JobDeadline:                  jobDeadline,
			Q7Report:                     q7Report,
			NativeStyleframeImages:       nativeStyleframeImages,
			NativeStyleframeArtifact:     nativeStyleframeArtifact,
			NativeStyleframeArtDirection: nativeStyleframeArtDir,
			ProductionAssetImages:        productionAssetImages,
			ProductionAssetAttachments:   productionAssetAttachments,
		},
		func(callCtx context.Context, req protocol.ChatRequest) (*protocol.ChatResult, error) {
			return h.invokeTextProtocol(callCtx, decision, req, nil)
		},
	)
	durationMs := time.Since(start).Milliseconds()
	if err != nil {
		usageIn := usage.Input{
			ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
			ModelID: decision.ProviderModelID, Modality: "text", RouteMode: decision.RouteMode,
			Status: motionagent.RunStatusFailed, DurationMs: durationMs,
		}
		errBody := gin.H{
			"status":               motionagent.RunStatusFailed,
			"error":                err.Error(),
			"durationMs":           durationMs,
			"imageLedger":          unifiedTracker.ImageLedger(),
			"resolvedProviderId":   decision.ProviderID,
			"resolvedChannelId":    decision.ChannelID,
			"resolvedProtocolType": decision.ProtocolType,
		}
		if q7Report != nil {
			errBody["q7Report"] = q7Report
		}
		if orchOut != nil {
			usageIn.PromptTokens = orchOut.PromptTokens
			usageIn.CompletionTokens = orchOut.CompTokens
			usageIn.TotalTokens = orchOut.TotalTokens
			if orchOut.RunReport != nil {
				errBody["runReport"] = orchOut.RunReport
			}
			if orchOut.PlanningStatus != "" {
				errBody["planningStatus"] = orchOut.PlanningStatus
			}
		}
		h.usage.Log(c.Request.Context(), usageIn)
		c.JSON(http.StatusBadGateway, errBody)
		return
	}

	techReport := critic.RunTechnicalCheck(orchOut.HTML, orchOut.Spec)
	runStatus := orchOut.Status
	if runStatus == "" {
		runStatus = motionagent.RunStatusSucceeded
	}
	if !techReport.Passed || protocol.IsTruncatedFinishReason(orchOut.FinishReason) {
		runStatus = motionagent.RunStatusFailed
		if orchOut.RunReport != nil {
			orchOut.RunReport.Status = motionagent.RunStatusFailed
			orchOut.RunReport.TechnicalPassed = techReport.Passed
		}
		h.usage.Log(c.Request.Context(), usage.Input{
			ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
			ModelID: decision.ProviderModelID, Modality: "text", RouteMode: decision.RouteMode,
			Status: motionagent.RunStatusFailed, DurationMs: durationMs,
			PromptTokens: orchOut.PromptTokens, CompletionTokens: orchOut.CompTokens, TotalTokens: orchOut.TotalTokens,
		})
		c.JSON(http.StatusBadGateway, gin.H{
			"status":          motionagent.RunStatusFailed,
			"error":           "motion HTML failed technical hard-gate or was incomplete",
			"technicalReport": techReport,
			"planningStatus":  orchOut.PlanningStatus,
			"runReport":       orchOut.RunReport,
		})
		return
	}

	h.usage.Log(c.Request.Context(), usage.Input{
		ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
		ModelID: decision.ProviderModelID, Modality: "text", RouteMode: decision.RouteMode,
		Status: runStatus, DurationMs: durationMs,
		PromptTokens: orchOut.PromptTokens, CompletionTokens: orchOut.CompTokens, TotalTokens: orchOut.TotalTokens,
	})

	// Q2: Create server-authoritative QualityRun sharing the live BudgetTracker and deadline.
	htmlSHA := motionagent.HashHTML(orchOut.HTML)
	specSHA := motionpatch.HashSpec(orchOut.Spec)
	var samplingPlan critic.SamplingPlan
	if orchOut.Q6Flags != nil && orchOut.Q6Flags.QualityLoopV2 && !motionagent.IsQualityLoopV2GloballyDisabled() {
		samplingPlan = critic.BuildAdaptiveSamplingPlan(orchOut.DurationSec, orchOut.Spec, orchOut.Mode, decision.ProtocolType, nil, nil)
	} else {
		samplingPlan = critic.BuildSamplingPlan(orchOut.DurationSec, orchOut.Spec, orchOut.Mode)
	}
	maxRepairRounds := motionagent.MaxRepairRoundsForMode(orchOut.Mode, disableQL)
	qlEnabled := maxRepairRounds > 0
	genCaps := motionagent.ResolveModelCapabilities(decision.ProviderModelID, decision.ProtocolType, capOverride)
	qlStatus := "disabled"
	if qlEnabled {
		qlStatus = "pending"
	}

	var baseReport motionagent.RunReport
	var priorDegraded []string
	var stageReports []motionagent.StageExecutionReport
	if orchOut.RunReport != nil {
		baseReport = *orchOut.RunReport
		priorDegraded = append([]string(nil), orchOut.RunReport.DegradedReasons...)
		stageReports = append([]motionagent.StageExecutionReport(nil), orchOut.RunReport.StageReports...)
	}

	initialRev := motionagent.CandidateRevision{
		RevisionID:    "rev-000",
		Round:         0,
		Source:        "initial",
		EditMode:      "full_gen",
		HTML:          orchOut.HTML,
		HTMLSHA256:    htmlSHA,
		Spec:          orchOut.Spec,
		SpecSHA256:    specSHA,
		AssetManifest: append([]spec.MotionAssetManifestEntry(nil), orchOut.AssetManifest...),
		Truncated:     protocol.IsTruncatedFinishReason(orchOut.FinishReason),
		Technical:     techReport,
		RenderStatus:  "not_rendered",
		Eligible:      techReport.Passed && !protocol.IsTruncatedFinishReason(orchOut.FinishReason),
	}

	qRun := &motionagent.QualityRun{
		Deadline:             orchOut.Deadline,
		Prompt:               prompt,
		StylePreset:          strings.TrimSpace(body.StylePreset),
		AspectRatio:          orchOut.AspectRatio,
		DurationSec:          orchOut.DurationSec,
		LogoURL:              strings.TrimSpace(body.LogoURL),
		Language:             lang,
		Mode:                 orchOut.Mode,
		DisableTaskRouting:   disableTaskRouting,
		RecipeID:             orchOut.RecipeID,
		Spec:                 orchOut.Spec,
		GenProviderID:        decision.ProviderID,
		GenChannelID:         decision.ChannelID,
		GenModelID:           decision.ProviderModelID,
		GenProtocolType:      decision.ProtocolType,
		GenRouteMode:         decision.RouteMode,
		GenCapabilities:      genCaps,
		GenInputPrice:        genInPrice,
		GenOutputPrice:       genOutPrice,
		SamplingPlan:         samplingPlan,
		MaxRepairRounds:      maxRepairRounds,
		Enabled:              qlEnabled,
		Tracker:              orchOut.Tracker,
		BaseReport:           baseReport,
		PriorDegradedReasons: priorDegraded,
		StageReports:         stageReports,
		Revisions:            []motionagent.CandidateRevision{initialRev},
		ActiveRevisionID:     "rev-000",
		SelectedRevisionID:   "rev-000",
		SelectionReason:      "initial technically verified draft (pending visual critique)",
		QualityLoopStatus:    qlStatus,
		Q6RequestedFlags: motionagent.Q6RequestedFlags{
			EnableNarrativeDirector:  body.EnableNarrativeDirector,
			DisableNarrativeDirector: body.DisableNarrativeDirector,
			EnableMotionSpecV2:       body.EnableMotionSpecV2,
			DisableMotionSpecV2:      body.DisableMotionSpecV2,
			EnableLocalPatchEdit:     body.EnableLocalPatchEdit,
			DisableLocalPatchEdit:    body.DisableLocalPatchEdit,
			EnableQualityLoopV2:      body.EnableQualityLoopV2,
			DisableQualityLoopV2:     body.DisableQualityLoopV2,
		},
		Q6EffectiveFlags:    orchOut.Q6Flags,
		NarrativeOverride:   body.NarrativeOverride,
		ObjectBindingReport: orchOut.ObjectBindingReport,
	}
	runID := h.qualityRuns.Create(qRun)
	// P0-07 / M3: Fail-closed finalization of business asset references.
	// Keep bound production assets AND frozen Q7-A reference_only styleframes pinned to runID;
	// release unused provisional refs so they are never permanently locked.
	// If ReassignRefsOwner fails, abort and return HTTP 500 (NEVER return HTTP 200 with unprotected assets).
	if h.assets != nil && len(authorizedManifest) > 0 {
		var keepAssetIDs []string
		if orchOut.AssetManifestAudit != nil && orchOut.AssetManifestAudit.Passed && len(orchOut.AssetManifestAudit.BoundProductionAssetIDs) > 0 {
			keepAssetIDs = append(keepAssetIDs, orchOut.AssetManifestAudit.BoundProductionAssetIDs...)
		}
		if styleframeAssetID != "" {
			keepAssetIDs = append(keepAssetIDs, styleframeAssetID)
		}
		if len(keepAssetIDs) > 0 {
			_ = h.assets.RemoveRefsByOwnerExceptAssets(c.Request.Context(), "motion_run", pendingRunOwnerID, keepAssetIDs)
			if err := h.assets.ReassignRefsOwner(c.Request.Context(), "motion_run", pendingRunOwnerID, runID); err != nil {
				// Leave runFinalized=false so defer cleans up provisional refs; return fail-closed error.
				c.JSON(http.StatusInternalServerError, gin.H{
					"status":      motionagent.RunStatusFailed,
					"error":       "failed to commit motion asset references: " + err.Error(),
					"durationMs":  durationMs,
					"imageLedger": unifiedTracker.ImageLedger(),
					"runReport":   orchOut.RunReport,
				})
				return
			}
			runFinalized = true
		} else {
			_ = h.assets.RemoveRefsByOwner(c.Request.Context(), "motion_run", pendingRunOwnerID)
			runFinalized = true
		}
	} else {
		runFinalized = true
	}

	c.JSON(http.StatusOK, gin.H{
		"status":                runStatus,
		"runId":                 runID,
		"revisionId":            "rev-000",
		"htmlSha256":            htmlSHA,
		"specSha256":            specSHA,
		"html":                  orchOut.HTML,
		"spec":                  orchOut.Spec,
		"skillRefs":             orchOut.SkillRefs,
		"styleProfileId":        orchOut.StyleProfileID,
		"recipeId":              orchOut.RecipeID,
		"knowledgeRefs":         orchOut.KnowledgeRefs,
		"caseRefs":              orchOut.CaseRefs,
		"primitiveRefs":         orchOut.PrimitiveRefs,
		"retrievalTrace":        orchOut.RetrievalTrace,
		"technicalReport":       techReport,
		"stages":                orchOut.Stages,
		"mode":                  orchOut.Mode,
		"durationSec":           orchOut.DurationSec,
		"aspectRatio":           orchOut.AspectRatio,
		"model":                 decision.ProviderModelID,
		"providerReturnedModel": orchOut.ProviderReturnedModel,
		"routeMode":             decision.RouteMode,
		"resolvedProviderId":    decision.ProviderID,
		"resolvedChannelId":     decision.ChannelID,
		"resolvedProtocolType":  decision.ProtocolType,
		"sourceKind":            "ai",
		"durationMs":            durationMs,
		"finishReason":          orchOut.FinishReason,
		"planningStatus":        orchOut.PlanningStatus,
		"taskAnalysis":          orchOut.TaskAnalysis,
		"budgetPlan":            orchOut.BudgetPlan,
		"modePolicy":            orchOut.ModePolicy,
		"runReport":             orchOut.RunReport,
		"q6Flags":               orchOut.Q6Flags,
		"q7Flags":               orchOut.Q7Flags,
		"q7Report":              orchOut.Q7Report,
		"assetManifest":         orchOut.AssetManifest,
		"assetManifestAudit":    orchOut.AssetManifestAudit,
		"imageLedger":           unifiedTracker.ImageLedger(),
		"objectBindingReport":   orchOut.ObjectBindingReport,
		"samplingPlan":          samplingPlan,
		"qualityLoop": gin.H{
			"runId":                runID,
			"enabled":              qlEnabled,
			"autoCritiqueEligible": qlEnabled && genCaps.SupportsVision,
			"visionCapable":        genCaps.SupportsVision,
			"maxRepairRounds":      maxRepairRounds,
			"status":               qlStatus,
		},
	})
}

// RefineMotion iteratively edits an existing GSAP 3 motion HTML document based on natural-language instructions.
func (h *Handlers) RefineMotion(c *gin.Context) {
	var body motionRefineReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	currentHTML := strings.TrimSpace(body.CurrentHTML)
	instruction := strings.TrimSpace(body.Instruction)
	if currentHTML == "" || instruction == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "currentHtml and instruction are required"})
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
	ensureMotionTimeout(decision)

	scopeRule := ""
	if sid := strings.TrimSpace(body.SceneID); sid != "" {
		if len(body.TimeRange) >= 2 {
			scopeRule = fmt.Sprintf("\n\nLOCALIZED SCENE EDIT CONSTRAINT (M6-06): Modify ONLY scene %q (time window %.2fs–%.2fs). Preserve all other scenes, their timestamps, styling, assets, and transitions verbatim.", sid, body.TimeRange[0], body.TimeRange[1])
		} else {
			scopeRule = fmt.Sprintf("\n\nLOCALIZED SCENE EDIT CONSTRAINT (M6-06): Modify ONLY scene %q. Preserve all other scenes, timestamps, assets, and transitions verbatim.", sid)
		}
	}

	sysPrompt := buildMotionSystemPrompt(lang, dur, ratio, "", strings.TrimSpace(body.LogoURL)) +
		"\n\nYou are refining an EXISTING motion HTML document. Preserve window.CanvloomMotion.registerTimeline(tl, DURATION) / window.__canvloomMotion and local /motion/gsap.min.js + /motion/canvloom-primitives.js while applying the user's requested edits. Return ONLY the complete updated HTML document." + scopeRule
	userPrompt := fmt.Sprintf("Current HTML:\n```html\n%s\n```\n\nRefinement Instruction: %s", currentHTML, instruction)

	maxTok := 8192
	start := time.Now()
	res, err := h.invokeTextProtocol(c.Request.Context(), decision, protocol.ChatRequest{
		Model:     decision.ProviderModelID,
		MaxTokens: &maxTok,
		Messages: []protocol.ChatMessage{
			{Role: "system", Content: sysPrompt},
			{Role: "user", Content: userPrompt},
		},
	}, nil)
	durationMs := time.Since(start).Milliseconds()
	if err != nil {
		h.usage.Log(c.Request.Context(), usage.Input{
			ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
			ModelID: decision.ProviderModelID, Modality: "text", RouteMode: decision.RouteMode,
			Status: "failed", DurationMs: durationMs,
		})
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	var pt, ct, tt int
	if res.Usage != nil {
		pt, ct, tt = res.Usage.PromptTokens, res.Usage.CompletionTokens, res.Usage.TotalTokens
	}

	html := normalizeMotionHTML(res.Text)
	if html == "" {
		h.usage.Log(c.Request.Context(), usage.Input{
			ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
			ModelID: decision.ProviderModelID, Modality: "text", RouteMode: decision.RouteMode,
			Status: motionagent.RunStatusFailed, DurationMs: durationMs,
			PromptTokens: pt, CompletionTokens: ct, TotalTokens: tt,
		})
		c.JSON(http.StatusBadGateway, gin.H{
			"status": motionagent.RunStatusFailed,
			"error":  "model returned empty refined HTML",
		})
		return
	}
	techReport := critic.RunTechnicalCheck(html, body.Spec)
	if protocol.IsTruncatedFinishReason(res.FinishReason) || !techReport.Passed {
		h.usage.Log(c.Request.Context(), usage.Input{
			ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
			ModelID: decision.ProviderModelID, Modality: "text", RouteMode: decision.RouteMode,
			Status: motionagent.RunStatusFailed, DurationMs: durationMs,
			PromptTokens: pt, CompletionTokens: ct, TotalTokens: tt,
		})
		c.JSON(http.StatusBadGateway, gin.H{
			"status":          motionagent.RunStatusFailed,
			"error":           "refined motion HTML was truncated or failed technical hard-gate verification",
			"technicalReport": techReport,
			"finishReason":    res.FinishReason,
		})
		return
	}

	h.usage.Log(c.Request.Context(), usage.Input{
		ProviderID: decision.ProviderID, ChannelID: decision.ChannelID,
		ModelID: decision.ProviderModelID, Modality: "text", RouteMode: decision.RouteMode,
		Status: motionagent.RunStatusSucceeded, DurationMs: durationMs,
		PromptTokens: pt, CompletionTokens: ct, TotalTokens: tt,
	})
	c.JSON(http.StatusOK, gin.H{
		"status":          motionagent.RunStatusSucceeded,
		"html":            html,
		"sceneId":         strings.TrimSpace(body.SceneID),
		"technicalReport": techReport,
		"durationSec":     dur,
		"aspectRatio":     ratio,
		"model":           decision.ProviderModelID,
		"routeMode":       decision.RouteMode,
		"sourceKind":      "ai",
		"durationMs":      durationMs,
		"finishReason":    res.FinishReason,
	})
}

func clampMotionDuration(d int) int {
	if d <= 0 {
		return 8
	}
	if d < 3 {
		return 3
	}
	if d > 360 {
		return 360
	}
	return d
}

func buildMotionSystemPrompt(lang string, durationSec int, aspectRatio, stylePreset, logoURL string) string {
	langRule := "Write all on-screen typography, headlines, callouts, and subtitles in crisp Simplified Chinese."
	if lang == "en" {
		langRule = "Write all on-screen typography, headlines, callouts, and subtitles in crisp English."
	}
	styleRule := ""
	if stylePreset != "" {
		styleRule = fmt.Sprintf("\n- Target visual style preset: %s.", stylePreset)
	}
	logoRule := ""
	if logoURL != "" {
		logoRule = fmt.Sprintf("\n- The user provided a brand Logo image URL: %s — embed it prominently using <img src=%q style=\"object-fit:contain\" /> with polished entrance lighting.", logoURL, logoURL)
	}

	return fmt.Sprintf(`You are Canvloom Motion, an elite After Effects / Apple Keynote motion graphics director and creative technologist.
Output ONLY a single complete, self-contained HTML5 document (starting with <!doctype html> and ending with </html>), with NO markdown explanation outside the code.

Design & Motion Quality Standards:
- %s
- Canvas aspect ratio: %s. Total animation duration: %d seconds.%s%s
- Load GSAP 3 strictly from the local runtime script: <script src="/motion/gsap.min.js"></script> (NEVER use external CDNs).
- Design for broadcast/keynote polish: bold typographic hierarchy, generous safe margins (at least 6%% padding), layered depth (radial light glow, subtle grid/grain, glassmorphism or editorial contrast), physical easing ('back.out(1.6)', 'expo.out', 'power4.out'), staggered choreography, and multi-beat scene transitions across the %d seconds. Never use stiff linear movement or overlapping text.
- Responsive viewport: html,body { width:100%%; height:100%%; margin:0; overflow:hidden; font-family: "Plus Jakarta Sans","PingFang SC","Microsoft YaHei UI",sans-serif; }.

Mandatory Deterministic Timeline Protocol (MUST include verbatim logic in <script>):
1. Build ONE paused master timeline: const DURATION = %d; const tl = gsap.timeline({ paused: true });
2. Pad tl so tl.duration() reaches DURATION.
3. Drive playback via requestAnimationFrame advancing currentTime from 0 to DURATION (looping), calling tl.time(currentTime, false), and posting { type: 'canvloom-time', timeSec: currentTime, durationSec: DURATION, playing } to window.parent.
4. Expose window.__canvloomMotion = { fps: 60, durationSec: DURATION, seek(t) { playing = false; renderAt(t); }, play() { playing = true; lastTs = performance.now(); }, pause() { playing = false; } };
5. Listen to window 'message' events for { type: 'canvloom-seek', timeSec } and { type: 'canvloom-play', playing }.`,
		langRule, aspectRatio, durationSec, styleRule, logoRule, durationSec, durationSec)
}

func ensureMotionTimeout(d *router.Decision) {
	if d != nil && d.ChannelConfig.TimeoutMs < 180000 {
		d.ChannelConfig.TimeoutMs = 180000
	}
}

func ensureMotionTimeoutForTask(d *router.Decision, mode, complexity string) {
	ensureMotionTimeout(d)
	if d == nil {
		return
	}
	floorMs := 180000
	if strings.EqualFold(strings.TrimSpace(mode), "pro") || strings.EqualFold(strings.TrimSpace(complexity), "high") {
		floorMs = 300000
	}
	if d.ChannelConfig.TimeoutMs < floorMs {
		d.ChannelConfig.TimeoutMs = floorMs
	}
}

func normalizeMotionHTML(raw string) string {
	return motionruntime.SanitizeAndWrapHTML(raw)
}

func validateOptionalImageSize(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", nil
	}
	if strings.EqualFold(s, "auto") {
		return "auto", nil
	}
	parts := strings.Split(strings.ToLower(s), "x")
	if len(parts) != 2 {
		return "", fmt.Errorf("invalid imageSize %q: expected WxH (e.g. 1536x1024) or auto", raw)
	}
	w, errW := strconv.Atoi(parts[0])
	h, errH := strconv.Atoi(parts[1])
	if errW != nil || errH != nil || w < 256 || w > 4096 || h < 256 || h > 4096 {
		return "", fmt.Errorf("invalid imageSize %q: width and height must be between 256 and 4096", raw)
	}
	return fmt.Sprintf("%dx%d", w, h), nil
}
