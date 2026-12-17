package agent

import (
	"encoding/base64"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/resources"
	"github.com/apizeno/Canvloom/internal/protocol"
)

const (
	MaxQ5VisualRefImages     = 2
	MaxQ5VisualRefImageBytes = 180 * 1024
	MaxQ5VisualRefTotalBytes = 360 * 1024
)

// ResolveVisualReferencesEnabled resolves whether Q5 visual reference conditioning
// is enabled under strict 4-level precedence (default: false -> Static Compatibility).
func ResolveVisualReferencesEnabled(enableParam, disableParam bool) bool {
	if isTruthyEnv("CANVLOOM_MOTION_DISABLE_VISUAL_REFERENCES") {
		return false
	}
	if disableParam {
		return false
	}
	if enableParam || isTruthyEnv("CANVLOOM_MOTION_ENABLE_VISUAL_REFERENCES") {
		return true
	}
	return false
}

// ResolveQ5PrimitivesEnabled resolves whether Q5 professional primitives prompt
// injection is enabled under strict 4-level precedence (default: false).
func ResolveQ5PrimitivesEnabled(enableParam, disableParam bool) bool {
	if isTruthyEnv("CANVLOOM_MOTION_DISABLE_Q5_PRIMITIVES") {
		return false
	}
	if disableParam {
		return false
	}
	if enableParam || isTruthyEnv("CANVLOOM_MOTION_ENABLE_Q5_PRIMITIVES") {
		return true
	}
	return false
}

func isTruthyEnv(key string) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	return v == "1" || v == "true" || v == "yes"
}

// AttachedVisualReference records an exact disk-hash-verified Q5 reference keyframe
// attached to an actual LLM HTTP request.
type AttachedVisualReference struct {
	ReferenceID string  `json:"referenceId"`
	Version     string  `json:"version"`
	KeyframeID  string  `json:"keyframeId"`
	TimeSec     float64 `json:"timeSec"`
	SHA256      string  `json:"sha256"`
	Bytes       int     `json:"bytes"`
	Stage       string  `json:"stage"`
	Source      string  `json:"source"`
}

// VisualReferenceSelection captures the complete deterministic outcome of Q5 visual
// reference retrieval, admission checking, budget enforcement, and multimodal packaging.
type VisualReferenceSelection struct {
	Enabled             bool                      `json:"enabled"`
	Mode                string                    `json:"mode"` // disabled | vision_images | text_structured_fallback | no_admitted_reference_fallback
	SelectedIDs         []string                  `json:"selectedIds,omitempty"`
	RejectedIDs         map[string]string         `json:"rejectedIds,omitempty"`
	AttachedImages      []AttachedVisualReference `json:"attachedImages,omitempty"`
	ProtocolImages      []protocol.ImageInput     `json:"-"`
	PromptText          string                    `json:"-"`
	EstimatedTextTokens int                       `json:"estimatedTextTokens,omitempty"`
	TotalImageBytes     int                       `json:"totalImageBytes,omitempty"`
	Warnings            []string                  `json:"warnings,omitempty"`
}

