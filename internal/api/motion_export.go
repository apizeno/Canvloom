package api

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/motion/templates"
	"github.com/gin-gonic/gin"
)

const (
	// TemplateAudioVideoDurationToleranceSec enforces the Template-First Roadmap Section 7.1 gate (<= 0.15s).
	TemplateAudioVideoDurationToleranceSec = 0.15
	// LegacySingleAudioDurationToleranceSec preserves backwards compatibility for legacy free-form
	// single-track audio/TTS exports (-shortest) without silently weakening template acceptance gates.
	LegacySingleAudioDurationToleranceSec = 0.35
)

// ExportProbeSummary records verified ffprobe stream facts for exported MP4 artifacts.
type ExportProbeSummary struct {
	ExportEvidenceStatus  string   `json:"exportEvidenceStatus"` // verified_passed | verified_failed | evidence_unavailable
	MissingEvidenceFields []string `json:"missingEvidenceFields,omitempty"`
	Verified              bool     `json:"verified"`
	Width                 int      `json:"width"`
	Height                int      `json:"height"`
	VideoCodec            string   `json:"videoCodec,omitempty"`
	VideoDurationSec      float64  `json:"videoDurationSec,omitempty"`
	HasAudioStream        bool     `json:"hasAudioStream"`
	AudioCodec            string   `json:"audioCodec,omitempty"`
	AudioDurationSec      float64  `json:"audioDurationSec,omitempty"`
	DurationDeltaSec      float64  `json:"durationDeltaSec"`
	RawDurationDeltaSec   float64  `json:"rawDurationDeltaSec,omitempty"`
	DurationToleranceSec  float64  `json:"durationToleranceSec,omitempty"`
	ExportToleranceMode   string   `json:"exportToleranceMode,omitempty"` // template_strict_0.15s | legacy_single_audio_0.35s | silent_video
	DurationConsistentOK  bool     `json:"durationConsistentOk"`
}

// exportGateFailure captures a structured fail-closed FFprobe/export verification failure.
type exportGateFailure struct {
	Code                  string
	ExportEvidenceStatus  string
	DegradedReason        string
	MissingEvidenceFields []string
	DurationDeltaSec      float64
}

// ffprobeRunnerFn is overridable in unit tests to simulate missing binary, exit error, or malformed JSON.
var ffprobeRunnerFn = runRealFFprobe

func runRealFFprobe(ctx context.Context, outPath string) ([]byte, error) {
	ffprobePath, err := exec.LookPath("ffprobe")
	if err != nil {
		return nil, fmt.Errorf("ffprobe_missing: %w", err)
	}
	cmd := exec.CommandContext(ctx, ffprobePath,
		"-v", "error",
		"-show_entries", "stream=codec_type,codec_name,width,height,duration",
		"-of", "json",
		outPath,
	)
	return cmd.Output()
}

// EvaluateExportProbeGate deterministically evaluates raw ffprobe JSON output using the strict
// template audio/video duration tolerance (<= 0.15s) by default.
func EvaluateExportProbeGate(
	probeOut []byte,
	probeErr error,
	expectAudio bool,
	expectedAudioCodec string,
) (ExportProbeSummary, *exportGateFailure) {
	mode := "silent_video"
	tol := 0.0
	if expectAudio {
		mode = "template_strict_0.15s"
		tol = TemplateAudioVideoDurationToleranceSec
	}
	return EvaluateExportProbeGateWithTolerance(probeOut, probeErr, expectAudio, expectedAudioCodec, tol, mode)
}

