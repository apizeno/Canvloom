package blender

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/apizeno/Canvloom/internal/asset"
)

//go:embed b01_template.py
var b01TemplateScript []byte

const (
	TemplateB01SmartHardware = "b01_smart_hardware_assembly"
	DefaultExportTimeout     = 60 * time.Second
	MaxExportTimeout         = 180 * time.Second
	MaxAssemblyParts         = 32
)

var (
	ErrBlenderUnavailable = errors.New("blender external tool is not installed or unavailable")
	ErrBlenderDisabled    = errors.New("blender extension is disabled")
	ErrInvalidSpec        = errors.New("invalid declarative blender assembly spec")

	partIDPattern   = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,48}$`)
	hexColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	versionPattern  = regexp.MustCompile(`Blender\s+(\d+)\.(\d+)(?:\.(\d+))?`)
)

// OfficialInstallSpec describes the maintainer-approved external optional Blender install contract
// (for future M5/M6 Extension Management UI; never auto-downloaded without explicit user action).
type OfficialInstallSpec struct {
	RecommendedVersion         string `json:"recommendedVersion"`
	License                    string `json:"license"`
	OfficialDownloadURL        string `json:"officialDownloadUrl"`
	OfficialReleaseBaseURL     string `json:"officialReleaseBaseUrl"`
	ExpectedDownloadMB         int    `json:"expectedDownloadMb"`
	ExpectedDiskMB             int    `json:"expectedDiskMb"`
	SHA256VerificationRequired bool   `json:"sha256VerificationRequired"`
	InstallScope               string `json:"installScope"`
	AutoDownloadAllowed        bool   `json:"autoDownloadAllowed"`
}

// ExtensionStatus reports real Blender detection, version compatibility, and extension contract state.
type ExtensionStatus struct {
	ID                  string              `json:"id"`
	Name                string              `json:"name"`
	Installed           bool                `json:"installed"`
	Available           bool                `json:"available"`
	Enabled             bool                `json:"enabled"`
	ExecutablePath      string              `json:"executablePath,omitempty"`
	Version             string              `json:"version,omitempty"`
	Compatible          bool                `json:"compatible"`
	Source              string              `json:"source"` // configured | path | standard_dir | not_installed
	Reason              string              `json:"reason,omitempty"`
	OfficialInstallSpec OfficialInstallSpec `json:"officialInstallSpec"`
}

// ParametricPartSpec declares one independent 3D part in a controlled Blender assembly.
// No Python code, shell commands, file paths, or URLs are accepted.
type ParametricPartSpec struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	Role         string     `json:"role"`
	Shape        string     `json:"shape"` // rounded_box | cylinder | lens_stack | chip_package | battery_pack
	Dimensions   [3]float64 `json:"dimensions"`
	BasePosition [3]float64 `json:"basePosition"`
	ColorHex     string     `json:"colorHex"`
	Metallic     float64    `json:"metallic"`
	Roughness    float64    `json:"roughness"`
}

// ParametricAssemblySpec is the strict declarative JSON contract passed to the controlled Blender worker.
type ParametricAssemblySpec struct {
	TemplateID string               `json:"templateId"`
	Parts      []ParametricPartSpec `json:"parts"`
}

// ExportResult records the governed GLB output and measured execution timings.
type ExportResult struct {
	GLBBytes             []byte               `json:"-"`
	Inspection           *asset.GLBInspection `json:"inspection"`
	BlenderVersion       string               `json:"blenderVersion"`
	ExecutablePath       string               `json:"executablePath"`
	ColdStartAndExportMs int64                `json:"coldStartAndExportMs"`
	PartNodeNames        []string             `json:"partNodeNames"`
}

// Worker manages optional external Blender detection and controlled declarative GLB export.
type Worker struct {
	mu             sync.RWMutex
	enabled        bool
	configuredPath string
	timeout        time.Duration
}

func NewWorker() *Worker {
	return &Worker{
		enabled: true,
		timeout: DefaultExportTimeout,
	}
}

func DefaultOfficialInstallSpec() OfficialInstallSpec {
	url := "https://download.blender.org/release/Blender4.2/blender-4.2.9-linux-x64.tar.xz"
	dlMB := 340
	diskMB := 1050
	switch runtime.GOOS {
	case "windows":
		url = "https://download.blender.org/release/Blender4.2/blender-4.2.9-windows-x64.zip"
		dlMB = 380
		diskMB = 1100
	case "darwin":
		url = "https://download.blender.org/release/Blender4.2/blender-4.2.9-macos-arm64.dmg"
		dlMB = 360
		diskMB = 1050
	}
	return OfficialInstallSpec{
		RecommendedVersion:         "4.2.9 LTS",
		License:                    "GPL-2.0-or-later / GPL-3.0 (External Optional Tool)",
		OfficialDownloadURL:        url,
		OfficialReleaseBaseURL:     "https://download.blender.org/release/Blender4.2/",
		ExpectedDownloadMB:         dlMB,
		ExpectedDiskMB:             diskMB,
		SHA256VerificationRequired: true,
		InstallScope:               "host_or_server_worker_only",
		AutoDownloadAllowed:        false,
	}
}

// Configure updates optional external Blender path and enabled flag.
// If executablePath is non-empty, it validates the binary via `--version` before saving.
func (w *Worker) Configure(ctx context.Context, enabled *bool, executablePath *string) (ExtensionStatus, error) {
	if executablePath != nil {
		cleaned := strings.TrimSpace(*executablePath)
		if cleaned != "" {
			if _, _, err := probeBlenderBinary(ctx, cleaned); err != nil {
				return w.Detect(ctx, cleaned), fmt.Errorf("invalid blender executable path: %w", err)
			}
		}
		w.mu.Lock()
		w.configuredPath = cleaned
		w.mu.Unlock()
	}
	if enabled != nil {
		w.mu.Lock()
		w.enabled = *enabled
		w.mu.Unlock()
	}
	return w.Detect(ctx, ""), nil
}

// Detect checks whether an external Blender installation is present and compatible.
// Never downloads or installs any software.
func (w *Worker) Detect(ctx context.Context, overridePath string) ExtensionStatus {
	w.mu.RLock()
	enabled := w.enabled
	cfgPath := w.configuredPath
	w.mu.RUnlock()

	st := ExtensionStatus{
		ID:                  "blender",
		Name:                "Blender (External Optional 3D Asset Worker)",
		Enabled:             enabled,
		Source:              "not_installed",
		Reason:              "blender_not_installed",
		OfficialInstallSpec: DefaultOfficialInstallSpec(),
	}

	candidates := []struct {
		path   string
		source string
	}{}
	if p := strings.TrimSpace(overridePath); p != "" {
		candidates = append(candidates, struct {
			path   string
			source string
		}{p, "configured"})
	} else if cfgPath != "" {
		candidates = append(candidates, struct {
			path   string
			source string
		}{cfgPath, "configured"})
	}
	if p, err := exec.LookPath("blender"); err == nil && p != "" {
		candidates = append(candidates, struct {
			path   string
			source string
		}{p, "path"})
	}
	for _, stdPath := range standardBlenderPaths() {
		candidates = append(candidates, struct {
			path   string
			source string
		}{stdPath, "standard_dir"})
	}

	for _, cand := range candidates {
		ver, compat, err := probeBlenderBinary(ctx, cand.path)
		if err != nil {
			continue
		}
		st.Installed = true
		st.ExecutablePath = cand.path
		st.Version = ver
		st.Compatible = compat
		st.Source = cand.source
		if !enabled {
			st.Available = false
			st.Reason = "extension_disabled"
		} else if !compat {
			st.Available = false
			st.Reason = "incompatible_blender_version"
		} else {
			st.Available = true
			st.Reason = "ok"
		}
		return st
	}

	if !enabled {
		st.Reason = "extension_disabled"
	}
	return st
}

// ValidateSpec strictly validates a declarative ParametricAssemblySpec.
func ValidateSpec(sp ParametricAssemblySpec) error {
	if sp.TemplateID != TemplateB01SmartHardware {
		return fmt.Errorf("%w: unsupported templateId %q (only whitelisted %q allowed)", ErrInvalidSpec, sp.TemplateID, TemplateB01SmartHardware)
	}
	if len(sp.Parts) == 0 || len(sp.Parts) > MaxAssemblyParts {
		return fmt.Errorf("%w: parts count must be between 1 and %d", ErrInvalidSpec, MaxAssemblyParts)
	}
	allowedShapes := map[string]bool{
		"rounded_box":  true,
		"cylinder":     true,
		"lens_stack":   true,
		"chip_package": true,
		"battery_pack": true,
	}
	seen := make(map[string]bool, len(sp.Parts))
	for i, p := range sp.Parts {
		if !partIDPattern.MatchString(p.ID) {
			return fmt.Errorf("%w: part[%d].id %q is invalid", ErrInvalidSpec, i, p.ID)
		}
		if seen[p.ID] {
			return fmt.Errorf("%w: duplicate part id %q", ErrInvalidSpec, p.ID)
		}
		seen[p.ID] = true
		if !allowedShapes[p.Shape] {
			return fmt.Errorf("%w: part[%d].shape %q is not whitelisted", ErrInvalidSpec, i, p.Shape)
		}
		if !hexColorPattern.MatchString(p.ColorHex) {
			return fmt.Errorf("%w: part[%d].colorHex %q must be #RRGGBB", ErrInvalidSpec, i, p.ColorHex)
		}
		for _, d := range p.Dimensions {
			if math.IsNaN(d) || math.IsInf(d, 0) || d <= 0 || d > 100 {
				return fmt.Errorf("%w: part[%d].dimensions out of range (0, 100]", ErrInvalidSpec, i)
			}
		}
		for _, pos := range p.BasePosition {
			if math.IsNaN(pos) || math.IsInf(pos, 0) || math.Abs(pos) > 100 {
				return fmt.Errorf("%w: part[%d].basePosition out of range [-100, 100]", ErrInvalidSpec, i)
			}
		}
		if math.IsNaN(p.Metallic) || p.Metallic < 0 || p.Metallic > 1 || math.IsNaN(p.Roughness) || p.Roughness < 0 || p.Roughness > 1 {
			return fmt.Errorf("%w: part[%d] metallic/roughness must be within [0, 1]", ErrInvalidSpec, i)
		}
	}
	return nil
}

// ExportAssemblyGLB runs the fixed, auditable Blender template script in an isolated temporary
// directory with strict timeout/cancellation and validates the resulting binary GLB before returning.
func (w *Worker) ExportAssemblyGLB(ctx context.Context, sp ParametricAssemblySpec) (*ExportResult, error) {
	if err := ValidateSpec(sp); err != nil {
		return nil, err
	}
	st := w.Detect(ctx, "")
	if !st.Enabled {
		return nil, ErrBlenderDisabled
	}
	if !st.Available || st.ExecutablePath == "" {
		return nil, fmt.Errorf("%w (%s)", ErrBlenderUnavailable, st.Reason)
	}

	w.mu.RLock()
	timeout := w.timeout
	w.mu.RUnlock()
	if timeout <= 0 || timeout > MaxExportTimeout {
		timeout = DefaultExportTimeout
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	tmpDir, err := os.MkdirTemp("", "canvloom-blender-*")
	if err != nil {
		return nil, fmt.Errorf("create isolated blender workspace: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	scriptPath := filepath.Join(tmpDir, "b01_template.py")
	specPath := filepath.Join(tmpDir, "spec.json")
	outGLBPath := filepath.Join(tmpDir, "output.glb")

	if err := os.WriteFile(scriptPath, b01TemplateScript, 0o600); err != nil {
		return nil, fmt.Errorf("write auditable template script: %w", err)
	}
	specBytes, err := json.MarshalIndent(sp, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal assembly spec: %w", err)
	}
	if err := os.WriteFile(specPath, specBytes, 0o600); err != nil {
		return nil, fmt.Errorf("write assembly spec: %w", err)
	}

	start := time.Now()
	cmd := exec.CommandContext(
		runCtx,
		st.ExecutablePath,
		"--background",
		"--factory-startup",
		"--python-exit-code", "1",
		"--python", scriptPath,
		"--",
		"--spec-json", specPath,
		"--out-glb", outGLBPath,
	)
	cmd.Dir = tmpDir
	cmd.Env = scrubbedBlenderEnv()
	var stderrBuf bytes.Buffer
	cmd.Stderr = &stderrBuf

	if err := cmd.Run(); err != nil {
		if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
			return nil, fmt.Errorf("blender export timed out after %s", timeout)
		}
		if errors.Is(runCtx.Err(), context.Canceled) {
			return nil, fmt.Errorf("blender export canceled: %w", runCtx.Err())
		}
		return nil, fmt.Errorf("blender export failed: %w (stderr: %s)", err, truncateStr(stderrBuf.String(), 400))
	}
	elapsedMs := time.Since(start).Milliseconds()

	glbBytes, err := os.ReadFile(outGLBPath)
	if err != nil {
		return nil, fmt.Errorf("read generated GLB output: %w", err)
	}
	insp, err := asset.ValidateGLB(glbBytes)
	if err != nil {
		return nil, fmt.Errorf("generated GLB failed governance validation: %w", err)
	}

	return &ExportResult{
		GLBBytes:             glbBytes,
		Inspection:           insp,
		BlenderVersion:       st.Version,
		ExecutablePath:       st.ExecutablePath,
		ColdStartAndExportMs: elapsedMs,
		PartNodeNames:        insp.NodeNames,
	}, nil
}

func probeBlenderBinary(ctx context.Context, binPath string) (string, bool, error) {
	info, err := os.Stat(binPath)
	if err != nil || info.IsDir() {
		return "", false, fmt.Errorf("not a regular executable file: %s", binPath)
	}
	probeCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(probeCtx, binPath, "--version")
	cmd.Env = scrubbedBlenderEnv()
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", false, fmt.Errorf("blender --version failed: %w", err)
	}
	m := versionPattern.FindSubmatch(out)
	if len(m) < 3 {
		return "", false, fmt.Errorf("unrecognized blender --version output")
	}
	major, _ := strconv.Atoi(string(m[1]))
	minor, _ := strconv.Atoi(string(m[2]))
	patch := "0"
	if len(m) >= 4 && len(m[3]) > 0 {
		patch = string(m[3])
	}
	ver := fmt.Sprintf("%d.%d.%s", major, minor, patch)
	compatible := major >= 4 || (major == 3 && minor >= 6)
	return ver, compatible, nil
}

func scrubbedBlenderEnv() []string {
	keep := map[string]bool{
		"PATH": true, "SYSTEMROOT": true, "WINDIR": true, "COMSPEC": true,
		"TEMP": true, "TMP": true, "HOME": true, "USERPROFILE": true, "APPDATA": true,
		"LOCALAPPDATA": true, "XDG_RUNTIME_DIR": true,
	}
	var env []string
	for _, kv := range os.Environ() {
		idx := strings.IndexByte(kv, '=')
		if idx <= 0 {
			continue
		}
		k := strings.ToUpper(kv[:idx])
		if keep[k] {
			env = append(env, kv)
		}
	}
	// Explicitly isolate from user scripts and outbound HTTP proxies.
	env = append(env, "BLENDER_USER_SCRIPTS=", "HTTP_PROXY=", "HTTPS_PROXY=", "NO_PROXY=*")
	return env
}

func standardBlenderPaths() []string {
	switch runtime.GOOS {
	case "windows":
		var out []string
		for _, base := range []string{`C:\Program Files\Blender Foundation`, `C:\Program Files (x86)\Blender Foundation`} {
			entries, err := os.ReadDir(base)
			if err != nil {
				continue
			}
			for _, e := range entries {
				if e.IsDir() {
					out = append(out, filepath.Join(base, e.Name(), "blender.exe"))
				}
			}
		}
		return out
	case "darwin":
		return []string{"/Applications/Blender.app/Contents/MacOS/Blender"}
	default:
		return []string{"/usr/bin/blender", "/usr/local/bin/blender", "/snap/bin/blender"}
	}
}

func truncateStr(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
