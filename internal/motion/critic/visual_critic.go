package critic

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"regexp"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol"
)

const (
	VisualCritiqueSchemaVersion   = "2.0"
	VisualCritiqueProtocolVersion = "2.1"
	DefaultVisualPassThreshold    = 82.0

	ScoreScale0To100       = "0-100"
	ScoreScaleAmbiguousLow = "ambiguous_low_scale"
	ScoreScaleUnknown      = "unknown"

	MaxFramesStandard      = 8
	MaxFramesPro           = 12
	MaxFrameDecodedBytes   = 1536 * 1024 // 1.5 MB per frame
	MaxTotalDecodedBytes   = 4608 * 1024 // 4.5 MB total decoded
	MaxTotalBase64Bytes    = 6291456     // 6.0 MB total base64
	MaxFramePixelDimension = 1920
)

// PlannedFrame describes a deterministic sampling point before browser capture.
type PlannedFrame struct {
	Index        int     `json:"index"`
	TimeSec      float64 `json:"timeSec"`
	SceneID      string  `json:"sceneId,omitempty"`
	StyleframeID string  `json:"styleframeId,omitempty"`
	Event        string  `json:"event"` // styleframe_anchor | opening | scene_entry | scene_mid | transition_pre | transition_post | motion_burst | ending | uniform_fill
	Reason       string  `json:"reason,omitempty"`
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

// CritiqueDiagnostics captures safe, redacted protocol & parsing diagnostics for VisualCritic calls.
// Never contains API keys, full image Base64, raw request bodies, or unredacted upstream errors.
type CritiqueDiagnostics struct {
	ProtocolType            string   `json:"protocolType"`
	ModelID                 string   `json:"modelId"`
	FrameCount              int      `json:"frameCount"`
	FrameDimensions         []string `json:"frameDimensions,omitempty"`
	StructuredOutputMode    string   `json:"structuredOutputMode"` // json_schema | json_object | prompt_only
	StructuredOutputApplied bool     `json:"structuredOutputApplied"`
	ResponseContentTypes    []string `json:"responseContentTypes,omitempty"`
	FinishReason            string   `json:"finishReason,omitempty"`
	ResponseCharCount       int      `json:"responseCharCount"`
	SanitizedSnippet        string   `json:"sanitizedSnippet,omitempty"`
	FailureCategory         string   `json:"failureCategory,omitempty"` // refusal | cannot_access_images | truncated | invalid_json | schema_mismatch | unsupported_structured_output | upstream_error
}

// VisualCritiqueReport is the Q2 backend-authoritative visual critique record.
type VisualCritiqueReport struct {
	SchemaVersion     string               `json:"schemaVersion"`
	ProtocolVersion   string               `json:"protocolVersion,omitempty"`
	ScoreScale        string               `json:"scoreScale,omitempty"` // 0-100 | ambiguous_low_scale | unknown
	EvaluationStatus  string               `json:"evaluationStatus"`     // evaluated | partial | not_evaluated | failed
	Technical         TechnicalReport      `json:"technical"`
	Coverage          []string             `json:"coverage"`
	MissingDimensions []string             `json:"missingDimensions,omitempty"`
	Dimensions        ArtisticDimensions   `json:"dimensions"`
	ArtisticScore     *float64             `json:"artisticScore"` // nil when any artistic dimension is missing
	Passed            bool                 `json:"passed"`
	Defects           []VisualDefect       `json:"defects"`
	Summary           string               `json:"summary"`
	ReviewLimitations []string             `json:"reviewLimitations"`
	Model             string               `json:"model,omitempty"`
	RouteMode         string               `json:"routeMode,omitempty"`
	Usage             *protocol.Usage      `json:"usage,omitempty"`
	Truncated         bool                 `json:"truncated"`
	SampledFrameCount int                  `json:"sampledFrameCount"`
	SampledTimestamps []float64            `json:"sampledTimestamps,omitempty"`
	Diagnostics       *CritiqueDiagnostics `json:"diagnostics,omitempty"`
}

// VisualCritiqueJSONSchema returns a strict JSON Schema for OpenAI Responses text.format
// structured outputs, allowing nullable artistic dimensions so unverifiable scores stay null.
func VisualCritiqueJSONSchema() map[string]any {
	nullableNum := map[string]any{"type": []string{"number", "null"}}
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"scoreScale", "passed", "summary", "dimensions", "defects", "reviewLimitations"},
		"properties": map[string]any{
			"scoreScale": map[string]any{"type": "string", "enum": []string{ScoreScale0To100}},
			"passed":     map[string]any{"type": "boolean"},
			"summary":    map[string]any{"type": "string"},
			"dimensions": map[string]any{
				"type":                 "object",
				"additionalProperties": false,
				"required":             []string{"visualBeauty", "creativity", "motion", "visualDetail", "rhythm", "intent", "consistency"},
				"properties": map[string]any{
					"visualBeauty": nullableNum,
					"creativity":   nullableNum,
					"motion":       nullableNum,
					"visualDetail": nullableNum,
					"rhythm":       nullableNum,
					"intent":       nullableNum,
					"consistency":  nullableNum,
				},
			},
			"defects": map[string]any{
				"type": "array",
				"items": map[string]any{
					"type":                 "object",
					"additionalProperties": false,
					"required": []string{
						"id", "category", "type", "severity", "sceneId",
						"timeRange", "evidenceFrames", "elementHint", "confidence",
						"evidence", "suggestion", "repairScope",
					},
					"properties": map[string]any{
						"id":             map[string]any{"type": "string"},
						"category":       map[string]any{"type": "string", "enum": []string{"vlm_visual_defect", "subjective_aesthetic"}},
						"type":           map[string]any{"type": "string"},
						"severity":       map[string]any{"type": "string", "enum": []string{"critical", "major", "minor"}},
						"sceneId":        map[string]any{"type": "string"},
						"timeRange":      map[string]any{"type": "array", "items": map[string]any{"type": "number"}},
						"evidenceFrames": map[string]any{"type": "array", "items": map[string]any{"type": "integer"}},
						"elementHint":    map[string]any{"type": "string"},
						"confidence":     map[string]any{"type": "string", "enum": []string{"high", "medium", "low"}},
						"evidence":       map[string]any{"type": "string"},
						"suggestion":     map[string]any{"type": "string"},
						"repairScope":    map[string]any{"type": "string", "enum": []string{"param", "scene", "global"}},
					},
				},
			},
			"reviewLimitations": map[string]any{
				"type":  "array",
				"items": map[string]any{"type": "string"},
			},
		},
	}
}