// EvaluateExportProbeGateWithTolerance deterministically evaluates raw ffprobe JSON output and enforces
// fail-closed gating against the explicit duration tolerance contract for the selected export mode.
func EvaluateExportProbeGateWithTolerance(
	probeOut []byte,
	probeErr error,
	expectAudio bool,
	expectedAudioCodec string,
	maxDurationDeltaSec float64,
	toleranceMode string,
) (ExportProbeSummary, *exportGateFailure) {
	if probeErr != nil {
		code := "ffprobe_execution_failed"
		if strings.Contains(probeErr.Error(), "ffprobe_missing") {
			code = "ffprobe_missing"
		}
		return ExportProbeSummary{
				ExportEvidenceStatus:  "evidence_unavailable",
				MissingEvidenceFields: []string{"videoStream", "videoDurationSec", "audioStream"},
				Verified:              false,
				DurationConsistentOK:  false,
			}, &exportGateFailure{
				Code:                  code,
				ExportEvidenceStatus:  "evidence_unavailable",
				DegradedReason:        probeErr.Error(),
				MissingEvidenceFields: []string{"videoStream", "videoDurationSec", "audioStream"},
			}
	}

	var raw struct {
		Streams []struct {
			CodecType string `json:"codec_type"`
			CodecName string `json:"codec_name"`
			Width     int    `json:"width"`
			Height    int    `json:"height"`
			Duration  string `json:"duration"`
		} `json:"streams"`
	}
	if err := json.Unmarshal(probeOut, &raw); err != nil {
		return ExportProbeSummary{
				ExportEvidenceStatus:  "verified_failed",
				MissingEvidenceFields: []string{"ffprobeJson"},
				Verified:              false,
				DurationConsistentOK:  false,
			}, &exportGateFailure{
				Code:                  "ffprobe_invalid_json",
				ExportEvidenceStatus:  "verified_failed",
				DegradedReason:        "ffprobe output could not be parsed as JSON: " + err.Error(),
				MissingEvidenceFields: []string{"ffprobeJson"},
			}
	}

	var sum ExportProbeSummary
	hasVideo := false
	for _, s := range raw.Streams {
		d, _ := strconv.ParseFloat(strings.TrimSpace(s.Duration), 64)
		if s.CodecType == "video" {
			hasVideo = true
			sum.Width = s.Width
			sum.Height = s.Height
			sum.VideoCodec = strings.ToLower(strings.TrimSpace(s.CodecName))
			sum.VideoDurationSec = d
		} else if s.CodecType == "audio" {
			sum.HasAudioStream = true
			sum.AudioCodec = strings.ToLower(strings.TrimSpace(s.CodecName))
			sum.AudioDurationSec = d
		}
	}

	if !hasVideo || sum.Width <= 0 || sum.Height <= 0 || sum.VideoDurationSec <= 0 {
		missing := []string{}
		if !hasVideo {
			missing = append(missing, "videoStream")
		}
		if sum.Width <= 0 || sum.Height <= 0 {
			missing = append(missing, "videoDimensions")
		}
		if sum.VideoDurationSec <= 0 {
			missing = append(missing, "videoDurationSec")
		}
		sum.ExportEvidenceStatus = "verified_failed"
		sum.MissingEvidenceFields = missing
		sum.Verified = false
		sum.DurationConsistentOK = false
		return sum, &exportGateFailure{
			Code:                  "invalid_video_stream",
			ExportEvidenceStatus:  "verified_failed",
			DegradedReason:        fmt.Sprintf("video stream invalid or missing (%s)", strings.Join(missing, ",")),
			MissingEvidenceFields: missing,
		}
	}

	if expectAudio {
		if !sum.HasAudioStream {
			sum.ExportEvidenceStatus = "verified_failed"
			sum.MissingEvidenceFields = []string{"audioStream"}
			sum.Verified = false
			sum.DurationConsistentOK = false
			return sum, &exportGateFailure{
				Code:                  "missing_audio_stream",
				ExportEvidenceStatus:  "verified_failed",
				DegradedReason:        "audio stream required but missing from exported MP4",
				MissingEvidenceFields: []string{"audioStream"},
			}
		}
		wantCodec := strings.ToLower(strings.TrimSpace(expectedAudioCodec))
		if wantCodec != "" && sum.AudioCodec != wantCodec {
			sum.ExportEvidenceStatus = "verified_failed"
			sum.Verified = false
			sum.DurationConsistentOK = false
			return sum, &exportGateFailure{
				Code:                 "unexpected_audio_codec",
				ExportEvidenceStatus: "verified_failed",
				DegradedReason:       fmt.Sprintf("expected audio codec %q, got %q", wantCodec, sum.AudioCodec),
			}
		}
		if sum.AudioDurationSec <= 0 {
			sum.ExportEvidenceStatus = "verified_failed"
			sum.MissingEvidenceFields = []string{"audioDurationSec"}
			sum.Verified = false
			sum.DurationConsistentOK = false
			return sum, &exportGateFailure{
				Code:                  "invalid_audio_duration",
				ExportEvidenceStatus:  "verified_failed",
				DegradedReason:        "exported audio stream has non-positive duration",
				MissingEvidenceFields: []string{"audioDurationSec"},
			}
		}
		if maxDurationDeltaSec <= 0 {
			maxDurationDeltaSec = TemplateAudioVideoDurationToleranceSec
		}
		if strings.TrimSpace(toleranceMode) == "" {
			toleranceMode = "template_strict_0.15s"
		}
		sum.DurationToleranceSec = maxDurationDeltaSec
		sum.ExportToleranceMode = toleranceMode
		// P2-01: Evaluate threshold against the RAW unrounded absolute delta (with 1e-9 float64 epsilon)
		// so deltas like 0.1504s NEVER pass a 0.15s gate via premature rounding. Rounding is display-only.
		rawDelta := math.Abs(sum.VideoDurationSec - sum.AudioDurationSec)
		sum.RawDurationDeltaSec = rawDelta
		sum.DurationDeltaSec = math.Round(rawDelta*1000) / 1000
		sum.DurationConsistentOK = rawDelta <= maxDurationDeltaSec+1e-9
		if !sum.DurationConsistentOK {
			sum.ExportEvidenceStatus = "verified_failed"
			sum.Verified = false
			return sum, &exportGateFailure{
				Code:                 "audio_video_duration_mismatch",
				ExportEvidenceStatus: "verified_failed",
				DegradedReason:       fmt.Sprintf("audio/video raw duration delta %.4fs exceeds %.2fs tolerance (%s)", rawDelta, maxDurationDeltaSec, toleranceMode),
				DurationDeltaSec:     sum.DurationDeltaSec,
			}
		}
	} else {
		sum.ExportToleranceMode = "silent_video"
		sum.DurationConsistentOK = true
	}

	sum.ExportEvidenceStatus = "verified_passed"
	sum.Verified = true
	return sum, nil
}

// errAudioSHA256Mismatch indicates that a real audio asset's declared, SQLite, or disk SHA-256 did not match.
var errAudioSHA256Mismatch = fmt.Errorf("audio_sha256_mismatch")