// SelectVisualReferences deterministically retrieves and validates production-admitted
// Q5 visual references with zero extra LLM calls. Explicit referenceIDs NEVER bypass
// the 6-gate admission check (license, hashes, technical verification, human review,
// version/content hash binding, and non-revoked maturity).
func SelectVisualReferences(
	reg *resources.Registry,
	enabled bool,
	visionCapable bool,
	stage string,
	workType string,
	prompt string,
	explicitIDs []string,
	availableImageSlots int,
) VisualReferenceSelection {
	res := VisualReferenceSelection{
		Enabled: enabled,
		Mode:    "disabled",
	}
	if !enabled || reg == nil {
		return res
	}

	rootDir := reg.ReferencesRoot()
	chosen := make([]resources.CaseEntry, 0, 2)
	rejected := make(map[string]string)

	// 1. Explicit user-selected referenceIDs (strict admission enforced — no bypass!)
	if len(explicitIDs) > 0 {
		seen := make(map[string]bool, len(explicitIDs))
		for _, rawID := range explicitIDs {
			id := strings.TrimSpace(rawID)
			if id == "" || seen[id] {
				continue
			}
			seen[id] = true
			entry, adm := reg.LookupProductionVisualReference(id)
			if !adm.Eligible || entry == nil {
				rejected[id] = strings.Join(adm.Reasons, "; ")
				continue
			}
			if len(chosen) < 2 {
				chosen = append(chosen, *entry)
			}
		}
	} else {
		// 2. Deterministic automatic retrieval from production-admitted curated references
		admitted := reg.ProductionVisualReferences()
		wt := strings.ToLower(strings.TrimSpace(workType))
		qLower := strings.ToLower(strings.TrimSpace(prompt))

		type scoredRef struct {
			entry resources.CaseEntry
			score float64
		}
		ranked := make([]scoredRef, 0, len(admitted))
		for _, ref := range admitted {
			sc := 0.0
			for _, rwt := range ref.WorkTypes {
				if wt != "" && strings.EqualFold(rwt, wt) {
					sc += 5.0
				}
			}
			for _, tag := range ref.Tags {
				tl := strings.ToLower(tag)
				if tl != "" && strings.Contains(qLower, tl) {
					sc += 1.5
				}
			}
			if sc >= 3.0 {
				ranked = append(ranked, scoredRef{entry: ref, score: sc})
			}
		}
		sort.SliceStable(ranked, func(i, j int) bool {
			if ranked[i].score != ranked[j].score {
				return ranked[i].score > ranked[j].score
			}
			return ranked[i].entry.ID < ranked[j].entry.ID
		})
		if len(ranked) > 0 {
			chosen = append(chosen, ranked[0].entry)
		}
	}

	if len(rejected) > 0 {
		res.RejectedIDs = rejected
	}
	if len(chosen) == 0 {
		res.Mode = "no_admitted_reference_fallback"
		if len(explicitIDs) > 0 {
			res.Warnings = append(res.Warnings, "requested referenceIds did not pass production admission gates")
		} else {
			res.Warnings = append(res.Warnings, "no high-relevance curated visual reference admitted for workType="+workType)
		}
		return res
	}

	for _, c := range chosen {
		res.SelectedIDs = append(res.SelectedIDs, c.ID)
	}

	// Build compact anti-template textual reference framing (strictly bounded)
	var sb strings.Builder
	sb.WriteString("### Curated Visual Reference Guidance (Inspiration Only — User Intent Always Overrides)\n")
	sb.WriteString("- Borrow ONLY composition structure, safe margins, visual hierarchy, and motion clarity.\n")
	sb.WriteString("- NEVER copy reference brand names, copy, fixed colors, or unrelated subjects verbatim.\n")
	for _, ref := range chosen {
		summary := strings.TrimSpace(ref.StructuredTextSummary)
		if len(summary) > 420 {
			summary = summary[:420] + "..."
		}
		sb.WriteString(fmt.Sprintf("- [%s v%s | %s]: %s\n", ref.ID, ref.Version, ref.Title, summary))
		if ref.ReuseBoundary != nil && len(ref.ReuseBoundary.ForbiddenReuse) > 0 {
			sb.WriteString("  Avoid copying: " + strings.Join(ref.ReuseBoundary.ForbiddenReuse, "; ") + "\n")
		}
	}
	res.PromptText = strings.TrimSpace(sb.String())
	res.EstimatedTextTokens = resources.EstimateTokens(res.PromptText)

	// Pure-text model path: NEVER attach images; honestly mark text_structured_fallback
	if !visionCapable {
		res.Mode = "text_structured_fallback"
		return res
	}

	// Vision-capable path: attach 1-2 verified keyframes within unified image slot & byte caps
	maxImgs := MaxQ5VisualRefImages
	if availableImageSlots >= 0 && availableImageSlots < maxImgs {
		maxImgs = availableImageSlots
	}
	if maxImgs <= 0 {
		res.Mode = "text_structured_fallback"
		res.Warnings = append(res.Warnings, "multimodal image budget exhausted; fell back to structured text reference")
		return res
	}

	totalBytes := 0
	for _, ref := range chosen {
		if len(res.AttachedImages) >= maxImgs {
			break
		}
		// Pick up to 2 representative keyframes (prefer middle/climax keyframes)
		kfs := pickRepresentativeKeyframes(ref.Keyframes, maxImgs-len(res.AttachedImages))
		for _, kf := range kfs {
			if len(res.AttachedImages) >= maxImgs {
				break
			}
			absPath, err := resources.ValidateReferencePath(rootDir, kf.Path)
			if err != nil {
				res.Warnings = append(res.Warnings, fmt.Sprintf("skipped keyframe %s/%s: %v", ref.ID, kf.ID, err))
				continue
			}
			actualHash, err := resources.FileSHA256Hex(absPath)
			if err != nil || !strings.EqualFold(actualHash, kf.SHA256) {
				res.Warnings = append(res.Warnings, fmt.Sprintf("skipped keyframe %s/%s: disk sha256 mismatch", ref.ID, kf.ID))
				continue
			}
			raw, err := os.ReadFile(absPath)
			if err != nil {
				res.Warnings = append(res.Warnings, fmt.Sprintf("skipped keyframe %s/%s: unreadable", ref.ID, kf.ID))
				continue
			}
			if len(raw) > MaxQ5VisualRefImageBytes || totalBytes+len(raw) > MaxQ5VisualRefTotalBytes {
				res.Warnings = append(res.Warnings, fmt.Sprintf("skipped keyframe %s/%s: exceeds visual reference byte budget", ref.ID, kf.ID))
				continue
			}
			totalBytes += len(raw)
			res.ProtocolImages = append(res.ProtocolImages, protocol.ImageInput{
				MimeType: "image/jpeg",
				Base64:   base64.StdEncoding.EncodeToString(raw),
			})
			res.AttachedImages = append(res.AttachedImages, AttachedVisualReference{
				ReferenceID: ref.ID,
				Version:     ref.Version,
				KeyframeID:  kf.ID,
				TimeSec:     kf.TimeSec,
				SHA256:      actualHash,
				Bytes:       len(raw),
				Stage:       stage,
				Source:      "curated_reference_library_2.0",
			})
		}
	}

	res.TotalImageBytes = totalBytes
	if len(res.AttachedImages) > 0 {
		res.Mode = "vision_images"
	} else {
		res.Mode = "text_structured_fallback"
	}
	return res
}

