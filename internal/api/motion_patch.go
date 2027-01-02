package api

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"

	"github.com/apizeno/Canvloom/internal/asset"
	motionagent "github.com/apizeno/Canvloom/internal/motion/agent"
	"github.com/apizeno/Canvloom/internal/motion/critic"
	motionpatch "github.com/apizeno/Canvloom/internal/motion/patch"
	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/motion/templates"
	"github.com/gin-gonic/gin"
)

type motionRunPatchReq struct {
	BaseRevisionID  string                      `json:"baseRevisionId"`
	BaseHTMLSHA256  string                      `json:"baseHtmlSha256"`
	BaseSpecSHA256  string                      `json:"baseSpecSha256"`
	Source          string                      `json:"source,omitempty"` // user_direct | user_nl_local | quality_loop_local
	TargetObjectIDs []string                    `json:"targetObjectIds,omitempty"`
	Ops             []motionpatch.MotionPatchOp `json:"ops"`
	IdempotencyKey  string                      `json:"idempotencyKey,omitempty"`
}

type motionRunPatchVerifyReq struct {
	RevisionID      string                          `json:"revisionId"`
	HTMLSHA256      string                          `json:"htmlSha256"`
	SpecSHA256      string                          `json:"specSha256"`
	Action          string                          `json:"action,omitempty"` // verify | accept_unverified | reject
	ExpectedSession string                          `json:"runSessionId,omitempty"`
	JSErrors        []string                        `json:"jsErrors,omitempty"`
	BlankFrameCount int                             `json:"blankFrameCount,omitempty"`
	BeforeProbe     *critic.RuntimeProbeSnapshot    `json:"beforeProbe,omitempty"`
	AfterProbe      *critic.RuntimeProbeSnapshot    `json:"afterProbe,omitempty"`
	BeforeProbes    []critic.RuntimeProbeSnapshot   `json:"beforeProbes,omitempty"`
	AfterProbes     []critic.RuntimeProbeSnapshot   `json:"afterProbes,omitempty"`
	BeforeFrames    []string                        `json:"beforeFrames,omitempty"`
	AfterFrames     []string                        `json:"afterFrames,omitempty"`
	ThreeStatus     *critic.RuntimeProbeThreeStatus `json:"threeStatus,omitempty"`
	IdempotencyKey  string                          `json:"idempotencyKey,omitempty"`
}

type patchConflictDetail struct {
	Kind             string  `json:"kind"` // text_overflow_clip | ancestor_clip | viewport_clip | new_harmful_collision
	ObjectID         string  `json:"objectId"`
	ConflictObjectID string  `json:"conflictObjectId,omitempty"`
	TimeSec          float64 `json:"timeSec"`
	Detail           string  `json:"detail"`
}

type motionRunRollbackReq struct {
	Action           string `json:"action,omitempty"`           // undo | select_revision
	TargetRevisionID string `json:"targetRevisionId,omitempty"` // required when action == select_revision
	IdempotencyKey   string `json:"idempotencyKey,omitempty"`
}

