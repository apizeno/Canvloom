package agent

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/resources"
)

// VisualDirectionRef is a concise visual direction summary inside a CreativeConcept.
type VisualDirectionRef struct {
	Palette    []string `json:"palette"`
	Typography string   `json:"typography"`
	Materials  string   `json:"materials"`
}

// ConceptFeasibility holds deterministic, server-verified feasibility checks.
// Model self-claims are never trusted directly as verification.
type ConceptFeasibility struct {
	MeetsUserConstraints bool     `json:"meetsUserConstraints"`
	RespectsNegations    bool     `json:"respectsNegations"`
	EnginesSupported     bool     `json:"enginesSupported"`
	BudgetCompatible     bool     `json:"budgetCompatible"`
	RequiredEngines      []string `json:"requiredEngines"`
	MissingCapabilities  []string `json:"missingCapabilities,omitempty"`
	Status               string   `json:"status"` // supported | degraded_supported | infeasible
	Notes                []string `json:"notes,omitempty"`
}

// CreativeConcept represents one distinct creative direction candidate (Q4-01/Q4-02).
// Deliberately contains NO fabricated creativeScore or visualScore fields.
type CreativeConcept struct {
	CandidateID     string             `json:"candidateId"` // concept-a | concept-b | concept-c
	Title           string             `json:"title"`
	Objective       string             `json:"objective"`
	VisualMetaphor  string             `json:"visualMetaphor"`
	Differentiator  string             `json:"differentiator"`
	SubjectDesign   string             `json:"subjectDesign"`
	Composition     string             `json:"composition"`
	NarrativeArc    NarrativeArc       `json:"narrativeArc"`
	VisualDirection VisualDirectionRef `json:"visualDirection"`
	MotionLanguage  string             `json:"motionLanguage"`
	CameraDirection string             `json:"cameraDirection,omitempty"`
	RequiredEngines []string           `json:"requiredEngines"`
	AssetNeedsBrief []string           `json:"assetNeedsBrief,omitempty"`
	Risks           []string           `json:"risks,omitempty"`
	EstimatedTier   string             `json:"estimatedTier"` // compact | standard | rich
	QualityTargets  []string           `json:"qualityTargets"`
	Feasibility     ConceptFeasibility `json:"feasibility"`
}

// CreativeExplorationRecord persists all generated candidates, deterministic
// feasibility outcomes, selection rationale, and version (Q4-04).
type CreativeExplorationRecord struct {
	SchemaVersion           string            `json:"schemaVersion"` // "1.0"
	Version                 int               `json:"version"`
	Status                  string            `json:"status"`        // succeeded | awaiting_user_selection | skipped_fast | skipped_low_complexity | fused_single_pass | degraded_fallback | failed_hard_constraints
	SelectionMode           string            `json:"selectionMode"` // auto | user
	Candidates              []CreativeConcept `json:"candidates"`
	SelectedCandidateID     string            `json:"selectedCandidateId,omitempty"`
	SelectionRationale      string            `json:"selectionRationale,omitempty"`
	RejectedReasons         map[string]string `json:"rejectedReasons,omitempty"`
	SubstantiveDiffVerified bool              `json:"substantiveDiffVerified"`
}

// ExplorationPlanResult is the parsed output of a Pro multi-candidate exploration call.
type ExplorationPlanResult struct {
	Candidates             []CreativeConcept `json:"candidates"`
	RecommendedCandidateID string            `json:"recommendedCandidateId,omitempty"`
	RecommendationReason   string            `json:"recommendationReason,omitempty"`
}

// MandatoryDownstreamCalls returns the minimum calls that MUST be reserved for
// final motion implementation + initial final visual critique (when QL & vision are enabled).
func MandatoryDownstreamCalls(qlEnabled, visionCapable bool) int {
	if qlEnabled && visionCapable {
		return 2 // 1 mandatory Implementing + 1 mandatory final VLM critique
	}
	return 1 // 1 mandatory Implementing
}

// ShouldRunMultiCandidateExplorer returns true only for medium/high complexity Pro
// tasks when Q4 creative design is enabled and budget has enough headroom.
func ShouldRunMultiCandidateExplorer(mode string, analysis TaskAnalysis, remainingCalls int, qlEnabled, visionCapable bool) bool {
	if normalizeMode(mode) != "pro" {
		return false
	}
	if analysis.Complexity == "low" {
		return false
	}
	// Need at least: 1 explorer + 1 planning + MandatoryDownstreamCalls + 1 headroom for styleframe.
	minReq := 2 + MandatoryDownstreamCalls(qlEnabled, visionCapable)
	return remainingCalls >= minReq
}

