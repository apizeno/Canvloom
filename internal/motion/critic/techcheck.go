package critic

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

// TechCheckItem represents one deterministic static/contract verification result.
type TechCheckItem struct {
	ID       string `json:"id"`
	Passed   bool   `json:"passed"`
	Blocking bool   `json:"blocking"`
	Detail   string `json:"detail"`
}

// TechnicalReport is Layer 1 (hard gate) of the M5 two-layer quality pipeline.
type TechnicalReport struct {
	Passed         bool            `json:"passed"`
	Score          float64         `json:"score"`
	Checks         []TechCheckItem `json:"checks"`
	BlockingIssues []CritiqueIssue `json:"blockingIssues,omitempty"`
}

var (
	reExternalScript   = regexp.MustCompile(`(?i)<script[^>]+src\s*=\s*["']https?://`)
	reNetworkCall      = regexp.MustCompile(`\b(fetch\s*\(|XMLHttpRequest|WebSocket|EventSource)\b`)
	reNonDetTimer      = regexp.MustCompile(`\b(setInterval\s*\(|setTimeout\s*\()`)
	reUnseededRand     = regexp.MustCompile(`\bMath\.random\s*\(`)
	reScriptOpen       = regexp.MustCompile(`(?i)<script\b`)
	reScriptClose      = regexp.MustCompile(`(?i)</script>`)
	reStyleframeVisual     = regexp.MustCompile(`(?i)<(svg|canvas|path|rect|circle|polygon|ellipse|line|text|img|h1|h2|h3|p|div|section|main)\b`)
	reLargePxTransformOrig = regexp.MustCompile(`(?i)transformOrigin\s*:\s*["'][^"']*\b([1-9]\d{2,})px`)
	reZeroPxTransformOrig  = regexp.MustCompile(`(?i)transformOrigin\s*:\s*["']\s*0px\s+0px\s*["']`)
)

