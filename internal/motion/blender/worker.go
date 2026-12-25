package blender

import (
	"bytes"
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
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
	MaxBlenderLogBytes       = 16 * 1024
	MaxBlenderRequestBytes   = 64 * 1024

	EnvEnableBlenderExtension = "CANVLOOM_ENABLE_BLENDER_EXTENSION"
	EnvBlenderExecutable      = "CANVLOOM_BLENDER_EXECUTABLE"
	EnvBlenderAdminToken      = "CANVLOOM_BLENDER_ADMIN_TOKEN"

	TrustBoundaryDisclosure = "External host subprocess with isolated temp directory, scrubbed proxy/script env vars, and hard context timeout; NOT an OS-level network or filesystem sandbox. Host-admin authorization required."
)

var (
	ErrBlenderUnavailable  = errors.New("blender external tool is not installed or unavailable")
	ErrBlenderDisabled     = errors.New("blender extension is disabled (requires host-admin authorization)")
	ErrBlenderUntrustedBin = errors.New("blender executable path is not within host-trusted locations")
	ErrBlenderBusy         = errors.New("blender worker is busy (max 1 concurrent export)")
	ErrInvalidSpec         = errors.New("invalid declarative blender assembly spec")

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

// ExtensionStatus reports real Blender detection, version compatibility, trust boundary, and extension state.
type ExtensionStatus struct {
	ID                  string              `json:"id"`
	Name                string              `json:"name"`
	Installed           bool                `json:"installed"`
	Available           bool                `json:"available"`
	Enabled             bool                `json:"enabled"`
	HostAdminAuthorized bool                `json:"hostAdminAuthorized"`
	ExecutablePath      string              `json:"executablePath,omitempty"`
	ExecutableSHA256    string              `json:"executableSha256,omitempty"`
	Version             string              `json:"version,omitempty"`
	Compatible          bool                `json:"compatible"`
	ManagedInstall      bool                `json:"managedInstall"`
	Source              string              `json:"source"` // env_admin | managed_ext_dir | standard_dir | path | not_installed
	Reason              string              `json:"reason,omitempty"`
	TrustBoundary       string              `json:"trustBoundary"`
	Deployment          DeploymentInfo      `json:"deployment"`
	InstallProgress     InstallProgress     `json:"installProgress"`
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
	ExecutableSHA256     string               `json:"executableSha256"`
	ColdStartAndExportMs int64                `json:"coldStartAndExportMs"`
	PartNodeNames        []string             `json:"partNodeNames"`
}

// Worker manages optional external Blender detection and controlled declarative GLB export.
// Security (P0-26):
//   - Disabled by default; requires explicit host-admin gate (CANVLOOM_ENABLE_BLENDER_EXTENSION=true).
//   - Untrusted arbitrary executable paths from HTTP callers are NEVER executed (not even --version).
//   - Single-concurrency semaphore + bounded output/log sizes + hard context timeout.
type Worker struct {
	mu              sync.RWMutex
	enabled         bool
	configuredPath  string
	managedExtDir   string
	timeout         time.Duration
	sem             chan struct{}
	installProgress InstallProgress
	installCancel   context.CancelFunc
}

func NewWorker(dataDir ...string) *Worker {
	managedDir := ""
	if len(dataDir) > 0 && strings.TrimSpace(dataDir[0]) != "" {
		managedDir = filepath.Join(strings.TrimSpace(dataDir[0]), "extensions", "blender")
	}
	hostAuthorized := IsHostAdminEnabled()
	envPath := strings.TrimSpace(os.Getenv(EnvBlenderExecutable))
	return &Worker{
		enabled:         hostAuthorized, // Default OFF unless explicitly authorized by host admin env!
		configuredPath:  envPath,
		managedExtDir:   managedDir,
		timeout:         DefaultExportTimeout,
		sem:             make(chan struct{}, 1),
		installProgress: InstallProgress{Status: "idle"},
	}
}

// IsHostAdminEnabled reports whether the host administrator explicitly enabled the optional Blender extension.
func IsHostAdminEnabled() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(EnvEnableBlenderExtension)))
	return v == "1" || v == "true" || v == "yes"
}

