package api

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/asset"
	motionagent "github.com/apizeno/Canvloom/internal/motion/agent"
	"github.com/apizeno/Canvloom/internal/motion/critic"
	motionpatch "github.com/apizeno/Canvloom/internal/motion/patch"
	"github.com/apizeno/Canvloom/internal/motion/templates"
	"github.com/gin-gonic/gin"
)

type motionTemplateInstantiateReq struct {
	TemplateID                     string            `json:"templateId"`
	AspectRatio                    string            `json:"aspectRatio,omitempty"`
	Seed                           int               `json:"seed,omitempty"`
	Palette                        string            `json:"palette,omitempty"`
	TextSlots                      map[string]string `json:"textSlots,omitempty"`
	Keywords                       []string          `json:"keywords,omitempty"`
	AssetSlots                     map[string]string `json:"assetSlots,omitempty"`
	EnableVisualQualityDiagnostics bool              `json:"enableVisualQualityDiagnostics,omitempty"`
}

// ListMotionTemplates returns registered T1/T2 templates from the authoritative TemplateRegistry.
// Templates are opt-in and never replace Static Compatibility as the default entry.
func (h *Handlers) ListMotionTemplates(c *gin.Context) {
	items := templates.DefaultRegistry().List()
	c.JSON(http.StatusOK, gin.H{
		"templates":                      items,
		"count":                          len(items),
		"staticCompatibilityDefaultKept": true,
		"modelCalls":                     0,
	})
}

