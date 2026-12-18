package critic

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

const (
	IntegrityPassed               = "PASSED"
	IntegrityWarning              = "WARNING"
	IntegrityPieceFailed          = "PIECE_INTEGRITY_FAILED"
	IntegrityInvalidRender        = "INVALID_RENDER"
	IntegrityInsufficientEvidence = "INSUFFICIENT_EVIDENCE"
)

const (
	FailureCategoryNone                 = "none"
	FailureCategoryRenderEnvironment    = "render_environment"
	FailureCategoryRuntimeDefect        = "runtime_defect"
	FailureCategoryPieceCodeDefect      = "piece_code_defect"
	FailureCategoryInsufficientEvidence = "insufficient_evidence"
)

// IntegrityIssue records a single deterministic piece-integrity or render-environment finding.
type IntegrityIssue struct {
	Code       string    `json:"code"`
	Severity   string    `json:"severity"` // invalid_render | blocking | warning
	TimeRange  []float64 `json:"timeRange,omitempty"`
	Detail     string    `json:"detail"`
	Suggestion string    `json:"suggestion,omitempty"`
}

// IntegrityReport is the deterministic technical integrity verdict separating
// render-environment failures (INVALID_RENDER) from authored piece failures (PIECE_INTEGRITY_FAILED).
type IntegrityReport struct {
	Status                  string           `json:"status"`          // PASSED | WARNING | PIECE_INTEGRITY_FAILED | INVALID_RENDER | INSUFFICIENT_EVIDENCE
	FailureCategory         string           `json:"failureCategory"` // none | render_environment | runtime_defect | piece_code_defect | insufficient_evidence
	Passed                  bool             `json:"passed"`
	InvalidRender           bool             `json:"invalidRender"`
	InsufficientEvidence    bool             `json:"insufficientEvidence,omitempty"`
	Issues                  []IntegrityIssue `json:"issues,omitempty"`
	BlankFrameCount         int              `json:"blankFrameCount"`
	MaxConsecutiveBlankSec  float64          `json:"maxConsecutiveBlankSec"`
	DistinctVisualFrames    int              `json:"distinctVisualFrames"`
	TotalSampledFrames      int              `json:"totalSampledFrames"`
	ActualTimelineDuration  *float64         `json:"actualTimelineDuration,omitempty"`
	DeclaredDurationSec     int              `json:"declaredDurationSec"`
	Summary                 string           `json:"summary"`
	TechnicalOnlyDisclaimer string           `json:"technicalOnlyDisclaimer"`
}

// IntegrityCheckInput aggregates multi-timestamp visual capture, runtime probes, and spec context.
type IntegrityCheckInput struct {
	Capture                *RenderCaptureResult
	ProbeSnapshots         []RuntimeProbeSnapshot
	Spec                   *spec.MotionSpec
	DeclaredDurationSec    int
	RuntimeLoaded          *bool
	GSAPLoaded             *bool
	ActualTimelineDuration *float64
	JSErrors               []string
	AllowIntentionalBlank  bool
	AllowStaticPiece       bool
}

