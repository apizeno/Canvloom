package critic

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol"
)

const (
	VisualCritiqueSchemaVersion = "2.0"
	DefaultVisualPassThreshold  = 82.0

	MaxFramesStandard      = 8
	MaxFramesPro           = 12
	MaxFrameDecodedBytes   = 1536 * 1024 // 1.5 MB per frame
	MaxTotalDecodedBytes   = 4608 * 1024 // 4.5 MB total decoded
	MaxTotalBase64Bytes    = 6291456     // 6.0 MB total base64
	MaxFramePixelDimension = 1920
)

// PlannedFrame describes a deterministic sampling point before browser capture.
type PlannedFrame struct {
	Index   int     `json:"index"`
	TimeSec float64 `json:"timeSec"`
	SceneID string  `json:"sceneId,omitempty"`
	Event   string  `json:"event"` // opening | scene_entry | scene_mid | transition_pre | transition_post | motion_burst | ending | uniform_fill
	Reason  string  `json:"reason,omitempty"`
}

// SamplingPlan defines bounded, scene- and event-aware keyframe sampling parameters.
type SamplingPlan struct {
	MaxFrames       int            `json:"maxFrames"`
	MaxLongEdgePx   int            `json:"maxLongEdgePx"`
	JPEGQuality     float64        `json:"jpegQuality"`
	PlannedFrames   []PlannedFrame `json:"plannedFrames,omitempty"`
	SampledScenes   []string       `json:"sampledScenes,omitempty"`
	UncoveredScenes []string       `json:"uncoveredScenes,omitempty"`
}

// FrameSample holds a captured browser screenshot plus scene/event metadata.
// Base64 image data is never serialized into RunReport or logs.
type FrameSample struct {
	Index    int     `json:"index"`
	TimeSec  float64 `json:"timeSec"`
	SceneID  string  `json:"sceneId,omitempty"`
	Event    string  `json:"event"`
	MimeType string  `json:"mimeType"`
	Base64   string  `json:"-"`
	DataURL  string  `json:"dataUrl,omitempty"` // accepted on API ingress only, stripped before storing
	Width    int     `json:"width"`
	Height   int     `json:"height"`
	ByteSize int     `json:"byteSize"`
	IsBlank  bool    `json:"isBlank"`
	MeanLuma float64 `json:"meanLuma"`
}

// RenderCaptureResult records real browser rendering and screenshot extraction outcomes,
// explicitly separating render_failed from capture_failed and partial capture.
type RenderCaptureResult struct {
	Status              string        `json:"status"` // succeeded | partial | capture_failed | render_failed | timeout
	Frames              []FrameSample `json:"frames"`
	SampledScenes       []string      `json:"sampledScenes,omitempty"`
	UncoveredScenes     []string      `json:"uncoveredScenes,omitempty"`
	CoveredTimeRange    *[2]float64   `json:"coveredTimeRange,omitempty"`
	UncoveredTimeRanges [][2]float64  `json:"uncoveredTimeRanges,omitempty"`
	BlankFrames         int           `json:"blankFrames"`
	DurationMs          int64         `json:"durationMs"`
	FailureReason       string        `json:"failureReason,omitempty"`
}

// ArtisticDimensions holds nullable Q2 artistic evaluation scores (0-100).
// Technical correctness is evaluated independently and MUST NOT be mixed here.
// Missing/unverifiable dimensions MUST stay nil (never fabricated as default scores).
type ArtisticDimensions struct {
	VisualBeauty *float64 `json:"visualBeauty"` // 20%
	Creativity   *float64 `json:"creativity"`   // 15%
	Motion       *float64 `json:"motion"`       // 20%
	VisualDetail *float64 `json:"visualDetail"` // 10%
	Rhythm       *float64 `json:"rhythm"`       // 15%
	Intent       *float64 `json:"intent"`       // 15%
	Consistency  *float64 `json:"consistency"`  // 5%
}

