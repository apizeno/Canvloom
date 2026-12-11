package critic

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strings"
)

const DefaultPassThreshold = 85.0

// Dimensions holds the 7 M5 evaluation dimensions (each 0-100).
type Dimensions struct {
	Visual     float64 `json:"visual"`     // 20%
	Motion     float64 `json:"motion"`     // 20%
	Rhythm     float64 `json:"rhythm"`     // 15%
	Creativity float64 `json:"creativity"` // 15%
	Intent     float64 `json:"intent"`     // 10%
	Layout     float64 `json:"layout"`     // 10%
	Technical  float64 `json:"technical"`  // 10%
}

// CritiqueIssue is an evidence-backed structured defect report item.
type CritiqueIssue struct {
	ID          string     `json:"id"`
	SceneID     string     `json:"sceneId,omitempty"`
	TimeRange   [2]float64 `json:"timeRange"`
	Severity    string     `json:"severity"` // critical | major | minor
	Type        string     `json:"type"`
	Evidence    string     `json:"evidence"`
	Suggestion  string     `json:"suggestion"`
	RepairScope string     `json:"repairScope"` // param | scene | global
}

// CritiqueReport is the M5 structured audit output with backend-computed weighted score
// plus backward-compatible flat fields (`passed`, `summary`, `issues`, `fixedHtml`).
type CritiqueReport struct {
	Status            string          `json:"status"` // passed | needs_repair | repaired | needs_review | not_reviewed
	Passed            bool            `json:"passed"`
	TechnicalPass     bool            `json:"technicalPass"`
	Score             float64         `json:"score"`
	Dimensions        Dimensions      `json:"dimensions"`
	Summary           string          `json:"summary"`
	Issues            []string        `json:"issues"`
	StructuredIssues  []CritiqueIssue `json:"structuredIssues"`
	ReviewLimitations []string        `json:"reviewLimitations"`
	TechnicalReport   TechnicalReport `json:"technicalReport"`
	FixedHTML         string          `json:"fixedHtml,omitempty"`
	Model             string          `json:"model,omitempty"`
	RouteMode         string          `json:"routeMode,omitempty"`
}

// ComputeWeightedScore calculates the authoritative backend score (rounded to 1 decimal)
// using the M5 weights: visual 20%, motion 20%, rhythm 15%, creativity 15%, intent 10%, layout 10%, technical 10%.
func ComputeWeightedScore(d Dimensions) float64 {
	raw := clamp100(d.Visual)*0.20 +
		clamp100(d.Motion)*0.20 +
		clamp100(d.Rhythm)*0.15 +
		clamp100(d.Creativity)*0.15 +
		clamp100(d.Intent)*0.10 +
		clamp100(d.Layout)*0.10 +
		clamp100(d.Technical)*0.10
	return math.Round(raw*10) / 10
}