// PatchMotionRun atomically applies strictly validated declarative M4 MotionPatchOps
// against the authoritative QualityRun revision.
//
// P0/P1 invariants enforced:
//  1. Global force-disable (CANVLOOM_MOTION_DISABLE_LOCAL_PATCH=1) ALWAYS takes precedence.
//  2. The run's pinned Q6 config MUST have LocalPatchEdit enabled (default-off, explicitly disabled,
//     and legacy runs cannot bypass via direct API call or client-supplied source).
//  3. Mandatory triple version lock: baseRevisionId, baseHtmlSha256, AND baseSpecSha256 are ALL
//     required (400 if missing, 409 on any mismatch with authoritative revision).
//  4. Creates a new immutable revision in VerificationState="pending_runtime_verification"
//     (RenderStatus="not_rendered", RuntimeVerified=false). It updates ActiveRevisionID for
//     fast preview while keeping SelectedRevisionID on the prior verified revision until
//     POST /patch/verify succeeds or the user explicitly accepts unverified preview.
func (h *Handlers) PatchMotionRun(c *gin.Context) {
	if motionagent.IsLocalPatchGloballyDisabled() {
		c.JSON(http.StatusForbidden, gin.H{
			"status":         motionagent.RunStatusFailed,
			"applied":        false,
			"fallbackReason": "local_patch_globally_disabled",
			"error":          "local patch editing is globally disabled by CANVLOOM_MOTION_DISABLE_LOCAL_PATCH",
		})
		return
	}

	runID := strings.TrimSpace(c.Param("runId"))
	run, err := h.qualityRuns.Get(runID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": motionagent.RunStatusFailed, "applied": false, "error": err.Error()})
		return
	}

	var body motionRunPatchReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "applied": false, "error": "invalid patch request body"})
		return
	}
	if strings.TrimSpace(body.BaseRevisionID) == "" ||
		strings.TrimSpace(body.BaseHTMLSHA256) == "" ||
		strings.TrimSpace(body.BaseSpecSHA256) == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  motionagent.RunStatusFailed,
			"applied": false,
			"error":   "baseRevisionId, baseHtmlSha256, and baseSpecSha256 are all required",
		})
		return
	}

	reqHash := hashRequestPayload(body)

	run.Lock()
	defer run.Unlock()

	cacheKey := ""
	if k := strings.TrimSpace(body.IdempotencyKey); k != "" {
		cacheKey = "patch:" + body.BaseRevisionID + ":" + k
		if checkIdempotencyReplay(c, run, cacheKey, reqHash) {
			return
		}
	}

	// P0: Enforce the run's pinned Q6 LocalPatch configuration (never bypass default-off or legacy runs).
	verifiedBindings := 0
	if run.ObjectBindingReport != nil {
		verifiedBindings = run.ObjectBindingReport.EditableObjectCount
	}
	effQ6 := motionagent.ResolveQ6Flags(run.Q6RequestedFlags, verifiedBindings)
	run.Q6EffectiveFlags = &effQ6
	if !effQ6.LocalPatchEdit {
		reason := "local_patch_disabled_for_run"
		if len(effQ6.DegradedReasons) > 0 {
			reason = strings.Join(effQ6.DegradedReasons, "; ")
		}
		c.JSON(http.StatusForbidden, gin.H{
			"status":         motionagent.RunStatusFailed,
			"applied":        false,
			"fallbackReason": reason,
			"q6Flags":        effQ6,
			"error":          "local patch editing is not enabled or available for this run",
		})
		return
	}

	// Authoritative base revision lookup & P1 mandatory triple version/hash lock.
	activeRev := run.SelectedRevision()
	if activeRev == nil {
		activeRev = run.FindRevision(run.ActiveRevisionID)
	}
	if activeRev == nil {
		c.JSON(http.StatusConflict, gin.H{
			"status":  motionagent.RunStatusFailed,
			"applied": false,
			"error":   "no active revision available for patching",
		})
		return
	}
	currentSpec := activeRev.Spec
	if currentSpec == nil {
		currentSpec = run.Spec
	}
	currentSpecHash := activeRev.SpecSHA256
	if currentSpecHash == "" {
		currentSpecHash = motionpatch.HashSpec(currentSpec)
	}

	if activeRev.RevisionID != body.BaseRevisionID ||
		activeRev.HTMLSHA256 != body.BaseHTMLSHA256 ||
		currentSpecHash == "" ||
		currentSpecHash != body.BaseSpecSHA256 {
		c.JSON(http.StatusConflict, gin.H{
			"status":             motionagent.RunStatusFailed,
			"applied":            false,
			"error":              "baseRevisionId, baseHtmlSha256, or baseSpecSha256 conflict with authoritative revision",
			"currentRevisionId":  activeRev.RevisionID,
			"currentHtmlSha256":  activeRev.HTMLSHA256,
			"currentSpecSha256":  currentSpecHash,
			"fullRefineOptional": true,
		})
		return
	}

	source := strings.TrimSpace(body.Source)
	if source == "" {
		source = "user_direct"
	}

	// M4: Server-authoritative asset resolution for declarative replace_asset ops.
	// Never trust client-supplied AssetManifest; re-verify existence, MIME decode eligibility,
	// and asset_governance on the server before applying patch or committing asset_refs.
	resolvedOps := make([]motionpatch.MotionPatchOp, len(body.Ops))
	copy(resolvedOps, body.Ops)
	nextManifest := make([]spec.MotionAssetManifestEntry, len(activeRev.AssetManifest))
	copy(nextManifest, activeRev.AssetManifest)
	var pendingNewAssetIDs []string

	for i := range resolvedOps {
		resolvedOps[i].ResolvedAsset = nil
		// Stage 5-A1 & A2: Enforce template-specific field clearability and layered-mode asset compatibility.
		if run.TemplateID == templates.TemplateIDProductLaunchShowcase {
			oid := strings.TrimSpace(resolvedOps[i].ObjectID)
			if resolvedOps[i].Op == motionpatch.OpSetText {
				if oid == "obj-product-hero" || oid == "obj-brand-logo" || oid == "obj-studio-optics" {
					c.JSON(http.StatusUnprocessableEntity, gin.H{
						"status":         motionagent.RunStatusFailed,
						"applied":        false,
						"fallbackReason": "locked_or_non_text_object",
						"error":          fmt.Sprintf("op[%d]: object %q does not accept set_text", i, oid),
						"llmCallsUsed":   0,
						"imageCallsUsed": 0,
					})
					return
				}
				if resolvedOps[i].Text != nil && strings.TrimSpace(*resolvedOps[i].Text) == "" {
					switch oid {
					case "obj-s04-feature", "obj-s05-feature", "obj-s06-feature":
						// Optional feature slots are explicitly clearable to empty string.
					default:
						c.JSON(http.StatusUnprocessableEntity, gin.H{
							"status":         motionagent.RunStatusFailed,
							"applied":        false,
							"fallbackReason": "required_field_cannot_be_empty",
							"error":          fmt.Sprintf("op[%d]: required text object %q cannot be cleared to empty", i, oid),
							"llmCallsUsed":   0,
							"imageCallsUsed": 0,
						})
						return
					}
				}
			}
			if resolvedOps[i].Op == motionpatch.OpReplaceAsset && oid == "obj-product-hero" &&
				strings.Contains(activeRev.HTML, `"assetMode":"layered_hardware"`) {
				c.JSON(http.StatusUnprocessableEntity, gin.H{
					"status":         motionagent.RunStatusFailed,
					"applied":        false,
					"fallbackReason": "layered_mode_incompatible_single_image",
					"error":          fmt.Sprintf("op[%d]: layered_hardware mode rejects arbitrary single-image replace_asset on %q; switch to single_image mode for user product photos", i, oid),
					"llmCallsUsed":   0,
					"imageCallsUsed": 0,
				})
				return
			}
		}
		if resolvedOps[i].Op != motionpatch.OpReplaceAsset {
			continue
		}
		if resolvedOps[i].AssetID == nil || strings.TrimSpace(*resolvedOps[i].AssetID) == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"status":         motionagent.RunStatusFailed,
				"applied":        false,
				"fallbackReason": "missing_asset_id",
				"error":          fmt.Sprintf("op[%d]: replace_asset requires assetId", i),
				"llmCallsUsed":   0,
				"imageCallsUsed": 0,
			})
			return
		}
		if h.assets == nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"status":         motionagent.RunStatusFailed,
				"applied":        false,
				"fallbackReason": "asset_service_unavailable",
				"error":          "asset service is not configured",
				"llmCallsUsed":   0,
				"imageCallsUsed": 0,
			})
			return
		}
		aid := strings.TrimSpace(*resolvedOps[i].AssetID)
		a, aErr := h.assets.Get(c.Request.Context(), aid)
		if aErr != nil {
			code := http.StatusUnprocessableEntity
			if errors.Is(aErr, asset.ErrNotFound) {
				code = http.StatusNotFound
			}
			c.JSON(code, gin.H{
				"status":         motionagent.RunStatusFailed,
				"applied":        false,
				"fallbackReason": "asset_not_found",
				"error":          fmt.Sprintf("op[%d]: asset %q unavailable: %v", i, aid, aErr),
				"llmCallsUsed":   0,
				"imageCallsUsed": 0,
			})
			return
		}
		if !asset.IsSupportedMotionRasterMime(a.MimeType) {
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"status":         motionagent.RunStatusFailed,
				"applied":        false,
				"fallbackReason": "unsupported_asset_mime",
				"error":          fmt.Sprintf("op[%d]: asset %q mime %q is not an admitted static PNG/JPEG production asset", i, aid, a.MimeType),
				"llmCallsUsed":   0,
				"imageCallsUsed": 0,
			})
			return
		}
		usageClass := asset.UsageProductionAsset
		originKind := "legacy_unclassified"
		licenseStr := ""
		authScope := ""
		publicRedist := false

		// P1-01B: Template-derived runs (identified strictly from authoritative server QualityRun state,
		// never client-forged flags) MUST enforce the exact same full fail-closed governance gate as
		// /templates/select and /templates/instantiate on replace_asset.
		isTemplateDerivedRun := strings.TrimSpace(run.TemplateID) != "" ||
			run.Source == "template_t2" ||
			activeRev.EditMode == "template_instantiate"
		if isTemplateDerivedRun {
			ev, vErr := h.verifyTemplateImageAssetGovernance(c.Request.Context(), strings.TrimSpace(resolvedOps[i].ObjectID), a.ID)
			if vErr != nil {
				c.JSON(http.StatusUnprocessableEntity, gin.H{
					"status":         motionagent.RunStatusFailed,
					"applied":        false,
					"fallbackReason": "asset_governance_rejected",
					"error":          fmt.Sprintf("op[%d]: template replace_asset governance rejected for %q: %v", i, aid, vErr),
					"llmCallsUsed":   0,
					"imageCallsUsed": 0,
				})
				return
			}
			usageClass = ev.UsageClass
			originKind = ev.OriginKind
			licenseStr = ev.License
			authScope = ev.AuthorizationScope
			publicRedist = ev.PublicRedistributionAllow
		} else {
			gov, gErr := h.assets.GetGovernance(c.Request.Context(), a.ID)
			if gErr != nil {
				if !errors.Is(gErr, asset.ErrNotFound) {
					c.JSON(http.StatusInternalServerError, gin.H{
						"status":         motionagent.RunStatusFailed,
						"applied":        false,
						"fallbackReason": "asset_governance_lookup_failed",
						"error":          fmt.Sprintf("op[%d]: governance lookup failed for %q: %v", i, aid, gErr),
						"llmCallsUsed":   0,
						"imageCallsUsed": 0,
					})
					return
				}
			} else if gov != nil {
				usageClass = gov.UsageClass
				originKind = gov.OriginKind
				licenseStr = gov.License
				if sc, ok, pub := asset.ClassifyImageLicense(gov.License); ok {
					authScope = sc
					publicRedist = pub
				}
			}
			if usageClass != asset.UsageProductionAsset {
				c.JSON(http.StatusForbidden, gin.H{
					"status":         motionagent.RunStatusFailed,
					"applied":        false,
					"fallbackReason": "asset_not_authorized_for_production",
					"error":          fmt.Sprintf("op[%d]: asset %q (usageClass=%q) is not authorized for production replace_asset", i, aid, usageClass),
					"llmCallsUsed":   0,
					"imageCallsUsed": 0,
				})
				return
			}
		}

		resolvedOps[i].ResolvedAsset = &motionpatch.ResolvedPatchAsset{
			AssetID:    a.ID,
			URL:        a.URL,
			MimeType:   a.MimeType,
			Width:      a.Width,
			Height:     a.Height,
			SHA256:     a.SHA256,
			HasAlpha:   a.HasAlpha,
			UsageClass: usageClass,
			OriginKind: originKind,
			Label:      a.FileName,
		}
		pendingNewAssetIDs = append(pendingNewAssetIDs, a.ID)

		// Upsert authoritative manifest entry for target objectId in nextManifest
		// (previous revision's AssetManifest remains completely immutable).
		newEntry := spec.MotionAssetManifestEntry{
			AssetID:                   a.ID,
			URL:                       a.URL,
			MimeType:                  a.MimeType,
			Width:                     a.Width,
			Height:                    a.Height,
			SHA256:                    a.SHA256,
			HasAlpha:                  a.HasAlpha,
			UsageClass:                usageClass,
			OriginKind:                originKind,
			License:                   licenseStr,
			AuthorizationScope:        authScope,
			PublicRedistributionAllow: publicRedist,
			AuthorizedForProduction:   true,
			ObjectID:                  strings.TrimSpace(resolvedOps[i].ObjectID),
			Label:                     a.FileName,
		}
		replaced := false
		for mi := range nextManifest {
			if nextManifest[mi].ObjectID == newEntry.ObjectID && nextManifest[mi].UsageClass == asset.UsageProductionAsset {
				if newEntry.SemanticRole == "" {
					newEntry.SemanticRole = nextManifest[mi].SemanticRole
				}
				nextManifest[mi] = newEntry
				replaced = true
				break
			}
		}
		if !replaced {
			nextManifest = append(nextManifest, newEntry)
		}
	}

	patchRes, patchErr := motionpatch.ApplyPatch(activeRev.HTML, currentSpec, motionpatch.MotionPatchRequest{
		BaseRevisionID:  body.BaseRevisionID,
		BaseHTMLSHA256:  body.BaseHTMLSHA256,
		BaseSpecSHA256:  currentSpecHash,
		Source:          source,
		TargetObjectIDs: body.TargetObjectIDs,
		Ops:             resolvedOps,
	})
	if patchErr != nil || !patchRes.Applied {
		reason := "patch_rejected"
		if patchRes != nil && patchRes.FallbackReason != "" {
			reason = patchRes.FallbackReason
		}
		errText := "local patch rejected"
		if patchErr != nil {
			errText = patchErr.Error()
		}
		writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusUnprocessableEntity, gin.H{
			"runId":                run.RunID,
			"status":               motionagent.RunStatusDegraded,
			"applied":              false,
			"fallbackReason":       reason,
			"error":                errText,
			"preservedRevisionId":  activeRev.RevisionID,
			"preservedHtmlSha256":  activeRev.HTMLSHA256,
			"preservedSpecSha256":  currentSpecHash,
			"fullRefineAvailable":  true,
			"autoFullRegenBlocked": true,
			"llmCallsUsed":         0,
			"imageCallsUsed":       0,
		})
		return
	}

	// Verify static AssetManifest integrity on patched HTML when manifest entries exist.
	var assetAudit *critic.AssetManifestAuditReport
	if len(nextManifest) > 0 {
		assetAudit = critic.AuditHTMLAssetManifest(patchRes.NewHTML, nextManifest)
		if !assetAudit.Passed {
			writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusUnprocessableEntity, gin.H{
				"runId":               run.RunID,
				"status":              motionagent.RunStatusDegraded,
				"applied":             false,
				"fallbackReason":      "patched_html_asset_manifest_violation",
				"error":               fmt.Sprintf("patched HTML violated server-authoritative AssetManifest (%d violation(s))", len(assetAudit.Violations)),
				"assetManifestAudit":  assetAudit,
				"preservedRevisionId": activeRev.RevisionID,
				"preservedHtmlSha256": activeRev.HTMLSHA256,
				"preservedSpecSha256": currentSpecHash,
				"llmCallsUsed":        0,
				"imageCallsUsed":      0,
			})
			return
		}
		if patchRes.NewSpec != nil {
			patchRes.NewSpec.AssetManifest = append([]spec.MotionAssetManifestEntry(nil), nextManifest...)
			if patchRes.NewSpec.AssetChoreography != nil {
				if chErrs, _ := spec.ValidateAssetChoreography(patchRes.NewSpec, nextManifest); len(chErrs) > 0 {
					patchRes.NewSpec.AssetChoreography = nil
					patchRes.Warnings = append(patchRes.Warnings, "assetChoreography invalidated after patch: "+strings.Join(chErrs, "; "))
				}
			}
			patchRes.NewSpecSHA256 = motionpatch.HashSpec(patchRes.NewSpec)
		}
	}

	// M4 / P1-17 Atomic multi-asset asset_refs transaction BEFORE switching ActiveRevisionID (fail-closed).
	// All new asset refs in this patch commit together or roll back together; historical refs for run.RunID remain intact.
	if h.assets != nil && len(pendingNewAssetIDs) > 0 {
		batchRefs := make([]asset.AssetRef, 0, len(pendingNewAssetIDs))
		seenAID := make(map[string]bool, len(pendingNewAssetIDs))
		for _, newAID := range pendingNewAssetIDs {
			if seenAID[newAID] {
				continue
			}
			seenAID[newAID] = true
			batchRefs = append(batchRefs, asset.AssetRef{
				AssetID:    newAID,
				RefType:    "motion_run",
				OwnerID:    run.RunID,
				UsageClass: asset.UsageProductionAsset,
			})
		}
		if refErr := h.assets.AddRefsBatch(c.Request.Context(), batchRefs); refErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"runId":               run.RunID,
				"status":              motionagent.RunStatusFailed,
				"applied":             false,
				"fallbackReason":      "asset_ref_commit_failed",
				"error":               "failed to atomically commit replacement asset references: " + refErr.Error(),
				"preservedRevisionId": activeRev.RevisionID,
				"preservedHtmlSha256": activeRev.HTMLSHA256,
				"preservedSpecSha256": currentSpecHash,
				"llmCallsUsed":        0,
				"imageCallsUsed":      0,
			})
			return
		}
	}

	// Commit new immutable candidate revision in pending_runtime_verification state.
	// SelectedRevisionID remains on the prior verified/accepted revision until /patch/verify!
	nextRevID := fmt.Sprintf("rev-%03d", len(run.Revisions))
	revSource := "user_edit"
	if source == "quality_loop_local" {
		revSource = "quality_loop_local"
	}
	newRev := motionagent.CandidateRevision{
		RevisionID:        nextRevID,
		ParentID:          activeRev.RevisionID,
		Round:             activeRev.Round,
		Source:            revSource,
		EditMode:          "local_patch",
		TargetObjectIDs:   patchRes.AffectedObjectIDs,
		PatchSummary:      fmt.Sprintf("%d op(s) on %v", patchRes.AppliedOps, patchRes.AffectedObjectIDs),
		HTML:              patchRes.NewHTML,
		HTMLSHA256:        patchRes.NewHTMLSHA256,
		Spec:              patchRes.NewSpec,
		SpecSHA256:        patchRes.NewSpecSHA256,
		AssetManifest:     nextManifest,
		Truncated:         false,
		Technical:         *patchRes.TechnicalReport,
		RenderStatus:      "not_rendered",
		RuntimeVerified:   false,
		VerificationState: "pending_runtime_verification",
		VerificationNote:  "static patch applied; awaiting real browser runtime verification",
		Eligible:          true,
	}
	run.Revisions = append(run.Revisions, newRev)
	run.ActiveRevisionID = nextRevID

	rep := run.BuildRunReportLocked()
	writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, gin.H{
		"runId":                       run.RunID,
		"status":                      motionagent.RunStatusSucceeded,
		"applied":                     true,
		"revisionId":                  nextRevID,
		"parentRevisionId":            activeRev.RevisionID,
		"source":                      revSource,
		"html":                        patchRes.NewHTML,
		"htmlSha256":                  patchRes.NewHTMLSHA256,
		"spec":                        patchRes.NewSpec,
		"specSha256":                  patchRes.NewSpecSHA256,
		"assetManifest":               nextManifest,
		"assetManifestAudit":          assetAudit,
		"appliedOps":                  patchRes.AppliedOps,
		"affectedObjectIds":           patchRes.AffectedObjectIDs,
		"nonTargetCheckPassed":        patchRes.NonTargetCheckPassed,
		"renderStatus":                newRev.RenderStatus,
		"runtimeVerified":             false,
		"verificationState":           newRev.VerificationState,
		"requiresRuntimeVerification": true,
		"activeRevisionId":            run.ActiveRevisionID,
		"selectedRevisionId":          run.SelectedRevisionID,
		"technicalReport":             patchRes.TechnicalReport,
		"objectBindingReport":         patchRes.BindingReport,
		"warnings":                    patchRes.Warnings,
		"llmCallsUsed":                0,
		"imageCallsUsed":              0,
		"runReport":                   rep,
	})
}