// InstantiateMotionTemplate deterministically resolves a registered template through TemplateRegistry,
// enforces fail-closed SQLite asset governance, injects Strict CSP, and creates an authoritative
// QualityRun (supporting Local Patch, Undo/Rollback, Critique, and Project persistence) with 0 LLM calls.
func (h *Handlers) InstantiateMotionTemplate(c *gin.Context) {
	var body motionTemplateInstantiateReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "invalid_request", "error": "invalid request body"})
		return
	}
	if strings.TrimSpace(body.TemplateID) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": "missing_template_id", "error": "templateId is required"})
		return
	}

	ctx := c.Request.Context()
	// Authoritative SQLite asset governance verifier (strict fail-closed).
	verifier := func(slotID, assetID string) (*templates.VerifiedAssetEvidence, error) {
		if h.assets == nil {
			return nil, errors.New("asset service unavailable")
		}
		data, meta, err := h.assets.ReadBytes(ctx, assetID)
		if err != nil || meta == nil {
			return nil, fmt.Errorf("asset %q not found or unreadable", assetID)
		}
		gov, gErr := h.assets.GetGovernance(ctx, assetID)
		if gErr != nil || gov == nil {
			return nil, fmt.Errorf("asset %q lacks governance record", assetID)
		}
		if gov.UsageClass == asset.UsageReferenceOnly {
			return nil, fmt.Errorf("reference_only asset %q is forbidden in production template slot %q", assetID, slotID)
		}
		if gov.UsageClass == asset.UsageSubjectAnchor {
			return nil, fmt.Errorf("subject_anchor asset %q is forbidden in production template slot %q", assetID, slotID)
		}
		if gov.UsageClass != asset.UsageProductionAsset || !gov.Verified {
			return nil, fmt.Errorf("asset %q governance not authorized (usageClass=%q verified=%t)", assetID, gov.UsageClass, gov.Verified)
		}
		sum := sha256.Sum256(data)
		actualSHA := hex.EncodeToString(sum[:])
		if strings.TrimSpace(meta.SHA256) != "" && !strings.EqualFold(meta.SHA256, actualSHA) {
			return nil, fmt.Errorf("asset %q SHA-256 mismatch", assetID)
		}
		return &templates.VerifiedAssetEvidence{
			AssetID:    meta.ID,
			URL:        fmt.Sprintf("/api/v1/assets/%s/content", meta.ID),
			MimeType:   meta.MimeType,
			SHA256:     actualSHA,
			UsageClass: gov.UsageClass,
			OriginKind: gov.OriginKind,
			Verified:   gov.Verified,
		}, nil
	}

	res, err := templates.DefaultRegistry().ResolveTemplateInstance(body.TemplateID, templates.RenderParams{
		AspectRatio: body.AspectRatio,
		Seed:        body.Seed,
		Palette:     body.Palette,
		TextSlots:   body.TextSlots,
		Keywords:    body.Keywords,
		AssetSlots:  body.AssetSlots,
	}, verifier)
	if err != nil {
		var te *templates.TemplateError
		if errors.As(err, &te) {
			status := http.StatusBadRequest
			if te.Code == "unknown_template" {
				status = http.StatusNotFound
			}
			c.JSON(status, gin.H{"code": te.Code, "field": te.Field, "error": te.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"code": "template_error", "error": err.Error()})
		return
	}

	tech := critic.RunTechnicalCheck(res.HTML, res.Spec)
	bindingRep := critic.AuditHTMLObjectBindings(res.HTML, res.Spec)
	specSHA := motionpatch.HashSpec(res.Spec)

	plan := motionagent.BudgetPlan{Mode: "standard", MaxCalls: 6, MaxWallTimeSeconds: 180}
	tracker := motionagent.NewBudgetTracker(plan)
	q6Eff := motionagent.ResolveQ6Flags(motionagent.Q6RequestedFlags{
		EnableMotionSpecV2:   true,
		EnableLocalPatchEdit: true,
	}, bindingRep.EditableObjectCount)

	rev0 := motionagent.CandidateRevision{
		RevisionID:        "rev-000",
		Round:             0,
		Source:            "template_t2",
		EditMode:          "template_instantiate",
		HTML:              res.HTML,
		HTMLSHA256:        res.HTMLSHA256,
		Spec:              res.Spec,
		SpecSHA256:        specSHA,
		AssetManifest:     res.AuthorizedAssets,
		Technical:         tech,
		RenderStatus:      "succeeded",
		RuntimeVerified:   true,
		VerificationState: "runtime_verified",
		Eligible:          tech.Passed,
	}

	run := &motionagent.QualityRun{
		Source:                         "template_t2",
		Deadline:                       time.Now().Add(3 * time.Minute),
		Prompt:                         fmt.Sprintf("Template %s (%s)", res.TemplateID, res.TemplateVer),
		AspectRatio:                    res.AspectRatio,
		DurationSec:                    res.Spec.Canvas.Duration,
		Language:                       "zh",
		Mode:                           "standard",
		TemplateID:                     res.TemplateID,
		TemplateVersion:                res.TemplateVer,
		Spec:                           res.Spec,
		AuthorizedAssets:               res.AuthorizedAssets,
		EnableVisualQualityDiagnostics: body.EnableVisualQualityDiagnostics,
		MaxRepairRounds:                0,
		Enabled:                        true,
		Tracker:                        tracker,
		BaseReport: motionagent.RunReport{
			SchemaVersion:   "1.0",
			Status:          motionagent.RunStatusSucceeded,
			BudgetPlan:      plan,
			PlanningStatus:  "template_deterministic",
			TechnicalPassed: tech.Passed,
			TemplateID:      res.TemplateID,
			TemplateVersion: res.TemplateVer,
			Q6Flags:         &q6Eff,
		},
		PriorDegradedReasons: res.DegradedReasons,
		Q6RequestedFlags: motionagent.Q6RequestedFlags{
			EnableMotionSpecV2:   true,
			EnableLocalPatchEdit: true,
		},
		Q6EffectiveFlags:    &q6Eff,
		ObjectBindingReport: bindingRep,
		Revisions:           []motionagent.CandidateRevision{rev0},
		ActiveRevisionID:    "rev-000",
		SelectedRevisionID:  "rev-000",
		SelectionReason:     "deterministic T2 template instantiation",
		QualityLoopStatus:   "pending",
	}
	if run.EnableVisualQualityDiagnostics {
		run.VisualQualityDiagnostics = h.collectVisualQualityDiagnosticsForRunLocked(ctx, run, &run.Revisions[0], nil, nil, nil, nil)
	}
	runID := h.qualityRuns.Create(run)

	run.Lock()
	rep := run.BuildRunReportLocked()
	run.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"runId":               runID,
		"revisionId":          "rev-000",
		"templateId":          res.TemplateID,
		"templateVersion":     res.TemplateVer,
		"aspectRatio":         res.AspectRatio,
		"width":               res.Width,
		"height":              res.Height,
		"seed":                res.Seed,
		"strictCspEnabled":    res.StrictCSPEnabled,
		"html":                res.HTML,
		"htmlSha256":          res.HTMLSHA256,
		"spec":                res.Spec,
		"specSha256":          specSHA,
		"audioPlan":           res.AudioPlan,
		"assetManifest":       res.AssetManifest,
		"authorizedAssets":    res.AuthorizedAssets,
		"resolvedParams":      res.ResolvedParams,
		"degradedReasons":     res.DegradedReasons,
		"fallbackUsed":        res.FallbackUsed,
		"technicalReport":     tech,
		"objectBindingReport": bindingRep,
		"runReport":           rep,
		"modelCalls":          0,
	})
}