// verifyRealAudioAssetGovernance enforces fail-closed production governance and SHA-256 integrity
// for real audio assets. When requireDeclaredSHA is true (real audioPlan BGM/SFX), declaredSHA256
// must match both the SQLite asset record and the actual disk file SHA-256.
// verifyBuiltinT5OriginalAudio verifies a built-in Canvloom MIT-licensed T5 original audio track
// (`builtin:t5/<fileName>`) fail-closed against `frontend/public/motion/audio/t5/manifest.json`
// and the actual disk file SHA-256.
func (h *Handlers) verifyBuiltinT5OriginalAudio(assetID string, declaredSHA256 string, requireDeclaredSHA bool) (string, error) {
	const prefix = "builtin:t5/"
	fileName := strings.TrimPrefix(assetID, prefix)
	if fileName == "" || strings.Contains(fileName, "/") || strings.Contains(fileName, "\\") || strings.Contains(fileName, "..") {
		return "", fmt.Errorf("invalid builtin audio assetId %q", assetID)
	}
	candidates := []string{
		filepath.Join("frontend", "public", "motion", "audio", "t5"),
		filepath.Join("frontend", "dist", "motion", "audio", "t5"),
		filepath.Join("..", "..", "frontend", "public", "motion", "audio", "t5"),
	}
	var baseDir string
	for _, c := range candidates {
		if st, err := os.Stat(filepath.Join(c, "manifest.json")); err == nil && !st.IsDir() {
			baseDir = c
			break
		}
	}
	if baseDir == "" {
		return "", fmt.Errorf("builtin T5 audio manifest unavailable for %q", assetID)
	}
	manifestBytes, err := os.ReadFile(filepath.Join(baseDir, "manifest.json"))
	if err != nil {
		return "", fmt.Errorf("failed reading builtin T5 audio manifest: %w", err)
	}
	var manifest struct {
		License string `json:"license"`
		Tracks  []struct {
			FileName             string `json:"fileName"`
			License              string `json:"license"`
			CommercialUseAllowed bool   `json:"commercialUseAllowed"`
			MimeType             string `json:"mimeType"`
			SHA256               string `json:"sha256"`
		} `json:"tracks"`
	}
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		return "", fmt.Errorf("invalid builtin T5 audio manifest JSON: %w", err)
	}
	for _, tr := range manifest.Tracks {
		if tr.FileName != fileName {
			continue
		}
		if strings.TrimSpace(tr.License) != "MIT" || !tr.CommercialUseAllowed {
			return "", fmt.Errorf("builtin audio %q lacks verified MIT commercial license", assetID)
		}
		if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(tr.MimeType)), "audio/") {
			return "", fmt.Errorf("builtin audio %q mimeType %q invalid", assetID, tr.MimeType)
		}
		diskPath := filepath.Join(baseDir, fileName)
		data, rErr := os.ReadFile(diskPath)
		if rErr != nil {
			return "", fmt.Errorf("builtin audio %q unreadable: %w", assetID, rErr)
		}
		sum := sha256.Sum256(data)
		actualSHA := hex.EncodeToString(sum[:])
		if !strings.EqualFold(strings.TrimSpace(tr.SHA256), actualSHA) {
			return "", fmt.Errorf("%w: builtin audio %q disk SHA-256 %q != manifest SHA-256 %q", errAudioSHA256Mismatch, assetID, actualSHA, tr.SHA256)
		}
		decl := strings.TrimSpace(declaredSHA256)
		if requireDeclaredSHA || decl != "" {
			if decl == "" || !strings.EqualFold(decl, actualSHA) {
				return "", fmt.Errorf("%w: builtin audio %q declared SHA-256 %q != verified SHA-256 %q", errAudioSHA256Mismatch, assetID, decl, actualSHA)
			}
		}
		absPath, _ := filepath.Abs(diskPath)
		if absPath != "" {
			return absPath, nil
		}
		return diskPath, nil
	}
	return "", fmt.Errorf("builtin audio %q not registered in manifest", assetID)
}

func (h *Handlers) verifyBuiltinUserTemplateAudio(assetID string, declaredSHA256 string, requireDeclaredSHA bool) (string, error) {
	const prefix = "builtin:user_templates/"
	rel := strings.TrimPrefix(assetID, prefix)
	parts := strings.Split(rel, "/")
	if len(parts) != 2 || strings.Contains(rel, "..") || strings.Contains(rel, "\\") {
		return "", fmt.Errorf("invalid builtin user-template audio assetId %q", assetID)
	}
	tplDir, fileName := parts[0], parts[1]
	if tplDir != "star_rain_newyear" && tplDir != "christmas_code_letter" {
		return "", fmt.Errorf("unauthorized builtin user-template audio dir %q", tplDir)
	}
	candidates := []string{
		filepath.Join("frontend", "public", "motion", "audio", "user_templates", tplDir),
		filepath.Join("frontend", "dist", "motion", "audio", "user_templates", tplDir),
		filepath.Join("..", "..", "frontend", "public", "motion", "audio", "user_templates", tplDir),
	}
	var baseDir string
	for _, c := range candidates {
		if st, err := os.Stat(filepath.Join(c, "manifest.json")); err == nil && !st.IsDir() {
			baseDir = c
			break
		}
	}
	if baseDir == "" {
		return "", fmt.Errorf("builtin user-template audio manifest unavailable for %q", assetID)
	}
	manifestBytes, err := os.ReadFile(filepath.Join(baseDir, "manifest.json"))
	if err != nil {
		return "", fmt.Errorf("failed reading user-template audio manifest: %w", err)
	}
	var manifest struct {
		License string `json:"license"`
		Tracks  []struct {
			FileName                        string `json:"fileName"`
			License                         string `json:"license"`
			CommercialUseAllowed            bool   `json:"commercialUseAllowed"`
			OpenSourceRedistributionAllowed bool   `json:"openSourceRedistributionAllowed"`
			MimeType                        string `json:"mimeType"`
			SHA256                          string `json:"sha256"`
		} `json:"tracks"`
	}
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		return "", fmt.Errorf("invalid user-template audio manifest JSON: %w", err)
	}
	for _, tr := range manifest.Tracks {
		if tr.FileName != fileName {
			continue
		}
		if strings.TrimSpace(tr.License) != "MIT" || !tr.CommercialUseAllowed || !tr.OpenSourceRedistributionAllowed {
			return "", fmt.Errorf("builtin user-template audio %q lacks verified MIT commercial & open-source redistribution license", assetID)
		}
		if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(tr.MimeType)), "audio/") {
			return "", fmt.Errorf("builtin user-template audio %q mimeType %q invalid", assetID, tr.MimeType)
		}
		diskPath := filepath.Join(baseDir, fileName)
		data, rErr := os.ReadFile(diskPath)
		if rErr != nil {
			return "", fmt.Errorf("builtin user-template audio %q unreadable: %w", assetID, rErr)
		}
		sum := sha256.Sum256(data)
		actualSHA := hex.EncodeToString(sum[:])
		if !strings.EqualFold(strings.TrimSpace(tr.SHA256), actualSHA) {
			return "", fmt.Errorf("%w: builtin user-template audio %q disk SHA-256 %q != manifest SHA-256 %q", errAudioSHA256Mismatch, assetID, actualSHA, tr.SHA256)
		}
		decl := strings.TrimSpace(declaredSHA256)
		if requireDeclaredSHA || decl != "" {
			if decl == "" || !strings.EqualFold(decl, actualSHA) {
				return "", fmt.Errorf("%w: builtin user-template audio %q declared SHA-256 %q != verified SHA-256 %q", errAudioSHA256Mismatch, assetID, decl, actualSHA)
			}
		}
		absPath, _ := filepath.Abs(diskPath)
		if absPath != "" {
			return absPath, nil
		}
		return diskPath, nil
	}
	return "", fmt.Errorf("builtin user-template audio %q not registered in manifest", assetID)
}