// VisualDefect represents a VLM-observed visual or aesthetic issue (distinct from deterministic Layer 1 technical issues).
type VisualDefect struct {
	ID             string     `json:"id"`
	Category       string     `json:"category"` // vlm_visual_defect | subjective_aesthetic
	Type           string     `json:"type"`     // text_overlap | text_clipping | contrast | element_occlusion | composition | scene_transition | unexpected_blank | intent_mismatch | pacing | visual_hierarchy
	Severity       string     `json:"severity"` // critical | major | minor
	SceneID        string     `json:"sceneId,omitempty"`
	TimeRange      [2]float64 `json:"timeRange"`
	EvidenceFrames []int      `json:"evidenceFrames,omitempty"`
	ElementHint    string     `json:"elementHint,omitempty"`
	Confidence     string     `json:"confidence"` // high | medium | low
	Evidence       string     `json:"evidence"`
	Suggestion     string     `json:"suggestion"`
	RepairScope    string     `json:"repairScope"` // param | scene | global
}

// VisualCritiqueReport is the Q2 backend-authoritative visual critique record.
type VisualCritiqueReport struct {
	SchemaVersion     string             `json:"schemaVersion"`
	EvaluationStatus  string             `json:"evaluationStatus"` // evaluated | partial | not_evaluated | failed
	Technical         TechnicalReport    `json:"technical"`
	Coverage          []string           `json:"coverage"`
	MissingDimensions []string           `json:"missingDimensions,omitempty"`
	Dimensions        ArtisticDimensions `json:"dimensions"`
	ArtisticScore     *float64           `json:"artisticScore"` // nil when any artistic dimension is missing
	Passed            bool               `json:"passed"`
	Defects           []VisualDefect     `json:"defects"`
	Summary           string             `json:"summary"`
	ReviewLimitations []string           `json:"reviewLimitations"`
	Model             string             `json:"model,omitempty"`
	RouteMode         string             `json:"routeMode,omitempty"`
	Usage             *protocol.Usage    `json:"usage,omitempty"`
	Truncated         bool               `json:"truncated"`
	SampledFrameCount int                `json:"sampledFrameCount"`
	SampledTimestamps []float64          `json:"sampledTimestamps,omitempty"`
}