func clamp100(v float64) float64 {
	if math.IsNaN(v) || v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

var critiqueFenceRe = regexp.MustCompile("(?s)```(?:json)?\\s*(\\{.*?\\})\\s*```")

type rawVLMResponse struct {
	Passed            *bool           `json:"passed"`
	Status            string          `json:"status"`
	Summary           string          `json:"summary"`
	Dimensions        *Dimensions     `json:"dimensions"`
	Issues            json.RawMessage `json:"issues"`
	StructuredIssues  []CritiqueIssue `json:"structuredIssues"`
	ReviewLimitations []string        `json:"reviewLimitations"`
	FixedHTML         string          `json:"fixedHtml"`
}

// ParseAndValidateCritique parses the VLM's JSON output, merges Layer 1 technical findings,
// recomputes the weighted score on the backend, and enforces the technical hard-gate.
func ParseAndValidateCritique(raw string, tech TechnicalReport, lang string, passThreshold float64) (*CritiqueReport, error) {
	if passThreshold <= 0 {
		passThreshold = DefaultPassThreshold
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

	var parsed rawVLMResponse
	if err := json.Unmarshal([]byte(s), &parsed); err != nil {
		return nil, err
	}

	// Parse issues flexibly: supports either structured CritiqueIssue[] or legacy string[]
	structured := make([]CritiqueIssue, 0)
	flatIssues := make([]string, 0)

	if len(parsed.StructuredIssues) > 0 {
		structured = append(structured, parsed.StructuredIssues...)
	}
	if len(parsed.Issues) > 0 {
		var asStruct []CritiqueIssue
		if err := json.Unmarshal(parsed.Issues, &asStruct); err == nil && len(asStruct) > 0 && (asStruct[0].Evidence != "" || asStruct[0].Type != "") {
			structured = append(structured, asStruct...)
		} else {
			var asStrings []string
			if err := json.Unmarshal(parsed.Issues, &asStrings); err == nil {
				for i, msg := range asStrings {
					msg = strings.TrimSpace(msg)
					if msg == "" {
						continue
					}
					flatIssues = append(flatIssues, msg)
					if len(structured) == 0 {
						structured = append(structured, CritiqueIssue{
							ID:          fmt.Sprintf("issue-%02d", i+1),
							SceneID:     "global",
							TimeRange:   [2]float64{0, 0},
							Severity:    "major",
							Type:        "visual-defect",
							Evidence:    msg,
							Suggestion:  msg,
							RepairScope: "scene",
						})
					}
				}
			}
		}
	}

	// Prepend Layer 1 blocking technical issues
	if len(tech.BlockingIssues) > 0 {
		structured = append(append([]CritiqueIssue(nil), tech.BlockingIssues...), structured...)
	}

	// Normalize structured issue IDs, severities, and flat summary list
	for i := range structured {
		if strings.TrimSpace(structured[i].ID) == "" {
			structured[i].ID = fmt.Sprintf("issue-%02d", i+1)
		}
		sev := strings.ToLower(strings.TrimSpace(structured[i].Severity))
		if sev != "critical" && sev != "major" && sev != "minor" {
			sev = "major"
		}
		structured[i].Severity = sev
		scope := strings.ToLower(strings.TrimSpace(structured[i].RepairScope))
		if scope != "param" && scope != "scene" && scope != "global" {
			scope = "scene"
		}
		structured[i].RepairScope = scope
		if structured[i].TimeRange[1] < structured[i].TimeRange[0] {
			structured[i].TimeRange[1] = structured[i].TimeRange[0]
		}
	}
	if len(flatIssues) == 0 {
		for _, it := range structured {
			label := it.Evidence
			if label == "" {
				label = it.Suggestion
			}
			if it.SceneID != "" && it.SceneID != "global" {
				label = fmt.Sprintf("[%s] %s", it.SceneID, label)
			}
			if label != "" {
				flatIssues = append(flatIssues, label)
			}
		}
	}

	// Compute dimensions (fallback to sensible defaults if legacy VLM omitted dimensions)
	var dims Dimensions
	if parsed.Dimensions != nil {
		dims = Dimensions{
			Visual:     clamp100(parsed.Dimensions.Visual),
			Motion:     clamp100(parsed.Dimensions.Motion),
			Rhythm:     clamp100(parsed.Dimensions.Rhythm),
			Creativity: clamp100(parsed.Dimensions.Creativity),
			Intent:     clamp100(parsed.Dimensions.Intent),
			Layout:     clamp100(parsed.Dimensions.Layout),
			Technical:  clamp100(parsed.Dimensions.Technical),
		}
	} else {
		base := 68.0
		if parsed.Passed != nil && *parsed.Passed && tech.Passed {
			base = 88.0
		}
		dims = Dimensions{
			Visual:     base,
			Motion:     base,
			Rhythm:     base,
			Creativity: base,
			Intent:     base,
			Layout:     base,
			Technical:  tech.Score,
		}
	}

	// Technical hard-gate: cap technical dimension by Layer 1 technical score
	if dims.Technical > tech.Score {
		dims.Technical = tech.Score
	}
	if !tech.Passed && dims.Technical > 40 {
		dims.Technical = 40
	}

	// Authoritative backend weighted score
	score := ComputeWeightedScore(dims)

	// Hard gate: cannot pass if technical check failed OR score < threshold OR critical issue exists
	hasCritical := false
	for _, it := range structured {
		if it.Severity == "critical" {
			hasCritical = true
			break
		}
	}
	passed := tech.Passed && !hasCritical && score >= passThreshold
	if parsed.Passed != nil && !*parsed.Passed {
		passed = false
	}

	status := "passed"
	if !passed {
		if strings.TrimSpace(parsed.FixedHTML) != "" {
			status = "needs_repair"
		} else {
			status = "needs_review"
		}
	}

	// Honest review limitations (M5-01 / 10.1)
	limitations := append([]string(nil), parsed.ReviewLimitations...)
	defaultLim := "视觉模型仅分析带时间戳的关键帧序列，未直接读取完整视频"
	if lang == "en" {
		defaultLim = "Vision model evaluated timestamped keyframe snapshots rather than full 60fps video."
	}
	hasDefault := false
	for _, l := range limitations {
		if strings.Contains(strings.ToLower(l), "keyframe") || strings.Contains(l, "关键帧") {
			hasDefault = true
			break
		}
	}
	if !hasDefault {
		limitations = append(limitations, defaultLim)
	}

	summary := strings.TrimSpace(parsed.Summary)
	if summary == "" {
		if passed {
			summary = "技术检查与视觉审片均已通过"
			if lang == "en" {
				summary = "Technical hard-gate and visual critique passed."
			}
		} else {
			summary = "发现待优化的技术或视觉问题"
			if lang == "en" {
				summary = "Detected technical or visual issues requiring repair."
			}
		}
	}

	return &CritiqueReport{
		Status:            status,
		Passed:            passed,
		TechnicalPass:     tech.Passed,
		Score:             score,
		Dimensions:        dims,
		Summary:           summary,
		Issues:            flatIssues,
		StructuredIssues:  structured,
		ReviewLimitations: limitations,
		TechnicalReport:   tech,
		FixedHTML:         strings.TrimSpace(parsed.FixedHTML),
	}, nil
}
