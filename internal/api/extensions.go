package api

import (
	"crypto/subtle"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"strings"

	"github.com/apizeno/Canvloom/internal/asset"
	motionblender "github.com/apizeno/Canvloom/internal/motion/blender"
	"github.com/gin-gonic/gin"
)

// authorizeBlenderAdmin enforces P0-26 host-admin boundary for Blender extension management & execution:
//  1. CANVLOOM_ENABLE_BLENDER_EXTENSION=true must be explicitly set by the host administrator (default OFF).
//  2. If CANVLOOM_BLENDER_ADMIN_TOKEN is set, X-Canvloom-Admin-Token must match in constant time.
//  3. Otherwise, caller must be loopback (127.0.0.1 / ::1) so remote/Docker clients cannot invoke host tools.
func authorizeBlenderAdmin(c *gin.Context) (int, string, bool) {
	if !motionblender.IsHostAdminEnabled() {
		return http.StatusForbidden, "blender extension is disabled by default; set CANVLOOM_ENABLE_BLENDER_EXTENSION=true on the host to authorize", false
	}
	if adminToken := strings.TrimSpace(os.Getenv(motionblender.EnvBlenderAdminToken)); adminToken != "" {
		got := strings.TrimSpace(c.GetHeader("X-Canvloom-Admin-Token"))
		if len(got) != len(adminToken) || subtle.ConstantTimeCompare([]byte(got), []byte(adminToken)) != 1 {
			return http.StatusForbidden, "missing or invalid X-Canvloom-Admin-Token for Blender host administration", false
		}
		return http.StatusOK, "", true
	}
	ipStr := strings.TrimSpace(c.ClientIP())
	if host, _, err := net.SplitHostPort(c.Request.RemoteAddr); err == nil && host != "" {
		ipStr = host
	}
	ip := net.ParseIP(ipStr)
	if ip == nil || !ip.IsLoopback() {
		return http.StatusForbidden, "blender extension administration requires loopback host access or CANVLOOM_BLENDER_ADMIN_TOKEN", false
	}
	return http.StatusOK, "", true
}

// GetBlenderExtension returns the real detection status, version compatibility, trust boundary,
// and official on-demand install contract. Never triggers downloads or executes untrusted paths.
func (h *Handlers) GetBlenderExtension(c *gin.Context) {
	st := h.blenderWorker.Detect(c.Request.Context(), "")
	c.JSON(http.StatusOK, st)
}

// DetectBlenderExtension runs fresh detection for Blender.
// Ordinary HTTP callers CANNOT pass arbitrary untrusted executablePath; custom paths require host-admin
// authorization AND strict trusted-location allowlist validation before any binary is probed (P0-26).
func (h *Handlers) DetectBlenderExtension(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, motionblender.MaxBlenderRequestBytes)
	var body struct {
		ExecutablePath string `json:"executablePath,omitempty"`
	}
	_ = c.ShouldBindJSON(&body)
	customPath := strings.TrimSpace(body.ExecutablePath)
	if customPath != "" {
		if code, msg, ok := authorizeBlenderAdmin(c); !ok {
			c.JSON(code, gin.H{"error": msg, "reason": "host_admin_authorization_required"})
			return
		}
		if _, _, err := h.blenderWorker.ValidateTrustedExecutablePath(customPath); err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error(), "reason": "untrusted_executable_path"})
			return
		}
	}
	st := h.blenderWorker.Detect(c.Request.Context(), customPath)
	c.JSON(http.StatusOK, st)
}

// ConfigureBlenderExtension updates the enabled state or host-trusted executable path for Blender.
func (h *Handlers) ConfigureBlenderExtension(c *gin.Context) {
	if code, msg, ok := authorizeBlenderAdmin(c); !ok {
		c.JSON(code, gin.H{"error": msg, "reason": "host_admin_authorization_required"})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, motionblender.MaxBlenderRequestBytes)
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
		code := http.StatusUnprocessableEntity
		if errors.Is(err, motionblender.ErrBlenderUntrustedBin) || errors.Is(err, motionblender.ErrBlenderDisabled) {
			code = http.StatusForbidden
		}
		c.JSON(code, gin.H{
			"error":  err.Error(),
			"status": st,
		})
		return
	}
	c.JSON(http.StatusOK, st)
}