// EvaluatePieceIntegrity runs deterministic quality-floor checks on captured frames and runtime probes
// while protecting legitimate minimalist design, negative space, brief fades (<1s), ending lockup holds,
// and textless abstract animations.
func EvaluatePieceIntegrity(in IntegrityCheckInput) IntegrityReport {
	rep := IntegrityReport{
		Status:                  IntegrityPassed,
		FailureCategory:         FailureCategoryNone,
		Passed:                  true,
		DeclaredDurationSec:     in.DeclaredDurationSec,
		ActualTimelineDuration:  in.ActualTimelineDuration,
		TechnicalOnlyDisclaimer: "Deterministic technical integrity check only; never represents artistic quality.",
	}

	// 1. Render environment / runtime load checks -> INVALID_RENDER (never misclassified as model failure).
	if in.RuntimeLoaded != nil && !*in.RuntimeLoaded {
		rep.Issues = append(rep.Issues, IntegrityIssue{
			Code:       "runtime_not_loaded",
			Severity:   "invalid_render",
			Detail:     "Canvloom trusted runtime (window.__canvloomMotion) did not load in sandbox (possible CSP or asset error)",
			Suggestion: "Verify /motion/canvloom-runtime.js is served same-origin or inlined under strict CSP.",
		})
	}
	if in.GSAPLoaded != nil && !*in.GSAPLoaded {
		rep.Issues = append(rep.Issues, IntegrityIssue{
			Code:       "gsap_not_loaded",
			Severity:   "invalid_render",
			Detail:     "GSAP runtime did not load in sandbox (possible CSP or script path error)",
			Suggestion: "Verify /motion/gsap.min.js is loaded inside the isolated sandbox.",
		})
	}
	if in.Capture != nil {
		st := strings.ToLower(strings.TrimSpace(in.Capture.Status))
		if st == "capture_failed" || st == "timeout" {
			rep.Issues = append(rep.Issues, IntegrityIssue{
				Code:     "capture_environment_failed",
				Severity: "invalid_render",
				Detail:   fmt.Sprintf("browser frame capture failed with status=%q", in.Capture.Status),
			})
		}
	}
	for _, iss := range rep.Issues {
		if iss.Severity == "invalid_render" {
			rep.Status = IntegrityInvalidRender
			rep.FailureCategory = FailureCategoryRenderEnvironment
			rep.Passed = false
			rep.InvalidRender = true
			rep.Summary = "INVALID_RENDER: render environment or runtime failed to initialize; evidence invalid."
			return rep
		}
	}

	// 1.5. Insufficient evidence gate: never silently mark PASSED when neither rendered frames nor probes nor runtime errors were supplied.
	hasFrames := in.Capture != nil && len(in.Capture.Frames) > 0
	hasProbes := len(in.ProbeSnapshots) > 0
	if !hasFrames && !hasProbes && len(in.JSErrors) == 0 && in.ActualTimelineDuration == nil {
		rep.Status = IntegrityInsufficientEvidence
		rep.FailureCategory = FailureCategoryInsufficientEvidence
		rep.Passed = false
		rep.InsufficientEvidence = true
		rep.Summary = "INSUFFICIENT_EVIDENCE: no rendered frames or runtime probe evidence supplied; piece integrity was not evaluated."
		return rep
	}

	// 2. JavaScript initialization or execution exceptions -> PIECE_INTEGRITY_FAILED (distinguishing runtime vs piece defect).
	runtimeDefect := false
	if len(in.JSErrors) > 0 {
		firstErr := SanitizeDiagnosticText(in.JSErrors[0])
		lowErr := strings.ToLower(firstErr)
		code := "js_runtime_error"
		if strings.Contains(lowErr, "canvloom-runtime") || strings.Contains(lowErr, "canvloom-primitives") ||
			strings.Contains(lowErr, "canvloomprimitives") || strings.Contains(lowErr, "canvloommotion") {
			code = "runtime_implementation_error"
			runtimeDefect = true
		}
		rep.Issues = append(rep.Issues, IntegrityIssue{
			Code:       code,
			Severity:   "blocking",
			Detail:     fmt.Sprintf("%d JavaScript runtime error(s): %s", len(in.JSErrors), firstErr),
			Suggestion: "Inspect timeline script and selector bindings to eliminate uncaught JS exceptions.",
		})
	}

	// 3. Timeline duration mismatch vs declared duration.
	if in.ActualTimelineDuration != nil && in.DeclaredDurationSec > 0 {
		actual := *in.ActualTimelineDuration
		decl := float64(in.DeclaredDurationSec)
		tol := math.Max(1.5, decl*0.20)
		if actual <= 0.1 || math.Abs(actual-decl) > tol {
			rep.Issues = append(rep.Issues, IntegrityIssue{
				Code:       "timeline_duration_mismatch",
				Severity:   "blocking",
				Detail:     fmt.Sprintf("registered timeline duration %.2fs mismatches declared duration %ds (tolerance %.2fs)", actual, in.DeclaredDurationSec, tol),
				Suggestion: "Ensure window.CanvloomMotion.registerTimeline(tl, DURATION) matches the declared duration.",
			})
		}
	}

	// 4. Multi-timestamp visual capture analysis (blank spans, post-transition disappearance, full-piece static).
	if in.Capture != nil && len(in.Capture.Frames) > 0 {
		frames := append([]FrameSample(nil), in.Capture.Frames...)
		sort.Slice(frames, func(i, j int) bool { return frames[i].TimeSec < frames[j].TimeSec })
		rep.TotalSampledFrames = len(frames)

		// Detect blank frames and consecutive blank spans (protecting brief fades < 1.0s).
		grids := make([][]float64, len(frames))
		distinct := 0
		var lastGrid []float64
		nonBlankCount := 0
		openingHasContent := false

		consecStart := -1.0
		consecCount := 0
		maxConsecSec := 0.0
		var maxConsecRange []float64

		for i, f := range frames {
			grids[i] = downsampleFrameLumaGrid(f.Base64)
			isBlank := f.IsBlank
			if !isBlank && len(f.Base64) > 1000 && grids[i] != nil {
				// Pure uniform or empty vignette background check -> only blank if ALSO no visible runtime objects at this timestamp.
				fullStd := gridStdDev(grids[i])
				if (fullStd < 0.8 || (fullStd < 3.5 && gridRange(grids[i]) < 16.0)) && !hasVisibleProbeAt(in.ProbeSnapshots, f.TimeSec) {
					isBlank = true
				}
			}
			if isBlank {
				rep.BlankFrameCount++
				if consecCount == 0 {
					consecStart = f.TimeSec
				}
				consecCount++
				span := f.TimeSec - consecStart
				// Estimate covered tail if this is the final frame of a prolonged blank run.
				if i == len(frames)-1 && in.DeclaredDurationSec > 0 && consecCount >= 2 {
					tail := float64(in.DeclaredDurationSec) - consecStart
					if tail > span {
						span = tail
					}
				}
				if span > maxConsecSec {
					maxConsecSec = span
					endT := f.TimeSec
					if i == len(frames)-1 && float64(in.DeclaredDurationSec) > endT {
						endT = float64(in.DeclaredDurationSec)
					}
					maxConsecRange = []float64{math.Round(consecStart*100) / 100, math.Round(endT*100) / 100}
				}
			} else {
				nonBlankCount++
				if f.TimeSec <= 2.2 {
					openingHasContent = true
				}
				consecCount = 0
				consecStart = -1.0
			}

			if grids[i] != nil {
				if lastGrid == nil {
					distinct++
					lastGrid = grids[i]
				} else if meanAbsGridDiff(lastGrid, grids[i]) >= 0.35 || maxAbsGridDiff(lastGrid, grids[i]) >= 3.0 {
					distinct++
					lastGrid = grids[i]
				}
			}
		}
		rep.MaxConsecutiveBlankSec = math.Round(maxConsecSec*100) / 100
		rep.DistinctVisualFrames = distinct

		// Prolonged consecutive blank check (e.g., B02-OFF blank after 2.2s):
		// Protects brief fades/transitions (< 1.5s or single frame) and explicit user-requested blanks.
		blankThresholdSec := 2.0
		if in.DeclaredDurationSec > 0 && float64(in.DeclaredDurationSec)*0.35 > blankThresholdSec {
			blankThresholdSec = float64(in.DeclaredDurationSec) * 0.35
		}
		if !in.AllowIntentionalBlank && rep.BlankFrameCount >= 2 && maxConsecSec >= blankThresholdSec {
			code := "prolonged_consecutive_blank"
			detail := fmt.Sprintf("unintended consecutive blank span %.2fs (%d/%d sampled frames blank)", maxConsecSec, rep.BlankFrameCount, len(frames))
			if openingHasContent && len(maxConsecRange) == 2 && maxConsecRange[0] >= 1.5 {
				code = "post_transition_scene_missing"
				detail = fmt.Sprintf("opening rendered normally, then content disappeared after transition (blank %.2fs..%.2fs, %.2fs continuous)", maxConsecRange[0], maxConsecRange[1], maxConsecSec)
			}
			rep.Issues = append(rep.Issues, IntegrityIssue{
				Code:       code,
				Severity:   "blocking",
				TimeRange:  maxConsecRange,
				Detail:     detail,
				Suggestion: "Check scene visibility/autoAlpha transitions (ensure incoming scenes set visibility:visible / autoAlpha:1).",
			})
		}

		// Unintended full-piece static check:
		// Protects legitimate ending lockup holds (where earlier frames had motion -> distinct >= 2)
		// and explicit static pieces. Requires >= 3 frames spanning >= 50% of duration with 0 visual motion AND 0 probe motion.
		spanSec := frames[len(frames)-1].TimeSec - frames[0].TimeSec
		minSpan := 2.0
		if in.DeclaredDurationSec > 0 {
			minSpan = float64(in.DeclaredDurationSec) * 0.50
		}
		// Combine visual evidence with runtime probes OR multi-scene lifecycle expectation
		// so single-scene minimalist cards or mock fixtures without probes are never false-positived.
		hasNonUniformFrame := len(grids) > 0 && grids[0] != nil && gridStdDev(grids[0]) >= 0.8
		hasMultiScene := in.Spec != nil && len(in.Spec.Scenes) >= 2 && len(frames[0].Base64) > 1500
		hasMultiSignalStatic := hasNonUniformFrame && (len(in.ProbeSnapshots) >= 2 || hasMultiScene)
		if !in.AllowStaticPiece && hasMultiSignalStatic && len(frames) >= 3 && spanSec >= minSpan && nonBlankCount >= 2 && distinct <= 1 && !probesShowMotion(in.ProbeSnapshots) {
			rep.Issues = append(rep.Issues, IntegrityIssue{
				Code:       "unintended_full_piece_static",
				Severity:   "blocking",
				TimeRange:  []float64{frames[0].TimeSec, frames[len(frames)-1].TimeSec},
				Detail:     fmt.Sprintf("all %d sampled frames across %.2fs are visually static with zero detected object motion", len(frames), spanSec),
				Suggestion: "Verify GSAP timeline tweens advance elements across the declared duration.",
			})
		}
	}

	// 5. Declared MotionSpec 2.0 objects never rendered at runtime across probes.
	if in.Spec != nil && len(in.ProbeSnapshots) > 0 {
		declared := 0
		for _, sc := range in.Spec.Scenes {
			declared += len(sc.Objects)
		}
		if declared > 0 {
			everVisible := make(map[string]bool)
			for _, ps := range in.ProbeSnapshots {
				for _, o := range ps.Objects {
					if o.ExistsAtRuntime && o.Visible && o.EffectiveOpacity > 0.01 {
						everVisible[o.ObjectID] = true
					}
				}
			}
			if len(everVisible) == 0 {
				rep.Issues = append(rep.Issues, IntegrityIssue{
					Code:       "declared_objects_never_rendered",
					Severity:   "blocking",
					Detail:     fmt.Sprintf("MotionSpec declared %d object(s) but 0 were ever visible across %d runtime probe snapshot(s)", declared, len(in.ProbeSnapshots)),
					Suggestion: "Verify data-cv-obj attributes and scene visibility/opacity animations.",
				})
			}
		}
	}

	hasBlocking := false
	for _, iss := range rep.Issues {
		if iss.Severity == "blocking" {
			hasBlocking = true
			break
		}
	}
	if hasBlocking {
		rep.Status = IntegrityPieceFailed
		if runtimeDefect {
			rep.FailureCategory = FailureCategoryRuntimeDefect
		} else {
			rep.FailureCategory = FailureCategoryPieceCodeDefect
		}
		rep.Passed = false
		rep.Summary = fmt.Sprintf("PIECE_INTEGRITY_FAILED: %d blocking integrity defect(s) detected.", len(rep.Issues))
	} else if len(rep.Issues) > 0 {
		rep.Status = IntegrityWarning
		rep.FailureCategory = FailureCategoryNone
		rep.Passed = true
		rep.Summary = fmt.Sprintf("PASSED with %d advisory warning(s).", len(rep.Issues))
	} else {
		rep.FailureCategory = FailureCategoryNone
		rep.Summary = "PASSED: deterministic piece integrity checks succeeded."
	}
	return rep
}