// TargetStyleframeCount returns the adaptive number of Styleframes to render for the
// selected candidate while ALWAYS preserving MandatoryDownstreamCalls (Implementing + final critique).
func TargetStyleframeCount(mode string, analysis TaskAnalysis, remainingCallsAfterPlanning int, visionCapable, qlEnabled bool) int {
	m := normalizeMode(mode)
	if m == "fast" || analysis.Complexity == "low" {
		return 0
	}
	downstream := MandatoryDownstreamCalls(qlEnabled, visionCapable)
	callsPerSF := 1 // styleframe_gen
	if visionCapable {
		callsPerSF = 2 // styleframe_gen + styleframe_critique
	}
	if remainingCallsAfterPlanning < callsPerSF+downstream {
		return 0
	}
	if m == "standard" {
		if analysis.VisualDifficulty == "high" || analysis.Complexity == "high" {
			return 1
		}
		// Medium standard: allow 1 styleframe when at least 1 extra call remains beyond downstream.
		if remainingCallsAfterPlanning >= callsPerSF+downstream {
			return 1
		}
		return 0
	}
	// Pro mode: 1 for medium, 2 for high complexity ONLY when 2 styleframes + downstream still leave headroom.
	if analysis.Complexity == "high" && remainingCallsAfterPlanning >= 2*callsPerSF+downstream {
		return 2
	}
	return 1
}

var supportedEngineSet = map[string]bool{
	"gsap-svg":    true,
	"gsap-html":   true,
	"gsap-canvas": true,
}

// ValidateConceptFeasibility performs independent, deterministic hard-gate checks
// on a CreativeConcept. Never trusts model-supplied Feasibility fields.
func ValidateConceptFeasibility(c *CreativeConcept, in GenerateInput, analysis TaskAnalysis, remainingCalls int) ConceptFeasibility {
	f := ConceptFeasibility{
		MeetsUserConstraints: true,
		RespectsNegations:    true,
		EnginesSupported:     true,
		BudgetCompatible:     true,
		RequiredEngines:      append([]string(nil), c.RequiredEngines...),
	}

	combinedText := strings.ToLower(strings.Join([]string{
		c.Title, c.Objective, c.VisualMetaphor, c.SubjectDesign, c.Composition,
		c.MotionLanguage, c.CameraDirection,
		c.NarrativeArc.Opening, c.NarrativeArc.Development, c.NarrativeArc.Climax, c.NarrativeArc.Ending,
		strings.Join(c.AssetNeedsBrief, " "),
	}, " "))

	// 1. Check required fields (non-empty subject & objective).
	if strings.TrimSpace(c.Title) == "" || strings.TrimSpace(c.Objective) == "" || strings.TrimSpace(c.SubjectDesign) == "" {
		f.MeetsUserConstraints = false
		f.Notes = append(f.Notes, "missing required title, objective, or subjectDesign")
	}

	// 2. Check user explicit logo constraint if LogoURL provided.
	if strings.TrimSpace(in.LogoURL) != "" && !strings.Contains(combinedText, "logo") && !strings.Contains(combinedText, "标志") {
		f.Notes = append(f.Notes, "user supplied logoUrl should be explicitly staged in concept")
	}

	// 3. Check user explicit negations (e.g. "不要卡片", "no neon").
	for _, neg := range analysis.NegatedConcepts {
		switch neg {
		case "card":
			if containsAny(combinedText, "dashboard card", "card grid", "卡片网格", "卡片堆叠") {
				f.RespectsNegations = false
				f.Notes = append(f.Notes, "violates user negation: "+neg)
			}
		case "neon":
			if containsAny(combinedText, "neon", "霓虹", "cyberpunk", "赛博朋克") {
				f.RespectsNegations = false
				f.Notes = append(f.Notes, "violates user negation: "+neg)
			}
		case "dark":
			if containsAny(combinedText, "dark black background", "暗黑背景", "纯黑背景") {
				f.RespectsNegations = false
				f.Notes = append(f.Notes, "violates user negation: "+neg)
			}
		default:
			if neg != "" && strings.Contains(combinedText, strings.ToLower(neg)) {
				f.RespectsNegations = false
				f.Notes = append(f.Notes, "violates user negation: "+neg)
			}
		}
	}

	// 4. Deterministic engine & capability verification.
	if len(f.RequiredEngines) == 0 {
		f.RequiredEngines = []string{recommendedSingleEngine(analysis.RecommendedEngine)}
	}
	avail := make(map[string]bool, len(analysis.AvailableTools))
	for _, t := range analysis.AvailableTools {
		avail[strings.ToLower(strings.TrimSpace(t))] = true
	}
	if len(avail) == 0 {
		avail = supportedEngineSet
	}

	for _, eng := range f.RequiredEngines {
		e := strings.ToLower(strings.TrimSpace(eng))
		if e == "" || e == "hybrid" {
			continue
		}
		if !avail[e] {
			f.EnginesSupported = false
			f.MissingCapabilities = appendUnique(f.MissingCapabilities, "engine:"+e)
			f.Notes = append(f.Notes, fmt.Sprintf("engine %q is not supported in current trusted runtime", eng))
		}
	}
	if containsAny(combinedText, "three.js", "webgl", "blender", "raytracing", "live video footage") {
		f.EnginesSupported = false
		f.MissingCapabilities = appendUnique(f.MissingCapabilities, "webgl-3d-or-video-footage-unavailable")
		f.Notes = append(f.Notes, "concept depends on unavailable WebGL 3D or external video footage")
	}

	// 5. Budget compatibility.
	if remainingCalls <= 1 && c.EstimatedTier == "rich" {
		f.BudgetCompatible = false
		f.Notes = append(f.Notes, "remaining call budget too low for rich multi-stage tier")
	}

	// 6. Final deterministic status.
	switch {
	case !f.MeetsUserConstraints || !f.RespectsNegations:
		f.Status = "infeasible"
	case !f.EnginesSupported || !f.BudgetCompatible:
		f.Status = "degraded_supported"
	default:
		f.Status = "supported"
	}

	c.Feasibility = f
	return f
}