// BuildSamplingPlan computes a deterministic scene- and event-aware sampling plan
// bounded by mode hard caps (standard <= 8, pro <= 12).
func BuildSamplingPlan(durationSec int, sp *spec.MotionSpec, mode string) SamplingPlan {
	dur := float64(durationSec)
	if dur < 1 {
		dur = 8
	}
	maxFrames := MaxFramesStandard
	if strings.EqualFold(strings.TrimSpace(mode), "pro") {
		maxFrames = MaxFramesPro
	}
	plan := SamplingPlan{
		MaxFrames:     maxFrames,
		MaxLongEdgePx: 768,
		JPEGQuality:   0.80,
	}

	type rawCandidate struct {
		timeSec  float64
		sceneID  string
		event    string
		priority int
		reason   string
	}
	var cands []rawCandidate

	// Opening & ending anchors always have highest priority.
	cands = append(cands, rawCandidate{
		timeSec: math.Min(0.25, dur*0.05), sceneID: firstSceneID(sp), event: "opening", priority: 1,
		reason: "opening establish frame",
	})
	cands = append(cands, rawCandidate{
		timeSec: math.Max(0.1, dur-0.25), sceneID: lastSceneID(sp), event: "ending", priority: 1,
		reason: "final landing frame",
	})

	if sp != nil && len(sp.Scenes) > 0 {
		for i, sc := range sp.Scenes {
			span := sc.End - sc.Start
			if span <= 0 {
				continue
			}
			// Scene midpoint (subject establish / main visual state).
			cands = append(cands, rawCandidate{
				timeSec: sc.Start + span*0.5, sceneID: sc.ID, event: "scene_mid", priority: 2,
				reason: fmt.Sprintf("scene %s midpoint", sc.ID),
			})
			// Scene entry (after entrance settles).
			if span >= 1.2 {
				cands = append(cands, rawCandidate{
					timeSec: sc.Start + math.Min(0.45, span*0.2), sceneID: sc.ID, event: "scene_entry", priority: 3,
					reason: fmt.Sprintf("scene %s entry", sc.ID),
				})
			}
			// Transition pre/post around scene boundaries.
			if i < len(sp.Scenes)-1 {
				cands = append(cands, rawCandidate{
					timeSec: math.Max(sc.Start+0.1, sc.End-0.15), sceneID: sc.ID, event: "transition_pre", priority: 3,
					reason: fmt.Sprintf("pre-transition out of %s", sc.ID),
				})
				next := sp.Scenes[i+1]
				cands = append(cands, rawCandidate{
					timeSec: math.Min(next.End-0.1, next.Start+0.2), sceneID: next.ID, event: "transition_post", priority: 4,
					reason: fmt.Sprintf("post-transition into %s", next.ID),
				})
			}
			// Short burst on high-motion scenes (explode, camera push, kinetic) when budget allows.
			if isHighMotionScene(sc) && span >= 1.5 {
				cands = append(cands, rawCandidate{
					timeSec: sc.Start + span*0.35, sceneID: sc.ID, event: "motion_burst", priority: 4,
					reason: fmt.Sprintf("high-motion burst start in %s", sc.ID),
				})
				cands = append(cands, rawCandidate{
					timeSec: sc.Start + span*0.68, sceneID: sc.ID, event: "motion_burst", priority: 4,
					reason: fmt.Sprintf("high-motion burst follow-through in %s", sc.ID),
				})
			}
		}
	} else {
		// Fallback uniform anchors when MotionSpec is unavailable.
		for _, r := range []float64{0.2, 0.4, 0.6, 0.8} {
			cands = append(cands, rawCandidate{
				timeSec: dur * r, event: "uniform_fill", priority: 2,
				reason: "uniform coverage without MotionSpec",
			})
		}
	}

	// Clamp, deduplicate (min gap 0.25s, preserving higher priority), and cap at maxFrames.
	selected := make([]rawCandidate, 0, maxFrames)
	for prio := 1; prio <= 4 && len(selected) < maxFrames; prio++ {
		for _, c := range cands {
			if c.priority != prio || len(selected) >= maxFrames {
				continue
			}
			t := math.Round(math.Max(0.05, math.Min(dur-0.05, c.timeSec))*100) / 100
			tooClose := false
			for _, ex := range selected {
				if math.Abs(ex.timeSec-t) < 0.25 {
					tooClose = true
					break
				}
			}
			if !tooClose {
				c.timeSec = t
				selected = append(selected, c)
			}
		}
	}

	// Sort chronologically.
	for i := 0; i < len(selected); i++ {
		for j := i + 1; j < len(selected); j++ {
			if selected[j].timeSec < selected[i].timeSec {
				selected[i], selected[j] = selected[j], selected[i]
			}
		}
	}

	sampledSet := map[string]bool{}
	plan.PlannedFrames = make([]PlannedFrame, 0, len(selected))
	for i, c := range selected {
		plan.PlannedFrames = append(plan.PlannedFrames, PlannedFrame{
			Index:   i + 1,
			TimeSec: c.timeSec,
			SceneID: c.sceneID,
			Event:   c.event,
			Reason:  c.reason,
		})
		if c.sceneID != "" {
			sampledSet[c.sceneID] = true
		}
	}
	if sp != nil {
		for _, sc := range sp.Scenes {
			if sampledSet[sc.ID] {
				plan.SampledScenes = append(plan.SampledScenes, sc.ID)
			} else {
				plan.UncoveredScenes = append(plan.UncoveredScenes, sc.ID)
			}
		}
	}
	return plan
}

func firstSceneID(sp *spec.MotionSpec) string {
	if sp != nil && len(sp.Scenes) > 0 {
		return sp.Scenes[0].ID
	}
	return ""
}

