package resources

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ResourceKind strictly describes the physical/functional form of a case or reference.
// It is orthogonal to ResourceMaturity and HumanReviewStatus.
type ResourceKind string

const (
	ResourceKindTextBlueprint   ResourceKind = "text_blueprint"
	ResourceKindVisualReference ResourceKind = "visual_reference"
	ResourceKindExecutableCase  ResourceKind = "executable_case"
)

// ResourceMaturity strictly describes the lifecycle / approval maturity of a resource.
type ResourceMaturity string

const (
	MaturityCandidateUnreviewed ResourceMaturity = "candidate_unreviewed"
	MaturityCuratedApproved     ResourceMaturity = "curated_approved"
	MaturityRevoked             ResourceMaturity = "revoked"
	MaturityDeprecated          ResourceMaturity = "deprecated"
)

// VisualTraits captures high-level visual characteristics for retrieval and pure-text fallback.
type VisualTraits struct {
	PaletteRoles       []string `json:"paletteRoles,omitempty"`
	CompositionPattern string   `json:"compositionPattern,omitempty"`
	TypographyStyle    string   `json:"typographyStyle,omitempty"`
	SafeMarginPercent  int      `json:"safeMarginPercent,omitempty"`
}

// MotionTraits captures motion pacing, easing, and camera language metadata.
type MotionTraits struct {
	PacingProfile   string `json:"pacingProfile,omitempty"`
	EasingCharacter string `json:"easingCharacter,omitempty"`
	CameraLanguage  string `json:"cameraLanguage,omitempty"`
}

// ReferencePreview points to verified local preview media relative to the trusted references root.
type ReferencePreview struct {
	ThumbnailPath   string `json:"thumbnailPath,omitempty"`
	ThumbnailSHA256 string `json:"thumbnailSha256,omitempty"`
	VideoPath       string `json:"videoPath,omitempty"`
	VideoSHA256     string `json:"videoSha256,omitempty"`
	Width           int    `json:"width,omitempty"`
	Height          int    `json:"height,omitempty"`
	FPS             int    `json:"fps,omitempty"`
}

// ReferenceKeyframe describes a real rendered keyframe at a specific timestamp.
type ReferenceKeyframe struct {
	ID      string  `json:"id"`
	TimeSec float64 `json:"timeSec"`
	Role    string  `json:"role"`
	Path    string  `json:"path"`
	SHA256  string  `json:"sha256"`
	Width   int     `json:"width,omitempty"`
	Height  int     `json:"height,omitempty"`
	Caption string  `json:"caption,omitempty"`
}

// ReferenceImplementation describes the executable HTML source and runtime compatibility.
type ReferenceImplementation struct {
	EntryHTMLPath     string   `json:"entryHtmlPath,omitempty"`
	EntryHTMLSHA256   string   `json:"entryHtmlSha256,omitempty"`
	SupportedEngines  []string `json:"supportedEngines,omitempty"`
	RuntimeVersion    string   `json:"runtimeVersion,omitempty"`
	PrimitivesVersion string   `json:"primitivesVersion,omitempty"`
	SelfContained     bool     `json:"selfContained,omitempty"`
}

// ReferenceFontDep records font usage and license provenance.
type ReferenceFontDep struct {
	Family  string `json:"family"`
	License string `json:"license"`
	Bundled bool   `json:"bundled"`
}

// ReferenceAssetDep records any bundled sub-asset and its license.
type ReferenceAssetDep struct {
	Path    string `json:"path"`
	License string `json:"license"`
	SHA256  string `json:"sha256,omitempty"`
}

// ReferenceDependencies declares all font/media/network requirements.
type ReferenceDependencies struct {
	Fonts                   []ReferenceFontDep  `json:"fonts,omitempty"`
	Assets                  []ReferenceAssetDep `json:"assets,omitempty"`
	ExternalNetworkRequired bool                `json:"externalNetworkRequired"`
}

// ReferenceProvenance records origin, upstream pinning, and licensing status.
type ReferenceProvenance struct {
	SourceType            string `json:"sourceType"` // original_canvloom | legacy_m4_blueprint | adapted_upstream | external_analysis_only
	SourceURL             string `json:"sourceUrl,omitempty"`
	UpstreamCommit        string `json:"upstreamCommit,omitempty"`
	License               string `json:"license"`
	LicenseNote           string `json:"licenseNote,omitempty"`
	RedistributionAllowed bool   `json:"redistributionAllowed"`
	AttributionRequired   bool   `json:"attributionRequired"`
	VerifiedAt            string `json:"verifiedAt,omitempty"`
}