func gridStdDev(grid []float64) float64 {
	if len(grid) == 0 {
		return 0
	}
	sum := 0.0
	for _, v := range grid {
		sum += v
	}
	mean := sum / float64(len(grid))
	varSq := 0.0
	for _, v := range grid {
		d := v - mean
		varSq += d * d
	}
	return math.Sqrt(varSq / float64(len(grid)))
}

// gridRange computes max(grid) - min(grid) on the downsampled luma grid.
// Empty flat or paper-vignette canvases have tiny luma range (< 24/255), whereas even
// ultra-minimalist single-line typography or abstract shapes produce high contrast (> 40/255).
func gridRange(grid []float64) float64 {
	if len(grid) == 0 {
		return 0
	}
	minV, maxV := grid[0], grid[0]
	for _, v := range grid[1:] {
		if v < minV {
			minV = v
		}
		if v > maxV {
			maxV = v
		}
	}
	return maxV - minV
}

func maxAbsGridDiff(a, b []float64) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	maxD := 0.0
	for i := range a {
		d := math.Abs(a[i] - b[i])
		if d > maxD {
			maxD = d
		}
	}
	return maxD
}

// CompareFrameVisualDiff compares two rendered frames (base64 or data URL) using the
// downsampled luma grid and returns (meanAbsDiff, maxAbsDiff, ok).
func CompareFrameVisualDiff(beforeFrame, afterFrame string) (float64, float64, bool) {
	strip := func(s string) string {
		s = strings.TrimSpace(s)
		if idx := strings.Index(s, ";base64,"); idx >= 0 {
			return strings.TrimSpace(s[idx+len(";base64,"):])
		}
		return s
	}
	gA := downsampleFrameLumaGrid(strip(beforeFrame))
	gB := downsampleFrameLumaGrid(strip(afterFrame))
	if len(gA) == 0 || len(gA) != len(gB) {
		return 0, 0, false
	}
	return meanAbsGridDiff(gA, gB), maxAbsGridDiff(gA, gB), true
}