func lastSceneID(sp *spec.MotionSpec) string {
	if sp != nil && len(sp.Scenes) > 0 {
		return sp.Scenes[len(sp.Scenes)-1].ID
	}
	return ""
}

func isHighMotionScene(sc spec.Scene) bool {
	joined := strings.ToLower(sc.Visual + " " + sc.Camera + " " + strings.Join(sc.Primitives, " "))
	for _, kw := range []string{"explode", "burst", "fast", "zoom", "camera", "stagger", "morph", "sweep", "爆炸", "拆解", "推进"} {
		if strings.Contains(joined, kw) {
			return true
		}
	}
	return false
}

// ValidateAndDecodeCapture validates frame count, pixel dimensions, decoded size, and base64 payload limits,
// populating protocol.ImageInput slices while stripping DataURLs from stored FrameSample metadata.
func ValidateAndDecodeCapture(capture *RenderCaptureResult, mode string) ([]protocol.ImageInput, error) {
	if capture == nil {
		return nil, fmt.Errorf("capture result is required")
	}
	maxFrames := MaxFramesStandard
	if strings.EqualFold(strings.TrimSpace(mode), "pro") {
		maxFrames = MaxFramesPro
	}
	if len(capture.Frames) > maxFrames {
		return nil, fmt.Errorf("capture frame count (%d) exceeds mode limit (%d)", len(capture.Frames), maxFrames)
	}

	images := make([]protocol.ImageInput, 0, len(capture.Frames))
	totalDecoded := 0
	totalB64 := 0

	for i := range capture.Frames {
		f := &capture.Frames[i]
		if f.Index <= 0 {
			f.Index = i + 1
		}
		if f.Width > MaxFramePixelDimension || f.Height > MaxFramePixelDimension {
			return nil, fmt.Errorf("frame %d dimensions (%dx%d) exceed max %dpx", f.Index, f.Width, f.Height, MaxFramePixelDimension)
		}
		rawB64 := strings.TrimSpace(f.Base64)
		mime := strings.TrimSpace(f.MimeType)
		if rawB64 == "" && strings.TrimSpace(f.DataURL) != "" {
			m, b64, err := parseImageDataURL(f.DataURL)
			if err != nil {
				return nil, fmt.Errorf("frame %d invalid dataUrl: %w", f.Index, err)
			}
			mime = m
			rawB64 = b64
		}
		// Always strip DataURL from metadata so it never leaks into reports/logs.
		f.DataURL = ""
		if rawB64 == "" {
			return nil, fmt.Errorf("frame %d missing image payload", f.Index)
		}
		if mime == "" {
			mime = "image/jpeg"
		}
		switch mime {
		case "image/jpeg", "image/png", "image/webp":
		default:
			return nil, fmt.Errorf("frame %d unsupported mimeType %q", f.Index, mime)
		}
		totalB64 += len(rawB64)
		if totalB64 > MaxTotalBase64Bytes {
			return nil, fmt.Errorf("total base64 image payload exceeds limit (%d bytes)", MaxTotalBase64Bytes)
		}
		decoded, err := base64.StdEncoding.DecodeString(rawB64)
		if err != nil {
			return nil, fmt.Errorf("frame %d invalid base64: %w", f.Index, err)
		}
		if len(decoded) == 0 || len(decoded) > MaxFrameDecodedBytes {
			return nil, fmt.Errorf("frame %d decoded size (%d bytes) out of bounds (max %d)", f.Index, len(decoded), MaxFrameDecodedBytes)
		}
		totalDecoded += len(decoded)
		if totalDecoded > MaxTotalDecodedBytes {
			return nil, fmt.Errorf("total decoded image payload exceeds limit (%d bytes)", MaxTotalDecodedBytes)
		}
		f.MimeType = mime
		f.Base64 = rawB64
		f.ByteSize = len(decoded)

		ext := "jpg"
		if mime == "image/png" {
			ext = "png"
		} else if mime == "image/webp" {
			ext = "webp"
		}
		images = append(images, protocol.ImageInput{
			MimeType: mime,
			Base64:   rawB64,
			FileName: fmt.Sprintf("frame_%02d_%.2fs.%s", f.Index, f.TimeSec, ext),
		})
	}
	return images, nil
}