// TechnicalVerification records deterministic offline Chromium & FFmpeg checks.
type TechnicalVerification struct {
	Status               string `json:"status"` // passed | failed | pending | not_applicable
	VerifiedAt           string `json:"verifiedAt,omitempty"`
	RuntimeSHA256        string `json:"runtimeSha256,omitempty"`
	PrimitivesSHA256     string `json:"primitivesSha256,omitempty"`
	ChromiumRendered     bool   `json:"chromiumRendered,omitempty"`
	SeekVerified         bool   `json:"seekVerified,omitempty"`
	ZeroExternalRequests bool   `json:"zeroExternalRequests,omitempty"`
	TechScore            int    `json:"techScore,omitempty"`
	Notes                string `json:"notes,omitempty"`
}

// HumanReviewRecord binds human aesthetic approval to an exact version and content hash.
// Automated model scores can NEVER populate or approve this record.
type HumanReviewRecord struct {
	Status                string         `json:"status"` // pending | approved | rejected
	Reviewer              string         `json:"reviewer,omitempty"`
	ReviewedAt            string         `json:"reviewedAt,omitempty"`
	ReviewedVersion       string         `json:"reviewedVersion,omitempty"`
	ReviewedContentSHA256 string         `json:"reviewedContentSha256,omitempty"`
	RubricScores          map[string]int `json:"rubricScores,omitempty"`
	HasSevereDefect       bool           `json:"hasSevereDefect,omitempty"`
	Notes                 string         `json:"notes,omitempty"`
}

// ReuseBoundary defines what patterns are safe to borrow and what must not be copied verbatim.
type ReuseBoundary struct {
	ApplicableScope  []string `json:"applicableScope,omitempty"`
	ReusablePatterns []string `json:"reusablePatterns,omitempty"`
	ForbiddenReuse   []string `json:"forbiddenReuse,omitempty"`
}

// ReferenceAdmissionResult explains whether a reference entry is admitted to production visual retrieval.
type ReferenceAdmissionResult struct {
	Eligible      bool     `json:"eligible"`
	ContentSHA256 string   `json:"contentSha256,omitempty"`
	Reasons       []string `json:"reasons,omitempty"`
}

// ReferenceIndex is the top-level index.json manifest inside a trusted references directory.
type ReferenceIndex struct {
	SchemaVersion string                `json:"schemaVersion"`
	UpdatedAt     string                `json:"updatedAt,omitempty"`
	Entries       []ReferenceIndexEntry `json:"entries"`
}

// ReferenceIndexEntry points to an individual reference manifest.json inside the root directory.
type ReferenceIndexEntry struct {
	ID           string `json:"id"`
	Version      string `json:"version"`
	ManifestPath string `json:"manifestPath"`
	Maturity     string `json:"maturity"`
}

var allowedProductionLicenses = map[string]bool{
	"MIT":          true,
	"Apache-2.0":   true,
	"CC0-1.0":      true,
	"BSD-3-Clause": true,
	"ISC":          true,
}

var forbiddenAutomatedReviewerNames = map[string]bool{
	"vlm":       true,
	"auto":      true,
	"automated": true,
	"model":     true,
	"ai":        true,
	"bot":       true,
	"llm":       true,
	"critic":    true,
	"system":    true,
}