func (h *Handlers) verifyRealAudioAssetGovernance(ctx context.Context, assetID string, declaredSHA256 string, requireDeclaredSHA bool) (string, error) {
	id := strings.TrimSpace(assetID)
	if id == "" {
		return "", fmt.Errorf("empty audio assetId")
	}
	if strings.HasPrefix(id, "builtin:t5/") {
		return h.verifyBuiltinT5OriginalAudio(id, declaredSHA256, requireDeclaredSHA)
	}
	if strings.HasPrefix(id, "builtin:user_templates/") {
		return h.verifyBuiltinUserTemplateAudio(id, declaredSHA256, requireDeclaredSHA)
	}
	if h.assets == nil {
		return "", fmt.Errorf("asset service unavailable")
	}
	data, meta, err := h.assets.ReadBytes(ctx, id)
	if err != nil || meta == nil {
		return "", fmt.Errorf("audio asset %q not found or unreadable", id)
	}
	audioPath, pErr := h.assets.FilePath(meta)
	if pErr != nil {
		return "", fmt.Errorf("audio asset %q file path invalid: %v", id, pErr)
	}
	gov, gErr := h.assets.GetGovernance(ctx, id)
	if gErr != nil || gov == nil {
		return "", fmt.Errorf("audio asset %q lacks governance record", id)
	}
	if gov.UsageClass == asset.UsageReferenceOnly {
		return "", fmt.Errorf("reference_only asset %q is forbidden for audio export", id)
	}
	if gov.UsageClass == asset.UsageSubjectAnchor {
		return "", fmt.Errorf("subject_anchor asset %q is forbidden for audio export", id)
	}
	if gov.UsageClass != asset.UsageProductionAsset {
		return "", fmt.Errorf("audio asset %q usageClass %q is not authorized for production export", id, gov.UsageClass)
	}
	if !gov.Verified {
		return "", fmt.Errorf("audio asset %q has verified=false", id)
	}
	lic := strings.TrimSpace(gov.License)
	licL := strings.ToLower(lic)
	if lic == "" || licL == "user_unverified" || licL == "unknown" || licL == "unverified" || licL == "license_unknown" {
		return "", fmt.Errorf("audio asset %q has empty or unverified license %q", id, lic)
	}
	combinedMeta := strings.ToLower(lic + " " + gov.OriginKind + " " + gov.ProvenanceJSON)
	if strings.Contains(combinedMeta, "synthetic_test_fixture") || strings.Contains(combinedMeta, "not_commercial_audio") {
		return "", fmt.Errorf("asset %q is marked synthetic_test_fixture and cannot be used as real licensed audio", id)
	}
	if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(meta.MimeType)), "audio/") {
		return "", fmt.Errorf("asset %q mimeType %q is not an audio asset", id, meta.MimeType)
	}
	sum := sha256.Sum256(data)
	actualSHA := hex.EncodeToString(sum[:])
	dbSHA := strings.TrimSpace(meta.SHA256)
	if dbSHA == "" || !strings.EqualFold(dbSHA, actualSHA) {
		return "", fmt.Errorf("%w: audio asset %q disk SHA-256 %q does not match SQLite record %q", errAudioSHA256Mismatch, id, actualSHA, dbSHA)
	}
	decl := strings.TrimSpace(declaredSHA256)
	if requireDeclaredSHA || decl != "" {
		if decl == "" || !strings.EqualFold(decl, actualSHA) || !strings.EqualFold(decl, dbSHA) {
			return "", fmt.Errorf("%w: audio asset %q declared SHA-256 %q does not match verified disk/SQLite SHA-256 %q", errAudioSHA256Mismatch, id, decl, actualSHA)
		}
	}
	if strings.TrimSpace(gov.ProvenanceJSON) != "" {
		var prov struct {
			SHA256 string `json:"sha256"`
		}
		if json.Unmarshal([]byte(gov.ProvenanceJSON), &prov) == nil && strings.TrimSpace(prov.SHA256) != "" {
			if !strings.EqualFold(strings.TrimSpace(prov.SHA256), actualSHA) {
				return "", fmt.Errorf("%w: audio asset %q governance provenance SHA-256 %q does not match disk SHA-256 %q", errAudioSHA256Mismatch, id, prov.SHA256, actualSHA)
			}
		}
	}
	return audioPath, nil
}

func (h *Handlers) MotionCapabilities(c *gin.Context) {
	_, ffmpegErr := exec.LookPath("ffmpeg")
	_, ffprobeErr := exec.LookPath("ffprobe")
	c.JSON(http.StatusOK, gin.H{
		"ffmpegAvailable":   ffmpegErr == nil,
		"ffprobeAvailable":  ffprobeErr == nil,
		"maxFps":            30,
		"supportedProfiles": []string{"540p24", "1080p30"},
	})
}