// StartBlenderInstall triggers a host-admin-authorized, user-confirmed official Blender portable install
// into Canvloom's managed directory with SHA-256 verification (never auto-runs; disabled on Docker/remote).
func (h *Handlers) StartBlenderInstall(c *gin.Context) {
	if code, msg, ok := authorizeBlenderAdmin(c); !ok {
		c.JSON(code, gin.H{"error": msg, "reason": "host_admin_authorization_required"})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, motionblender.MaxBlenderRequestBytes)
	var body struct {
		Confirmed bool `json:"confirmed"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || !body.Confirmed {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "explicit user confirmation (confirmed=true) is required before downloading official Blender",
			"reason": "confirmation_required",
		})
		return
	}
	prog, err := h.blenderWorker.StartManagedInstall(c.Request.Context())
	if err != nil {
		code := http.StatusUnprocessableEntity
		if errors.Is(err, motionblender.ErrBlenderDisabled) {
			code = http.StatusForbidden
		} else if errors.Is(err, motionblender.ErrInstallAlreadyRunning) {
			code = http.StatusConflict
		}
		c.JSON(code, gin.H{"error": err.Error(), "installProgress": prog})
		return
	}
	c.JSON(http.StatusAccepted, gin.H{
		"installProgress": prog,
		"status":          h.blenderWorker.Detect(c.Request.Context(), ""),
	})
}

// CancelBlenderInstall cancels an active managed Blender download/install.
func (h *Handlers) CancelBlenderInstall(c *gin.Context) {
	if code, msg, ok := authorizeBlenderAdmin(c); !ok {
		c.JSON(code, gin.H{"error": msg, "reason": "host_admin_authorization_required"})
		return
	}
	prog := h.blenderWorker.CancelInstall()
	c.JSON(http.StatusOK, gin.H{"installProgress": prog})
}

// UninstallManagedBlender removes ONLY Canvloom-managed Blender files; refuses to delete external installations.
func (h *Handlers) UninstallManagedBlender(c *gin.Context) {
	if code, msg, ok := authorizeBlenderAdmin(c); !ok {
		c.JSON(code, gin.H{"error": msg, "reason": "host_admin_authorization_required"})
		return
	}
	st, err := h.blenderWorker.UninstallManaged(c.Request.Context())
	if err != nil {
		code := http.StatusInternalServerError
		if errors.Is(err, motionblender.ErrCannotUninstallExternal) || errors.Is(err, motionblender.ErrBlenderDisabled) {
			code = http.StatusForbidden
		}
		c.JSON(code, gin.H{"error": err.Error(), "status": st})
		return
	}
	c.JSON(http.StatusOK, st)
}

// ExportBlenderAssemblyGLB executes the controlled, auditable declarative Blender assembly template
// and persists the resulting governed GLB 3D asset. Requires host-admin authorization (P0-26).
func (h *Handlers) ExportBlenderAssemblyGLB(c *gin.Context) {
	if code, msg, ok := authorizeBlenderAdmin(c); !ok {
		c.JSON(code, gin.H{"error": msg, "reason": "host_admin_authorization_required"})
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, motionblender.MaxBlenderRequestBytes)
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
		} else if errors.Is(err, motionblender.ErrBlenderBusy) {
			code = http.StatusTooManyRequests
			reason = "blender_worker_busy"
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
		"executableSha256":     res.ExecutableSHA256,
		"coldStartAndExportMs": res.ColdStartAndExportMs,
		"partNodeNames":        res.PartNodeNames,
	})
}

// UploadGLBAsset validates and persists a self-contained binary GLB 2.0 3D asset
// through strict GLB structural/security governance (zero external URIs, resource limits, SHA-256).
// P0-28: External uploaded GLB defaults to License="user_unverified" (never falsely marks commercial license verified).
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
	licenseConfirmed := strings.EqualFold(strings.TrimSpace(c.Query("userLicenseConfirmed")), "true")
	licenseStatus := "user_unverified"
	if licenseConfirmed {
		licenseStatus = "user_confirmed_at_upload"
	}

	raw, err := io.ReadAll(io.LimitReader(c.Request.Body, asset.MaxGLBBytes+1))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read GLB body"})
		return
	}
	if len(raw) > asset.MaxGLBBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "GLB file exceeds 8 MiB governance limit"})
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
			License:    licenseStatus,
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
		"license":    licenseStatus,
	})
}