// RunTechnicalCheck executes deterministic hard-gate checks on motion HTML.
// A failure in any blocking check sets TechnicalReport.Passed = false, which
// cannot be overridden by a high VLM aesthetic score.
func RunTechnicalCheck(html string, sp *spec.MotionSpec) TechnicalReport {
	trimmed := strings.TrimSpace(html)
	lower := strings.ToLower(trimmed)

	checks := make([]TechCheckItem, 0, 7)
	blockingIssues := make([]CritiqueIssue, 0)

	addCheck := func(id string, passed, blocking bool, detail, issueType, suggestion string) {
		checks = append(checks, TechCheckItem{
			ID:       id,
			Passed:   passed,
			Blocking: blocking,
			Detail:   detail,
		})
		if !passed && blocking {
			blockingIssues = append(blockingIssues, CritiqueIssue{
				ID:          fmt.Sprintf("tech-%s", id),
				SceneID:     "global",
				TimeRange:   [2]float64{0, 0},
				Severity:    "critical",
				Type:        issueType,
				Evidence:    detail,
				Suggestion:  suggestion,
				RepairScope: "global",
			})
		}
	}

	// 1. Complete HTML5 document structure
	hasDoc := len(trimmed) > 80 && strings.Contains(lower, "<html") && strings.Contains(lower, "</html>") && strings.Contains(lower, "<body")
	addCheck(
		"html-structure",
		hasDoc,
		true,
		boolMsg(hasDoc, "Valid HTML5 document envelope", "HTML document is empty or missing <html>/<body>/</html> closing tags"),
		"technical-structure",
		"Return a complete self-contained <!doctype html><html>...<body>...</body></html> document.",
	)

	// 2. Balanced script tags
	openCount := len(reScriptOpen.FindAllString(trimmed, -1))
	closeCount := len(reScriptClose.FindAllString(trimmed, -1))
	balanced := openCount > 0 && openCount == closeCount
	addCheck(
		"script-balance",
		balanced,
		true,
		boolMsg(balanced, fmt.Sprintf("Balanced <script> tags (%d)", openCount), fmt.Sprintf("Unbalanced or missing <script> tags (open=%d, close=%d)", openCount, closeCount)),
		"technical-syntax",
		"Ensure every <script> block is properly closed and contains valid GSAP timeline code.",
	)

	// 3. Deterministic timeline registration
	hasTimeline := strings.Contains(trimmed, "gsap.timeline") ||
		strings.Contains(trimmed, "registerTimeline") ||
		strings.Contains(trimmed, "__canvloomTimeline") ||
		strings.Contains(trimmed, "__canvloomMotion")
	addCheck(
		"gsap-timeline",
		hasTimeline,
		true,
		boolMsg(hasTimeline, "GSAP timeline & Canvloom runtime hook present", "Missing GSAP timeline or window.CanvloomMotion.registerTimeline / window.__canvloomTimeline hook"),
		"technical-runtime",
		"Create a master gsap.timeline({ paused: true }) and register it via window.CanvloomMotion.registerTimeline(tl, DURATION).",
	)

	// 4. Sandbox isolation (no external script URLs or network calls)
	noExtScript := !reExternalScript.MatchString(trimmed)
	noNetwork := !reNetworkCall.MatchString(trimmed)
	sandboxOK := noExtScript && noNetwork
	addCheck(
		"sandbox-isolation",
		sandboxOK,
		true,
		boolMsg(sandboxOK, "No external CDN scripts or runtime network calls", "Detected external http(s) <script> or fetch/XHR call blocked by strict sandbox CSP"),
		"technical-security",
		"Remove all remote script URLs and network calls; use local /motion/gsap.min.js and window.CanvloomPrimitives only.",
	)

	// 5. Non-deterministic timers (advisory warning, deducts technical score)
	noTimers := !reNonDetTimer.MatchString(trimmed)
	addCheck(
		"deterministic-clock",
		noTimers,
		false,
		boolMsg(noTimers, "No setInterval/setTimeout wall-clock timers", "Detected setInterval/setTimeout; prefer GSAP timeline timestamps for deterministic seek"),
		"technical-determinism",
		"Replace setInterval/setTimeout with GSAP timeline tweens/callbacks.",
	)

	// 6. Seeded randomness (advisory warning)
	noUnseeded := !reUnseededRand.MatchString(trimmed)
	addCheck(
		"seeded-rng",
		noUnseeded,
		false,
		boolMsg(noUnseeded, "No unseeded Math.random() calls", "Detected Math.random(); use window.CanvloomMotion.createRng(seed) for deterministic visuals"),
		"technical-determinism",
		"Replace Math.random() with window.CanvloomMotion.createRng(2026).",
	)

	// 6b. Auxiliary (non-blocking) SVG transformOrigin risk signal (M4.5-A).
	// Real Runtime geometry evidence takes priority; this lint only flags suspicious CSS px origins inside SVG scenes.
	if strings.Contains(lower, "<svg") {
		hasLargePxOrigin := reLargePxTransformOrig.MatchString(trimmed)
		hasZeroPxWithRotOrScale := reZeroPxTransformOrig.MatchString(trimmed) && (strings.Contains(lower, "rotation") || strings.Contains(lower, "scale"))
		if hasLargePxOrigin || hasZeroPxWithRotOrScale {
			addCheck(
				"svg-transform-origin-risk",
				false,
				false,
				"Auxiliary risk signal: SVG scene uses CSS pixel transformOrigin (e.g. >=100px or 0px 0px with rotation/scale); verify real Runtime geometry or use svgOrigin / percentage origin / barChartGrow",
				"svg-anchor-risk",
				"Prefer GSAP svgOrigin (in SVG viewBox space), percentage transformOrigin (e.g. '50% 100%'), or CanvloomPrimitives.barChartGrow for SVG elements.",
			)
		}
	}

	// 7. Optional MotionSpec structural sanity
	if sp != nil {
		specErr := sp.Validate()
		specOK := specErr == nil
		detail := "MotionSpec v1.0 valid"
		if specErr != nil {
			detail = "MotionSpec validation error: " + specErr.Error()
		}
		addCheck(
			"spec-contract",
			specOK,
			false,
			detail,
			"spec-contract",
			"Ensure all scenes have unique IDs and valid [start, end] ranges within canvas duration.",
		)
	}

	passed := len(blockingIssues) == 0
	score := 100.0
	for _, ch := range checks {
		if !ch.Passed {
			if ch.Blocking {
				score -= 30
			} else {
				score -= 8
			}
		}
	}
	if score < 0 {
		score = 0
	}
	if !passed && score > 40 {
		score = 40
	}

	return TechnicalReport{
		Passed:         passed,
		Score:          score,
		Checks:         checks,
		BlockingIssues: blockingIssues,
	}
}