type motionExportReq struct {
	Frames                     []string                     `json:"frames"`
	FPS                        int                          `json:"fps"`
	AudioAssetID               string                       `json:"audioAssetId"`
	AudioPlan                  *templates.TemplateAudioPlan `json:"audioPlan,omitempty"`
	AllowSyntheticAudioFixture bool                         `json:"allowSyntheticAudioFixture,omitempty"`
	RequireAudio               bool                         `json:"requireAudio,omitempty"`
	TemplateID                 string                       `json:"templateId,omitempty"`
	ExportMode                 string                       `json:"exportMode,omitempty"` // template_strict | legacy_single_audio
	Title                      string                       `json:"title"`
}

var safeFileRe = regexp.MustCompile(`[^\w-]+`)

type resolvedSFXTrack struct {
	Cue        templates.TemplateAudioAssetRef
	SourceKind string // licensed_file | synthetic_test_tone | silence
	FilePath   string
	FreqHz     int
}

type resolvedAudioPlan struct {
	HasAudio          bool
	BGMSourceKind     string // "" | licensed_file | synthetic_test_tone | silence
	BGMFilePath       string
	BGMSlot           templates.TemplateAudioAssetRef
	SFXTracks         []resolvedSFXTrack
	AudioStatus       string
	LicensedBgmCount  int
	LicensedSfxCount  int
	SyntheticSfxCount int
	SkippedSfxCount   int
	AudioFixtureTags  []string
	DegradedReasons   []string
}

type audioPlanGateError struct {
	HTTPStatus  int
	Code        string
	AudioStatus string
	Message     string
}

func isPlaceholderAudioKind(kind string) bool {
	k := strings.TrimSpace(kind)
	return k == "synthetic_test_tone" || k == "silence"
}

// resolveAudioPlanForExport validates BGM and every SFXCue against fail-closed governance BEFORE FFmpeg runs,
// strictly enforces opt-in synthetic fixture rules (never implicitly generating sine tones when disallowed),
// and computes honest audio status & track counters.
func (h *Handlers) resolveAudioPlanForExport(
	ctx context.Context,
	plan templates.TemplateAudioPlan,
	videoDurSec float64,
	allowSynthetic bool,
	requireAudio bool,
) (*resolvedAudioPlan, *audioPlanGateError) {
	if err := templates.ValidateAudioPlan(plan, math.Max(videoDurSec, plan.BGMSlot.DurationSec)); err != nil {
		return nil, &audioPlanGateError{
			HTTPStatus:  http.StatusBadRequest,
			Code:        "invalid_audio_plan",
			AudioStatus: "invalid_audio_plan",
			Message:     err.Error(),
		}
	}

	res := &resolvedAudioPlan{
		BGMSlot: plan.BGMSlot,
	}

	// 1. Resolve BGM slot
	syntheticBGM := false
	if !isPlaceholderAudioKind(plan.BGMSlot.PlaceholderKind) {
		p, govErr := h.verifyRealAudioAssetGovernance(ctx, plan.BGMSlot.AssetID, plan.BGMSlot.SHA256, true)
		if govErr != nil {
			code := "audio_governance_rejected"
			if errors.Is(govErr, errAudioSHA256Mismatch) {
				code = "audio_sha256_mismatch"
			}
			return nil, &audioPlanGateError{
				HTTPStatus:  http.StatusUnprocessableEntity,
				Code:        code,
				AudioStatus: "governance_rejected",
				Message:     govErr.Error(),
			}
		}
		res.BGMSourceKind = "licensed_file"
		res.BGMFilePath = p
		res.LicensedBgmCount = 1
	} else if allowSynthetic {
		res.BGMSourceKind = strings.TrimSpace(plan.BGMSlot.PlaceholderKind)
		syntheticBGM = true
	} else {
		reason := fmt.Sprintf("bgm audio asset %q unavailable and allowSyntheticAudioFixture=false", plan.BGMSlot.AssetID)
		if requireAudio {
			return nil, &audioPlanGateError{
				HTTPStatus:  http.StatusUnprocessableEntity,
				Code:        "audio_missing",
				AudioStatus: "audio_missing",
				Message:     reason,
			}
		}
		res.DegradedReasons = append(res.DegradedReasons, reason)
	}

	// 2. Resolve every SFXCue (real governed files vs explicit opt-in synthetic fixtures)
	for i, cue := range plan.SFXCues {
		if len(res.SFXTracks) >= 12 {
			res.SkippedSfxCount++
			res.DegradedReasons = append(res.DegradedReasons, fmt.Sprintf("sfx cue %q skipped: exceeds maximum 12 mixed cues", cue.CueID))
			continue
		}
		if cue.TimeSec >= videoDurSec {
			res.SkippedSfxCount++
			res.DegradedReasons = append(res.DegradedReasons, fmt.Sprintf("sfx cue %q at %.2fs skipped: outside video duration %.2fs", cue.CueID, cue.TimeSec, videoDurSec))
			continue
		}

		if !isPlaceholderAudioKind(cue.PlaceholderKind) {
			p, govErr := h.verifyRealAudioAssetGovernance(ctx, cue.AssetID, cue.SHA256, true)
			if govErr != nil {
				code := "audio_governance_rejected"
				if errors.Is(govErr, errAudioSHA256Mismatch) {
					code = "audio_sha256_mismatch"
				}
				return nil, &audioPlanGateError{
					HTTPStatus:  http.StatusUnprocessableEntity,
					Code:        code,
					AudioStatus: "governance_rejected",
					Message:     fmt.Sprintf("sfx cue %q: %v", cue.CueID, govErr),
				}
			}
			res.SFXTracks = append(res.SFXTracks, resolvedSFXTrack{
				Cue:        cue,
				SourceKind: "licensed_file",
				FilePath:   p,
			})
			res.LicensedSfxCount++
			continue
		}

		// Placeholder SFX cue ("synthetic_test_tone" or "silence")
		if allowSynthetic {
			res.SFXTracks = append(res.SFXTracks, resolvedSFXTrack{
				Cue:        cue,
				SourceKind: strings.TrimSpace(cue.PlaceholderKind),
				FreqHz:     440 + (i%5)*110,
			})
			res.SyntheticSfxCount++
			continue
		}

		// allowSyntheticAudioFixture == false -> NEVER generate implicit sine tones!
		reason := fmt.Sprintf("sfx cue %q (%s) unavailable and allowSyntheticAudioFixture=false", cue.CueID, cue.AssetID)
		if requireAudio {
			return nil, &audioPlanGateError{
				HTTPStatus:  http.StatusUnprocessableEntity,
				Code:        "audio_missing",
				AudioStatus: "audio_missing",
				Message:     reason,
			}
		}
		res.SkippedSfxCount++
		res.DegradedReasons = append(res.DegradedReasons, reason)
	}

	// 3. Determine honest audioStatus & fixture tags
	if syntheticBGM || res.SyntheticSfxCount > 0 {
		res.AudioFixtureTags = append([]string(nil), templates.SyntheticFixtureTags...)
	}

	hasAnyTrack := res.BGMSourceKind != "" || len(res.SFXTracks) > 0
	res.HasAudio = hasAnyTrack

	switch {
	case !hasAnyTrack:
		res.AudioStatus = "degraded_missing_audio"
	case res.LicensedBgmCount > 0 && res.SyntheticSfxCount > 0:
		res.AudioStatus = "mixed_licensed_bgm_with_synthetic_sfx"
	case res.LicensedBgmCount > 0 && res.LicensedSfxCount > 0:
		res.AudioStatus = "mixed_licensed_bgm_with_licensed_sfx"
	case res.LicensedBgmCount > 0 || (res.LicensedSfxCount > 0 && !syntheticBGM && res.SyntheticSfxCount == 0):
		res.AudioStatus = "mixed_licensed_audio"
	default:
		res.AudioStatus = "mixed_synthetic_test_fixture"
	}

	return res, nil
}