func parseImageDataURL(dataURL string) (string, string, error) {
	s := strings.TrimSpace(dataURL)
	if !strings.HasPrefix(s, "data:image/") {
		return "", "", fmt.Errorf("must start with data:image/")
	}
	idx := strings.Index(s, ";base64,")
	if idx <= 5 {
		return "", "", fmt.Errorf("missing ;base64, separator")
	}
	mime := strings.ToLower(strings.TrimPrefix(s[:idx], "data:"))
	if mime == "image/jpg" {
		mime = "image/jpeg"
	}
	return mime, s[idx+len(";base64,"):], nil
}

// ComputeArtisticScore calculates the authoritative backend artistic score ONLY when
// all 7 artistic dimensions are present. Missing dimensions stay nil and never receive fabricated scores.
func ComputeArtisticScore(d ArtisticDimensions) (*float64, []string, []string) {
	type dimEntry struct {
		name   string
		val    *float64
		weight float64
	}
	entries := []dimEntry{
		{"visualBeauty", d.VisualBeauty, 0.20},
		{"creativity", d.Creativity, 0.15},
		{"motion", d.Motion, 0.20},
		{"visualDetail", d.VisualDetail, 0.10},
		{"rhythm", d.Rhythm, 0.15},
		{"intent", d.Intent, 0.15},
		{"consistency", d.Consistency, 0.05},
	}
	coverage := make([]string, 0, len(entries))
	missing := make([]string, 0)
	weightedSum := 0.0
	for _, e := range entries {
		if e.val == nil || math.IsNaN(*e.val) {
			missing = append(missing, e.name)
			continue
		}
		coverage = append(coverage, e.name)
		weightedSum += clamp100(*e.val) * e.weight
	}
	if len(missing) > 0 {
		return nil, coverage, missing
	}
	rounded := math.Round(weightedSum*10) / 10
	return &rounded, coverage, nil
}

type rawVisualCritique struct {
	Passed     *bool  `json:"passed"`
	Summary    string `json:"summary"`
	Dimensions *struct {
		VisualBeauty *float64 `json:"visualBeauty"`
		Visual       *float64 `json:"visual"` // legacy alias
		Creativity   *float64 `json:"creativity"`
		Motion       *float64 `json:"motion"`
		VisualDetail *float64 `json:"visualDetail"`
		Layout       *float64 `json:"layout"` // legacy alias
		Rhythm       *float64 `json:"rhythm"`
		Intent       *float64 `json:"intent"`
		Consistency  *float64 `json:"consistency"`
	} `json:"dimensions"`
	Defects           []VisualDefect `json:"defects"`
	Issues            []VisualDefect `json:"issues"`
	ReviewLimitations []string       `json:"reviewLimitations"`
}

var (
	redactURLRe    = regexp.MustCompile(`https?://\S+`)
	redactSecretRe = regexp.MustCompile(`(?i)(authorization:\s*bearer\s+\S+|bearer\s+\S+|sk-[a-z0-9_-]+)`)
	stripScriptRe  = regexp.MustCompile(`(?is)<script[^>]*>.*?</script>`)
)

// SanitizeDiagnosticText redacts URLs, bearer tokens, API keys, and script tags from model output.
func SanitizeDiagnosticText(s string) string {
	s = stripScriptRe.ReplaceAllString(s, "[redacted-script]")
	s = redactURLRe.ReplaceAllString(s, "<url>")
	s = redactSecretRe.ReplaceAllString(s, "<redacted>")
	return strings.TrimSpace(s)
}

func clampPtr(v *float64) *float64 {
	if v == nil || math.IsNaN(*v) {
		return nil
	}
	c := clamp100(*v)
	return &c
}