// VerifyMotionPatchRun completes the P0 production verification loop for a locally patched
// candidate revision using client-rendered sandbox probe evidence (zero server Chromium required).
//   - action="verify": validates hash binding, zero JS/blank errors, target runtime existence,
//     and non-target survival at the shared sampled timestamp; promotes on pass, rolls back on fail.
//   - action="accept_unverified": allowed ONLY for user_edit (explicitly forbidden for quality_loop_local)
//     so users can accept fast preview while preserving the prior revision for undo.
//   - action="reject": discards candidate and restores parent revision cleanly.
func (h *Handlers) VerifyMotionPatchRun(c *gin.Context) {
	runID := strings.TrimSpace(c.Param("runId"))
	run, err := h.qualityRuns.Get(runID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": motionagent.RunStatusFailed, "error": err.Error()})
		return
	}

	var body motionRunPatchVerifyReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "error": "invalid patch verification request body"})
		return
	}
	if strings.TrimSpace(body.RevisionID) == "" || strings.TrimSpace(body.HTMLSHA256) == "" || strings.TrimSpace(body.SpecSHA256) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "error": "revisionId, htmlSha256, and specSha256 are required"})
		return
	}

	run.Lock()
	defer run.Unlock()

	cand := run.FindRevision(strings.TrimSpace(body.RevisionID))
	if cand == nil {
		c.JSON(http.StatusNotFound, gin.H{"status": motionagent.RunStatusFailed, "error": "candidate revision not found"})
		return
	}
	action := strings.ToLower(strings.TrimSpace(body.Action))
	if action == "" {
		action = "verify"
	}

	// P0 State-Machine Guard: ONLY the current active pending_runtime_verification candidate
	// may transition (plus allowing explicit user accept_unverified after an initial instance
	// runtime_verification_failed so draft recovery remains available). Stale, duplicate,
	// already-verified, rejected, or rolled-back candidates are strictly rejected with 409 Conflict.
	allowAcceptAfterInitialFail := action == "accept_unverified" && cand.ParentID == "" && cand.VerificationState == "runtime_verification_failed"
	if cand.RevisionID != run.ActiveRevisionID || (cand.VerificationState != "pending_runtime_verification" && !allowAcceptAfterInitialFail) {
		c.JSON(http.StatusConflict, gin.H{
			"status":             motionagent.RunStatusFailed,
			"error":              fmt.Sprintf("revision %s is not the active pending_runtime_verification candidate (active=%s, state=%s)", cand.RevisionID, run.ActiveRevisionID, cand.VerificationState),
			"activeRevisionId":   run.ActiveRevisionID,
			"selectedRevisionId": run.SelectedRevisionID,
			"verificationState":  cand.VerificationState,
		})
		return
	}
	candSpecHash := cand.SpecSHA256
	if candSpecHash == "" {
		candSpecHash = motionpatch.HashSpec(cand.Spec)
	}
	if cand.HTMLSHA256 != body.HTMLSHA256 || candSpecHash != body.SpecSHA256 {
		c.JSON(http.StatusConflict, gin.H{
			"status":             motionagent.RunStatusFailed,
			"error":              "revision hash mismatch during verification",
			"expectedHtmlSha256": cand.HTMLSHA256,
			"expectedSpecSha256": candSpecHash,
		})
		return
	}

	restoreParent := func(finalState, reason string) (*motionagent.CandidateRevision, bool) {
		cand.RenderStatus = "render_failed"
		cand.RuntimeVerified = false
		cand.Eligible = false
		cand.VerificationNote = reason
		var restored *motionagent.CandidateRevision
		if parent := run.FindRevision(cand.ParentID); parent != nil {
			restored = parent
		} else if sel := run.SelectedRevision(); sel != nil && sel.RevisionID != cand.RevisionID {
			restored = sel
		}
		if restored != nil {
			cand.VerificationState = finalState
			run.RolledBack = true
			run.SelectedRevisionID = restored.RevisionID
			run.ActiveRevisionID = restored.RevisionID
			if restored.Spec != nil {
				run.Spec = restored.Spec
			}
			run.ObjectBindingReport = critic.AuditHTMLObjectBindings(restored.HTML, restored.Spec)
			run.SelectionReason = reason
			return restored, true
		}
		// Initial instance (no parent revision to roll back to): mark failed honestly while keeping draft inspectable.
		if finalState == "verification_failed_rolled_back" {
			cand.VerificationState = "runtime_verification_failed"
		} else {
			cand.VerificationState = finalState
		}
		run.RolledBack = false
		run.SelectionReason = reason
		return cand, false
	}

	buildRestoredPayload := func(restored *motionagent.CandidateRevision, rolledBack bool, reason string, failReasons []string) gin.H {
		rep := run.BuildRunReportLocked()
		payload := gin.H{
			"runId":                    run.RunID,
			"status":                   motionagent.RunStatusDegraded,
			"candidateRevisionId":      cand.RevisionID,
			"revisionId":               run.SelectedRevisionID,
			"verified":                 false,
			"runtimeVerified":          false,
			"technicalRuntimeVerified": false,
			"visualQualityVerified":    false,
			"verificationState":        cand.VerificationState,
			"verificationNote":         reason,
			"selectedRevisionId":       run.SelectedRevisionID,
			"activeRevisionId":         run.ActiveRevisionID,
			"rolledBack":               rolledBack,
			"reason":                   reason,
			"objectBindingReport":      run.ObjectBindingReport,
			"runReport":                rep,
		}
		if len(failReasons) > 0 {
			payload["reasons"] = failReasons
		}
		if restored != nil {
			rSpec := restored.Spec
			if rSpec == nil {
				rSpec = run.Spec
			}
			rSpecSHA := restored.SpecSHA256
			if rSpecSHA == "" {
				rSpecSHA = motionpatch.HashSpec(rSpec)
			}
			rManifest := make([]spec.MotionAssetManifestEntry, len(restored.AssetManifest))
			copy(rManifest, restored.AssetManifest)
			payload["revisionId"] = restored.RevisionID
			payload["html"] = restored.HTML
			payload["htmlSha256"] = restored.HTMLSHA256
			payload["spec"] = rSpec
			payload["specSha256"] = rSpecSHA
			payload["assetManifest"] = rManifest
		} else {
			payload["assetManifest"] = []spec.MotionAssetManifestEntry{}
		}
		return payload
	}

	switch action {
	case "reject":
		restored, rolledBack := restoreParent("user_rejected_rolled_back", "candidate patch rejected by user; rolled back to parent revision")
		c.JSON(http.StatusOK, buildRestoredPayload(restored, rolledBack, cand.VerificationNote, nil))
		return

	case "accept_unverified":
		// QualityLoop auto-repair MUST NEVER promote without runtime verification.
		if cand.Source == "quality_loop_local" || cand.Source == "quality_loop_full" {
			c.JSON(http.StatusForbidden, gin.H{
				"status": motionagent.RunStatusFailed,
				"error":  "quality_loop auto-repair candidate cannot be promoted without runtime verification",
			})
			return
		}
		cand.RuntimeVerified = false
		cand.VerificationState = "user_accepted_unverified"
		cand.VerificationNote = "user accepted fast preview without runtime probe verification; prior revision preserved for undo"
		run.SelectedRevisionID = cand.RevisionID
		run.ActiveRevisionID = cand.RevisionID
		if cand.Spec != nil {
			run.Spec = cand.Spec
		}
		run.ObjectBindingReport = critic.AuditHTMLObjectBindings(cand.HTML, cand.Spec)
		run.SelectionReason = cand.VerificationNote
		rep := run.BuildRunReportLocked()
		c.JSON(http.StatusOK, gin.H{
			"runId":                    run.RunID,
			"status":                   motionagent.RunStatusSucceeded,
			"revisionId":               cand.RevisionID,
			"verified":                 false,
			"runtimeVerified":          false,
			"technicalRuntimeVerified": false,
			"visualQualityVerified":    false,
			"verificationState":        cand.VerificationState,
			"verificationNote":         cand.VerificationNote,
			"selectedRevisionId":       run.SelectedRevisionID,
			"activeRevisionId":         run.ActiveRevisionID,
			"rolledBack":               false,
			"objectBindingReport":      run.ObjectBindingReport,
			"runReport":                rep,
		})
		return

	case "verify":
		var failReasons []string
		var conflictDetails []patchConflictDetail
		techFail := false
		visualSafetyFail := false
		if len(body.JSErrors) > 0 {
			techFail = true
			failReasons = append(failReasons, fmt.Sprintf("runtime JS errors detected (%d)", len(body.JSErrors)))
		}
		if body.BlankFrameCount > 0 {
			visualSafetyFail = true
			failReasons = append(failReasons, fmt.Sprintf("blank frames detected (%d)", body.BlankFrameCount))
		}
		beforeList := append([]critic.RuntimeProbeSnapshot(nil), body.BeforeProbes...)
		if len(beforeList) == 0 && body.BeforeProbe != nil {
			beforeList = append(beforeList, *body.BeforeProbe)
		}
		afterList := append([]critic.RuntimeProbeSnapshot(nil), body.AfterProbes...)
		if len(afterList) == 0 && body.AfterProbe != nil {
			afterList = append(afterList, *body.AfterProbe)
		}
		// P0-25 & P1-31: Unify runtime Three.js evidence across top-level body.ThreeStatus and
		// per-probe afterProbes[i].ThreeStatus (fail-closed: any probe failure/anomaly blocks promotion).
		// Require real runtime registration of ALL declared required three_object IDs in cand.Spec
		// (plus any patched three_object), and reject duplicate, aliased, detached, or non-Object3D registrations.
		var declaredThreeIDs []string
		var patchedThreeIDs []string
		if cand.Spec != nil {
			threeObjSet := make(map[string]bool)
			for _, sc := range cand.Spec.Scenes {
				for _, obj := range sc.Objects {
					if obj.RenderKind == "three_object" {
						if !threeObjSet[obj.ID] {
							threeObjSet[obj.ID] = true
							declaredThreeIDs = append(declaredThreeIDs, obj.ID)
						}
					}
				}
			}
			for _, tid := range cand.TargetObjectIDs {
				if threeObjSet[tid] {
					patchedThreeIDs = append(patchedThreeIDs, tid)
				}
			}
		}
		// Collect all ThreeStatus reports from top-level and afterProbes.
		var threeReports []*critic.RuntimeProbeThreeStatus
		if body.ThreeStatus != nil {
			threeReports = append(threeReports, body.ThreeStatus)
		}
		for i := range afterList {
			if afterList[i].ThreeStatus != nil {
				threeReports = append(threeReports, afterList[i].ThreeStatus)
			}
		}
		if len(declaredThreeIDs) > 0 || len(patchedThreeIDs) > 0 {
			if len(threeReports) == 0 {
				techFail = true
				failReasons = append(failReasons, "three_object runtime verification failed (missing_three_runtime_probe_status): real Object3D registration not confirmed")
			} else {
				for _, ts := range threeReports {
					if !ts.Available {
						techFail = true
						reason := ts.Reason
						if reason == "" {
							reason = "three_runtime_unavailable"
						}
						failReasons = append(failReasons, fmt.Sprintf("three_object runtime verification failed (%s): %s", reason, ts.Error))
					}
					if len(ts.DuplicatePartIDs) > 0 {
						techFail = true
						failReasons = append(failReasons, fmt.Sprintf("duplicate Three.js Object3D registrations rejected: %v", ts.DuplicatePartIDs))
					}
					if len(ts.AliasPartIDs) > 0 {
						techFail = true
						failReasons = append(failReasons, fmt.Sprintf("aliased Three.js Object3D registrations rejected (distinct IDs sharing one Object3D): %v", ts.AliasPartIDs))
					}
					if len(ts.DetachedPartIDs) > 0 {
						techFail = true
						failReasons = append(failReasons, fmt.Sprintf("detached Three.js Object3D registrations rejected (not attached to active Scene): %v", ts.DetachedPartIDs))
					}
					if len(ts.InvalidPartRegistrations) > 0 {
						techFail = true
						failReasons = append(failReasons, fmt.Sprintf("invalid Three.js Object3D registrations rejected: %+v", ts.InvalidPartRegistrations))
					}
					regSet := make(map[string]bool, len(ts.PartIDs))
					for _, pid := range ts.PartIDs {
						regSet[strings.TrimSpace(pid)] = true
					}
					for _, reqID := range declaredThreeIDs {
						if !regSet[reqID] {
							techFail = true
							failReasons = append(failReasons, fmt.Sprintf("required three_object %q was NOT registered as a real Scene-attached Object3D in Runtime (registered=%v)", reqID, ts.PartIDs))
						}
					}
				}
			}
		}
		if len(afterList) == 0 {
			failReasons = append(failReasons, "missing afterProbe/afterProbes snapshot for runtime verification")
		}
		if cand.Source == "quality_loop_local" && len(beforeList) == 0 {
			failReasons = append(failReasons, "quality_loop_local verification requires beforeProbes at shared multi-timestamp anchors")
		}
		if len(beforeList) > 0 && len(afterList) > 0 && len(beforeList) != len(afterList) {
			failReasons = append(failReasons, fmt.Sprintf("beforeProbes count (%d) does not match afterProbes count (%d)", len(beforeList), len(afterList)))
		}

		maxDur := float64(run.DurationSec)
		if maxDur <= 0 {
			maxDur = 8.0
		}
		var distinctTimes []float64
		addDistinctTime := func(t float64) {
			for _, existing := range distinctTimes {
				if math.Abs(existing-t) < 0.15 {
					return
				}
			}
			distinctTimes = append(distinctTimes, t)
		}
		for idx, ap := range afterList {
			if ap.TimeSec < 0 || ap.TimeSec > maxDur+0.25 {
				failReasons = append(failReasons, fmt.Sprintf("afterProbe[%d] timestamp %.2fs out of bounds [0, %.2f]", idx, ap.TimeSec, maxDur))
			} else {
				addDistinctTime(ap.TimeSec)
			}
		}
		for idx, bp := range beforeList {
			if bp.TimeSec < 0 || bp.TimeSec > maxDur+0.25 {
				failReasons = append(failReasons, fmt.Sprintf("beforeProbe[%d] timestamp %.2fs out of bounds [0, %.2f]", idx, bp.TimeSec, maxDur))
			}
		}
		if cand.Source == "quality_loop_local" {
			minDistinct := 3
			if maxDur < 2.0 {
				minDistinct = 2
			}
			if len(distinctTimes) < minDistinct {
				failReasons = append(failReasons, fmt.Sprintf("quality_loop_local requires at least %d distinct valid timestamps across piece lifecycle, got %d", minDistinct, len(distinctTimes)))
			}
		}

		targetSet := make(map[string]bool, len(cand.TargetObjectIDs))
		for _, tid := range cand.TargetObjectIDs {
			targetSet[tid] = true
		}
		targetSeenEver := make(map[string]bool, len(cand.TargetObjectIDs))
		targetEffectObserved := make(map[string]bool, len(cand.TargetObjectIDs))

		for idx, ap := range afterList {
			assess := critic.ValidateAndClassifyRuntimeProbe(ap, ap.RequestID, body.ExpectedSession)
			if !assess.Valid {
				failReasons = append(failReasons, fmt.Sprintf("invalid afterProbe[%d] (t=%.2fs): %s", idx, ap.TimeSec, assess.RejectionReason))
				continue
			}
			if assess.HasHardFailure {
				failReasons = append(failReasons, fmt.Sprintf("confirmed technical anomaly in afterProbe[%d] (t=%.2fs)", idx, ap.TimeSec))
			}
			afterMap := make(map[string]critic.RuntimeProbeObject, len(ap.Objects))
			for _, o := range ap.Objects {
				afterMap[o.ObjectID] = o
				if targetSet[o.ObjectID] {
					targetSeenEver[o.ObjectID] = true
				}
			}
			if idx < len(beforeList) {
				bp := beforeList[idx]
				beforeAssess := critic.ValidateAndClassifyRuntimeProbe(bp, bp.RequestID, body.ExpectedSession)
				if !beforeAssess.Valid {
					failReasons = append(failReasons, fmt.Sprintf("invalid beforeProbe[%d] (t=%.2fs): %s", idx, bp.TimeSec, beforeAssess.RejectionReason))
					continue
				}
				if math.Abs(bp.TimeSec-ap.TimeSec) > 0.25 {
					failReasons = append(failReasons, fmt.Sprintf("probe[%d] timestamp mismatch: before=%.2fs vs after=%.2fs", idx, bp.TimeSec, ap.TimeSec))
				}
				beforeMap := make(map[string]critic.RuntimeProbeObject, len(bp.Objects))
				for _, bo := range bp.Objects {
					beforeMap[bo.ObjectID] = bo
				}
				for tid := range targetSet {
					bo, bOk := beforeMap[tid]
					ao, aOk := afterMap[tid]
					if bOk != aOk {
						targetEffectObserved[tid] = true
					} else if bOk && aOk {
						if bo.Text != ao.Text ||
							bo.Visible != ao.Visible ||
							bo.ExistsAtRuntime != ao.ExistsAtRuntime ||
							math.Abs(bo.EffectiveOpacity-ao.EffectiveOpacity) > 0.02 ||
							math.Abs(bo.BBox.X-ao.BBox.X) > 0.005 ||
							math.Abs(bo.BBox.Y-ao.BBox.Y) > 0.005 ||
							math.Abs(bo.BBox.Width-ao.BBox.Width) > 0.005 ||
							math.Abs(bo.BBox.Height-ao.BBox.Height) > 0.005 {
							targetEffectObserved[tid] = true
						}
					}
				}
				for _, bo := range bp.Objects {
					if targetSet[bo.ObjectID] || targetSet[bo.ParentObjectID] {
						continue
					}
					ao, ok := afterMap[bo.ObjectID]
					if !ok {
						visualSafetyFail = true
						failReasons = append(failReasons, fmt.Sprintf("non-target object %q disappeared at t=%.2fs after patch", bo.ObjectID, ap.TimeSec))
						continue
					}
					if bo.Visible && !ao.Visible {
						visualSafetyFail = true
						failReasons = append(failReasons, fmt.Sprintf("non-target object %q became invisible at t=%.2fs after patch", bo.ObjectID, ap.TimeSec))
					}
					if math.Abs(ao.BBox.X-bo.BBox.X) > 0.25 || math.Abs(ao.BBox.Y-bo.BBox.Y) > 0.25 {
						visualSafetyFail = true
						failReasons = append(failReasons, fmt.Sprintf("non-target object %q shifted unexpectedly at t=%.2fs (dx=%.2f, dy=%.2f)", bo.ObjectID, ap.TimeSec, ao.BBox.X-bo.BBox.X, ao.BBox.Y-bo.BBox.Y))
					}
				}

				// P0: Target text overflow / ancestor clipping / viewport clipping & NEW harmful target-vs-non-target collision guard!
				for tid := range targetSet {
					ao, aOk := afterMap[tid]
					if !aOk || !ao.Visible || ao.EffectiveOpacity <= 0.05 {
						continue
					}
					bo, bOk := beforeMap[tid]
					beforeHOverflow := 0
					beforeVOverflow := 0
					if bOk && bo.ClientWidth > 0 && bo.ScrollWidth > bo.ClientWidth {
						beforeHOverflow = bo.ScrollWidth - bo.ClientWidth
					}
					if bOk && bo.ClientHeight > 0 && bo.ScrollHeight > bo.ClientHeight {
						beforeVOverflow = bo.ScrollHeight - bo.ClientHeight
					}
					afterHOverflow := 0
					afterVOverflow := 0
					if ao.ClientWidth > 0 && ao.ScrollWidth > ao.ClientWidth {
						afterHOverflow = ao.ScrollWidth - ao.ClientWidth
					}
					if ao.ClientHeight > 0 && ao.ScrollHeight > ao.ClientHeight {
						afterVOverflow = ao.ScrollHeight - ao.ClientHeight
					}
					newHOverflow := afterHOverflow > 4 && afterHOverflow > beforeHOverflow+4
					newVOverflow := afterVOverflow > 6 && afterVOverflow > beforeVOverflow+6
					newFlagClip := ao.TextOverflowClipped && (!bOk || !bo.TextOverflowClipped)
					if newHOverflow || newVOverflow || newFlagClip {
						visualSafetyFail = true
						d := fmt.Sprintf("target object %q text overflows or is clipped at t=%.2fs (scroll=%dx%d > client=%dx%d)", tid, ap.TimeSec, ao.ScrollWidth, ao.ScrollHeight, ao.ClientWidth, ao.ClientHeight)
						failReasons = append(failReasons, d)
						conflictDetails = append(conflictDetails, patchConflictDetail{Kind: "text_overflow_clip", ObjectID: tid, TimeSec: ap.TimeSec, Detail: d})
					}
					if ao.AncestorClipped && (!bOk || !bo.AncestorClipped) {
						visualSafetyFail = true
						d := fmt.Sprintf("target object %q is clipped by an overflow:hidden ancestor at t=%.2fs", tid, ap.TimeSec)
						failReasons = append(failReasons, d)
						conflictDetails = append(conflictDetails, patchConflictDetail{Kind: "ancestor_clip", ObjectID: tid, TimeSec: ap.TimeSec, Detail: d})
					}
					if ao.Clipped && (!bOk || !bo.Clipped) {
						visualSafetyFail = true
						d := fmt.Sprintf("target object %q clipped outside viewport (%s) at t=%.2fs", tid, strings.Join(ao.ClippedEdges, ","), ap.TimeSec)
						failReasons = append(failReasons, d)
						conflictDetails = append(conflictDetails, patchConflictDetail{Kind: "viewport_clip", ObjectID: tid, TimeSec: ap.TimeSec, Detail: d})
					}

					// Check NEW harmful collision against every visible non-decorative non-target object.
					// Preserves pre-existing legitimate overlap/transitions (beforeOv > 0.02), parent-child pairs, and background/decorative layers!
					if !isDecorativeOrBackgroundObj(ao) {
						for _, nt := range ap.Objects {
							if nt.ObjectID == tid || targetSet[nt.ObjectID] || !nt.Visible || nt.EffectiveOpacity <= 0.05 {
								continue
							}
							if nt.ParentObjectID == tid || ao.ParentObjectID == nt.ObjectID {
								continue
							}
							if ao.SceneID != "" && nt.SceneID != "" && ao.SceneID != nt.SceneID {
								continue
							}
							if isDecorativeOrBackgroundObj(nt) {
								continue
							}
							afterOv := patchBBoxOverlapRatio(ao.BBox, nt.BBox)
							if afterOv <= 0.04 {
								continue
							}
							beforeOv := 0.0
							if bOk && bo.Visible {
								if bnt, okNT := beforeMap[nt.ObjectID]; okNT && bnt.Visible {
									beforeOv = patchBBoxOverlapRatio(bo.BBox, bnt.BBox)
								}
							}
							if harmful, kind := evaluatePatchCollisionChange(beforeOv, afterOv); harmful {
								visualSafetyFail = true
								d := fmt.Sprintf("%s between target %q and non-target %q at t=%.2fs (overlap %.0f%% -> %.0f%%)", kind, tid, nt.ObjectID, ap.TimeSec, beforeOv*100, afterOv*100)
								failReasons = append(failReasons, d)
								conflictDetails = append(conflictDetails, patchConflictDetail{
									Kind: kind, ObjectID: tid, ConflictObjectID: nt.ObjectID, TimeSec: ap.TimeSec, Detail: d,
								})
							}
						}
						// Also check NEW or WORSENED harmful collision against unregistered visible sibling text landmarks (e.g. #s01-kicker, #s01-subnote).
						beforeLandmarks := make(map[string]critic.RuntimeProbeLandmark, len(bp.UnregisteredLandmarks))
						for _, blm := range bp.UnregisteredLandmarks {
							beforeLandmarks[blm.ID] = blm
						}
						for _, alm := range ap.UnregisteredLandmarks {
							if !alm.Visible || alm.EffectiveOpacity <= 0.05 {
								continue
							}
							if ao.SceneID != "" && alm.SceneID != "" && ao.SceneID != alm.SceneID {
								continue
							}
							afterOv := patchBBoxOverlapRatio(ao.BBox, alm.BBox)
							if afterOv <= 0.04 {
								continue
							}
							beforeOv := 0.0
							if bOk && bo.Visible {
								if blm, okLM := beforeLandmarks[alm.ID]; okLM && blm.Visible {
									beforeOv = patchBBoxOverlapRatio(bo.BBox, blm.BBox)
								}
							}
							if harmful, kind := evaluatePatchCollisionChange(beforeOv, afterOv); harmful {
								visualSafetyFail = true
								lmLabel := alm.ID
								if alm.Text != "" {
									lmLabel = fmt.Sprintf("%s (%s)", alm.ID, alm.Text)
								}
								d := fmt.Sprintf("%s between target %q and sibling landmark %q at t=%.2fs (overlap %.0f%% -> %.0f%%)", kind, tid, lmLabel, ap.TimeSec, beforeOv*100, afterOv*100)
								failReasons = append(failReasons, d)
								conflictDetails = append(conflictDetails, patchConflictDetail{
									Kind: kind, ObjectID: tid, ConflictObjectID: lmLabel, TimeSec: ap.TimeSec, Detail: d,
								})
							}
						}
					}
				}
			}
		}
		if len(afterList) > 0 {
			for tid := range targetSet {
				if !targetSeenEver[tid] {
					failReasons = append(failReasons, fmt.Sprintf("target object %q missing across all %d runtime afterProbe(s)", tid, len(afterList)))
				} else if cand.Source == "quality_loop_local" && len(beforeList) > 0 && !targetEffectObserved[tid] {
					failReasons = append(failReasons, fmt.Sprintf("target object %q modification had no observable runtime effect across %d paired probe(s)", tid, len(beforeList)))
				}
			}
		}

		// P1-01: Strict runtime verification gate for deterministic template instances (rev-000).
		// Prevents empty probes, empty objects[], decorative-only placeholders, missing session binding,
		// unmeaningful timestamps, or missing required MotionSpec objects from entering runtime_verified.
		if cand.EditMode == "template_instantiate" || cand.Source == "template_t2" {
			expSess := strings.TrimSpace(body.ExpectedSession)
			if expSess == "" {
				techFail = true
				failReasons = append(failReasons, "template runtime verification requires non-empty expectedSession")
			}
			hasMeaningfulTime := false
			for idx, ap := range afterList {
				if strings.TrimSpace(ap.RequestID) == "" {
					techFail = true
					failReasons = append(failReasons, fmt.Sprintf("template afterProbe[%d] missing requestId", idx))
				}
				if expSess != "" && strings.TrimSpace(ap.RunSessionID) != expSess {
					techFail = true
					failReasons = append(failReasons, fmt.Sprintf("template afterProbe[%d] runSessionId %q does not match expectedSession %q", idx, ap.RunSessionID, expSess))
				}
				if ap.ViewportWidth <= 0 || ap.ViewportHeight <= 0 {
					techFail = true
					failReasons = append(failReasons, fmt.Sprintf("template afterProbe[%d] has invalid viewport %dx%d", idx, ap.ViewportWidth, ap.ViewportHeight))
				}
				if len(ap.Objects) == 0 {
					techFail = true
					failReasons = append(failReasons, fmt.Sprintf("template afterProbe[%d] returned empty objects array", idx))
				}
				if maxDur < 2.0 || ap.TimeSec >= 0.5 || len(distinctTimes) >= 2 {
					hasMeaningfulTime = true
				}
			}
			if len(afterList) > 0 && !hasMeaningfulTime {
				techFail = true
				failReasons = append(failReasons, "template runtime verification probes did not sample a meaningful animation timestamp (>= 0.5s or multiple distinct timestamps)")
			}

			if cand.Spec != nil && len(afterList) > 0 {
				declaredAll := make(map[string]bool)
				declaredRequired := make(map[string]bool)
				type sceneWindow struct {
					start float64
					end   float64
				}
				requiredWindows := make(map[string][]sceneWindow)
				for _, sc := range cand.Spec.Scenes {
					for _, obj := range sc.Objects {
						oid := strings.TrimSpace(obj.ID)
						if oid == "" {
							continue
						}
						declaredAll[oid] = true
						roleL := strings.ToLower(strings.TrimSpace(obj.Role))
						rkL := strings.ToLower(strings.TrimSpace(obj.RenderKind))
						if rkL == "canvas-custom" || roleL == "background" || roleL == "decoration" || roleL == "overlay" || roleL == "watermark" {
							continue
						}
						declaredRequired[oid] = true
						requiredWindows[oid] = append(requiredWindows[oid], sceneWindow{start: sc.Start, end: sc.End})
					}
				}

				seenRequired := make(map[string]bool)
				visibleRequired := make(map[string]bool)
				matchedAnyDeclared := false
				for _, ap := range afterList {
					probeByID := make(map[string]critic.RuntimeProbeObject, len(ap.Objects))
					for _, o := range ap.Objects {
						probeByID[o.ObjectID] = o
						if declaredAll[o.ObjectID] {
							matchedAnyDeclared = true
						}
						oRoleL := strings.ToLower(strings.TrimSpace(o.Role))
						isObjDecor := o.IsDecorativeLayer || oRoleL == "background" || oRoleL == "decoration" || oRoleL == "overlay" || oRoleL == "watermark"
						if declaredRequired[o.ObjectID] && o.ExistsAtRuntime && !isObjDecor {
							seenRequired[o.ObjectID] = true
							if o.Visible && !o.HiddenByAncestor && o.EffectiveOpacity > 0.05 {
								visibleRequired[o.ObjectID] = true
							}
						}
					}
					// Lifecycle-aware check: for required objects whose scene window is strictly active at ap.TimeSec,
					// verify they exist at runtime in that probe (never requiring pre-entry/post-exit objects to be visible).
					for reqID, wins := range requiredWindows {
						inActiveWindow := false
						for _, w := range wins {
							if w.end-w.start >= 0.4 && ap.TimeSec >= w.start+0.15 && ap.TimeSec <= w.end-0.15 {
								inActiveWindow = true
								break
							}
						}
						if inActiveWindow {
							o, ok := probeByID[reqID]
							if !ok || !o.ExistsAtRuntime {
								techFail = true
								failReasons = append(failReasons, fmt.Sprintf("required template object %q missing from runtime probe during active scene window at t=%.2fs", reqID, ap.TimeSec))
							}
						}
					}
				}

				if len(declaredAll) > 0 && !matchedAnyDeclared {
					techFail = true
					failReasons = append(failReasons, "runtime probe objects do not match any declared object in template MotionSpec")
				}
				if len(declaredRequired) > 0 {
					if len(seenRequired) == 0 {
						techFail = true
						failReasons = append(failReasons, "template runtime verification found zero required non-decorative declared objects (decorative placeholders cannot substitute)")
					} else {
						minRequired := len(declaredRequired)
						if minRequired > 2 {
							minRequired = (len(declaredRequired) + 1) / 2
						}
						if len(seenRequired) < minRequired {
							techFail = true
							failReasons = append(failReasons, fmt.Sprintf("template runtime verification covered only %d/%d required declared objects (minimum %d)", len(seenRequired), len(declaredRequired), minRequired))
						}
					}
					if len(visibleRequired) == 0 {
						visualSafetyFail = true
						failReasons = append(failReasons, "template runtime verification observed zero visible required non-decorative objects across sampled timestamps")
					}
				}
			}
		}

		if len(failReasons) > 0 {
			reason := "runtime verification failed (" + strings.Join(failReasons, "; ") + ")"
			restored, rolledBack := restoreParent("verification_failed_rolled_back", reason)
			if rolledBack {
				reason += "; rolled back to parent revision"
				cand.VerificationNote = reason
			}
			payload := buildRestoredPayload(restored, rolledBack, reason, failReasons)
			payload["technicalExecutionPassed"] = !techFail
			payload["visualSafetyPassed"] = !visualSafetyFail
			payload["visualEffectObserved"] = "not_evaluated"
			if len(conflictDetails) > 0 {
				payload["conflictDetails"] = conflictDetails
			}
			c.JSON(http.StatusOK, payload)
			return
		}

		// P1: Evaluate real visual effect observability (separate from technicalExecutionPassed & visualSafetyPassed).
		allDecorative := len(targetSet) > 0 && len(afterList) > 0
		for _, ap := range afterList {
			for _, o := range ap.Objects {
				if targetSet[o.ObjectID] && !isDecorativeOrBackgroundObj(o) {
					allDecorative = false
				}
			}
		}
		visualEffectObserved := "not_evaluated"
		visualEffectNote := "no rendered before/after frame pair supplied; visual effect observability not evaluated"
		var frameMaxDiff, frameMeanDiff float64
		if len(body.BeforeFrames) > 0 && len(body.BeforeFrames) == len(body.AfterFrames) {
			compared := 0
			for i := range body.BeforeFrames {
				mDiff, xDiff, ok := critic.CompareFrameVisualDiff(body.BeforeFrames[i], body.AfterFrames[i])
				if ok {
					compared++
					if mDiff > frameMeanDiff {
						frameMeanDiff = mDiff
					}
					if xDiff > frameMaxDiff {
						frameMaxDiff = xDiff
					}
				}
			}
			if compared > 0 {
				if (allDecorative && frameMeanDiff < 3.0 && frameMaxDiff < 15.0) || (!allDecorative && frameMaxDiff < 3.0 && frameMeanDiff < 0.4) {
					visualEffectObserved = "weak_or_imperceptible"
					visualEffectNote = fmt.Sprintf("DOM attribute updated, but rendered frames show weak or imperceptible visual difference (maxCellDiff=%.2f, meanDiff=%.2f, decorativeLayer=%v; underlying stage background remains unchanged)", frameMaxDiff, frameMeanDiff, allDecorative)
				} else {
					visualEffectObserved = "effective"
					visualEffectNote = fmt.Sprintf("observable visual change confirmed across %d rendered frame pair(s) (maxCellDiff=%.2f, meanDiff=%.2f)", compared, frameMaxDiff, frameMeanDiff)
				}
			}
		} else if allDecorative {
			visualEffectObserved = "not_evaluated"
			visualEffectNote = "no rendered before/after frame pair supplied (pixel visual effect not_evaluated; target is a decorative/background overlay whose visual impact may be weak)"
		}

		// Technical runtime verification succeeded at sampled timestamp(s)!
		cand.RenderStatus = "succeeded"
		cand.RuntimeVerified = true
		visualVerified := cand.Critique != nil && cand.Critique.Passed
		if cand.Source == "quality_loop_local" {
			if visualVerified {
				cand.VerificationState = "promoted_auto_repair"
				cand.VerificationNote = "runtime and visual re-critique both verified; QualityLoop local patch promoted"
				run.SelectedRevisionID = cand.RevisionID
				run.ActiveRevisionID = cand.RevisionID
			} else {
				// Separate technical runtime verification from visual quality verification:
				// heuristic local patch is NOT promoted until visual re-critique confirms improvement!
				cand.VerificationState = "runtime_verified_pending_visual"
				cand.VerificationNote = "technical runtime probe passed at sampled timestamp; awaiting visual re-critique to confirm defect resolution before promotion"
				run.ActiveRevisionID = cand.RevisionID
			}
		} else {
			cand.VerificationState = "runtime_verified"
			cand.VerificationNote = "runtime verified at sampled timestamp(s); user local patch promoted (finite sampling does not prove un-sampled timestamps)"
			run.SelectedRevisionID = cand.RevisionID
			run.ActiveRevisionID = cand.RevisionID
		}
		if run.SelectedRevisionID == cand.RevisionID && cand.Spec != nil {
			run.Spec = cand.Spec
		}
		run.ObjectBindingReport = critic.AuditHTMLObjectBindings(cand.HTML, cand.Spec)
		run.SelectionReason = cand.VerificationNote

		verScope := "single_timestamp_user_edit"
		if cand.Source == "quality_loop_local" {
			verScope = "multi_timestamp_auto_repair"
		} else if len(distinctTimes) >= 2 {
			verScope = "multi_timestamp_user_edit"
		}
		rep := run.BuildRunReportLocked()
		blankFrameEvalStatus := "evaluated"
		if len(body.AfterFrames) == 0 && body.BlankFrameCount == 0 {
			blankFrameEvalStatus = "not_evaluated_in_probe_only_mode"
		}
		c.JSON(http.StatusOK, gin.H{
			"runId":                      run.RunID,
			"status":                     motionagent.RunStatusSucceeded,
			"revisionId":                 cand.RevisionID,
			"verified":                   true,
			"runtimeVerified":            true,
			"technicalRuntimeVerified":   true,
			"technicalExecutionPassed":   true,
			"visualSafetyPassed":         true,
			"visualEffectObserved":       visualEffectObserved,
			"visualEffectNote":           visualEffectNote,
			"visualQualityVerified":      visualVerified,
			"verificationState":          cand.VerificationState,
			"verificationNote":           cand.VerificationNote,
			"verificationScope":          verScope,
			"distinctTimestampsVerified": len(distinctTimes),
			"selectedRevisionId":         run.SelectedRevisionID,
			"activeRevisionId":           run.ActiveRevisionID,
			"rolledBack":                 false,
			"objectBindingReport":        run.ObjectBindingReport,
			"samplingScopeNote":          "finite keyframe probe verifies sampled timestamp(s) only; advisory evidence combined with server static checks",
			"runtimeEvidenceBoundary": gin.H{
				"objectSamplingVerified":      true,
				"fullVisualQualityChecked":    false,
				"blankFrameCheckStatus":       blankFrameEvalStatus,
				"unsampledTimestampsVerified": false,
				"artisticQualityStatus":       "not_evaluated",
				"commercialUsabilityStatus":   "not_evaluated",
			},
			"runReport": rep,
		})
		return

	default:
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "error": "unsupported verification action"})
	}
}