func boolMsg(ok bool, passMsg, failMsg string) string {
	if ok {
		return passMsg
	}
	return failMsg
}

// RunStyleframeTechnicalCheck executes deterministic Layer 1 checks for static
// Q4 HTML/SVG/Canvas Styleframes. Unlike full motion HTML, a static Styleframe
// does NOT require a GSAP timeline registration, but MUST be complete, contain
// substantive visual elements, and strictly obey sandbox/CSP isolation.
func RunStyleframeTechnicalCheck(html string) TechnicalReport {
	trimmed := strings.TrimSpace(html)
	lower := strings.ToLower(trimmed)

	checks := make([]TechCheckItem, 0, 4)
	blockingIssues := make([]CritiqueIssue, 0)

	addCheck := func(id string, passed, blocking bool, detail, issueType, suggestion string) {
		checks = append(checks, TechCheckItem{
			ID:       id,
			Passed:   passed,
			Blocking: blocking,
			Detail:   detail,
		})
		if !passed && blocking {
			blockingIssues = append(blockingIssues, CritiqueIssue{
				ID:          fmt.Sprintf("sf-tech-%s", id),
				SceneID:     "styleframe",
				TimeRange:   [2]float64{0, 0},
				Severity:    "critical",
				Type:        issueType,
				Evidence:    detail,
				Suggestion:  suggestion,
				RepairScope: "global",
			})
		}
	}

	// 1. Complete HTML5 document structure
	hasDoc := len(trimmed) > 80 && strings.Contains(lower, "<html") && strings.Contains(lower, "</html>") && strings.Contains(lower, "<body")
	addCheck(
		"html-structure",
		hasDoc,
		true,
		boolMsg(hasDoc, "Valid static Styleframe HTML5 envelope", "Styleframe HTML is empty or missing <html>/<body>/</html> closing tags"),
		"technical-structure",
		"Return a complete self-contained <!doctype html><html>...<body>...</body></html> document.",
	)

	// 2. Balanced script tags (0 scripts is allowed for pure SVG/HTML static styleframes)
	openCount := len(reScriptOpen.FindAllString(trimmed, -1))
	closeCount := len(reScriptClose.FindAllString(trimmed, -1))
	balanced := openCount == closeCount
	addCheck(
		"script-balance",
		balanced,
		true,
		boolMsg(balanced, fmt.Sprintf("Balanced <script> tags (%d)", openCount), fmt.Sprintf("Unbalanced <script> tags (open=%d, close=%d)", openCount, closeCount)),
		"technical-syntax",
		"Ensure every <script> tag is properly closed.",
	)

	// 3. Substantive visual elements present
	hasVisual := reStyleframeVisual.MatchString(trimmed)
	addCheck(
		"visual-content",
		hasVisual,
		true,
		boolMsg(hasVisual, "Contains substantive SVG/Canvas/HTML visual elements", "Styleframe lacks substantive SVG, Canvas, or HTML visual elements"),
		"technical-visual",
		"Render concrete SVG, Canvas 2D, or HTML/CSS subject geometry and typography.",
	)

	// 4. Sandbox isolation (no external script URLs or network calls)
	noExtScript := !reExternalScript.MatchString(trimmed)
	noNetwork := !reNetworkCall.MatchString(trimmed)
	sandboxOK := noExtScript && noNetwork
	addCheck(
		"sandbox-isolation",
		sandboxOK,
		true,
		boolMsg(sandboxOK, "No external CDN scripts or runtime network calls", "Detected external http(s) <script> or fetch/XHR call blocked by strict sandbox CSP"),
		"technical-security",
		"Remove all remote script URLs and network calls.",
	)

	passed := len(blockingIssues) == 0
	score := 100.0
	for _, ch := range checks {
		if !ch.Passed {
			score -= 30
		}
	}
	if score < 0 {
		score = 0
	}
	if !passed && score > 40 {
		score = 40
	}

	return TechnicalReport{
		Passed:         passed,
		Score:          score,
		Checks:         checks,
		BlockingIssues: blockingIssues,
	}
}