// ParseVisualCritique parses VLM JSON output with strict separation of technical hard-gate
// and artistic evaluation, nullable dimensions (no forged scores), backend-authoritative Passed,
// and sanitized diagnostic text.
func ParseVisualCritique(
	raw string,
	tech TechnicalReport,
	lang string,
	passThreshold float64,
	truncated bool,
	sampledTimestamps []float64,
) (*VisualCritiqueReport, error) {
	if passThreshold <= 0 {
		passThreshold = DefaultVisualPassThreshold
	}
	if truncated {
		return &VisualCritiqueReport{
			SchemaVersion:     VisualCritiqueSchemaVersion,
			EvaluationStatus:  "failed",
			Technical:         tech,
			Coverage:          []string{},
			MissingDimensions: []string{"visualBeauty", "creativity", "motion", "visualDetail", "rhythm", "intent", "consistency"},
			ArtisticScore:     nil,
			Passed:            false,
			Defects:           []VisualDefect{},
			Summary:           "Visual critique output was truncated before completion.",
			ReviewLimitations: defaultVisualLimitations(lang, nil),
			Truncated:         true,
			SampledFrameCount: len(sampledTimestamps),
			SampledTimestamps: append([]float64(nil), sampledTimestamps...),
		}, fmt.Errorf("visual critique response was truncated")
	}

	s := strings.TrimSpace(raw)
	if m := critiqueFenceRe.FindStringSubmatch(s); len(m) > 1 {
		s = strings.TrimSpace(m[1])
	}
	if start := strings.Index(s, "{"); start >= 0 {
		if end := strings.LastIndex(s, "}"); end > start {
			s = s[start : end+1]
		}
	}

	var parsed rawVisualCritique
	if err := json.Unmarshal([]byte(s), &parsed); err != nil {
		return nil, fmt.Errorf("invalid visual critique JSON: %w", err)
	}

	var dims ArtisticDimensions
	if parsed.Dimensions != nil {
		vb := parsed.Dimensions.VisualBeauty
		if vb == nil {
			vb = parsed.Dimensions.Visual
		}
		vd := parsed.Dimensions.VisualDetail
		if vd == nil {
			vd = parsed.Dimensions.Layout
		}
		dims = ArtisticDimensions{
			VisualBeauty: clampPtr(vb),
			Creativity:   clampPtr(parsed.Dimensions.Creativity),
			Motion:       clampPtr(parsed.Dimensions.Motion),
			VisualDetail: clampPtr(vd),
			Rhythm:       clampPtr(parsed.Dimensions.Rhythm),
			Intent:       clampPtr(parsed.Dimensions.Intent),
			Consistency:  clampPtr(parsed.Dimensions.Consistency),
		}
	}

	score, coverage, missing := ComputeArtisticScore(dims)

	rawDefects := parsed.Defects
	if len(rawDefects) == 0 && len(parsed.Issues) > 0 {
		rawDefects = parsed.Issues
	}
	defects := make([]VisualDefect, 0, len(rawDefects))
	hasCritical := false
	for i, d := range rawDefects {
		id := strings.TrimSpace(d.ID)
		if id == "" {
			id = fmt.Sprintf("vdefect-%02d", i+1)
		}
		cat := strings.ToLower(strings.TrimSpace(d.Category))
		if cat != "vlm_visual_defect" && cat != "subjective_aesthetic" {
			cat = "vlm_visual_defect"
		}
		sev := strings.ToLower(strings.TrimSpace(d.Severity))
		if sev != "critical" && sev != "major" && sev != "minor" {
			sev = "major"
		}
		if sev == "critical" {
			hasCritical = true
		}
		conf := strings.ToLower(strings.TrimSpace(d.Confidence))
		if conf != "high" && conf != "medium" && conf != "low" {
			conf = "medium"
		}
		scope := strings.ToLower(strings.TrimSpace(d.RepairScope))
		if scope != "param" && scope != "scene" && scope != "global" {
			scope = "scene"
		}
		tr := d.TimeRange
		if tr[1] < tr[0] {
			tr[1] = tr[0]
		}
		defects = append(defects, VisualDefect{
			ID:             id,
			Category:       cat,
			Type:           SanitizeDiagnosticText(d.Type),
			Severity:       sev,
			SceneID:        SanitizeDiagnosticText(d.SceneID),
			TimeRange:      tr,
			EvidenceFrames: d.EvidenceFrames,
			ElementHint:    SanitizeDiagnosticText(d.ElementHint),
			Confidence:     conf,
			Evidence:       SanitizeDiagnosticText(d.Evidence),
			Suggestion:     SanitizeDiagnosticText(d.Suggestion),
			RepairScope:    scope,
		})
	}

	evalStatus := "evaluated"
	if len(coverage) == 0 {
		evalStatus = "failed"
	} else if len(missing) > 0 {
		evalStatus = "partial"
	}

	// Backend-authoritative Passed: never trust model self-reported passed=true
	// when technical hard-gate failed, evaluation is incomplete, score is below threshold, or critical defect exists.
	passed := tech.Passed && evalStatus == "evaluated" && score != nil && *score >= passThreshold && !hasCritical
	if parsed.Passed != nil && !*parsed.Passed {
		passed = false
	}

	summary := SanitizeDiagnosticText(parsed.Summary)
	if summary == "" {
		if passed {
			summary = "技术硬门槛与视觉审片均已通过"
			if lang == "en" {
				summary = "Technical hard-gate and visual critique passed."
			}
		} else {
			summary = "视觉审片发现需定向修复的问题或存在未评估维度"
			if lang == "en" {
				summary = "Visual critique found defects requiring repair or had incomplete evaluation."
			}
		}
	}

	return &VisualCritiqueReport{
		SchemaVersion:     VisualCritiqueSchemaVersion,
		EvaluationStatus:  evalStatus,
		Technical:         tech,
		Coverage:          coverage,
		MissingDimensions: missing,
		Dimensions:        dims,
		ArtisticScore:     score,
		Passed:            passed,
		Defects:           defects,
		Summary:           summary,
		ReviewLimitations: defaultVisualLimitations(lang, parsed.ReviewLimitations),
		Truncated:         false,
		SampledFrameCount: len(sampledTimestamps),
		SampledTimestamps: append([]float64(nil), sampledTimestamps...),
	}, nil
}