// RollbackMotionRun restores an earlier immutable revision (undo or explicit revision selection)
// on the authoritative QualityRun without losing history.
// Safe recovery is intentionally NOT blocked by CANVLOOM_MOTION_DISABLE_LOCAL_PATCH.
func (h *Handlers) RollbackMotionRun(c *gin.Context) {
	runID := strings.TrimSpace(c.Param("runId"))
	run, err := h.qualityRuns.Get(runID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": motionagent.RunStatusFailed, "error": err.Error()})
		return
	}

	var body motionRunRollbackReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "error": "invalid rollback request body"})
		return
	}

	run.Lock()
	defer run.Unlock()

	action := strings.ToLower(strings.TrimSpace(body.Action))
	if action == "" {
		action = "undo"
	}

	isSelectableForRollback := func(rev *motionagent.CandidateRevision) bool {
		if rev == nil || !rev.Eligible {
			return false
		}
		switch rev.VerificationState {
		case "verification_failed_rolled_back", "user_rejected_rolled_back", "runtime_verification_failed", "runtime_verified_pending_visual":
			return false
		case "pending_runtime_verification":
			// Allow safely rolling back to the initial deterministic template baseline draft (rev-000)
			// while preserving its truthful runtimeVerified=false / pending_runtime_verification state.
			if rev.ParentID == "" && rev.EditMode == "template_instantiate" && rev.Technical.Passed && rev.RenderStatus != "render_failed" {
				return true
			}
			return false
		}
		if rev.Source == "quality_loop_local" || rev.Source == "quality_loop_full" {
			return rev.RuntimeVerified && (rev.VerificationState == "promoted_auto_repair" || (rev.Critique != nil && rev.Critique.Passed))
		}
		return true
	}

	var target *motionagent.CandidateRevision
	switch action {
	case "select_revision":
		target = run.FindRevision(strings.TrimSpace(body.TargetRevisionID))
	case "undo":
		cur := run.SelectedRevision()
		visited := make(map[string]bool)
		for cur != nil && cur.ParentID != "" && !visited[cur.RevisionID] {
			visited[cur.RevisionID] = true
			p := run.FindRevision(cur.ParentID)
			if isSelectableForRollback(p) {
				target = p
				break
			}
			cur = p
		}
		if target == nil && len(run.Revisions) >= 2 {
			for i := len(run.Revisions) - 2; i >= 0; i-- {
				if isSelectableForRollback(&run.Revisions[i]) && run.Revisions[i].RevisionID != run.SelectedRevisionID {
					target = &run.Revisions[i]
					break
				}
			}
		}
	default:
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "error": "unsupported rollback action"})
		return
	}

	if !isSelectableForRollback(target) {
		c.JSON(http.StatusConflict, gin.H{
			"status": motionagent.RunStatusFailed,
			"error":  "target revision is not verified/eligible for selection or rollback",
		})
		return
	}

	restoredSpec := target.Spec
	if restoredSpec == nil {
		restoredSpec = run.Spec
	}
	restoredSpecHash := target.SpecSHA256
	if restoredSpecHash == "" {
		restoredSpecHash = motionpatch.HashSpec(restoredSpec)
	}
	run.SelectedRevisionID = target.RevisionID
	run.ActiveRevisionID = target.RevisionID
	run.Spec = restoredSpec
	run.ObjectBindingReport = critic.AuditHTMLObjectBindings(target.HTML, restoredSpec)
	run.SelectionReason = fmt.Sprintf("user rolled back to immutable revision %s", target.RevisionID)

	restoredManifest := make([]spec.MotionAssetManifestEntry, len(target.AssetManifest))
	copy(restoredManifest, target.AssetManifest)
	rep := run.BuildRunReportLocked()
	c.JSON(http.StatusOK, gin.H{
		"runId":               run.RunID,
		"status":              motionagent.RunStatusSucceeded,
		"revisionId":          target.RevisionID,
		"selectedRevisionId":  run.SelectedRevisionID,
		"activeRevisionId":    run.ActiveRevisionID,
		"html":                target.HTML,
		"htmlSha256":          target.HTMLSHA256,
		"spec":                restoredSpec,
		"specSha256":          restoredSpecHash,
		"assetManifest":       restoredManifest,
		"objectBindingReport": run.ObjectBindingReport,
		"runReport":           rep,
	})
}