// SetTimeoutForTest allows tests to bound execution timeout cleanly.
func (w *Worker) SetTimeout(d time.Duration) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if d > 0 && d <= MaxExportTimeout {
		w.timeout = d
	}
}

func DefaultOfficialInstallSpec() OfficialInstallSpec {
	url := "https://download.blender.org/release/Blender4.2/blender-4.2.9-linux-x64.tar.xz"
	dlMB := 340
	diskMB := 1050
	switch runtime.GOOS {
	case "windows":
		url = PinnedWindowsDownloadURL
		dlMB = 366
		diskMB = PinnedWindowsExpectedDiskMB
	case "darwin":
		url = "https://download.blender.org/release/Blender4.2/blender-4.2.23-macos-arm64.dmg"
		dlMB = 360
		diskMB = 1050
	}
	return OfficialInstallSpec{
		RecommendedVersion:         PinnedOfficialVersion,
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

// ValidateTrustedExecutablePath canonicalizes candidatePath (EvalSymlinks + Clean), verifies it is
// a regular executable named blender(.exe), and enforces that it resides strictly inside host-trusted
// locations (host-admin CANVLOOM_BLENDER_EXECUTABLE, managed extension dir, or standard OS install dirs).
// Untrusted paths are rejected BEFORE any subprocess is ever spawned (P0-26).
func (w *Worker) ValidateTrustedExecutablePath(candidatePath string) (string, string, error) {
	raw := strings.TrimSpace(candidatePath)
	if raw == "" {
		return "", "", fmt.Errorf("%w: empty executable path", ErrBlenderUntrustedBin)
	}
	if strings.ContainsAny(raw, "\x00\r\n;|&$`<>") {
		return "", "", fmt.Errorf("%w: illegal characters in path", ErrBlenderUntrustedBin)
	}
	absPath, err := filepath.Abs(filepath.Clean(raw))
	if err != nil {
		return "", "", fmt.Errorf("%w: cannot resolve path: %v", ErrBlenderUntrustedBin, err)
	}
	realPath, err := filepath.EvalSymlinks(absPath)
	if err != nil {
		return "", "", fmt.Errorf("%w: path does not exist or cannot resolve symlinks", ErrBlenderUntrustedBin)
	}
	info, err := os.Stat(realPath)
	if err != nil || info.IsDir() || !info.Mode().IsRegular() {
		return "", "", fmt.Errorf("%w: target is not a regular file", ErrBlenderUntrustedBin)
	}

	base := filepath.Base(realPath)
	if runtime.GOOS == "windows" {
		if !strings.EqualFold(base, "blender.exe") {
			return "", "", fmt.Errorf("%w: executable basename %q must be blender.exe", ErrBlenderUntrustedBin, base)
		}
	} else {
		if base != "blender" && base != "Blender" {
			return "", "", fmt.Errorf("%w: executable basename %q must be blender", ErrBlenderUntrustedBin, base)
		}
	}

	// Enforce host-trusted location allowlist.
	trusted := false
	if adminEnv := strings.TrimSpace(os.Getenv(EnvBlenderExecutable)); adminEnv != "" {
		if adminReal, err := filepath.EvalSymlinks(filepath.Clean(adminEnv)); err == nil && samePath(realPath, adminReal) {
			trusted = true
		}
	}
	w.mu.RLock()
	managedDir := w.managedExtDir
	w.mu.RUnlock()
	if !trusted && managedDir != "" {
		if managedReal, err := filepath.EvalSymlinks(managedDir); err == nil && isWithinDir(realPath, managedReal) {
			trusted = true
		}
	}
	if !trusted {
		for _, stdDir := range standardBlenderRootDirs() {
			if stdReal, err := filepath.EvalSymlinks(stdDir); err == nil && isWithinDir(realPath, stdReal) {
				trusted = true
				break
			}
		}
	}
	if !trusted {
		return "", "", fmt.Errorf("%w: %q is outside host-trusted Blender installation directories", ErrBlenderUntrustedBin, realPath)
	}

	shaHex, err := fileSHA256(realPath)
	if err != nil {
		return "", "", fmt.Errorf("%w: failed to hash executable: %v", ErrBlenderUntrustedBin, err)
	}
	return realPath, shaHex, nil
}

// Configure updates optional external Blender path and enabled flag.
// Requires host-admin authorization; untrusted paths are rejected BEFORE spawning any subprocess.
func (w *Worker) Configure(ctx context.Context, enabled *bool, executablePath *string) (ExtensionStatus, error) {
	if !IsHostAdminEnabled() {
		return w.Detect(ctx, ""), ErrBlenderDisabled
	}
	if executablePath != nil {
		cleaned := strings.TrimSpace(*executablePath)
		if cleaned != "" {
			realPath, _, err := w.ValidateTrustedExecutablePath(cleaned)
			if err != nil {
				return w.Detect(ctx, ""), err
			}
			if _, _, err := probeBlenderBinary(ctx, realPath); err != nil {
				return w.Detect(ctx, ""), fmt.Errorf("verified blender --version probe failed: %w", err)
			}
			cleaned = realPath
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

// Detect checks whether a host-trusted external Blender installation is present and compatible.
// Never downloads or installs any software, and NEVER executes untrusted paths.
func (w *Worker) Detect(ctx context.Context, overridePath string) ExtensionStatus {
	hostAuthorized := IsHostAdminEnabled()
	w.mu.RLock()
	enabled := w.enabled && hostAuthorized
	cfgPath := w.configuredPath
	managedDir := w.managedExtDir
	installProg := w.installProgress
	w.mu.RUnlock()

	st := ExtensionStatus{
		ID:                  "blender",
		Name:                "Blender (External Optional 3D Asset Worker)",
		Enabled:             enabled,
		HostAdminAuthorized: hostAuthorized,
		Source:              "not_installed",
		Reason:              "blender_not_installed",
		TrustBoundary:       TrustBoundaryDisclosure,
		Deployment:          DetectDeploymentInfo(),
		InstallProgress:     installProg,
		OfficialInstallSpec: DefaultOfficialInstallSpec(),
	}

	if !hostAuthorized {
		st.Available = false
		st.Enabled = false
		st.Reason = "host_admin_disabled"
		return st
	}

	type candEntry struct {
		path   string
		source string
	}
	var candidates []candEntry
	if p := strings.TrimSpace(overridePath); p != "" {
		candidates = append(candidates, candEntry{p, "configured"})
	}
	if envP := strings.TrimSpace(os.Getenv(EnvBlenderExecutable)); envP != "" {
		candidates = append(candidates, candEntry{envP, "env_admin"})
	}
	if cfgPath != "" {
		candidates = append(candidates, candEntry{cfgPath, "configured"})
	}
	if managedDir != "" {
		for _, mp := range scanManagedBlenderBins(managedDir) {
			candidates = append(candidates, candEntry{mp, "managed_ext_dir"})
		}
	}
	for _, stdPath := range standardBlenderPaths() {
		candidates = append(candidates, candEntry{stdPath, "standard_dir"})
	}

	for _, cand := range candidates {
		realPath, shaHex, err := w.ValidateTrustedExecutablePath(cand.path)
		if err != nil {
			continue
		}
		ver, compat, err := probeBlenderBinary(ctx, realPath)
		if err != nil {
			continue
		}
		st.Installed = true
		st.ExecutablePath = realPath
		st.ExecutableSHA256 = shaHex
		st.Version = ver
		st.Compatible = compat
		st.ManagedInstall = w.IsManagedPath(realPath)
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
// directory with strict concurrency, timeout/cancellation, output/log caps, and GLB governance validation.
func (w *Worker) ExportAssemblyGLB(ctx context.Context, sp ParametricAssemblySpec) (*ExportResult, error) {
	if !IsHostAdminEnabled() {
		return nil, ErrBlenderDisabled
	}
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

	// Enforce bounded concurrency (max 1 concurrent Blender export).
	select {
	case w.sem <- struct{}{}:
		defer func() { <-w.sem }()
	default:
		return nil, ErrBlenderBusy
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
	stderrCap := &limitedBuffer{max: MaxBlenderLogBytes}
	stdoutCap := &limitedBuffer{max: MaxBlenderLogBytes}
	cmd.Stderr = stderrCap
	cmd.Stdout = stdoutCap

	if err := cmd.Run(); err != nil {
		if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
			return nil, fmt.Errorf("blender export timed out after %s", timeout)
		}
		if errors.Is(runCtx.Err(), context.Canceled) {
			return nil, fmt.Errorf("blender export canceled: %w", runCtx.Err())
		}
		return nil, fmt.Errorf("blender export failed: %w (stderr: %s)", err, truncateStr(stderrCap.String(), 400))
	}
	elapsedMs := time.Since(start).Milliseconds()

	info, err := os.Stat(outGLBPath)
	if err != nil {
		return nil, fmt.Errorf("stat generated GLB output: %w", err)
	}
	if info.Size() > asset.MaxGLBBytes {
		return nil, fmt.Errorf("generated GLB size %d exceeds %d byte limit", info.Size(), asset.MaxGLBBytes)
	}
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
		ExecutableSHA256:     st.ExecutableSHA256,
		ColdStartAndExportMs: elapsedMs,
		PartNodeNames:        insp.NodeNames,
	}, nil
}

type limitedBuffer struct {
	buf bytes.Buffer
	max int
}

func (l *limitedBuffer) Write(p []byte) (int, error) {
	if l.buf.Len() < l.max {
		rem := l.max - l.buf.Len()
		if len(p) > rem {
			l.buf.Write(p[:rem])
		} else {
			l.buf.Write(p)
		}
	}
	return len(p), nil
}

func (l *limitedBuffer) String() string { return l.buf.String() }

func probeBlenderBinary(ctx context.Context, binPath string) (string, bool, error) {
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

func fileSHA256(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func samePath(a, b string) bool {
	ca, cb := filepath.Clean(a), filepath.Clean(b)
	if runtime.GOOS == "windows" {
		return strings.EqualFold(ca, cb)
	}
	return ca == cb
}

func isWithinDir(target, rootDir string) bool {
	rel, err := filepath.Rel(rootDir, target)
	if err != nil {
		return false
	}
	if rel == "." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || rel == ".." {
		return false
	}
	return true
}

func scanManagedBlenderBins(managedDir string) []string {
	var out []string
	targetName := "blender"
	if runtime.GOOS == "windows" {
		targetName = "blender.exe"
	}
	_ = filepath.WalkDir(managedDir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if (runtime.GOOS == "windows" && strings.EqualFold(d.Name(), targetName)) || d.Name() == targetName {
			out = append(out, p)
		}
		return nil
	})
	return out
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
	env = append(env, "BLENDER_USER_SCRIPTS=", "HTTP_PROXY=", "HTTPS_PROXY=", "NO_PROXY=*")
	return env
}

func standardBlenderRootDirs() []string {
	switch runtime.GOOS {
	case "windows":
		return []string{`C:\Program Files\Blender Foundation`, `C:\Program Files (x86)\Blender Foundation`}
	case "darwin":
		return []string{"/Applications/Blender.app/Contents/MacOS"}
	default:
		return []string{"/usr/bin", "/usr/local/bin", "/snap/bin"}
	}
}

func standardBlenderPaths() []string {
	switch runtime.GOOS {
	case "windows":
		var out []string
		for _, base := range standardBlenderRootDirs() {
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
