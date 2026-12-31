package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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
	StrictAssetGovernance          bool              `json:"strictAssetGovernance,omitempty"`
	EnableVisualQualityDiagnostics bool              `json:"enableVisualQualityDiagnostics,omitempty"`
}

// SelectMotionTemplate runs the zero-paid T3 template selection & parameterization contract
// against TemplateRegistry (0 LLM calls). Rejects unknown template IDs, raw HTML/CSS/GSAP overrides,
// cross-slot asset reuse, and invalid assets when strictMode=true.
func (h *Handlers) SelectMotionTemplate(c *gin.Context) {
	var req templates.TemplateSelectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "invalid_request", "error": "invalid selection request body"})
		return
	}

	sel := templates.SelectAndValidateTemplate(templates.DefaultRegistry(), req)

	// Verify any bound /api/v1/assets/<id> image assets against authoritative SQLite governance.
	ctx := c.Request.Context()
	for slotID, rawURL := range sel.AssetBindings {
		assetID, ok := extractTemplateLocalAssetID(rawURL)
		if !ok {
			delete(sel.AssetBindings, slotID)
			delete(sel.RenderParams.AssetSlots, slotID)
			sel.FallbackUsed = true
			sel.ValidationIssues = append(sel.ValidationIssues, templates.TemplateValidationIssue{
				Code:     "asset_governance_rejected",
				Field:    "assetBindings." + slotID,
				Severity: "error",
				Message:  fmt.Sprintf("asset binding %q is not a valid governed /api/v1/assets/<id>/content path", rawURL),
				Action:   "rejected",
			})
			if req.StrictMode {
				sel.Accepted = false
			}
			continue
		}
		ev, vErr := h.verifyTemplateImageAssetGovernance(ctx, slotID, assetID)
		if vErr != nil {
			delete(sel.AssetBindings, slotID)
			delete(sel.RenderParams.AssetSlots, slotID)
			sel.FallbackUsed = true
			sel.ValidationIssues = append(sel.ValidationIssues, templates.TemplateValidationIssue{
				Code:     "asset_governance_rejected",
				Field:    "assetBindings." + slotID,
				Severity: "error",
				Message:  vErr.Error(),
				Action:   "rejected",
			})
			if req.StrictMode {
				sel.Accepted = false
			}
			continue
		}
		sel.AssetBindings[slotID] = ev.URL
		sel.RenderParams.AssetSlots[slotID] = ev.URL
	}

	status := http.StatusOK
	if !sel.Accepted {
		status = http.StatusUnprocessableEntity
	}
	c.JSON(status, sel)
}

func extractTemplateLocalAssetID(rawURL string) (string, bool) {
	const prefix = "/api/v1/assets/"
	if !strings.HasPrefix(rawURL, prefix) {
		return "", false
	}
	rest := strings.TrimPrefix(rawURL, prefix)
	rest = strings.TrimSuffix(rest, "/content")
	rest = strings.Trim(rest, "/")
	if rest == "" || strings.Contains(rest, "/") || strings.Contains(rest, "..") {
		return "", false
	}
	return rest, true
}

// ClassifyTemplateImageLicense enforces a strict explicit allowlist (NO permissive fallback).
// Separates public redistribution, explicit commercial license, and local private use;
// any empty, unknown, restricted, non-commercial, or unrecognized license string is rejected.
func ClassifyTemplateImageLicense(lic string) (scope string, authorized bool, publicRedistribution bool) {
	low := strings.ToLower(strings.TrimSpace(lic))
	switch low {
	case "mit", "cc0-1.0", "cc0", "apache-2.0", "bsd-3-clause", "bsd-2-clause", "isc", "public_domain", "original_generated":
		return "public_redistribution", true, true
	case "commercial_licensed", "royalty_free_commercial":
		return "commercial_licensed", true, false
	case "user_private_use", "user_owned", "user_uploaded", "user_confirmed_at_upload":
		return "local_private_use", true, false
	default:
		return "unauthorized", false, false
	}
}

