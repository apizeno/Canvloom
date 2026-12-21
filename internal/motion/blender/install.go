package blender

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	// Pinned official Blender 4.2.23 LTS Windows x64 portable archive & official SHA-256
	// verified against https://download.blender.org/release/Blender4.2/blender-4.2.23.sha256.
	PinnedOfficialVersion        = "4.2.23 LTS"
	PinnedWindowsDownloadURL     = "https://download.blender.org/release/Blender4.2/blender-4.2.23-windows-x64.zip"
	PinnedWindowsOfficialSHA256  = "82e791475779a7342424a480bdde9a20b43710da9264c60346125aa16cd910cb"
	PinnedWindowsExpectedBytes   = int64(383193007)
	PinnedWindowsExpectedDiskMB  = 930
	MaxOfficialInstallerZipBytes = int64(600 * 1024 * 1024)
)

var (
	ErrInstallNotSupported     = errors.New("online Blender installation is not supported in this deployment mode")
	ErrInstallAlreadyRunning   = errors.New("a Blender installation is already in progress")
	ErrCannotUninstallExternal = errors.New("refusing to uninstall external user-installed Blender; only Canvloom-managed extensions can be removed")
)

// InstallProgress tracks controlled, cancellable on-demand installation state.
type InstallProgress struct {
	Status          string `json:"status"` // idle | downloading | verifying | extracting | installed | failed | canceled
	ProgressPct     int    `json:"progressPct"`
	DownloadedBytes int64  `json:"downloadedBytes"`
	TotalBytes      int64  `json:"totalBytes"`
	OfficialSHA256  string `json:"officialSha256,omitempty"`
	Error           string `json:"error,omitempty"`
}

// DeploymentInfo clarifies local vs Docker/remote installation boundaries (M5).
type DeploymentInfo struct {
	Mode                   string `json:"mode"` // local_windows | local_darwin | local_linux | docker_container | remote_server
	OnlineInstallSupported bool   `json:"onlineInstallSupported"`
	AdminGuidance          string `json:"adminGuidance"`
}

// DetectDeploymentInfo inspects OS and container/env markers to honestly report online install support.
func DetectDeploymentInfo() DeploymentInfo {
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return DeploymentInfo{
			Mode:                   "docker_container",
			OnlineInstallSupported: false,
			AdminGuidance:          "Docker deployment detected: do not download Blender from browser UI. Mount an optional external blender-worker sidecar or host volume and set CANVLOOM_ENABLE_BLENDER_EXTENSION=true + CANVLOOM_BLENDER_EXECUTABLE.",
		}
	}
	if strings.EqualFold(strings.TrimSpace(os.Getenv("CANVLOOM_ENV")), "production") {
		return DeploymentInfo{
			Mode:                   "remote_server",
			OnlineInstallSupported: false,
			AdminGuidance:          "Remote production server detected: online browser-triggered installation is disabled. Install official Blender 4.2 LTS on the server worker host, verify SHA-256, and configure CANVLOOM_ENABLE_BLENDER_EXTENSION=true + CANVLOOM_BLENDER_EXECUTABLE + CANVLOOM_BLENDER_ADMIN_TOKEN.",
		}
	}
	switch runtime.GOOS {
	case "windows":
		return DeploymentInfo{
			Mode:                   "local_windows",
			OnlineInstallSupported: true,
			AdminGuidance:          "Local Windows host: set CANVLOOM_ENABLE_BLENDER_EXTENSION=true to enable managed portable Blender 4.2.23 LTS install (verified SHA-256) into data/extensions/blender/ without modifying system PATH.",
		}
	case "darwin":
		return DeploymentInfo{
			Mode:                   "local_darwin",
			OnlineInstallSupported: false,
			AdminGuidance:          "Local macOS host: install official Blender 4.2 LTS into /Applications/Blender.app, verify SHA-256, then set CANVLOOM_ENABLE_BLENDER_EXTENSION=true.",
		}
	default:
		return DeploymentInfo{
			Mode:                   "local_linux",
			OnlineInstallSupported: false,
			AdminGuidance:          "Local Linux host: install official Blender 4.2 LTS via your package manager or official tar.xz into /usr/local/bin/blender, verify SHA-256, then set CANVLOOM_ENABLE_BLENDER_EXTENSION=true.",
		}
	}
}