// DetectImageInabilityOrRefusal detects explicit model refusals or statements that images
// could not be viewed/accessed, preventing image-blind outputs from being treated as valid critiques.
func DetectImageInabilityOrRefusal(text, refusal string) (category, reason string) {
	if strings.TrimSpace(refusal) != "" {
		return "refusal", "model returned explicit refusal: " + SanitizeSnippet(refusal, 160)
	}
	lower := strings.ToLower(text)
	inabilityPatterns := []string{
		"cannot see the image", "can't see the image", "unable to view", "cannot view the image",
		"cannot access image", "unable to see the image", "no image provided", "no images attached",
		"do not have access to the image", "don't have vision", "cannot inspect the screenshot",
		"无法查看图片", "看不到图片", "无法访问图片", "未提供图片", "无法识别图片", "无法直接查看截图", "看不到截图",
	}
	for _, pat := range inabilityPatterns {
		if strings.Contains(lower, pat) {
			return "cannot_access_images", fmt.Sprintf("model reported inability to access/view images (%s)", pat)
		}
	}
	return "", ""
}

// SanitizeSnippet redacts sensitive tokens/URLs/scripts and truncates to maxRunes safely.
func SanitizeSnippet(s string, maxRunes int) string {
	clean := SanitizeDiagnosticText(s)
	clean = strings.Join(strings.Fields(clean), " ")
	if maxRunes <= 0 {
		maxRunes = 240
	}
	runes := []rune(clean)
	if len(runes) <= maxRunes {
		return clean
	}
	return string(runes[:maxRunes]) + "..."
}