func (h *Handlers) verifyTemplateImageAssetGovernance(ctx context.Context, slotID, assetID string) (*templates.VerifiedAssetEvidence, error) {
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
	lic := strings.TrimSpace(gov.License)
	authScope, licAuthorized, publicRedist := ClassifyTemplateImageLicense(lic)
	if !licAuthorized {
		return nil, fmt.Errorf("asset %q license %q is not in the explicit authorized allowlist (scope=%s)", assetID, lic, authScope)
	}
	combinedMeta := strings.ToLower(lic + " " + gov.OriginKind + " " + gov.ProvenanceJSON)
	if strings.Contains(combinedMeta, "synthetic_test_fixture") {
		return nil, fmt.Errorf("asset %q is marked synthetic_test_fixture and forbidden in production template slot %q", assetID, slotID)
	}

	declaredMime := strings.ToLower(strings.TrimSpace(strings.Split(meta.MimeType, ";")[0]))
	switch declaredMime {
	case "image/png", "image/jpeg", "image/webp", "image/gif":
	default:
		return nil, fmt.Errorf("asset %q mimeType %q is not an allowed production raster image type", assetID, meta.MimeType)
	}
	insp, inspErr := asset.InspectImageBytes(data, declaredMime)
	if inspErr != nil || !insp.IsStaticRaster {
		return nil, fmt.Errorf("asset %q failed raster image content verification: %v", assetID, inspErr)
	}
	if !strings.EqualFold(declaredMime, insp.MimeType) {
		return nil, fmt.Errorf("asset %q MIME mismatch: database declares %q but content is %q", assetID, declaredMime, insp.MimeType)
	}

	dbSHA := strings.TrimSpace(meta.SHA256)
	if dbSHA == "" {
		return nil, fmt.Errorf("asset %q has empty SHA-256 in database", assetID)
	}
	sum := sha256.Sum256(data)
	actualSHA := hex.EncodeToString(sum[:])
	if !strings.EqualFold(dbSHA, actualSHA) {
		return nil, fmt.Errorf("asset %q SHA-256 mismatch (disk %s != db %s)", assetID, actualSHA, dbSHA)
	}
	if strings.TrimSpace(gov.ProvenanceJSON) != "" {
		var prov struct {
			SHA256 string `json:"sha256"`
		}
		if json.Unmarshal([]byte(gov.ProvenanceJSON), &prov) == nil && strings.TrimSpace(prov.SHA256) != "" {
			if !strings.EqualFold(strings.TrimSpace(prov.SHA256), actualSHA) {
				return nil, fmt.Errorf("asset %q provenance SHA-256 mismatch", assetID)
			}
		}
	}

	return &templates.VerifiedAssetEvidence{
		AssetID:                   meta.ID,
		URL:                       fmt.Sprintf("/api/v1/assets/%s/content", meta.ID),
		MimeType:                  insp.MimeType,
		SHA256:                    actualSHA,
		UsageClass:                gov.UsageClass,
		OriginKind:                gov.OriginKind,
		License:                   lic,
		AuthorizationScope:        authScope,
		PublicRedistributionAllow: publicRedist,
		Verified:                  gov.Verified,
	}, nil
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
	var strictAssetErr error
	verifier := func(slotID, assetID string) (*templates.VerifiedAssetEvidence, error) {
		ev, err := h.verifyTemplateImageAssetGovernance(ctx, slotID, assetID)
		if err != nil && body.StrictAssetGovernance && strictAssetErr == nil {
			strictAssetErr = err
		}
		return ev, err
	}

	res, err := templates.DefaultRegistry().ResolveTemplateInstance(body.TemplateID, templates.RenderParams{
		AspectRatio:           body.AspectRatio,
		Seed:                  body.Seed,
		Palette:               body.Palette,
		TextSlots:             body.TextSlots,
		Keywords:              body.Keywords,
		AssetSlots:            body.AssetSlots,
		StrictAssetGovernance: body.StrictAssetGovernance,
	}, verifier)
	if strictAssetErr != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"code":  "asset_governance_rejected",
			"error": strictAssetErr.Error(),
		})
		return
	}
	if err != nil {
		var te *templates.TemplateError
		if errors.As(err, &te) {
			status := http.StatusBadRequest
			if te.Code == "unknown_template" {
				status = http.StatusNotFound
			} else if te.Code == "asset_governance_rejected" {
				status = http.StatusUnprocessableEntity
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
		RenderStatus:      "not_rendered",
		RuntimeVerified:   false,
		VerificationState: "pending_runtime_verification",
		VerificationNote:  "template spec and static technical checks passed; awaiting real browser runtime verification",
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
		"runId":                       runID,
		"revisionId":                  "rev-000",
		"templateId":                  res.TemplateID,
		"templateVersion":             res.TemplateVer,
		"aspectRatio":                 res.AspectRatio,
		"width":                       res.Width,
		"height":                      res.Height,
		"seed":                        res.Seed,
		"strictCspEnabled":            res.StrictCSPEnabled,
		"html":                        res.HTML,
		"htmlSha256":                  res.HTMLSHA256,
		"spec":                        res.Spec,
		"specSha256":                  specSHA,
		"audioPlan":                   res.AudioPlan,
		"assetManifest":               res.AssetManifest,
		"authorizedAssets":            res.AuthorizedAssets,
		"resolvedParams":              res.ResolvedParams,
		"degradedReasons":             res.DegradedReasons,
		"fallbackUsed":                res.FallbackUsed,
		"templateSpecPassed":          true,
		"instanceGenerated":           true,
		"technicalCheckPassed":        tech.Passed,
		"renderStatus":                rev0.RenderStatus,
		"runtimeVerified":             false,
		"verificationState":           rev0.VerificationState,
		"requiresRuntimeVerification": true,
		"artisticQualityStatus":       "not_evaluated",
		"commercialUsabilityStatus":   "not_evaluated",
		"technicalReport":             tech,
		"objectBindingReport":         bindingRep,
		"runReport":                   rep,
		"modelCalls":                  0,
	})
}