func pickRepresentativeKeyframes(kfs []resources.ReferenceKeyframe, limit int) []resources.ReferenceKeyframe {
	if limit <= 0 || len(kfs) == 0 {
		return nil
	}
	if len(kfs) <= limit {
		return kfs
	}
	if limit == 1 {
		// Prefer hero/climax frame (index 2 of 4 if present, else middle)
		if len(kfs) >= 3 {
			return []resources.ReferenceKeyframe{kfs[2]}
		}
		return []resources.ReferenceKeyframe{kfs[len(kfs)/2]}
	}
	// Limit == 2: pick establishing + climax/detail frame
	if len(kfs) >= 3 {
		return []resources.ReferenceKeyframe{kfs[0], kfs[2]}
	}
	return kfs[:2]
}

// BuildQ5PrimitivesPromptBlock selects up to 4 task-relevant Q5 professional primitives
// and formats them as concise, exact API contracts with 1-line minimal examples.
// Returns empty when enableQ5Primitives is false (strict G0/G1 isolation).
func BuildQ5PrimitivesPromptBlock(reg *resources.Registry, enabled bool, workType, prompt string) (string, []string, int) {
	if !enabled || reg == nil {
		return "", nil, 0
	}
	cat := reg.Catalog()
	qLower := strings.ToLower(strings.TrimSpace(workType + " " + prompt))

	type scored struct {
		p     resources.PrimitiveInfo
		score float64
	}
	cands := make([]scored, 0, 6)
	for _, p := range cat.Primitives {
		if !p.IsQ5Pro() {
			continue
		}
		sc := 1.0
		if p.ID == "safeTypeReveal" {
			sc += 2.5 // broadly valuable for preventing text overlap across tasks
		}
		if (workType == "3d-product-explainer" || strings.Contains(qLower, "拆解") || strings.Contains(qLower, "exploded") || strings.Contains(qLower, "硬件")) &&
			(p.ID == "stagedExplode" || p.ID == "calloutLeader") {
			sc += 4.5
		}
		if (workType == "knowledge-explainer" || strings.Contains(qLower, "科普") || strings.Contains(qLower, "diagram")) &&
			(p.ID == "pathFlow" || p.ID == "calloutLeader") {
			sc += 4.0
		}
		if (workType == "brand-narrative" || workType == "web-portfolio-recap" || strings.Contains(qLower, "品牌")) &&
			(p.ID == "shapeMaskTransition" || p.ID == "cameraFocus") {
			sc += 4.0
		}
		for _, tag := range p.Tags {
			if strings.Contains(qLower, strings.ToLower(tag)) {
				sc += 1.2
			}
		}
		cands = append(cands, scored{p: p, score: sc})
	}
	sort.SliceStable(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return cands[i].p.ID < cands[j].p.ID
	})

	limit := 4
	if len(cands) < limit {
		limit = len(cands)
	}
	ids := make([]string, 0, limit)
	var sb strings.Builder
	sb.WriteString("### Q5 Composable Motion Primitives (window.CanvloomPrimitives v" + resources.PrimitivesContractVersion() + ")\n")
	sb.WriteString("Use only exact signatures below; adapt freely to the user's subject, theme, and aspect ratio:\n")
	for i := 0; i < limit; i++ {
		p := cands[i].p
		ids = append(ids, p.ID)
		sb.WriteString(fmt.Sprintf("- %s (v%s): %s | Example: `%s`\n", p.ID, p.Version, p.Signature, p.MinimalExample))
	}
	text := strings.TrimSpace(sb.String())
	return text, ids, resources.EstimateTokens(text)
}

// ScanReferencedPrimitivesInHTML detects static code mentions of CanvloomPrimitives.<id>(
// in generated HTML (strictly L3 static mention, distinct from L4 runtime execution).
func ScanReferencedPrimitivesInHTML(html string, reg *resources.Registry) []string {
	if html == "" || reg == nil {
		return nil
	}
	cat := reg.Catalog()
	found := make([]string, 0, 6)
	for _, p := range cat.Primitives {
		if strings.Contains(html, "CanvloomPrimitives."+p.ID+"(") {
			found = append(found, p.ID)
		}
	}
	return found
}