// BuildSamplingPlan computes a deterministic scene- and event-aware sampling plan
// bounded by mode hard caps (standard <= 8, pro <= 12).
func BuildSamplingPlan(durationSec int, sp *spec.MotionSpec, mode string) SamplingPlan {
	return BuildSamplingPlanWithAnchors(durationSec, sp, mode, nil)
}

// BuildSamplingPlanWithAnchors extends BuildSamplingPlan by injecting frozen Q4
// Styleframe (sceneId, targetTimeSec) anchors at highest priority so final rendered
// frames can be paired directly with their corresponding Styleframes (Q4-11).
func BuildSamplingPlanWithAnchors(durationSec int, sp *spec.MotionSpec, mode string, anchors []spec.StyleframeRef) SamplingPlan {
	dur := float64(durationSec)
	if dur < 1 {
		dur = 8
	}
	maxFrames := MaxFramesStandard
	if strings.EqualFold(strings.TrimSpace(mode), "pro") {
		maxFrames = MaxFramesPro
	}
	// Q4 Closeout #4: Reserve up to 2 image slots inside the existing multimodal cap
	// for frozen Styleframe reference images so consistency checks can pair real
	// Styleframes with matched video frames without raising MaxFrames or adding calls.
	reservedRefSlots := 0
	seenRefIDs := map[string]bool{}
	for _, anc := range anchors {
		if strings.TrimSpace(anc.StyleframeID) != "" && strings.TrimSpace(anc.AssetID) != "" && !seenRefIDs[anc.StyleframeID] {
			seenRefIDs[anc.StyleframeID] = true
			reservedRefSlots++
			if reservedRefSlots >= 2 {
				break
			}
		}
	}
	videoFrameCap := maxFrames - reservedRefSlots
	if videoFrameCap < 4 {
		videoFrameCap = maxFrames
	}
	plan := SamplingPlan{
		MaxFrames:     videoFrameCap,
		MaxLongEdgePx: 768,
		JPEGQuality:   0.80,
	}

	type rawCandidate struct {
		timeSec      float64
		sceneID      string
		styleframeID string
		event        string
		priority     int
		reason       string
	}
	var cands []rawCandidate

	// Priority 0: Q4 frozen Styleframe anchors always come first so exact scene/timestamp pairs exist.
	for _, anc := range anchors {
		if anc.StyleframeID == "" {
			continue
		}
		cands = append(cands, rawCandidate{
			timeSec:      anc.TargetTimeSec,
			sceneID:      anc.SceneID,
			styleframeID: anc.StyleframeID,
			event:        "styleframe_anchor",
			priority:     0,
			reason:       fmt.Sprintf("styleframe %s consistency anchor (scene %s)", anc.StyleframeID, anc.SceneID),
		})
	}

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

	// Clamp, deduplicate (min gap 0.25s, preserving higher priority), and cap at videoFrameCap.
	selected := make([]rawCandidate, 0, videoFrameCap)
	for prio := 0; prio <= 4 && len(selected) < videoFrameCap; prio++ {
		for _, c := range cands {
			if c.priority != prio || len(selected) >= videoFrameCap {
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
			Index:        i + 1,
			TimeSec:      c.timeSec,
			SceneID:      c.sceneID,
			StyleframeID: c.styleframeID,
			Event:        c.event,
			Reason:       c.reason,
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

// ValidateAndDecodeCapture validates frame count, index uniqueness, timestamp bounds,
// actual decoded image format & pixel dimensions (never trusting client-declared Width/Height),
// decoded byte size, and base64 payload limits, while stripping DataURLs from stored metadata.
func ValidateAndDecodeCapture(capture *RenderCaptureResult, mode string, durationSec int) ([]protocol.ImageInput, error) {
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
	maxTs := float64(durationSec) + 0.5
	if durationSec <= 0 {
		maxTs = 365.0
	}

	images := make([]protocol.ImageInput, 0, len(capture.Frames))
	seenIndices := make(map[int]bool, len(capture.Frames))
	totalDecoded := 0
	totalB64 := 0

	for i := range capture.Frames {
		f := &capture.Frames[i]
		if f.Index <= 0 {
			f.Index = i + 1
		}
		if seenIndices[f.Index] {
			return nil, fmt.Errorf("duplicate frame index %d in capture", f.Index)
		}
		seenIndices[f.Index] = true
		if math.IsNaN(f.TimeSec) || f.TimeSec < 0 || f.TimeSec > maxTs {
			return nil, fmt.Errorf("frame %d timestamp %.2fs out of valid range [0, %.2f]", f.Index, f.TimeSec, maxTs)
		}

		rawB64 := strings.TrimSpace(f.Base64)
		declaredMime := strings.TrimSpace(f.MimeType)
		if rawB64 == "" && strings.TrimSpace(f.DataURL) != "" {
			m, b64, err := parseImageDataURL(f.DataURL)
			if err != nil {
				return nil, fmt.Errorf("frame %d invalid dataUrl: %w", f.Index, err)
			}
			declaredMime = m
			rawB64 = b64
		}
		// Always strip DataURL from metadata so it never leaks into reports/logs.
		f.DataURL = ""
		if rawB64 == "" {
			return nil, fmt.Errorf("frame %d missing image payload", f.Index)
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

		// Verify actual image format and pixel dimensions from decoded bytes (do not trust client Width/Height).
		actualMime, actualW, actualH, dimErr := inspectEncodedImage(decoded)
		if dimErr != nil {
			return nil, fmt.Errorf("frame %d invalid or unsupported image content: %w", f.Index, dimErr)
		}
		if actualW <= 0 || actualH <= 0 || actualW > MaxFramePixelDimension || actualH > MaxFramePixelDimension {
			return nil, fmt.Errorf("frame %d decoded dimensions (%dx%d) out of bounds (max %dpx)", f.Index, actualW, actualH, MaxFramePixelDimension)
		}
		if declaredMime != "" && declaredMime != actualMime {
			return nil, fmt.Errorf("frame %d declared mimeType %q does not match actual content %q", f.Index, declaredMime, actualMime)
		}

		f.MimeType = actualMime
		f.Width = actualW
		f.Height = actualH
		f.Base64 = rawB64
		f.ByteSize = len(decoded)

		ext := "jpg"
		if actualMime == "image/png" {
			ext = "png"
		} else if actualMime == "image/webp" {
			ext = "webp"
		}
		images = append(images, protocol.ImageInput{
			MimeType: actualMime,
			Base64:   rawB64,
			FileName: fmt.Sprintf("frame_%02d_%.2fs.%s", f.Index, f.TimeSec, ext),
		})
	}
	return images, nil
}

// inspectEncodedImage decodes real image format and pixel dimensions from raw bytes (JPEG, PNG, WebP).
func inspectEncodedImage(data []byte) (mime string, width, height int, err error) {
	cfg, format, decErr := image.DecodeConfig(bytes.NewReader(data))
	if decErr == nil {
		switch format {
		case "jpeg":
			return "image/jpeg", cfg.Width, cfg.Height, nil
		case "png":
			return "image/png", cfg.Width, cfg.Height, nil
		default:
			return "", 0, 0, fmt.Errorf("unsupported image format %q", format)
		}
	}
	// Minimal RIFF/WEBP header inspection (VP8 / VP8L / VP8X).
	if len(data) >= 30 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		chunk := string(data[12:16])
		switch chunk {
		case "VP8X":
			w := 1 + int(data[24]) | (int(data[25]) << 8) | (int(data[26]) << 16)
			h := 1 + int(data[27]) | (int(data[28]) << 8) | (int(data[29]) << 16)
			return "image/webp", w, h, nil
		case "VP8 ":
			if len(data) >= 30 && data[23] == 0x9d && data[24] == 0x01 && data[25] == 0x2a {
				w := int(binary.LittleEndian.Uint16(data[26:28]) & 0x3fff)
				h := int(binary.LittleEndian.Uint16(data[28:30]) & 0x3fff)
				return "image/webp", w, h, nil
			}
		case "VP8L":
			if len(data) >= 25 && data[20] == 0x2f {
				bits := binary.LittleEndian.Uint32(data[21:25])
				w := int(bits&0x3fff) + 1
				h := int((bits>>14)&0x3fff) + 1
				return "image/webp", w, h, nil
			}
		}
	}
	return "", 0, 0, decErr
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

// DecodedStyleframeImage holds server-verified Styleframe image bytes, dimensions,
// and server-computed blank/solid-color detection (never trusting client isBlank alone).
type DecodedStyleframeImage struct {
	Bytes        []byte
	Base64       string
	MimeType     string
	Width        int
	Height       int
	IsBlank      bool
	LumaVariance float64
}

// ValidateAndDecodeStyleframeImage independently decodes a client-captured Styleframe
// image, validates MIME/format/size/pixel bounds, and computes server-side luminance
// variance to reject blank or flat solid-color screenshots (Q4 req #6).
func ValidateAndDecodeStyleframeImage(dataURL, rawB64, declaredMime string) (*DecodedStyleframeImage, error) {
	b64 := strings.TrimSpace(rawB64)
	mime := strings.TrimSpace(declaredMime)
	if b64 == "" && strings.TrimSpace(dataURL) != "" {
		m, parsed, err := parseImageDataURL(dataURL)
		if err != nil {
			return nil, fmt.Errorf("invalid styleframe dataUrl: %w", err)
		}
		mime = m
		b64 = parsed
	}
	if b64 == "" {
		return nil, fmt.Errorf("styleframe image payload is required")
	}
	if len(b64) > MaxTotalBase64Bytes {
		return nil, fmt.Errorf("styleframe base64 payload exceeds limit")
	}
	decoded, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, fmt.Errorf("invalid styleframe base64: %w", err)
	}
	if len(decoded) == 0 || len(decoded) > MaxFrameDecodedBytes {
		return nil, fmt.Errorf("styleframe decoded size (%d bytes) out of bounds (max %d)", len(decoded), MaxFrameDecodedBytes)
	}
	actualMime, actualW, actualH, dimErr := inspectEncodedImage(decoded)
	if dimErr != nil {
		return nil, fmt.Errorf("invalid or unsupported styleframe image: %w", dimErr)
	}
	if actualW < 64 || actualH < 64 || actualW > MaxFramePixelDimension || actualH > MaxFramePixelDimension {
		return nil, fmt.Errorf("styleframe dimensions (%dx%d) out of bounds [64..%d]", actualW, actualH, MaxFramePixelDimension)
	}
	if mime != "" && mime != actualMime {
		return nil, fmt.Errorf("styleframe declared mimeType %q does not match actual %q", mime, actualMime)
	}

	isBlank, variance := computeServerImageBlankCheck(decoded)
	return &DecodedStyleframeImage{
		Bytes:        decoded,
		Base64:       b64,
		MimeType:     actualMime,
		Width:        actualW,
		Height:       actualH,
		IsBlank:      isBlank,
		LumaVariance: variance,
	}, nil
}

// computeServerImageBlankCheck decodes actual JPEG/PNG pixels on the server and
// samples a grid to compute luminance variance. Variance < 2.0 indicates a blank
// or solid-color frame (matches browser analyzeFrameLuminance threshold).
func computeServerImageBlankCheck(data []byte) (isBlank bool, variance float64) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		// If format is WebP (header-validated only without stdlib decoder), do not falsely reject.
		return false, -1
	}
	b := img.Bounds()
	w := b.Dx()
	h := b.Dy()
	if w <= 0 || h <= 0 {
		return true, 0
	}
	stepX := maxIntCritic(1, w/32)
	stepY := maxIntCritic(1, h/18)
	var sum, sumSq float64
	var count int
	for y := b.Min.Y; y < b.Max.Y; y += stepY {
		for x := b.Min.X; x < b.Max.X; x += stepX {
			r16, g16, b16, _ := img.At(x, y).RGBA()
			r := float64(r16 >> 8)
			g := float64(g16 >> 8)
			bl := float64(b16 >> 8)
			luma := 0.2126*r + 0.7152*g + 0.0722*bl
			sum += luma
			sumSq += luma * luma
			count++
		}
	}
	if count == 0 {
		return true, 0
	}
	mean := sum / float64(count)
	variance = math.Max(0, sumSq/float64(count)-mean*mean)
	return variance < 2.0, math.Round(variance*100) / 100
}

func maxIntCritic(a, b int) int {
	if a > b {
		return a
	}
	return b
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
	ScoreScale string `json:"scoreScale"`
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

// IsBlockingVisualDefect returns true for critical defects and major objective visual defects
// (e.g. text overlap, clipping, occlusion, unexpected blank, contrast, intent mismatch, transition glitch)
// that MUST block Passed even when overall artistic score is high.
func IsBlockingVisualDefect(d VisualDefect) bool {
	if d.Severity == "critical" {
		return true
	}
	if d.Severity == "major" && d.Category != "subjective_aesthetic" {
		switch strings.ToLower(strings.TrimSpace(d.Type)) {
		case "text_overlap", "text_clipping", "element_occlusion", "unexpected_blank", "contrast", "intent_mismatch", "scene_transition", "layout-clipping", "intent-mismatch":
			return true
		default:
			// Treat any major vlm_visual_defect as blocking unless explicitly subjective_aesthetic.
			return d.Category == "vlm_visual_defect"
		}
	}
	return false
}

// ParseVisualCritiqueContext carries optional capture metadata for strict evidence validation.
type ParseVisualCritiqueContext struct {
	CaptureStatus   string
	ValidFrameIDs   map[int]bool
	ValidSceneIDs   map[string]bool
	UncoveredScenes []string
	DurationSec     int
}

// ParseVisualCritique parses VLM JSON output with strict separation of technical hard-gate
// and artistic evaluation, nullable dimensions (no forged scores), backend-authoritative Passed,
// blocking major visual defects, partial-capture reflection, and sanitized diagnostic text.
func ParseVisualCritique(
	raw string,
	tech TechnicalReport,
	lang string,
	passThreshold float64,
	truncated bool,
	sampledTimestamps []float64,
	ctxOpt ...ParseVisualCritiqueContext,
) (*VisualCritiqueReport, error) {
	var pctx ParseVisualCritiqueContext
	if len(ctxOpt) > 0 {
		pctx = ctxOpt[0]
	}
	if passThreshold <= 0 {
		passThreshold = DefaultVisualPassThreshold
	}
	if truncated {
		return &VisualCritiqueReport{
			SchemaVersion:     VisualCritiqueSchemaVersion,
			ProtocolVersion:   VisualCritiqueProtocolVersion,
			ScoreScale:        ScoreScaleUnknown,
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

	if parsed.Dimensions == nil {
		return nil, fmt.Errorf("schema mismatch: missing dimensions object in visual critique JSON")
	}

	// Reject even syntactically valid JSON if the model stated in summary/limitations that it could not see images.
	combinedText := parsed.Summary + " " + strings.Join(parsed.ReviewLimitations, " ")
	if cat, why := DetectImageInabilityOrRefusal(combinedText, ""); cat != "" {
		return nil, fmt.Errorf("%s: %s", cat, why)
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
	scoreScale := detectScoreScale(parsed.ScoreScale, dims)

	rawDefects := parsed.Defects
	if len(rawDefects) == 0 && len(parsed.Issues) > 0 {
		rawDefects = parsed.Issues
	}
	defects := make([]VisualDefect, 0, len(rawDefects))
	hasBlockingDefect := false
	maxDur := float64(pctx.DurationSec)
	if maxDur <= 0 {
		maxDur = 360
	}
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
		conf := strings.ToLower(strings.TrimSpace(d.Confidence))
		if conf != "high" && conf != "medium" && conf != "low" {
			conf = "medium"
		}
		scope := strings.ToLower(strings.TrimSpace(d.RepairScope))
		if scope != "param" && scope != "scene" && scope != "global" {
			scope = "scene"
		}
		tr := d.TimeRange
		if tr[0] < 0 {
			tr[0] = 0
		}
		if tr[0] > maxDur {
			tr[0] = maxDur
		}
		if tr[1] < tr[0] {
			tr[1] = tr[0]
		}
		if tr[1] > maxDur {
			tr[1] = maxDur
		}
		// Validate EvidenceFrames against actually captured frame indices.
		var validEvidence []int
		if len(pctx.ValidFrameIDs) > 0 {
			for _, fid := range d.EvidenceFrames {
				if pctx.ValidFrameIDs[fid] {
					validEvidence = append(validEvidence, fid)
				}
			}
			if len(d.EvidenceFrames) > 0 && len(validEvidence) == 0 {
				conf = "low"
			}
		} else {
			validEvidence = d.EvidenceFrames
		}
		sceneID := SanitizeDiagnosticText(d.SceneID)
		if len(pctx.ValidSceneIDs) > 0 && sceneID != "" && !pctx.ValidSceneIDs[sceneID] {
			sceneID = ""
		}

		vd := VisualDefect{
			ID:             id,
			Category:       cat,
			Type:           SanitizeDiagnosticText(d.Type),
			Severity:       sev,
			SceneID:        sceneID,
			TimeRange:      tr,
			EvidenceFrames: validEvidence,
			ElementHint:    SanitizeDiagnosticText(d.ElementHint),
			Confidence:     conf,
			Evidence:       SanitizeDiagnosticText(d.Evidence),
			Suggestion:     SanitizeDiagnosticText(d.Suggestion),
			RepairScope:    scope,
		}
		if IsBlockingVisualDefect(vd) {
			hasBlockingDefect = true
		}
		defects = append(defects, vd)
	}

	partialCapture := strings.EqualFold(strings.TrimSpace(pctx.CaptureStatus), "partial") || len(pctx.UncoveredScenes) > 0

	evalStatus := "evaluated"
	if len(coverage) == 0 {
		evalStatus = "failed"
	} else if len(missing) > 0 || partialCapture {
		evalStatus = "partial"
	}

	// Backend-authoritative Passed: never trust model self-reported passed=true
	// when technical hard-gate failed, capture/evaluation is partial/incomplete,
	// score scale is ambiguous/non-0-100, score is below threshold, or any blocking visual defect exists.
	passed := tech.Passed && evalStatus == "evaluated" && !partialCapture && scoreScale == ScoreScale0To100 && score != nil && *score >= passThreshold && !hasBlockingDefect
	if parsed.Passed != nil && !*parsed.Passed {
		passed = false
	}

	limitations := defaultVisualLimitations(lang, parsed.ReviewLimitations)
	if scoreScale == ScoreScaleAmbiguousLow {
		if lang == "en" {
			limitations = append(limitations, "All non-null artistic dimension scores are <= 10 (ambiguous_low_scale); raw scores are preserved without auto-scaling and excluded from cross-revision artistic score comparison.")
		} else {
			limitations = append(limitations, "全部非空艺术维度得分均 <= 10（疑似 0-10 尺度漂移，标记为 ambiguous_low_scale）；系统保留原始分数且不做自动乘 10，并禁止该分数直接参与跨版本艺术分比较。")
		}
	} else if scoreScale == ScoreScaleUnknown {
		if lang == "en" {
			limitations = append(limitations, "Score scale could not be verified as 0-100; excluded from cross-revision artistic score comparison.")
		} else {
			limitations = append(limitations, "未能确认评分尺度为 0-100 百分制，禁止该分数直接参与跨版本艺术分比较。")
		}
	}
	if partialCapture {
		if lang == "en" {
			limitations = append(limitations, fmt.Sprintf("Incomplete capture coverage (captureStatus=%s, uncoveredScenes=%v); cannot be marked as full visual pass.", pctx.CaptureStatus, pctx.UncoveredScenes))
		} else {
			limitations = append(limitations, fmt.Sprintf("抽帧覆盖不完整（captureStatus=%s，未覆盖场景=%v），本次评价为部分覆盖，不能判定为完整通过。", pctx.CaptureStatus, pctx.UncoveredScenes))
		}
	}

	summary := SanitizeDiagnosticText(parsed.Summary)
	if summary == "" {
		if passed {
			summary = "技术硬门槛与视觉审片均已通过"
			if lang == "en" {
				summary = "Technical hard-gate and visual critique passed."
			}
		} else {
			summary = "视觉审片发现需定向修复的问题或存在未完整评估项"
			if lang == "en" {
				summary = "Visual critique found blocking defects or had incomplete coverage/evaluation."
			}
		}
	}

	return &VisualCritiqueReport{
		SchemaVersion:     VisualCritiqueSchemaVersion,
		ProtocolVersion:   VisualCritiqueProtocolVersion,
		ScoreScale:        scoreScale,
		EvaluationStatus:  evalStatus,
		Technical:         tech,
		Coverage:          coverage,
		MissingDimensions: missing,
		Dimensions:        dims,
		ArtisticScore:     score,
		Passed:            passed,
		Defects:           defects,
		Summary:           summary,
		ReviewLimitations: limitations,
		Truncated:         false,
		SampledFrameCount: len(sampledTimestamps),
		SampledTimestamps: append([]float64(nil), sampledTimestamps...),
	}, nil
}

// detectScoreScale determines whether artistic scores reliably conform to the 0-100 scale.
// It NEVER multiplies low scores by 10; ambiguous <=10 scores are preserved as-is and flagged
// so CandidateSelector cannot treat scale drift as real quality improvement.
func detectScoreScale(declared string, dims ArtisticDimensions) string {
	vals := []*float64{
		dims.VisualBeauty, dims.Creativity, dims.Motion,
		dims.VisualDetail, dims.Rhythm, dims.Intent, dims.Consistency,
	}
	nonNull := 0
	maxVal := -1.0
	for _, v := range vals {
		if v == nil || math.IsNaN(*v) {
			continue
		}
		nonNull++
		if *v > maxVal {
			maxVal = *v
		}
	}
	if nonNull == 0 {
		return ScoreScaleUnknown
	}
	normDecl := strings.ToLower(strings.TrimSpace(declared))
	if normDecl != "" && normDecl != ScoreScale0To100 && normDecl != "0_100" && normDecl != "percent" {
		if strings.Contains(normDecl, "10") && !strings.Contains(normDecl, "100") {
			return ScoreScaleAmbiguousLow
		}
		return ScoreScaleUnknown
	}
	if maxVal <= 10.0 {
		return ScoreScaleAmbiguousLow
	}
	return ScoreScale0To100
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

Scoring rules (STRICT 0-100 integer scale, nullable — NEVER use a 0-10 scale):
- Set "scoreScale": "0-100". Every non-null dimension MUST be a 0-100 score (NOT 0-10):
  - 90-100: Broadcast-ready polish, clean layout, strong hierarchy and craft.
  - 82-89: Passes quality bar; minor polish opportunities only, zero blocking defects.
  - 60-81: Usable draft with noticeable visual/layout/contrast flaws needing targeted repair.
  - 0-59: Severe overlaps, broken layout, unreadable text, or major intent deviation.
- visualBeauty (20%%), creativity (15%%), motion (20%%), visualDetail (10%%), rhythm (15%%), intent (15%%), consistency (5%%).
- If a dimension CANNOT be reliably judged from the available frames, set it to null — NEVER guess or inflate missing dimensions.
- Technical correctness is checked independently; do NOT include a technical score in dimensions.
- Distinguish concrete visual defects ("vlm_visual_defect") from subjective polish ("subjective_aesthetic").
- Only fill elementHint when the element is clearly identifiable; otherwise leave it empty.

%s
Return ONLY valid JSON matching this schema (no prose outside JSON):
{
  "scoreScale": "0-100",
  "passed": false,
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
