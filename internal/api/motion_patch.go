package api

import (
	"fmt"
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
	RevisionID      string                       `json:"revisionId"`
	HTMLSHA256      string                       `json:"htmlSha256"`
	SpecSHA256      string                       `json:"specSha256"`
	Action          string                       `json:"action,omitempty"` // verify | accept_unverified | reject
	ExpectedSession string                       `json:"runSessionId,omitempty"`
	JSErrors        []string                     `json:"jsErrors,omitempty"`
	BlankFrameCount int                          `json:"blankFrameCount,omitempty"`
	BeforeProbe     *critic.RuntimeProbeSnapshot `json:"beforeProbe,omitempty"`
	AfterProbe      *critic.RuntimeProbeSnapshot `json:"afterProbe,omitempty"`
	IdempotencyKey  string                       `json:"idempotencyKey,omitempty"`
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

	restoreParent := func(reason string) {
		cand.RenderStatus = "render_failed"
		cand.RuntimeVerified = false
		cand.Eligible = false
		cand.VerificationState = "verification_failed_rolled_back"
		cand.VerificationNote = reason
		run.RolledBack = true
		if parent := run.FindRevision(cand.ParentID); parent != nil {
			run.SelectedRevisionID = parent.RevisionID
			run.ActiveRevisionID = parent.RevisionID
			if parent.Spec != nil {
				run.Spec = parent.Spec
			}
		}
		run.SelectionReason = reason
	}

	switch action {
	case "reject":
		restoreParent("candidate patch rejected; rolled back to parent revision")
		rep := run.BuildRunReportLocked()
		c.JSON(http.StatusOK, gin.H{
			"runId":              run.RunID,
			"revisionId":         cand.RevisionID,
			"verified":           false,
			"verificationState":  cand.VerificationState,
			"selectedRevisionId": run.SelectedRevisionID,
			"activeRevisionId":   run.ActiveRevisionID,
			"rolledBack":         true,
			"reason":             cand.VerificationNote,
			"runReport":          rep,
		})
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
		run.SelectionReason = cand.VerificationNote
		rep := run.BuildRunReportLocked()
		c.JSON(http.StatusOK, gin.H{
			"runId":              run.RunID,
			"revisionId":         cand.RevisionID,
			"verified":           false,
			"verificationState":  cand.VerificationState,
			"selectedRevisionId": run.SelectedRevisionID,
			"activeRevisionId":   run.ActiveRevisionID,
			"rolledBack":         false,
			"runReport":          rep,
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
		if body.AfterProbe == nil {
			failReasons = append(failReasons, "missing afterProbe snapshot for runtime verification")
		} else {
			assess := critic.ValidateAndClassifyRuntimeProbe(*body.AfterProbe, body.AfterProbe.RequestID, body.ExpectedSession)
			if !assess.Valid {
				failReasons = append(failReasons, "invalid afterProbe: "+assess.RejectionReason)
			} else if assess.HasHardFailure {
				failReasons = append(failReasons, "confirmed technical anomaly in afterProbe")
			} else {
				afterMap := make(map[string]critic.RuntimeProbeObject, len(body.AfterProbe.Objects))
				for _, o := range body.AfterProbe.Objects {
					afterMap[o.ObjectID] = o
				}
				targetSet := make(map[string]bool, len(cand.TargetObjectIDs))
				for _, tid := range cand.TargetObjectIDs {
					targetSet[tid] = true
					if _, exists := afterMap[tid]; !exists {
						failReasons = append(failReasons, fmt.Sprintf("target object %q missing at runtime after patch", tid))
					}
				}
				// Compare non-target runtime survival against beforeProbe at the shared timestamp.
				if body.BeforeProbe != nil {
					for _, bo := range body.BeforeProbe.Objects {
						if targetSet[bo.ObjectID] {
							continue
						}
						if _, ok := afterMap[bo.ObjectID]; !ok {
							failReasons = append(failReasons, fmt.Sprintf("non-target object %q disappeared at runtime after patch", bo.ObjectID))
						}
					}
				}
			}
		}

		if len(failReasons) > 0 {
			reason := "runtime patch verification failed (" + strings.Join(failReasons, "; ") + "); rolled back to parent revision"
			restoreParent(reason)
			rep := run.BuildRunReportLocked()
			c.JSON(http.StatusOK, gin.H{
				"runId":              run.RunID,
				"revisionId":         cand.RevisionID,
				"verified":           false,
				"verificationState":  cand.VerificationState,
				"selectedRevisionId": run.SelectedRevisionID,
				"activeRevisionId":   run.ActiveRevisionID,
				"rolledBack":         true,
				"reason":             reason,
				"runReport":          rep,
			})
			return
		}

		// Runtime verification succeeded at sampled timestamp(s)!
		cand.RenderStatus = "succeeded"
		cand.RuntimeVerified = true
		if cand.Source == "quality_loop_local" {
			cand.VerificationState = "promoted_auto_repair"
			cand.VerificationNote = "runtime verified at sampled timestamp(s); QualityLoop local patch promoted (finite sampling does not prove un-sampled timestamps)"
		} else {
			cand.VerificationState = "runtime_verified"
			cand.VerificationNote = "runtime verified at sampled timestamp(s); user local patch promoted (finite sampling does not prove un-sampled timestamps)"
		}
		run.SelectedRevisionID = cand.RevisionID
		run.ActiveRevisionID = cand.RevisionID
		if cand.Spec != nil {
			run.Spec = cand.Spec
		}
		run.ObjectBindingReport = critic.AuditHTMLObjectBindings(cand.HTML, cand.Spec)
		run.SelectionReason = cand.VerificationNote

		rep := run.BuildRunReportLocked()
		c.JSON(http.StatusOK, gin.H{
			"runId":               run.RunID,
			"revisionId":          cand.RevisionID,
			"verified":            true,
			"runtimeVerified":     true,
			"verificationState":   cand.VerificationState,
			"selectedRevisionId":  run.SelectedRevisionID,
			"activeRevisionId":    run.ActiveRevisionID,
			"rolledBack":          false,
			"objectBindingReport": run.ObjectBindingReport,
			"samplingScopeNote":   "finite keyframe probe verifies sampled timestamp(s) only; advisory evidence combined with server static checks",
			"runReport":           rep,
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

	var target *motionagent.CandidateRevision
	switch action {
	case "select_revision":
		target = run.FindRevision(strings.TrimSpace(body.TargetRevisionID))
	case "undo":
		cur := run.SelectedRevision()
		if cur != nil && cur.ParentID != "" {
			target = run.FindRevision(cur.ParentID)
		} else if len(run.Revisions) >= 2 {
			target = &run.Revisions[len(run.Revisions)-2]
		}
	default:
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "error": "unsupported rollback action"})
		return
	}

	if target == nil || !target.Eligible {
		c.JSON(http.StatusConflict, gin.H{
			"status": motionagent.RunStatusFailed,
			"error":  "no eligible target revision available for rollback",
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