// ValidateReferencePath strictly validates that relPath is a clean relative path
// contained within rootDir, rejecting path traversal, absolute paths, URL schemes,
// and symlink escapes.
func ValidateReferencePath(rootDir, relPath string) (string, error) {
	rootTrim := strings.TrimSpace(rootDir)
	relTrim := strings.TrimSpace(relPath)
	if rootTrim == "" {
		return "", errors.New("reference root directory is empty")
	}
	if relTrim == "" {
		return "", errors.New("reference relative path is empty")
	}
	lower := strings.ToLower(relTrim)
	for _, scheme := range []string{"http://", "https://", "file://", "data:", "javascript:", "ftp://"} {
		if strings.HasPrefix(lower, scheme) {
			return "", fmt.Errorf("external or URI path rejected: %q", relPath)
		}
	}
	if filepath.IsAbs(relTrim) || strings.HasPrefix(relTrim, "/") || strings.HasPrefix(relTrim, "\\") {
		return "", fmt.Errorf("absolute path rejected: %q", relPath)
	}
	// Reject Windows drive letters like C:foo
	if len(relTrim) >= 2 && relTrim[1] == ':' {
		return "", fmt.Errorf("drive-prefixed path rejected: %q", relPath)
	}

	cleaned := filepath.Clean(filepath.FromSlash(relTrim))
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("path traversal rejected: %q", relPath)
	}

	absRoot, err := filepath.Abs(rootTrim)
	if err != nil {
		return "", fmt.Errorf("resolve reference root: %w", err)
	}
	joined := filepath.Join(absRoot, cleaned)
	relCheck, err := filepath.Rel(absRoot, joined)
	if err != nil || relCheck == ".." || strings.HasPrefix(relCheck, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("path escapes reference root: %q", relPath)
	}

	// Verify symlinks do not escape root when target exists
	if realRoot, err := filepath.EvalSymlinks(absRoot); err == nil {
		if realTarget, err := filepath.EvalSymlinks(joined); err == nil {
			realRel, relErr := filepath.Rel(realRoot, realTarget)
			if relErr != nil || realRel == ".." || strings.HasPrefix(realRel, ".."+string(os.PathSeparator)) {
				return "", fmt.Errorf("symlink escapes reference root: %q", relPath)
			}
		}
	}

	return joined, nil
}