func hasVisibleProbeAt(snaps []RuntimeProbeSnapshot, t float64) bool {
	for _, s := range snaps {
		if math.Abs(s.TimeSec-t) <= 0.35 {
			for _, o := range s.Objects {
				if o.ExistsAtRuntime && o.Visible && o.EffectiveOpacity > 0.01 && o.BBox.Width > 0 && o.BBox.Height > 0 {
					return true
				}
			}
		}
	}
	return false
}

func probesShowMotion(snaps []RuntimeProbeSnapshot) bool {
	if len(snaps) < 2 {
		return false
	}
	first := make(map[string]RuntimeProbeObject)
	for _, o := range snaps[0].Objects {
		first[o.ObjectID] = o
	}
	for _, s := range snaps[1:] {
		for _, o := range s.Objects {
			prev, ok := first[o.ObjectID]
			if !ok {
				return true
			}
			if prev.Visible != o.Visible || math.Abs(prev.EffectiveOpacity-o.EffectiveOpacity) > 0.1 ||
				math.Abs(prev.BBox.X-o.BBox.X) > 0.01 || math.Abs(prev.BBox.Y-o.BBox.Y) > 0.01 ||
				math.Abs(prev.BBox.Width-o.BBox.Width) > 0.01 || math.Abs(prev.BBox.Height-o.BBox.Height) > 0.01 {
				return true
			}
		}
	}
	return false
}