func defaultVisualLimitations(lang string, existing []string) []string {
	out := make([]string, 0, len(existing)+1)
	hasLim := false
	for _, s := range existing {
		clean := SanitizeDiagnosticText(s)
		if clean == "" {
			continue
		}
		if strings.Contains(strings.ToLower(clean), "keyframe") || strings.Contains(clean, "帧序列") || strings.Contains(clean, "关键帧") {
			hasLim = true
		}
		out = append(out, clean)
	}
	if !hasLim {
		if lang == "en" {
			out = append(out, "Evaluation is based on finite timestamped screenshots rather than full 60fps video; motion smoothness and micro-rhythm judgments are bounded by sampled frames.")
		} else {
			out = append(out, "本次视觉审片基于有限带时间戳截图序列，而非完整 60fps 视频；动效流畅度与微观节奏判断受采样帧范围限制。")
		}
	}
	return out
}

// BuildVisualCritiquePrompts constructs the Q2 VisualCritic system & user prompts
// covering user brief, MotionSpec, art direction, ordered frame metadata, and historical defects.
func BuildVisualCritiquePrompts(
	lang string,
	brief string,
	aspectRatio string,
	durationSec int,
	sp *spec.MotionSpec,
	tech TechnicalReport,
	capture *RenderCaptureResult,
	priorDefects []VisualDefect,
) (string, string) {
	langRule := "Write summary, evidence, suggestion, and reviewLimitations in Simplified Chinese."
	if strings.EqualFold(lang, "en") {
		langRule = "Write summary, evidence, suggestion, and reviewLimitations in concise English."
	}

	sysPrompt := fmt.Sprintf(`You are the Canvloom Motion Visual Critic (Q2 Visual Audit).
Inspect the attached chronological rendered screenshots together with the original user brief, MotionSpec, art direction, and prior defects (if this is a re-verification round).
Do NOT output fixedHtml; your ONLY job is honest, evidence-backed visual diagnosis.

Check specifically for:
1. Text overlap, truncation, viewport clipping, or unreadable low contrast.
2. Element occlusion, visual glitches, callout arrows pointing to wrong targets, or broken spatial layout.
3. Unbalanced composition, poor alignment, or broken visual hierarchy.
4. Abrupt scene transitions, jarring jumps, or unintended blank frames.
5. Deviation from the user's brief or missing key narrative beats.
6. Pacing or motion continuity issues observable across the frame sequence.

Scoring rules (0-100, nullable):
- visualBeauty (20%%), creativity (15%%), motion (20%%), visualDetail (10%%), rhythm (15%%), intent (15%%), consistency (5%%).
- If a dimension CANNOT be reliably judged from the available frames, set it to null — NEVER guess or inflate missing dimensions.
- Technical correctness is checked independently; do NOT include a technical score in dimensions.
- Distinguish concrete visual defects ("vlm_visual_defect") from subjective polish ("subjective_aesthetic").
- Only fill elementHint when the element is clearly identifiable; otherwise leave it empty.

%s
Return ONLY valid JSON:
{
  "passed": true or false,
  "summary": "concise 1-sentence verdict",
  "dimensions": {
    "visualBeauty": 82,
    "creativity": 78,
    "motion": 75,
    "visualDetail": 80,
    "rhythm": 76,
    "intent": 88,
    "consistency": 85
  },
  "defects": [
    {
      "id": "vdefect-01",
      "category": "vlm_visual_defect",
      "type": "text_overlap",
      "severity": "critical",
      "sceneId": "s02",
      "timeRange": [2.0, 4.0],
      "evidenceFrames": [3, 4],
      "elementHint": "subtitle text over center diagram",
      "confidence": "high",
      "evidence": "Frame 3 (2.40s) shows white subtitle overlapping bright gold geometry.",
      "suggestion": "Move subtitle to bottom safe zone (y >= 82%%) and add dark scrim.",
      "repairScope": "scene"
    }
  ],
  "reviewLimitations": ["..."]
}`, langRule)

	var ub strings.Builder
	ub.WriteString(fmt.Sprintf("Aspect Ratio: %s | Duration: %ds\n", strings.TrimSpace(aspectRatio), durationSec))
	if strings.TrimSpace(brief) != "" {
		ub.WriteString(fmt.Sprintf("Original User Brief: %s\n", strings.TrimSpace(brief)))
	}
	if sp != nil {
		if b, err := json.Marshal(sp); err == nil {
			ub.WriteString(fmt.Sprintf("MotionSpec & Art Direction: %s\n", string(b)))
		}
	}
	if capture != nil {
		ub.WriteString("Attached Rendered Frames (chronological):\n")
		for _, f := range capture.Frames {
			blankNote := ""
			if f.IsBlank {
				blankNote = " [BLANK/UNIFORM]"
			}
			ub.WriteString(fmt.Sprintf("- Frame %d @ %.2fs (scene=%s, event=%s, %dx%d)%s\n",
				f.Index, f.TimeSec, f.SceneID, f.Event, f.Width, f.Height, blankNote))
		}
		if len(capture.UncoveredScenes) > 0 {
			ub.WriteString(fmt.Sprintf("Uncovered Scenes (not sampled): %s\n", strings.Join(capture.UncoveredScenes, ", ")))
		}
	}
	if len(priorDefects) > 0 {
		if b, err := json.Marshal(priorDefects); err == nil {
			ub.WriteString(fmt.Sprintf("Prior Round Defects (verify whether each is resolved without introducing regressions): %s\n", string(b)))
		}
	}
	if b, err := json.Marshal(tech); err == nil {
		ub.WriteString(fmt.Sprintf("Independent Layer 1 Technical Check (for context only): %s\n", string(b)))
	}
	return sysPrompt, ub.String()
}