// buildAudioPlanFFmpegArgs builds deterministic FFmpeg input arguments and filter_complex graph
// for a resolved audio plan (real licensed files + optional opt-in synthetic fixtures).
func buildAudioPlanFFmpegArgs(resolved *resolvedAudioPlan, videoDurSec float64) ([]string, string) {
	if resolved == nil || !resolved.HasAudio {
		return nil, ""
	}
	var inputArgs []string
	var filterParts []string
	var mixLabels []string
	inputIdx := 1

	// BGM or silent base bed (if only SFX tracks exist without BGM, a silent bed preserves exact video duration).
	switch resolved.BGMSourceKind {
	case "licensed_file":
		inputArgs = append(inputArgs, "-i", resolved.BGMFilePath)
	case "synthetic_test_tone":
		inputArgs = append(inputArgs, "-f", "lavfi", "-i", fmt.Sprintf("sine=frequency=220:sample_rate=44100:duration=%.3f", videoDurSec))
	case "silence", "":
		inputArgs = append(inputArgs, "-f", "lavfi", "-i", fmt.Sprintf("aevalsrc=0:s=44100:d=%.3f", videoDurSec))
	}
	if resolved.BGMSourceKind != "" {
		fadeIn := math.Max(0, resolved.BGMSlot.FadeInSec)
		fadeOut := math.Max(0, resolved.BGMSlot.FadeOutSec)
		fadeOutStart := math.Max(0, videoDurSec-fadeOut)
		bgmVol := math.Pow(10, resolved.BGMSlot.VolumeDB/20.0)
		filterParts = append(filterParts, fmt.Sprintf("[%d:a]volume=%.4f,afade=t=in:st=0:d=%.3f,afade=t=out:st=%.3f:d=%.3f[bgm]",
			inputIdx, bgmVol, fadeIn, fadeOutStart, fadeOut))
		mixLabels = append(mixLabels, "[bgm]")
	} else {
		filterParts = append(filterParts, fmt.Sprintf("[%d:a]anull[bed]", inputIdx))
		mixLabels = append(mixLabels, "[bed]")
	}
	inputIdx++

	for i, sfx := range resolved.SFXTracks {
		cue := sfx.Cue
		switch sfx.SourceKind {
		case "licensed_file":
			inputArgs = append(inputArgs, "-i", sfx.FilePath)
		case "synthetic_test_tone":
			cueDur := cue.DurationSec
			if cueDur <= 0 || cueDur > 2.0 {
				cueDur = 0.25
			}
			inputArgs = append(inputArgs, "-f", "lavfi", "-i", fmt.Sprintf("sine=frequency=%d:sample_rate=44100:duration=%.3f", sfx.FreqHz, cueDur))
		case "silence":
			cueDur := cue.DurationSec
			if cueDur <= 0 || cueDur > 2.0 {
				cueDur = 0.25
			}
			inputArgs = append(inputArgs, "-f", "lavfi", "-i", fmt.Sprintf("aevalsrc=0:s=44100:d=%.3f", cueDur))
		}

		cueVol := math.Pow(10, cue.VolumeDB/20.0)
		var chain []string
		if sfx.SourceKind == "licensed_file" && cue.DurationSec > 0 {
			chain = append(chain, fmt.Sprintf("atrim=0:%.3f", cue.DurationSec), "asetpts=PTS-STARTPTS")
		}
		chain = append(chain, fmt.Sprintf("volume=%.4f", cueVol))
		if cue.FadeInSec > 0 {
			chain = append(chain, fmt.Sprintf("afade=t=in:st=0:d=%.3f", cue.FadeInSec))
		}
		if cue.FadeOutSec > 0 && cue.DurationSec > 0 {
			outStart := math.Max(0, cue.DurationSec-cue.FadeOutSec)
			chain = append(chain, fmt.Sprintf("afade=t=out:st=%.3f:d=%.3f", outStart, cue.FadeOutSec))
		}
		delayMs := int(math.Round(cue.TimeSec * 1000))
		chain = append(chain, fmt.Sprintf("adelay=%d|%d", delayMs, delayMs))
		lbl := fmt.Sprintf("[sfx%d]", i)
		filterParts = append(filterParts, fmt.Sprintf("[%d:a]%s%s", inputIdx, strings.Join(chain, ","), lbl))
		mixLabels = append(mixLabels, lbl)
		inputIdx++
	}

	filterParts = append(filterParts, fmt.Sprintf("%samix=inputs=%d:duration=first:normalize=0,alimiter=limit=0.95[aout]",
		strings.Join(mixLabels, ""), len(mixLabels)))
	return inputArgs, strings.Join(filterParts, ";")
}

