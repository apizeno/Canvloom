package api

import (
	"fmt"
	"net/http"
	"strings"

	motionagent "github.com/apizeno/Canvloom/internal/motion/agent"
	motionpatch "github.com/apizeno/Canvloom/internal/motion/patch"
	"github.com/gin-gonic/gin"
)

type motionRunPatchReq struct {
	BaseRevisionID  string                      `json:"baseRevisionId"`
	BaseHTMLSHA256  string                      `json:"baseHtmlSha256"`
	BaseSpecSHA256  string                      `json:"baseSpecSha256,omitempty"`
	Source          string                      `json:"source,omitempty"` // user_direct | user_nl_local | quality_loop_local
	TargetObjectIDs []string                    `json:"targetObjectIds,omitempty"`
	Ops             []motionpatch.MotionPatchOp `json:"ops"`
	IdempotencyKey  string                      `json:"idempotencyKey,omitempty"`
}

type motionRunRollbackReq struct {
	Action           string `json:"action,omitempty"`           // undo | select_revision
	TargetRevisionID string `json:"targetRevisionId,omitempty"` // required when action == select_revision
	IdempotencyKey   string `json:"idempotencyKey,omitempty"`
}

// PatchMotionRun atomically applies strictly validated declarative M4 MotionPatchOps
// against the authoritative QualityRun revision with optimistic locking (409 on version/hash drift),
// idempotency replay, non-target object protection, and zero LLM calls for direct user edits.
// User direct edits are promoted immediately and are never silently discarded by QualityLoop auto-selection.
func (h *Handlers) PatchMotionRun(c *gin.Context) {
	// Global force-disable ALWAYS overrides historical run config (M1-M3 review fix).
	if !motionagent.ResolveLocalPatchEditEnabled(true, false) {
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
	if strings.TrimSpace(body.BaseRevisionID) == "" || strings.TrimSpace(body.BaseHTMLSHA256) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"status": motionagent.RunStatusFailed, "applied": false, "error": "baseRevisionId and baseHtmlSha256 are required"})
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

	// Authoritative base revision & hash lock check (prevents concurrent race commits).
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
	if activeRev.RevisionID != body.BaseRevisionID || activeRev.HTMLSHA256 != body.BaseHTMLSHA256 {
		c.JSON(http.StatusConflict, gin.H{
			"status":             motionagent.RunStatusFailed,
			"applied":            false,
			"error":              "baseRevisionId or baseHtmlSha256 conflict with current authoritative revision",
			"currentRevisionId":  activeRev.RevisionID,
			"currentHtmlSha256":  activeRev.HTMLSHA256,
			"currentSpecSha256":  motionpatch.HashSpec(run.Spec),
			"fullRefineOptional": true,
		})
		return
	}

	currentSpec := activeRev.Spec
	if currentSpec == nil {
		currentSpec = run.Spec
	}
	currentSpecHash := motionpatch.HashSpec(currentSpec)
	if body.BaseSpecSHA256 != "" && currentSpecHash != "" && body.BaseSpecSHA256 != currentSpecHash {
		c.JSON(http.StatusConflict, gin.H{
			"status":            motionagent.RunStatusFailed,
			"applied":           false,
			"error":             "baseSpecSha256 conflict with current authoritative MotionSpec",
			"currentRevisionId": activeRev.RevisionID,
			"currentSpecSha256": currentSpecHash,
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
		// Preserve original work completely; NEVER auto-trigger paid full regeneration.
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
			"fullRefineAvailable":  true,
			"autoFullRegenBlocked": true,
		})
		return
	}

	// Commit new immutable CandidateRevision atomically under run.mu.
	nextRevID := fmt.Sprintf("rev-%03d", len(run.Revisions))
	revSource := "user_edit"
	if source == "quality_loop_local" {
		revSource = "quality_loop_local"
	}
	newRev := motionagent.CandidateRevision{
		RevisionID:      nextRevID,
		ParentID:        activeRev.RevisionID,
		Round:           activeRev.Round,
		Source:          revSource,
		EditMode:        "local_patch",
		TargetObjectIDs: patchRes.AffectedObjectIDs,
		PatchSummary:    fmt.Sprintf("%d op(s) on %v", patchRes.AppliedOps, patchRes.AffectedObjectIDs),
		HTML:            patchRes.NewHTML,
		HTMLSHA256:      patchRes.NewHTMLSHA256,
		Spec:            patchRes.NewSpec,
		SpecSHA256:      patchRes.NewSpecSHA256,
		Truncated:       false,
		Technical:       *patchRes.TechnicalReport,
		RenderStatus:    "not_rendered",
		Eligible:        true,
	}
	run.Revisions = append(run.Revisions, newRev)
	run.ActiveRevisionID = nextRevID
	run.Spec = patchRes.NewSpec
	run.ObjectBindingReport = patchRes.BindingReport

	// Distinct commit policy: explicit user edits promote immediately and are never
	// silently discarded by QualityLoop auto-selection.
	if revSource == "user_edit" {
		run.SelectedRevisionID = nextRevID
		run.SelectionReason = fmt.Sprintf("explicit user local patch (%s) promoted immediately", newRev.PatchSummary)
	}

	if patchRes.BindingReport != nil {
		updatedQ6 := motionagent.ResolveQ6Flags(run.Q6RequestedFlags, patchRes.BindingReport.EditableObjectCount)
		run.Q6EffectiveFlags = &updatedQ6
	}

	rep := run.BuildRunReportLocked()
	writeCachedOrStore(c, run, cacheKey, reqHash, http.StatusOK, gin.H{
		"runId":                run.RunID,
		"status":               motionagent.RunStatusSucceeded,
		"applied":              true,
		"revisionId":           nextRevID,
		"parentRevisionId":     activeRev.RevisionID,
		"source":               revSource,
		"html":                 patchRes.NewHTML,
		"htmlSha256":           patchRes.NewHTMLSHA256,
		"spec":                 patchRes.NewSpec,
		"specSha256":           patchRes.NewSpecSHA256,
		"appliedOps":           patchRes.AppliedOps,
		"affectedObjectIds":    patchRes.AffectedObjectIDs,
		"nonTargetCheckPassed": patchRes.NonTargetCheckPassed,
		"technicalReport":      patchRes.TechnicalReport,
		"objectBindingReport":  patchRes.BindingReport,
		"warnings":             patchRes.Warnings,
		"selectedRevisionId":   run.SelectedRevisionID,
		"llmCallsUsed":         0,
		"runReport":            rep,
	})
}

// RollbackMotionRun restores an earlier immutable revision (undo or explicit revision selection)
// on the authoritative QualityRun without losing history.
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
	run.SelectedRevisionID = target.RevisionID
	run.ActiveRevisionID = target.RevisionID
	run.Spec = restoredSpec
	run.SelectionReason = fmt.Sprintf("user rolled back to immutable revision %s", target.RevisionID)

	rep := run.BuildRunReportLocked()
	c.JSON(http.StatusOK, gin.H{
		"runId":              run.RunID,
		"status":             motionagent.RunStatusSucceeded,
		"revisionId":         target.RevisionID,
		"selectedRevisionId": run.SelectedRevisionID,
		"html":               target.HTML,
		"htmlSha256":         target.HTMLSHA256,
		"spec":               restoredSpec,
		"specSha256":         motionpatch.HashSpec(restoredSpec),
		"runReport":          rep,
	})
}
