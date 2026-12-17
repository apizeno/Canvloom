package api

import (
	"fmt"
	"math"
	"net/http"
	"strings"

	motionagent "github.com/apizeno/Canvloom/internal/motion/agent"
	"github.com/apizeno/Canvloom/internal/motion/critic"
	motionpatch "github.com/apizeno/Canvloom/internal/motion/patch"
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
	RevisionID      string                        `json:"revisionId"`
	HTMLSHA256      string                        `json:"htmlSha256"`
	SpecSHA256      string                        `json:"specSha256"`
	Action          string                        `json:"action,omitempty"` // verify | accept_unverified | reject
	ExpectedSession string                        `json:"runSessionId,omitempty"`
	JSErrors        []string                      `json:"jsErrors,omitempty"`
	BlankFrameCount int                           `json:"blankFrameCount,omitempty"`
	BeforeProbe     *critic.RuntimeProbeSnapshot  `json:"beforeProbe,omitempty"`
	AfterProbe      *critic.RuntimeProbeSnapshot  `json:"afterProbe,omitempty"`
	BeforeProbes    []critic.RuntimeProbeSnapshot `json:"beforeProbes,omitempty"`
	AfterProbes     []critic.RuntimeProbeSnapshot `json:"afterProbes,omitempty"`
	IdempotencyKey  string                        `json:"idempotencyKey,omitempty"`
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

	patchRes, patchErr := motionpatch.ApplyPatch(activeRev.HTML, currentSpec, motionpatch.MotionPatchRequest{
		BaseRevisionID:  body.BaseRevisionID,
		BaseHTMLSHA256:  body.BaseHTMLSHA256,
		BaseSpecSHA256:  currentSpecHash,
		Source:          source,
		TargetObjectIDs: body.TargetObjectIDs,
		Ops:             body.Ops,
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
		})
		return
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
	// P0 State-Machine Guard: ONLY the current active pending_runtime_verification candidate
	// may transition. Stale, duplicate, already-verified, rejected, or failed candidates are
	// strictly rejected with 409 Conflict so they can never mutate SelectedRevisionID.
	if cand.RevisionID != run.ActiveRevisionID || cand.VerificationState != "pending_runtime_verification" {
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

	action := strings.ToLower(strings.TrimSpace(body.Action))
	if action == "" {
		action = "verify"
	}

	restoreParent := func(finalState, reason string) *motionagent.CandidateRevision {
		cand.RenderStatus = "render_failed"
		cand.RuntimeVerified = false
		cand.Eligible = false
		cand.VerificationState = finalState
		cand.VerificationNote = reason
		run.RolledBack = true
		var restored *motionagent.CandidateRevision
		if parent := run.FindRevision(cand.ParentID); parent != nil {
			restored = parent
		} else if sel := run.SelectedRevision(); sel != nil {
			restored = sel
		}
		if restored != nil {
			run.SelectedRevisionID = restored.RevisionID
			run.ActiveRevisionID = restored.RevisionID
			if restored.Spec != nil {
				run.Spec = restored.Spec
			}
			run.ObjectBindingReport = critic.AuditHTMLObjectBindings(restored.HTML, restored.Spec)
		}
		run.SelectionReason = reason
		return restored
	}

	buildRestoredPayload := func(restored *motionagent.CandidateRevision, reason string, failReasons []string) gin.H {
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
			"rolledBack":               true,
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
			payload["revisionId"] = restored.RevisionID
			payload["html"] = restored.HTML
			payload["htmlSha256"] = restored.HTMLSHA256
			payload["spec"] = rSpec
			payload["specSha256"] = rSpecSHA
		}
		return payload
	}

	switch action {
	case "reject":
		restored := restoreParent("user_rejected_rolled_back", "candidate patch rejected by user; rolled back to parent revision")
		c.JSON(http.StatusOK, buildRestoredPayload(restored, cand.VerificationNote, nil))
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
		if len(body.JSErrors) > 0 {
			failReasons = append(failReasons, fmt.Sprintf("runtime JS errors detected (%d)", len(body.JSErrors)))
		}
		if body.BlankFrameCount > 0 {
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
						failReasons = append(failReasons, fmt.Sprintf("non-target object %q disappeared at t=%.2fs after patch", bo.ObjectID, ap.TimeSec))
						continue
					}
					if bo.Visible && !ao.Visible {
						failReasons = append(failReasons, fmt.Sprintf("non-target object %q became invisible at t=%.2fs after patch", bo.ObjectID, ap.TimeSec))
					}
					if math.Abs(ao.BBox.X-bo.BBox.X) > 0.25 || math.Abs(ao.BBox.Y-bo.BBox.Y) > 0.25 {
						failReasons = append(failReasons, fmt.Sprintf("non-target object %q shifted unexpectedly at t=%.2fs (dx=%.2f, dy=%.2f)", bo.ObjectID, ap.TimeSec, ao.BBox.X-bo.BBox.X, ao.BBox.Y-bo.BBox.Y))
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

		if len(failReasons) > 0 {
			reason := "runtime patch verification failed (" + strings.Join(failReasons, "; ") + "); rolled back to parent revision"
			restored := restoreParent("verification_failed_rolled_back", reason)
			c.JSON(http.StatusOK, buildRestoredPayload(restored, reason, failReasons))
			return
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
		c.JSON(http.StatusOK, gin.H{
			"runId":                      run.RunID,
			"status":                     motionagent.RunStatusSucceeded,
			"revisionId":                 cand.RevisionID,
			"verified":                   true,
			"runtimeVerified":            true,
			"technicalRuntimeVerified":   true,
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
			"runReport":                  rep,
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
		case "pending_runtime_verification", "verification_failed_rolled_back", "user_rejected_rolled_back", "runtime_verified_pending_visual":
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
		"objectBindingReport": run.ObjectBindingReport,
		"runReport":           rep,
	})
}