// ExportMotionMP4 encodes a deterministic frame sequence (and optional TTS/audio track) into an H.264 MP4 asset via ffmpeg.
func (h *Handlers) ExportMotionMP4(c *gin.Context) {
	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err != nil {
		c.JSON(http.StatusNotImplemented, gin.H{
			"error":         "ffmpeg is not installed on this machine",
			"ffmpegMissing": true,
		})
		return
	}

	var body motionExportReq
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	if len(body.Frames) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "at least 2 frames are required"})
		return
	}
	if len(body.Frames) > 1800 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "maximum 1800 frames per export"})
		return
	}
	fps := body.FPS
	if fps <= 0 {
		fps = 24
	}
	if fps > 60 {
		fps = 60
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 3*time.Minute)
	defer cancel()

	// Fail-closed governance check BEFORE writing frames or launching FFmpeg.
	videoDurSec := float64(len(body.Frames)) / float64(fps)
	hasAudio := false
	hasFilterComplex := false
	audioStatus := "none"
	licensedBgmCount := 0
	licensedSfxCount := 0
	syntheticSfxCount := 0
	skippedSfxCount := 0
	var audioFixtureTags []string
	var degradedReasons []string
	verifiedSingleAudioPath := ""
	var resolvedPlan *resolvedAudioPlan

	if aid := strings.TrimSpace(body.AudioAssetID); aid != "" {
		audioPath, govErr := h.verifyRealAudioAssetGovernance(ctx, aid, "", false)
		if govErr != nil {
			code := "audio_governance_rejected"
			if errors.Is(govErr, errAudioSHA256Mismatch) {
				code = "audio_sha256_mismatch"
			}
			c.JSON(http.StatusUnprocessableEntity, gin.H{
				"code":                 code,
				"audioStatus":          "governance_rejected",
				"exportEvidenceStatus": "verified_failed",
				"degradedReason":       govErr.Error(),
				"degradedReasons":      []string{govErr.Error()},
				"error":                govErr.Error(),
			})
			return
		}
		verifiedSingleAudioPath = audioPath
		hasAudio = true
		audioStatus = "single_audio_asset"
		licensedBgmCount = 1
	} else if body.AudioPlan != nil {
		rp, planErr := h.resolveAudioPlanForExport(ctx, *body.AudioPlan, videoDurSec, body.AllowSyntheticAudioFixture, body.RequireAudio)
		if planErr != nil {
			c.JSON(planErr.HTTPStatus, gin.H{
				"code":                 planErr.Code,
				"audioStatus":          planErr.AudioStatus,
				"exportEvidenceStatus": "verified_failed",
				"degradedReason":       planErr.Message,
				"degradedReasons":      []string{planErr.Message},
				"error":                planErr.Message,
			})
			return
		}
		resolvedPlan = rp
		hasAudio = rp.HasAudio
		audioStatus = rp.AudioStatus
		licensedBgmCount = rp.LicensedBgmCount
		licensedSfxCount = rp.LicensedSfxCount
		syntheticSfxCount = rp.SyntheticSfxCount
		skippedSfxCount = rp.SkippedSfxCount
		audioFixtureTags = rp.AudioFixtureTags
		degradedReasons = rp.DegradedReasons
	} else if body.RequireAudio {
		reason := "requireAudio=true but neither audioAssetId nor audioPlan was provided"
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"code":                 "audio_missing",
			"audioStatus":          "audio_missing",
			"exportEvidenceStatus": "verified_failed",
			"degradedReason":       reason,
			"degradedReasons":      []string{reason},
			"error":                reason,
		})
		return
	}

	tmpDir, err := os.MkdirTemp("", "canvloom-motion-*")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "create temp dir: " + err.Error()})
		return
	}
	defer os.RemoveAll(tmpDir)

	ext := "jpg"
	for i, raw := range body.Frames {
		frameExt, data, decErr := decodeDataURLFrame(raw)
		if decErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("invalid frame %d: %v", i, decErr)})
			return
		}
		if i == 0 && frameExt != "" {
			ext = frameExt
		}
		framePath := filepath.Join(tmpDir, fmt.Sprintf("frame_%05d.%s", i, ext))
		if writeErr := os.WriteFile(framePath, data, 0o600); writeErr != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "write frame: " + writeErr.Error()})
			return
		}
	}

	args := []string{
		"-y",
		"-framerate", fmt.Sprintf("%d", fps),
		"-i", filepath.Join(tmpDir, fmt.Sprintf("frame_%%05d.%s", ext)),
	}

	if verifiedSingleAudioPath != "" {
		args = append(args, "-i", verifiedSingleAudioPath)
	} else if resolvedPlan != nil && resolvedPlan.HasAudio {
		audioInArgs, filterComplex := buildAudioPlanFFmpegArgs(resolvedPlan, videoDurSec)
		args = append(args, audioInArgs...)
		args = append(args, "-filter_complex", filterComplex)
		hasAudio = true
		hasFilterComplex = true
	}

	outName := safeFileRe.ReplaceAllString(strings.TrimSpace(body.Title), "_")
	outName = strings.Trim(outName, "_")
	if outName == "" {
		outName = "canvloom_motion"
	}
	fileName := outName + ".mp4"
	outPath := filepath.Join(tmpDir, fileName)

	args = append(args,
		"-vf", "scale=trunc(iw/2)*2:trunc(ih/2)*2",
		"-c:v", "libx264",
		"-pix_fmt", "yuv420p",
		"-movflags", "+faststart",
	)
	if hasFilterComplex {
		args = append(args, "-map", "0:v:0", "-map", "[aout]", "-c:a", "aac", "-t", fmt.Sprintf("%.3f", videoDurSec))
	} else if hasAudio {
		args = append(args, "-c:a", "aac", "-shortest")
	}
	args = append(args, outPath)

	cmd := exec.CommandContext(ctx, ffmpegPath, args...)
	if output, runErr := cmd.CombinedOutput(); runErr != nil {
		msg := strings.TrimSpace(string(output))
		if len(msg) > 400 {
			msg = msg[len(msg)-400:]
		}
		c.JSON(http.StatusBadGateway, gin.H{
			"code":                 "ffmpeg_export_failed",
			"audioStatus":          audioStatus,
			"exportEvidenceStatus": "verified_failed",
			"degradedReason":       msg,
			"error":                "ffmpeg motion export failed: " + msg,
		})
		return
	}

	// Authoritative FFprobe verification BEFORE saving the MP4.
	isTemplateStrict := body.AudioPlan != nil ||
		body.RequireAudio ||
		strings.TrimSpace(body.TemplateID) != "" ||
		strings.EqualFold(strings.TrimSpace(body.ExportMode), "template_strict")
	strictProbeGate := isTemplateStrict || hasAudio
	expectAudio := hasAudio || body.RequireAudio
	toleranceMode := "silent_video"
	toleranceSec := 0.0
	if expectAudio {
		if isTemplateStrict {
			toleranceMode = "template_strict_0.15s"
			toleranceSec = TemplateAudioVideoDurationToleranceSec
		} else {
			toleranceMode = "legacy_single_audio_0.35s"
			toleranceSec = LegacySingleAudioDurationToleranceSec
		}
	}
	probeOut, probeErr := ffprobeRunnerFn(ctx, outPath)
	probeSummary, gateFail := EvaluateExportProbeGateWithTolerance(probeOut, probeErr, expectAudio, "aac", toleranceSec, toleranceMode)

	if strictProbeGate && (gateFail != nil || probeSummary.ExportEvidenceStatus != "verified_passed") {
		fail := gateFail
		if fail == nil {
			fail = &exportGateFailure{
				Code:                 "export_evidence_not_verified",
				ExportEvidenceStatus: probeSummary.ExportEvidenceStatus,
				DegradedReason:       "export evidence status is not verified_passed",
				DurationDeltaSec:     probeSummary.DurationDeltaSec,
			}
		}
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"code":                  fail.Code,
			"audioStatus":           audioStatus,
			"exportEvidenceStatus":  fail.ExportEvidenceStatus,
			"degradedReason":        fail.DegradedReason,
			"missingEvidenceFields": fail.MissingEvidenceFields,
			"durationDeltaSec":      fail.DurationDeltaSec,
			"error":                 fail.DegradedReason,
		})
		return
	}

	c.Header("X-Canvloom-Export-Evidence-Status", probeSummary.ExportEvidenceStatus)
	if probeSummary.ExportToleranceMode != "" {
		c.Header("X-Canvloom-Export-Tolerance-Mode", probeSummary.ExportToleranceMode)
	}
	if probeSummary.Verified {
		c.Header("X-Canvloom-Export-Verified", "true")
		c.Header("X-Canvloom-Export-Dims", fmt.Sprintf("%dx%d", probeSummary.Width, probeSummary.Height))
	} else {
		c.Header("X-Canvloom-Export-Verified", "false")
	}
	c.Header("X-Canvloom-Audio-Status", audioStatus)
	if probeSummary.HasAudioStream {
		c.Header("X-Canvloom-Audio-Codec", probeSummary.AudioCodec)
		c.Header("X-Canvloom-Audio-Duration", fmt.Sprintf("%.3f", probeSummary.AudioDurationSec))
	}
	if len(audioFixtureTags) > 0 {
		c.Header("X-Canvloom-Audio-Fixture-Tags", strings.Join(audioFixtureTags, ","))
	}

	f, err := os.Open(outPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "open exported mp4: " + err.Error()})
		return
	}
	defer f.Close()

	saved, err := h.assets.SaveFromReader(ctx, f, fileName, "video/mp4", "motion")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "save exported mp4: " + err.Error()})
		return
	}

	if body.AudioPlan != nil || body.RequireAudio || strings.TrimSpace(body.TemplateID) != "" {
		c.JSON(http.StatusCreated, gin.H{
			"id":                   saved.ID,
			"fileName":             saved.FileName,
			"mimeType":             saved.MimeType,
			"sizeBytes":            saved.SizeBytes,
			"url":                  saved.URL,
			"sha256":               saved.SHA256,
			"audioStatus":          audioStatus,
			"licensedBgmCount":     licensedBgmCount,
			"licensedSfxCount":     licensedSfxCount,
			"syntheticSfxCount":    syntheticSfxCount,
			"skippedSfxCount":      skippedSfxCount,
			"audioFixtureTags":     audioFixtureTags,
			"exportEvidenceStatus": probeSummary.ExportEvidenceStatus,
			"degradedReasons":      degradedReasons,
			"exportProbe":          probeSummary,
		})
		return
	}
	c.JSON(http.StatusCreated, saved)
}

func decodeDataURLFrame(raw string) (string, []byte, error) {
	s := strings.TrimSpace(raw)
	ext := "jpg"
	if strings.HasPrefix(s, "data:") {
		comma := strings.Index(s, ",")
		if comma < 0 {
			return "", nil, fmt.Errorf("malformed data URL")
		}
		meta := strings.ToLower(s[:comma])
		if strings.Contains(meta, "image/png") {
			ext = "png"
		} else if strings.Contains(meta, "image/webp") {
			ext = "webp"
		}
		s = s[comma+1:]
	}
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return "", nil, err
	}
	return ext, b, nil
}