func patchBBoxOverlapRatio(a, b critic.ProbeBBox) float64 {
	if a.Width <= 0 || a.Height <= 0 || b.Width <= 0 || b.Height <= 0 {
		return 0
	}
	x1 := math.Max(a.X, b.X)
	y1 := math.Max(a.Y, b.Y)
	x2 := math.Min(a.X+a.Width, b.X+b.Width)
	y2 := math.Min(a.Y+a.Height, b.Y+b.Height)
	if x2 <= x1 || y2 <= y1 {
		return 0
	}
	inter := (x2 - x1) * (y2 - y1)
	minArea := math.Min(a.Width*a.Height, b.Width*b.Height)
	if minArea <= 0 {
		return 0
	}
	return inter / minArea
}

func isDecorativeOrBackgroundObj(o critic.RuntimeProbeObject) bool {
	if o.IsDecorativeLayer || strings.EqualFold(strings.TrimSpace(o.Role), "background") {
		return true
	}
	if o.BBox.Width*o.BBox.Height >= 0.70 && strings.TrimSpace(o.Text) == "" {
		return true
	}
	return false
}

// evaluatePatchCollisionChange classifies whether an edit introduced a new harmful collision
// or severely worsened a previously minor overlap, while tolerating pre-existing legitimate
// layered overlaps and small incremental shifts.
func evaluatePatchCollisionChange(beforeOv, afterOv float64) (bool, string) {
	if beforeOv <= 0.02 && afterOv >= 0.05 {
		return true, "new_harmful_collision"
	}
	// Pre-existing minor overlap (2%..20%) severely worsened to >=25% with >=15% jump
	if beforeOv > 0.02 && beforeOv <= 0.20 && afterOv >= 0.25 && (afterOv-beforeOv) >= 0.15 {
		return true, "worsened_collision"
	}
	return false, ""
}
