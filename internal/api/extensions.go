package api

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/apizeno/Canvloom/internal/asset"
	motionblender "github.com/apizeno/Canvloom/internal/motion/blender"
	"github.com/gin-gonic/gin"
)

// GetBlenderExtension returns the real detection status, version compatibility, and
// official on-demand install contract for the optional external Blender 3D asset worker.
// Never triggers downloads or installs automatically.
func (h *Handlers) GetBlenderExtension(c *gin.Context) {
	st := h.blenderWorker.Detect(c.Request.Context(), "")
	c.JSON(http.StatusOK, st)
}

// DetectBlenderExtension runs fresh detection for Blender, optionally testing a user-supplied
// executable path via `--version` (no shell execution, no auto-download).
func (h *Handlers) DetectBlenderExtension(c *gin.Context) {
	var body struct {
		ExecutablePath string `json:"executablePath,omitempty"`
	}
	_ = c.ShouldBindJSON(&body)
	st := h.blenderWorker.Detect(c.Request.Context(), strings.TrimSpace(body.ExecutablePath))
	c.JSON(http.StatusOK, st)
}

// ConfigureBlenderExtension updates the enabled state or verified local executable path for Blender.
func (h *Handlers) ConfigureBlenderExtension(c *gin.Context) {
	var body struct {
		Enabled        *bool   `json:"enabled,omitempty"`
		ExecutablePath *string `json:"executablePath,omitempty"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid blender extension configuration payload"})
		return
	}
	st, err := h.blenderWorker.Configure(c.Request.Context(), body.Enabled, body.ExecutablePath)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"error":  err.Error(),
			"status": st,
		})
		return
	}
	c.JSON(http.StatusOK, st)
}

// ExportBlenderAssemblyGLB executes the controlled, auditable declarative Blender assembly template
// and persists the resulting governed GLB 3D asset. Returns 503 honestly when Blender is not installed.
func (h *Handlers) ExportBlenderAssemblyGLB(c *gin.Context) {
	var body struct {
		Spec     motionblender.ParametricAssemblySpec `json:"spec"`
		FileName string                               `json:"fileName,omitempty"`
		OwnerID  string                               `json:"ownerId,omitempty"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid declarative blender assembly request"})
		return
	}
	res, err := h.blenderWorker.ExportAssemblyGLB(c.Request.Context(), body.Spec)
	if err != nil {
		code := http.StatusUnprocessableEntity
		reason := "blender_export_failed"
		if errors.Is(err, motionblender.ErrBlenderUnavailable) {
			code = http.StatusServiceUnavailable
			reason = "blender_not_installed"
		} else if errors.Is(err, motionblender.ErrBlenderDisabled) {
			code = http.StatusForbidden
			reason = "extension_disabled"
		} else if errors.Is(err, motionblender.ErrInvalidSpec) {
			code = http.StatusBadRequest
			reason = "invalid_declarative_spec"
		}
		c.JSON(code, gin.H{
			"error":  err.Error(),
			"reason": reason,
			"status": h.blenderWorker.Detect(c.Request.Context(), ""),
		})
		return
	}

	var ref *asset.AssetRef
	if oid := strings.TrimSpace(body.OwnerID); oid != "" {
		ref = &asset.AssetRef{RefType: "motion_run", OwnerID: oid, UsageClass: asset.UsageProductionAsset}
	}
	a, insp, err := h.assets.SaveGLBWithGovernanceAndRef(
		c.Request.Context(),
		res.GLBBytes,
		body.FileName,
		"blender_worker",
		&asset.AssetGovernance{
			OriginKind: "blender_parametric_glb",
			UsageClass: asset.UsageProductionAsset,
			License:    "original_generated",
		},
		ref,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"asset":                a,
		"inspection":           insp,
		"blenderVersion":       res.BlenderVersion,
		"coldStartAndExportMs": res.ColdStartAndExportMs,
		"partNodeNames":        res.PartNodeNames,
	})
}

// UploadGLBAsset validates and persists a self-contained binary GLB 2.0 3D asset
// through strict GLB structural/security governance (zero external URIs, resource limits, SHA-256).
func (h *Handlers) UploadGLBAsset(c *gin.Context) {
	if h.assets == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "asset service unavailable"})
		return
	}
	fileName := strings.TrimSpace(c.Query("fileName"))
	if fileName == "" {
		fileName = "assembly.glb"
	}
	ownerID := strings.TrimSpace(c.Query("ownerId"))
	source := strings.TrimSpace(c.Query("source"))
	if source == "" {
		source = "external_glb_upload"
	}

	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, asset.MaxGLBBytes+1))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read GLB body"})
		return
	}
	if len(raw) > asset.MaxGLBBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "GLB file exceeds 20 MiB governance limit"})
		return
	}

	var ref *asset.AssetRef
	if ownerID != "" {
		ref = &asset.AssetRef{RefType: "motion_run", OwnerID: ownerID, UsageClass: asset.UsageProductionAsset}
	}
	a, insp, err := h.assets.SaveGLBWithGovernanceAndRef(
		c.Request.Context(),
		raw,
		fileName,
		source,
		&asset.AssetGovernance{
			OriginKind: "external_3d_glb",
			UsageClass: asset.UsageProductionAsset,
			License:    "user_verified",
		},
		ref,
	)
	if err != nil {
		code := http.StatusUnprocessableEntity
		if !errors.Is(err, asset.ErrInvalidGLB) {
			code = http.StatusInternalServerError
		}
		c.JSON(code, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"asset":      a,
		"inspection": insp,
	})
}