// IsManagedPath reports whether targetPath resides strictly inside Canvloom's managed extension directory.
func (w *Worker) IsManagedPath(targetPath string) bool {
	w.mu.RLock()
	managedDir := w.managedExtDir
	w.mu.RUnlock()
	if managedDir == "" || strings.TrimSpace(targetPath) == "" {
		return false
	}
	realTarget, err1 := filepath.EvalSymlinks(filepath.Clean(targetPath))
	realManaged, err2 := filepath.EvalSymlinks(filepath.Clean(managedDir))
	if err1 != nil || err2 != nil {
		return false
	}
	return isWithinDir(realTarget, realManaged)
}

// GetInstallProgress returns a thread-safe snapshot of the current installation state.
func (w *Worker) GetInstallProgress() InstallProgress {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.installProgress
}

// CancelInstall cancels an in-progress managed Blender download/install.
func (w *Worker) CancelInstall() InstallProgress {
	w.mu.Lock()
	cancel := w.installCancel
	if cancel != nil {
		cancel()
		w.installCancel = nil
		w.installProgress.Status = "canceled"
		w.installProgress.Error = "Installation canceled by user"
	}
	snap := w.installProgress
	w.mu.Unlock()
	return snap
}

// StartManagedInstall launches a controlled, cancellable official Blender portable install
// into Canvloom's managed directory (<dataDir>/extensions/blender/4.2.23/) with strict SHA-256 verification.
// Only permitted on supported local hosts with host-admin authorization and explicit user confirmation.
func (w *Worker) StartManagedInstall(ctx context.Context) (InstallProgress, error) {
	if !IsHostAdminEnabled() {
		return w.GetInstallProgress(), ErrBlenderDisabled
	}
	dep := DetectDeploymentInfo()
	if !dep.OnlineInstallSupported {
		return w.GetInstallProgress(), fmt.Errorf("%w (%s): %s", ErrInstallNotSupported, dep.Mode, dep.AdminGuidance)
	}
	w.mu.Lock()
	if w.managedExtDir == "" {
		w.mu.Unlock()
		return w.GetInstallProgress(), fmt.Errorf("%w: managed extension directory is not configured", ErrInstallNotSupported)
	}
	if w.installCancel != nil {
		snap := w.installProgress
		w.mu.Unlock()
		return snap, ErrInstallAlreadyRunning
	}
	runCtx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	w.installCancel = cancel
	w.installProgress = InstallProgress{
		Status:         "downloading",
		ProgressPct:    0,
		TotalBytes:     PinnedWindowsExpectedBytes,
		OfficialSHA256: PinnedWindowsOfficialSHA256,
	}
	managedDir := w.managedExtDir
	snap := w.installProgress
	w.mu.Unlock()

	go w.runManagedWindowsInstall(runCtx, managedDir)
	return snap, nil
}