// VerifySubstantiveDifferentiation checks that multiple candidates genuinely differ
// in visual metaphor, subject design, composition, or motion language — not merely palette swaps.
func VerifySubstantiveDifferentiation(candidates []CreativeConcept) (bool, string) {
	if len(candidates) <= 1 {
		return true, ""
	}
	for i := 0; i < len(candidates); i++ {
		for j := i + 1; j < len(candidates); j++ {
			a := strings.ToLower(strings.TrimSpace(candidates[i].VisualMetaphor + " " + candidates[i].SubjectDesign + " " + candidates[i].MotionLanguage))
			b := strings.ToLower(strings.TrimSpace(candidates[j].VisualMetaphor + " " + candidates[j].SubjectDesign + " " + candidates[j].MotionLanguage))
			if a == b {
				return false, fmt.Sprintf("candidates %s and %s share identical visual metaphor, subject, and motion language", candidates[i].CandidateID, candidates[j].CandidateID)
			}
			sim := lexicalOverlapRatio(a, b)
			if sim > 0.85 {
				return false, fmt.Sprintf("candidates %s and %s have excessive conceptual overlap (%.0f%%)", candidates[i].CandidateID, candidates[j].CandidateID, sim*100)
			}
		}
	}
	return true, ""
}

func lexicalOverlapRatio(a, b string) float64 {
	pa := resources.AnalyzeQuery(a)
	pb := resources.AnalyzeQuery(b)
	if len(pa.Tokens) == 0 || len(pb.Tokens) == 0 {
		return 0
	}
	inter := 0
	for t := range pb.Tokens {
		if pa.Tokens[t] {
			inter++
		}
	}
	union := len(pa.Tokens) + len(pb.Tokens) - inter
	if union <= 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

// EvaluateAndSelectCandidate runs deterministic feasibility checks on all candidates
// and selects the best valid candidate without fabricating scores.
// If all candidates fail hard user constraints/negations, returns status "failed_hard_constraints"
// rather than disguising an invalid candidate as passed.
func EvaluateAndSelectCandidate(
	candidates []CreativeConcept,
	recommendedID string,
	recommendationReason string,
	in GenerateInput,
	analysis TaskAnalysis,
	remainingCalls int,
	interactive bool,
) CreativeExplorationRecord {
	rec := CreativeExplorationRecord{
		SchemaVersion:   "1.0",
		Version:         1,
		SelectionMode:   "auto",
		RejectedReasons: make(map[string]string),
	}
	if interactive {
		rec.SelectionMode = "user"
	}

	if len(candidates) == 0 {
		rec.Status = "failed_hard_constraints"
		rec.SelectionRationale = "no creative candidates were produced"
		return rec
	}

	// Normalize IDs and run independent deterministic feasibility checks.
	supportedIdx := make([]int, 0, len(candidates))
	degradedIdx := make([]int, 0, len(candidates))
	for i := range candidates {
		if strings.TrimSpace(candidates[i].CandidateID) == "" {
			candidates[i].CandidateID = fmt.Sprintf("concept-%c", 'a'+i)
		}
		f := ValidateConceptFeasibility(&candidates[i], in, analysis, remainingCalls)
		switch f.Status {
		case "supported":
			supportedIdx = append(supportedIdx, i)
		case "degraded_supported":
			degradedIdx = append(degradedIdx, i)
		default:
			rec.RejectedReasons[candidates[i].CandidateID] = strings.Join(f.Notes, "; ")
		}
	}

	rec.Candidates = candidates
	diffOK, diffNote := VerifySubstantiveDifferentiation(candidates)
	rec.SubstantiveDiffVerified = diffOK
	if !diffOK && diffNote != "" {
		rec.SelectionRationale = "warning: " + diffNote
	}

	// All candidates violated hard user constraints or negations: never disguise as pass.
	if len(supportedIdx) == 0 && len(degradedIdx) == 0 {
		rec.Status = "failed_hard_constraints"
		rec.SelectionRationale = "all candidates failed deterministic user hard-constraint or negation checks"
		return rec
	}

	pool := supportedIdx
	degradedSelection := false
	if len(pool) == 0 {
		pool = degradedIdx
		degradedSelection = true
	}

	// Pick model's recommended candidate if it passed the highest available gate; otherwise first passing candidate.
	chosenIdx := pool[0]
	for _, idx := range pool {
		if strings.EqualFold(candidates[idx].CandidateID, strings.TrimSpace(recommendedID)) {
			chosenIdx = idx
			break
		}
	}

	if interactive {
		rec.Status = "awaiting_user_selection"
		rec.SelectedCandidateID = candidates[chosenIdx].CandidateID
		rec.SelectionRationale = "recommended candidate passed deterministic gates; awaiting explicit user selection"
		return rec
	}

	rec.SelectedCandidateID = candidates[chosenIdx].CandidateID
	for _, idx := range candidates {
		if idx.CandidateID != rec.SelectedCandidateID {
			if _, already := rec.RejectedReasons[idx.CandidateID]; !already {
				rec.RejectedReasons[idx.CandidateID] = "not selected in favor of " + rec.SelectedCandidateID
			}
		}
	}

	if degradedSelection {
		rec.Status = "degraded_fallback"
		rec.SelectionRationale = fmt.Sprintf("selected %s under explicit non-critical capability/budget degradation (%s)",
			rec.SelectedCandidateID, strings.Join(candidates[chosenIdx].Feasibility.Notes, "; "))
	} else {
		rec.Status = "succeeded"
		if strings.TrimSpace(recommendationReason) != "" {
			rec.SelectionRationale = fmt.Sprintf("passed all deterministic hard gates; %s", strings.TrimSpace(recommendationReason))
		} else {
			rec.SelectionRationale = fmt.Sprintf("selected %s: passed user constraints, negation checks, engine feasibility, and budget gates", rec.SelectedCandidateID)
		}
	}
	return rec
}

// ParseExplorationJSON parses raw LLM output into ExplorationPlanResult.
func ParseExplorationJSON(raw string) (*ExplorationPlanResult, error) {
	s := extractJSONObject(raw)
	if s == "" {
		return nil, fmt.Errorf("no JSON object found in exploration output")
	}
	var out ExplorationPlanResult
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil, fmt.Errorf("parse exploration JSON: %w", err)
	}
	if len(out.Candidates) == 0 {
		return nil, fmt.Errorf("exploration output returned zero candidates")
	}
	if len(out.Candidates) > 3 {
		out.Candidates = out.Candidates[:3]
	}
	return &out, nil
}

func extractJSONObject(raw string) string {
	s := strings.TrimSpace(raw)
	if start := strings.Index(s, "{"); start >= 0 {
		if end := strings.LastIndex(s, "}"); end > start {
			return s[start : end+1]
		}
	}
	return ""
}