// FileSHA256Hex computes the lowercase hex SHA-256 of a local file.
func FileSHA256Hex(absPath string) (string, error) {
	f, err := os.Open(absPath)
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

// FileTextNormalizedSHA256Hex computes a cross-platform SHA-256 for text files
// (.md, .html, .json, .txt) normalizing CRLF -> LF so Windows and Linux checkouts
// produce identical digests.
func FileTextNormalizedSHA256Hex(absPath string) (string, error) {
	raw, err := os.ReadFile(absPath)
	if err != nil {
		return "", err
	}
	ext := strings.ToLower(filepath.Ext(absPath))
	if ext == ".md" || ext == ".html" || ext == ".json" || ext == ".txt" {
		raw = []byte(strings.ReplaceAll(string(raw), "\r\n", "\n"))
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// ComputeReferenceContentSHA256 computes a deterministic content digest binding
// version, design/motion metadata, analysis files, preview, keyframes, and source code.
// Any material change invalidates prior human review approval.
func ComputeReferenceContentSHA256(entry CaseEntry, rootDir string) (string, error) {
	type fileDigest struct {
		Role   string `json:"role"`
		Path   string `json:"path"`
		SHA256 string `json:"sha256"`
	}
	files := make([]fileDigest, 0, 8)
	addFile := func(role, relPath string) error {
		if strings.TrimSpace(relPath) == "" {
			return nil
		}
		absPath, err := ValidateReferencePath(rootDir, relPath)
		if err != nil {
			return err
		}
		sum, err := FileTextNormalizedSHA256Hex(absPath)
		if err != nil {
			return fmt.Errorf("hash %s (%s): %w", role, relPath, err)
		}
		files = append(files, fileDigest{Role: role, Path: filepath.ToSlash(relPath), SHA256: sum})
		return nil
	}

	if entry.Preview != nil {
		if err := addFile("thumbnail", entry.Preview.ThumbnailPath); err != nil {
			return "", err
		}
		if err := addFile("video", entry.Preview.VideoPath); err != nil {
			return "", err
		}
	}
	for _, kf := range entry.Keyframes {
		if err := addFile("keyframe:"+kf.ID, kf.Path); err != nil {
			return "", err
		}
	}
	if entry.Implementation != nil {
		if err := addFile("implementation", entry.Implementation.EntryHTMLPath); err != nil {
			return "", err
		}
	}
	if err := addFile("design_analysis", entry.DesignAnalysisPath); err != nil {
		return "", err
	}
	if err := addFile("motion_analysis", entry.MotionAnalysisPath); err != nil {
		return "", err
	}

	sort.Slice(files, func(i, j int) bool {
		if files[i].Role != files[j].Role {
			return files[i].Role < files[j].Role
		}
		return files[i].Path < files[j].Path
	})

	canonical := struct {
		ID                    string               `json:"id"`
		Version               string               `json:"version"`
		ResourceKind          ResourceKind         `json:"resourceKind"`
		Title                 string               `json:"title"`
		WorkTypes             []string             `json:"workTypes,omitempty"`
		VisualTraits          *VisualTraits        `json:"visualTraits,omitempty"`
		MotionTraits          *MotionTraits        `json:"motionTraits,omitempty"`
		ReuseBoundary         *ReuseBoundary       `json:"reuseBoundary,omitempty"`
		StructuredTextSummary string               `json:"structuredTextSummary,omitempty"`
		Provenance            *ReferenceProvenance `json:"provenance,omitempty"`
		Files                 []fileDigest         `json:"files"`
	}{
		ID:                    entry.ID,
		Version:               entry.Version,
		ResourceKind:          entry.ResourceKind,
		Title:                 entry.Title,
		WorkTypes:             entry.WorkTypes,
		VisualTraits:          entry.VisualTraits,
		MotionTraits:          entry.MotionTraits,
		ReuseBoundary:         entry.ReuseBoundary,
		StructuredTextSummary: entry.StructuredTextSummary,
		Provenance:            entry.Provenance,
		Files:                 files,
	}

	raw, err := json.Marshal(canonical)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// EvaluateProductionAdmission enforces all 6 mandatory Q5 admission gates for
// production visual references (used by retrieval, explicit referenceIds, recipes,
// and model image attachment — no bypass allowed).
func EvaluateProductionAdmission(entry CaseEntry, rootDir string) ReferenceAdmissionResult {
	res := ReferenceAdmissionResult{Eligible: false, Reasons: make([]string, 0, 4)}

	if entry.ResourceKind != ResourceKindVisualReference && entry.ResourceKind != ResourceKindExecutableCase {
		res.Reasons = append(res.Reasons, fmt.Sprintf("resourceKind %q is not a visual reference or executable case", entry.ResourceKind))
		return res
	}

	// Gate 6: Not revoked, deprecated, or unreviewed
	if entry.Maturity != MaturityCuratedApproved {
		res.Reasons = append(res.Reasons, fmt.Sprintf("maturity %q is not curated_approved", entry.Maturity))
	}

	// Gate 1: Clear provenance and license
	if entry.Provenance == nil {
		res.Reasons = append(res.Reasons, "missing provenance metadata")
	} else {
		if strings.TrimSpace(entry.Provenance.SourceType) == "" {
			res.Reasons = append(res.Reasons, "missing provenance sourceType")
		}
		if !allowedProductionLicenses[strings.TrimSpace(entry.Provenance.License)] {
			res.Reasons = append(res.Reasons, fmt.Sprintf("license %q is not in approved production allowlist", entry.Provenance.License))
		}
		if entry.ResourceKind == ResourceKindExecutableCase && !entry.Provenance.RedistributionAllowed {
			res.Reasons = append(res.Reasons, "executable_case requires redistributionAllowed=true")
		}
	}
	if entry.Dependencies != nil && entry.Dependencies.ExternalNetworkRequired {
		res.Reasons = append(res.Reasons, "external network dependencies are forbidden in trusted visual references")
	}

	// Gate 2: Real preview and keyframes intact on disk with matching SHA-256
	if entry.Preview == nil || strings.TrimSpace(entry.Preview.ThumbnailPath) == "" || strings.TrimSpace(entry.Preview.ThumbnailSHA256) == "" {
		res.Reasons = append(res.Reasons, "missing verified preview thumbnail")
	} else if rootDir != "" {
		if absThumb, err := ValidateReferencePath(rootDir, entry.Preview.ThumbnailPath); err != nil {
			res.Reasons = append(res.Reasons, "invalid thumbnail path: "+err.Error())
		} else if actual, err := FileSHA256Hex(absThumb); err != nil {
			res.Reasons = append(res.Reasons, "thumbnail unreadable: "+err.Error())
		} else if !strings.EqualFold(actual, entry.Preview.ThumbnailSHA256) {
			res.Reasons = append(res.Reasons, "thumbnail sha256 mismatch")
		}
	}
	if len(entry.Keyframes) == 0 {
		res.Reasons = append(res.Reasons, "missing real rendered keyframes")
	} else {
		for _, kf := range entry.Keyframes {
			if strings.TrimSpace(kf.Path) == "" || strings.TrimSpace(kf.SHA256) == "" {
				res.Reasons = append(res.Reasons, fmt.Sprintf("keyframe %q missing path or sha256", kf.ID))
				continue
			}
			if rootDir != "" {
				absKF, err := ValidateReferencePath(rootDir, kf.Path)
				if err != nil {
					res.Reasons = append(res.Reasons, fmt.Sprintf("keyframe %q invalid path: %v", kf.ID, err))
					continue
				}
				actual, err := FileSHA256Hex(absKF)
				if err != nil {
					res.Reasons = append(res.Reasons, fmt.Sprintf("keyframe %q unreadable: %v", kf.ID, err))
					continue
				}
				if !strings.EqualFold(actual, kf.SHA256) {
					res.Reasons = append(res.Reasons, fmt.Sprintf("keyframe %q sha256 mismatch", kf.ID))
				}
			}
		}
	}
	if entry.ResourceKind == ResourceKindExecutableCase {
		if entry.Implementation == nil || strings.TrimSpace(entry.Implementation.EntryHTMLPath) == "" || strings.TrimSpace(entry.Implementation.EntryHTMLSHA256) == "" {
			res.Reasons = append(res.Reasons, "executable_case missing entryHtmlPath or entryHtmlSha256")
		} else if rootDir != "" {
			if absHTML, err := ValidateReferencePath(rootDir, entry.Implementation.EntryHTMLPath); err != nil {
				res.Reasons = append(res.Reasons, "invalid implementation path: "+err.Error())
			} else if actual, err := FileTextNormalizedSHA256Hex(absHTML); err != nil {
				res.Reasons = append(res.Reasons, "implementation unreadable: "+err.Error())
			} else if !strings.EqualFold(actual, entry.Implementation.EntryHTMLSHA256) {
				res.Reasons = append(res.Reasons, "implementation sha256 mismatch")
			}
		}
	}

	// Gate 3: Technical verification passed
	if entry.TechnicalVerification == nil {
		res.Reasons = append(res.Reasons, "missing technicalVerification record")
	} else {
		tv := entry.TechnicalVerification
		if tv.Status != "passed" || !tv.ChromiumRendered || !tv.SeekVerified || !tv.ZeroExternalRequests {
			res.Reasons = append(res.Reasons, "technicalVerification must have status=passed, chromiumRendered=true, seekVerified=true, zeroExternalRequests=true")
		}
	}

	// Gate 4 & Gate 5: Human review passed and bound to exact version + content SHA-256
	if entry.HumanReview == nil {
		res.Reasons = append(res.Reasons, "missing humanReview record")
	} else {
		hr := entry.HumanReview
		if hr.Status != "approved" {
			res.Reasons = append(res.Reasons, fmt.Sprintf("humanReview status is %q (must be approved)", hr.Status))
		}
		reviewer := strings.TrimSpace(hr.Reviewer)
		if reviewer == "" {
			res.Reasons = append(res.Reasons, "humanReview missing reviewer")
		} else if forbiddenAutomatedReviewerNames[strings.ToLower(reviewer)] {
			res.Reasons = append(res.Reasons, fmt.Sprintf("automated reviewer %q cannot approve humanReview", reviewer))
		}
		if strings.TrimSpace(hr.ReviewedAt) == "" {
			res.Reasons = append(res.Reasons, "humanReview missing reviewedAt timestamp")
		}
		if hr.HasSevereDefect {
			res.Reasons = append(res.Reasons, "humanReview flagged severe visual defect")
		}
		if strings.TrimSpace(hr.ReviewedVersion) == "" || hr.ReviewedVersion != entry.Version {
			res.Reasons = append(res.Reasons, fmt.Sprintf("humanReview reviewedVersion %q does not match entry version %q", hr.ReviewedVersion, entry.Version))
		}
		if rootDir != "" {
			contentHash, err := ComputeReferenceContentSHA256(entry, rootDir)
			if err != nil {
				res.Reasons = append(res.Reasons, "failed to compute content sha256: "+err.Error())
			} else {
				res.ContentSHA256 = contentHash
				if strings.TrimSpace(hr.ReviewedContentSHA256) == "" || !strings.EqualFold(hr.ReviewedContentSHA256, contentHash) {
					res.Reasons = append(res.Reasons, "humanReview reviewedContentSha256 does not match current content digest (re-review required)")
				}
			}
		} else if strings.TrimSpace(hr.ReviewedContentSHA256) == "" {
			res.Reasons = append(res.Reasons, "humanReview missing reviewedContentSha256")
		}
	}

	if len(res.Reasons) == 0 {
		res.Eligible = true
	}
	return res
}

// ResolveReferenceRootDir locates the trusted references directory across
// dev, production build (CANVLOOM_STATIC_DIR), release, and test environments.
func ResolveReferenceRootDir(configuredRoot string) string {
	candidates := make([]string, 0, 8)
	if envDir := strings.TrimSpace(os.Getenv("CANVLOOM_MOTION_REFERENCES_DIR")); envDir != "" {
		candidates = append(candidates, envDir)
	}
	if staticDir := strings.TrimSpace(os.Getenv("CANVLOOM_STATIC_DIR")); staticDir != "" {
		candidates = append(candidates, filepath.Join(staticDir, "motion", "references"))
	}
	if strings.TrimSpace(configuredRoot) != "" {
		candidates = append(candidates, strings.TrimSpace(configuredRoot))
	}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(exeDir, "motion", "references"),
			filepath.Join(exeDir, "frontend", "dist", "motion", "references"),
			filepath.Join(exeDir, "frontend", "public", "motion", "references"),
		)
	}
	if wd, err := os.Getwd(); err == nil {
		cur := wd
		for i := 0; i < 6; i++ {
			candidates = append(candidates,
				filepath.Join(cur, "frontend", "public", "motion", "references"),
				filepath.Join(cur, "frontend", "dist", "motion", "references"),
			)
			parent := filepath.Dir(cur)
			if parent == cur {
				break
			}
			cur = parent
		}
	}

	for _, c := range candidates {
		idx := filepath.Join(c, "index.json")
		if info, err := os.Stat(idx); err == nil && !info.IsDir() {
			if abs, absErr := filepath.Abs(c); absErr == nil {
				return abs
			}
			return c
		}
	}
	return ""
}

// LoadReferencesFromDir safely reads index.json and each reference manifest.json
// inside rootDir, rejecting any path traversal or external URI.
func LoadReferencesFromDir(rootDir string) ([]CaseEntry, error) {
	if strings.TrimSpace(rootDir) == "" {
		return nil, nil
	}
	idxPath, err := ValidateReferencePath(rootDir, "index.json")
	if err != nil {
		return nil, err
	}
	rawIdx, err := os.ReadFile(idxPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("read references index: %w", err)
	}
	var idx ReferenceIndex
	if err := json.Unmarshal(rawIdx, &idx); err != nil {
		return nil, fmt.Errorf("parse references index: %w", err)
	}

	out := make([]CaseEntry, 0, len(idx.Entries))
	seen := make(map[string]bool, len(idx.Entries))
	for _, item := range idx.Entries {
		if strings.TrimSpace(item.ID) == "" || seen[item.ID] {
			continue
		}
		manPath, err := ValidateReferencePath(rootDir, item.ManifestPath)
		if err != nil {
			return nil, fmt.Errorf("invalid manifestPath for %q: %w", item.ID, err)
		}
		rawMan, err := os.ReadFile(manPath)
		if err != nil {
			return nil, fmt.Errorf("read manifest for %q: %w", item.ID, err)
		}
		var entry CaseEntry
		if err := json.Unmarshal(rawMan, &entry); err != nil {
			return nil, fmt.Errorf("parse manifest for %q: %w", item.ID, err)
		}
		if entry.ID == "" {
			entry.ID = item.ID
		}
		if entry.ResourceKind == "" {
			entry.ResourceKind = ResourceKindExecutableCase
		}
		if entry.Maturity == "" {
			entry.Maturity = MaturityCandidateUnreviewed
		}
		if contentHash, hashErr := ComputeReferenceContentSHA256(entry, rootDir); hashErr == nil {
			entry.ContentSHA256 = contentHash
		}
		admission := EvaluateProductionAdmission(entry, rootDir)
		entry.ProductionAdmitted = admission.Eligible
		entry.AdmissionReasons = admission.Reasons
		seen[entry.ID] = true
		out = append(out, entry)
	}
	return out, nil
}