func (w *Worker) runManagedWindowsInstall(ctx context.Context, managedDir string) {
	defer func() {
		w.mu.Lock()
		if w.installCancel != nil {
			w.installCancel()
			w.installCancel = nil
		}
		w.mu.Unlock()
	}()

	setFail := func(status, msg string) {
		w.mu.Lock()
		w.installProgress.Status = status
		w.installProgress.Error = msg
		w.mu.Unlock()
	}

	if err := os.MkdirAll(managedDir, 0o755); err != nil {
		setFail("failed", fmt.Sprintf("create managed dir: %v", err))
		return
	}
	tmpZip := filepath.Join(managedDir, "blender-4.2.23-windows-x64.zip.part")
	defer os.Remove(tmpZip)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, PinnedWindowsDownloadURL, nil)
	if err != nil {
		setFail("failed", fmt.Sprintf("build download request: %v", err))
		return
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			setFail("canceled", "Installation canceled by user")
		} else {
			setFail("failed", fmt.Sprintf("official blender.org download failed: %v", err))
		}
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		setFail("failed", fmt.Sprintf("official download returned HTTP %d", resp.StatusCode))
		return
	}

	outFile, err := os.OpenFile(tmpZip, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		setFail("failed", fmt.Sprintf("create temp archive: %v", err))
		return
	}
	hasher := sha256.New()
	total := resp.ContentLength
	if total <= 0 {
		total = PinnedWindowsExpectedBytes
	}
	buf := make([]byte, 256*1024)
	var downloaded int64
	for {
		n, rErr := resp.Body.Read(buf)
		if n > 0 {
			downloaded += int64(n)
			if downloaded > MaxOfficialInstallerZipBytes {
				_ = outFile.Close()
				setFail("failed", "downloaded archive exceeded maximum expected size ceiling")
				return
			}
			if _, wErr := outFile.Write(buf[:n]); wErr != nil {
				_ = outFile.Close()
				setFail("failed", fmt.Sprintf("write temp archive: %v", wErr))
				return
			}
			_, _ = hasher.Write(buf[:n])
			pct := int((downloaded * 85) / total)
			if pct > 85 {
				pct = 85
			}
			w.mu.Lock()
			w.installProgress.DownloadedBytes = downloaded
			w.installProgress.TotalBytes = total
			w.installProgress.ProgressPct = pct
			w.mu.Unlock()
		}
		if rErr == io.EOF {
			break
		}
		if rErr != nil {
			_ = outFile.Close()
			if errors.Is(ctx.Err(), context.Canceled) {
				setFail("canceled", "Installation canceled by user")
			} else {
				setFail("failed", fmt.Sprintf("download interrupted: %v", rErr))
			}
			return
		}
	}
	_ = outFile.Close()

	w.mu.Lock()
	w.installProgress.Status = "verifying"
	w.installProgress.ProgressPct = 90
	w.mu.Unlock()

	actualSHA := hex.EncodeToString(hasher.Sum(nil))
	if !strings.EqualFold(actualSHA, PinnedWindowsOfficialSHA256) {
		setFail("failed", fmt.Sprintf("SHA-256 verification failed (expected %s, got %s)", PinnedWindowsOfficialSHA256, actualSHA))
		return
	}

	w.mu.Lock()
	w.installProgress.Status = "extracting"
	w.installProgress.ProgressPct = 94
	w.mu.Unlock()

	destDir := filepath.Join(managedDir, "4.2.23")
	_ = os.RemoveAll(destDir)
	if err := extractZipSafely(ctx, tmpZip, destDir); err != nil {
		_ = os.RemoveAll(destDir)
		setFail("failed", fmt.Sprintf("extract archive failed: %v", err))
		return
	}

	w.mu.Lock()
	w.installProgress.Status = "installed"
	w.installProgress.ProgressPct = 100
	w.installProgress.Error = ""
	w.enabled = true
	w.mu.Unlock()
}

// UninstallManaged removes ONLY Canvloom-managed Blender installations under <dataDir>/extensions/blender/.
// Refuses to touch external user-installed Blender directories (M5 safety invariant).
func (w *Worker) UninstallManaged(ctx context.Context) (ExtensionStatus, error) {
	if !IsHostAdminEnabled() {
		return w.Detect(ctx, ""), ErrBlenderDisabled
	}
	st := w.Detect(ctx, "")
	w.mu.RLock()
	managedDir := w.managedExtDir
	w.mu.RUnlock()
	if managedDir == "" {
		return st, ErrCannotUninstallExternal
	}
	if st.Installed && !st.ManagedInstall {
		// Check if there are any managed files at all; if active install is external and no managed dir exists, refuse.
		if _, err := os.Stat(managedDir); os.IsNotExist(err) {
			return st, ErrCannotUninstallExternal
		}
	}
	if err := os.RemoveAll(managedDir); err != nil {
		return w.Detect(ctx, ""), fmt.Errorf("remove managed blender extension dir: %w", err)
	}
	w.mu.Lock()
	if w.configuredPath != "" && strings.HasPrefix(strings.ToLower(filepath.Clean(w.configuredPath)), strings.ToLower(filepath.Clean(managedDir))) {
		w.configuredPath = ""
	}
	w.installProgress = InstallProgress{Status: "idle"}
	w.mu.Unlock()
	return w.Detect(ctx, ""), nil
}

func extractZipSafely(ctx context.Context, zipPath, destDir string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()

	cleanDest := filepath.Clean(destDir)
	if err := os.MkdirAll(cleanDest, 0o755); err != nil {
		return err
	}
	for _, f := range zr.File {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		targetPath := filepath.Join(cleanDest, filepath.FromSlash(f.Name))
		if !isWithinDir(targetPath, cleanDest) && filepath.Clean(targetPath) != cleanDest {
			return fmt.Errorf("blocked zip-slip entry: %s", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(targetPath, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(targetPath), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(targetPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, f.Mode())
		if err != nil {
			_ = rc.Close()
			return err
		}
		_, cpErr := io.Copy(out, rc)
		_ = out.Close()
		_ = rc.Close()
		if cpErr != nil {
			return cpErr
		}
	}
	return nil
}
