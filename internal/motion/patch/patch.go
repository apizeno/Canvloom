package patch

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/critic"
	motionruntime "github.com/apizeno/Canvloom/internal/motion/runtime"
	"github.com/apizeno/Canvloom/internal/motion/spec"
	"golang.org/x/net/html"
)

// The 7 strictly typed declarative Patch operations (M4).
const (
	OpSetText               = "set_text"
	OpSetTransform          = "set_transform"
	OpSetStyle              = "set_style"
	OpSetZIndex             = "set_z_index"
	OpSetVisibility         = "set_visibility"
	OpSetTiming             = "set_timing"
	OpReplaceObjectSubtree  = "replace_object_subtree"
	overrideStyleElementID  = "cv-patch-overrides"
	maxPatchOpsPerRequest   = 24
	maxTextReplacementChars = 240
)

var (
	reValidColor = regexp.MustCompile(`^(#([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})|rgba?\(\s*\d{1,3}\s*,\s*\d{1,3}\s*,\s*\d{1,3}(\s*,\s*(0|1|0?\.\d+))?\s*\))$`)
	svgTagSet    = map[string]bool{
		"svg": true, "g": true, "path": true, "rect": true, "circle": true,
		"ellipse": true, "line": true, "polyline": true, "polygon": true,
		"text": true, "tspan": true, "use": true, "image": true,
	}
)

// MotionPatchOp is a single strictly typed, parameter-validated declarative operation.
type MotionPatchOp struct {
	Op              string   `json:"op"`
	ObjectID        string   `json:"objectId"`
	Text            *string  `json:"text,omitempty"`
	DX              *float64 `json:"dx,omitempty"`
	DY              *float64 `json:"dy,omitempty"`
	Scale           *float64 `json:"scale,omitempty"`
	Color           *string  `json:"color,omitempty"`
	BackgroundColor *string  `json:"backgroundColor,omitempty"`
	Fill            *string  `json:"fill,omitempty"`
	Stroke          *string  `json:"stroke,omitempty"`
	Opacity         *float64 `json:"opacity,omitempty"`
	ZIndex          *int     `json:"zIndex,omitempty"`
	Visible         *bool    `json:"visible,omitempty"`
	StartSec        *float64 `json:"startSec,omitempty"`
	EndSec          *float64 `json:"endSec,omitempty"`
	ReplacementHTML *string  `json:"replacementHtml,omitempty"`
}

// MotionPatchRequest is the version-locked atomic patch input.
type MotionPatchRequest struct {
	BaseRevisionID  string          `json:"baseRevisionId"`
	BaseHTMLSHA256  string          `json:"baseHtmlSha256"`
	BaseSpecSHA256  string          `json:"baseSpecSha256,omitempty"`
	Source          string          `json:"source"` // user_direct | user_nl_local | quality_loop_local
	TargetObjectIDs []string        `json:"targetObjectIds,omitempty"`
	Ops             []MotionPatchOp `json:"ops"`
}

// PatchResult records the atomic outcome, hashes, non-target protection status, and diagnostics.
type PatchResult struct {
	Applied              bool                        `json:"applied"`
	NewHTML              string                      `json:"newHtml,omitempty"`
	NewHTMLSHA256        string                      `json:"newHtmlSha256,omitempty"`
	NewSpec              *spec.MotionSpec            `json:"newSpec,omitempty"`
	NewSpecSHA256        string                      `json:"newSpecSha256,omitempty"`
	AppliedOps           int                         `json:"appliedOps"`
	AffectedObjectIDs    []string                    `json:"affectedObjectIds,omitempty"`
	NonTargetCheckPassed bool                        `json:"nonTargetCheckPassed"`
	TechnicalReport      *critic.TechnicalReport     `json:"technicalReport,omitempty"`
	BindingReport        *critic.ObjectBindingReport `json:"bindingReport,omitempty"`
	FallbackReason       string                      `json:"fallbackReason,omitempty"`
	Warnings             []string                    `json:"warnings,omitempty"`
}

// HashSpec computes a deterministic SHA-256 digest of a MotionSpec (empty string if nil).
func HashSpec(sp *spec.MotionSpec) string {
	if sp == nil {
		return ""
	}
	b, err := json.Marshal(sp)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func hashBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// ApplyPatch atomically validates and applies a batch of declarative MotionPatchOps
// against currentHTML and currentSpec, enforcing:
//   - strict operation/parameter whitelists (zero arbitrary JS/CSS injection)
//   - verified object binding & text ownership boundaries
//   - non-target object structural & hash integrity
//   - Layer 1 technical hard-gate verification
//
// On any error, the original HTML and MotionSpec remain completely untouched.
func ApplyPatch(currentHTML string, currentSpec *spec.MotionSpec, req MotionPatchRequest) (*PatchResult, error) {
	res := &PatchResult{}
	if strings.TrimSpace(currentHTML) == "" {
		res.FallbackReason = "current_html_empty"
		return res, fmt.Errorf("current HTML is empty")
	}
	if len(req.Ops) == 0 {
		res.FallbackReason = "no_patch_ops"
		return res, fmt.Errorf("at least one patch operation is required")
	}
	if len(req.Ops) > maxPatchOpsPerRequest {
		res.FallbackReason = "too_many_patch_ops"
		return res, fmt.Errorf("patch op count %d exceeds limit %d", len(req.Ops), maxPatchOpsPerRequest)
	}

	// Pre-audit current bindings so only deterministically verified capabilities can execute.
	preAudit := critic.AuditHTMLObjectBindings(currentHTML, currentSpec)
	auditByID := make(map[string]critic.ObjectBindingAuditItem, len(preAudit.Items))
	for _, it := range preAudit.Items {
		auditByID[it.ObjectID] = it
	}

	// Clone MotionSpec so partial failures never mutate caller's spec.
	var workingSpec *spec.MotionSpec
	if currentSpec != nil {
		rawSpec, err := json.Marshal(currentSpec)
		if err != nil {
			res.FallbackReason = "spec_clone_failed"
			return res, fmt.Errorf("clone spec: %w", err)
		}
		var cloned spec.MotionSpec
		if err := json.Unmarshal(rawSpec, &cloned); err != nil {
			res.FallbackReason = "spec_clone_unmarshal_failed"
			return res, fmt.Errorf("unmarshal cloned spec: %w", err)
		}
		workingSpec = &cloned
	}

	// Parse HTML document into DOM tree.
	doc, err := html.Parse(strings.NewReader(currentHTML))
	if err != nil {
		res.FallbackReason = "html_parse_failed"
		return res, fmt.Errorf("parse HTML: %w", err)
	}

	// Collect allowed target object set.
	targetSet := make(map[string]bool)
	for _, tid := range req.TargetObjectIDs {
		if t := strings.TrimSpace(tid); t != "" {
			targetSet[t] = true
		}
	}
	for _, op := range req.Ops {
		oid := strings.TrimSpace(op.ObjectID)
		if oid == "" {
			res.FallbackReason = "missing_object_id"
			return res, fmt.Errorf("patch op %q requires non-empty objectId", op.Op)
		}
		if len(req.TargetObjectIDs) > 0 && !targetSet[oid] {
			res.FallbackReason = "op_outside_declared_target_scope"
			return res, fmt.Errorf("patch op targets %q which is outside targetObjectIds", oid)
		}
		targetSet[oid] = true
	}

	// Snapshot non-target object DOM hashes before mutation.
	beforeNonTarget := snapshotNonTargetSubtrees(doc, targetSet)

	// Load existing override CSS rules (if previously patched) keyed by objectId.
	overrideRules := parseExistingOverrideRules(doc)
	timingUpdates := make(map[string][2]float64)

	appliedCount := 0
	for i, op := range req.Ops {
		oid := strings.TrimSpace(op.ObjectID)
		item, hasAudit := auditByID[oid]
		if !hasAudit {
			res.FallbackReason = "object_not_declared_in_spec"
			return res, fmt.Errorf("op[%d]: object %q not declared in MotionSpec", i, oid)
		}
		if item.Status == "missing" || item.Status == "duplicate" {
			res.FallbackReason = fmt.Sprintf("object_%s_binding", item.Status)
			return res, fmt.Errorf("op[%d]: object %q has %s binding and cannot be patched", i, oid, item.Status)
		}
		if item.Status == "unsupported_canvas" {
			res.FallbackReason = "canvas_custom_not_dom_editable"
			return res, fmt.Errorf("op[%d]: object %q is canvas-custom and not DOM-editable", i, oid)
		}

		objNode := findUniqueObjectNode(doc, oid)
		if objNode == nil {
			res.FallbackReason = "unique_dom_node_not_found"
			return res, fmt.Errorf("op[%d]: unique DOM node for %q not found", i, oid)
		}
		isSVG := svgTagSet[strings.ToLower(objNode.Data)] || item.RenderKind == "svg"

		switch op.Op {
		case OpSetText:
			if op.Text == nil {
				res.FallbackReason = "missing_text_value"
				return res, fmt.Errorf("op[%d]: set_text requires text value", i)
			}
			newText := *op.Text
			if len([]rune(newText)) > maxTextReplacementChars {
				res.FallbackReason = "text_exceeds_max_length"
				return res, fmt.Errorf("op[%d]: text exceeds %d char limit", i, maxTextReplacementChars)
			}
			if !item.HasTextSlot {
				res.FallbackReason = "unsafe_or_missing_owned_text_slot"
				return res, fmt.Errorf("op[%d]: object %q lacks a verified owned leaf text slot", i, oid)
			}
			slotNode := findOwnedSafeTextSlot(objNode, oid)
			if slotNode == nil {
				res.FallbackReason = "owned_text_slot_not_found"
				return res, fmt.Errorf("op[%d]: could not locate safe owned text slot inside %q", i, oid)
			}
			replaceLeafTextContent(slotNode, newText)
			updateSpecObjectCopyText(workingSpec, oid, newText)
			appliedCount++

		case OpSetTransform:
			dx, dy, scale := 0.0, 0.0, 1.0
			if op.DX != nil {
				if math.IsNaN(*op.DX) || math.IsInf(*op.DX, 0) || *op.DX < -960 || *op.DX > 960 {
					res.FallbackReason = "invalid_transform_dx"
					return res, fmt.Errorf("op[%d]: dx %.2f out of bounds [-960, 960]", i, *op.DX)
				}
				dx = *op.DX
			}
			if op.DY != nil {
				if math.IsNaN(*op.DY) || math.IsInf(*op.DY, 0) || *op.DY < -960 || *op.DY > 960 {
					res.FallbackReason = "invalid_transform_dy"
					return res, fmt.Errorf("op[%d]: dy %.2f out of bounds [-960, 960]", i, *op.DY)
				}
				dy = *op.DY
			}
			if op.Scale != nil {
				if math.IsNaN(*op.Scale) || math.IsInf(*op.Scale, 0) || *op.Scale < 0.1 || *op.Scale > 4.0 {
					res.FallbackReason = "invalid_transform_scale"
					return res, fmt.Errorf("op[%d]: scale %.2f out of bounds [0.1, 4.0]", i, *op.Scale)
				}
				scale = *op.Scale
			}
			// Use CSS individual translate/scale properties so they compose with GSAP's transform matrix!
			props := ensureRuleMap(overrideRules, oid)
			props["translate"] = fmt.Sprintf("%.1fpx %.1fpx", dx, dy)
			props["scale"] = fmt.Sprintf("%.3f", scale)
			if isSVG {
				props["transform-box"] = "fill-box"
				props["transform-origin"] = "center"
			}
			appliedCount++

		case OpSetStyle:
			props := ensureRuleMap(overrideRules, oid)
			changed := false
			if op.Color != nil {
				c := strings.TrimSpace(*op.Color)
				if !reValidColor.MatchString(c) {
					res.FallbackReason = "invalid_color_value"
					return res, fmt.Errorf("op[%d]: invalid color %q", i, c)
				}
				if isSVG {
					props["fill"] = c + " !important"
				} else {
					props["color"] = c + " !important"
				}
				changed = true
			}
			if op.BackgroundColor != nil {
				c := strings.TrimSpace(*op.BackgroundColor)
				if !reValidColor.MatchString(c) {
					res.FallbackReason = "invalid_background_color_value"
					return res, fmt.Errorf("op[%d]: invalid backgroundColor %q", i, c)
				}
				props["background-color"] = c + " !important"
				changed = true
			}
			if op.Fill != nil {
				c := strings.TrimSpace(*op.Fill)
				if !reValidColor.MatchString(c) {
					res.FallbackReason = "invalid_fill_value"
					return res, fmt.Errorf("op[%d]: invalid fill %q", i, c)
				}
				props["fill"] = c + " !important"
				changed = true
			}
			if op.Stroke != nil {
				c := strings.TrimSpace(*op.Stroke)
				if !reValidColor.MatchString(c) {
					res.FallbackReason = "invalid_stroke_value"
					return res, fmt.Errorf("op[%d]: invalid stroke %q", i, c)
				}
				props["stroke"] = c + " !important"
				changed = true
			}
			if op.Opacity != nil {
				if math.IsNaN(*op.Opacity) || math.IsInf(*op.Opacity, 0) || *op.Opacity < 0 || *op.Opacity > 1 {
					res.FallbackReason = "invalid_opacity_value"
					return res, fmt.Errorf("op[%d]: opacity %.2f out of bounds [0, 1]", i, *op.Opacity)
				}
				props["opacity"] = fmt.Sprintf("%.3f !important", *op.Opacity)
				res.Warnings = append(res.Warnings, fmt.Sprintf("opacity override on %s uses !important and may supersede GSAP fade tweens", oid))
				changed = true
			}
			if !changed {
				res.FallbackReason = "empty_style_op"
				return res, fmt.Errorf("op[%d]: set_style requires at least one style field", i)
			}
			appliedCount++

		case OpSetZIndex:
			if op.ZIndex == nil || *op.ZIndex < 0 || *op.ZIndex > 999 {
				res.FallbackReason = "invalid_z_index"
				return res, fmt.Errorf("op[%d]: zIndex must be in [0, 999]", i)
			}
			z := *op.ZIndex
			if isSVG {
				// SVG ignores CSS z-index; reorder element within its SVG parent deterministically.
				reorderSVGElement(objNode, z)
			} else {
				props := ensureRuleMap(overrideRules, oid)
				props["z-index"] = strconv.Itoa(z)
			}
			updateSpecObjectZIndex(workingSpec, oid, z)
			appliedCount++

		case OpSetVisibility:
			if op.Visible == nil {
				res.FallbackReason = "missing_visible_flag"
				return res, fmt.Errorf("op[%d]: set_visibility requires visible boolean", i)
			}
			props := ensureRuleMap(overrideRules, oid)
			if !*op.Visible {
				props["display"] = "none !important"
				props["visibility"] = "hidden !important"
			} else {
				delete(props, "display")
				delete(props, "visibility")
			}
			appliedCount++

		case OpSetTiming:
			if op.StartSec == nil || op.EndSec == nil {
				res.FallbackReason = "missing_timing_bounds"
				return res, fmt.Errorf("op[%d]: set_timing requires startSec and endSec", i)
			}
			startS, endS := *op.StartSec, *op.EndSec
			maxDur := 360.0
			if workingSpec != nil && workingSpec.Canvas.Duration > 0 {
				maxDur = float64(workingSpec.Canvas.Duration)
			}
			if math.IsNaN(startS) || math.IsNaN(endS) || startS < 0 || endS <= startS || endS > maxDur {
				res.FallbackReason = "invalid_timing_bounds"
				return res, fmt.Errorf("op[%d]: timing [%.2f, %.2f] out of canvas bounds [0, %.0f]", i, startS, endS, maxDur)
			}
			if !item.HasTimingAnchor {
				res.FallbackReason = "timing_not_deterministically_editable"
				return res, fmt.Errorf("op[%d]: object %q timing is not deterministically bound to CV_TIMINGS", i, oid)
			}
			// Check dependsOn temporal ordering in spec before accepting.
			if err := validateTimingDependencies(workingSpec, oid, startS); err != nil {
				res.FallbackReason = "timing_violates_dependency_order"
				return res, fmt.Errorf("op[%d]: %w", i, err)
			}
			timingUpdates[oid] = [2]float64{startS, endS}
			updateSpecObjectLifecycle(workingSpec, oid, startS, endS)
			appliedCount++

		case OpReplaceObjectSubtree:
			if op.ReplacementHTML == nil {
				res.FallbackReason = "missing_replacement_html"
				return res, fmt.Errorf("op[%d]: replace_object_subtree requires replacementHtml", i)
			}
			if item.HasChildObjects {
				res.FallbackReason = "cannot_replace_parent_with_child_objects"
				return res, fmt.Errorf("op[%d]: object %q owns nested child data-cv-obj elements; cannot replace whole subtree", i, oid)
			}
			nonTargetIDs := collectNonTargetElementIDs(doc, objNode)
			reqScriptIDs := ExtractScriptReferencedIDs(currentHTML, objNode)
			sanitizedRoot, sErr := SanitizeObjectSubtree(*op.ReplacementHTML, oid, nonTargetIDs, reqScriptIDs)
			if sErr != nil {
				res.FallbackReason = "subtree_sanitization_rejected"
				return res, fmt.Errorf("op[%d]: %w", i, sErr)
			}
			if objNode.Parent == nil {
				res.FallbackReason = "detached_target_node"
				return res, fmt.Errorf("op[%d]: target node %q has no parent", i, oid)
			}
			objNode.Parent.InsertBefore(sanitizedRoot, objNode)
			objNode.Parent.RemoveChild(objNode)
			appliedCount++

		default:
			res.FallbackReason = "unsupported_patch_op"
			return res, fmt.Errorf("op[%d]: unsupported patch operation %q", i, op.Op)
		}
	}

	// Write deterministic CSS overrides block into <head> (or <body> fallback).
	upsertOverrideStyleBlock(doc, overrideRules)

	// Verify non-target objects remained structurally and hash-wise untouched!
	afterNonTarget := snapshotNonTargetSubtrees(doc, targetSet)
	if len(beforeNonTarget) != len(afterNonTarget) {
		res.FallbackReason = "non_target_object_count_changed"
		return res, fmt.Errorf("non-target object count changed (%d -> %d)", len(beforeNonTarget), len(afterNonTarget))
	}
	for oid, beforeHash := range beforeNonTarget {
		if afterHash, ok := afterNonTarget[oid]; !ok || afterHash != beforeHash {
			res.FallbackReason = "non_target_object_mutated"
			return res, fmt.Errorf("non-target object %q was unexpectedly modified", oid)
		}
	}
	res.NonTargetCheckPassed = true

	// Render updated HTML document.
	var outBuf bytes.Buffer
	if err := html.Render(&outBuf, doc); err != nil {
		res.FallbackReason = "html_render_failed"
		return res, fmt.Errorf("render patched HTML: %w", err)
	}
	renderedHTML := outBuf.String()

	// Apply deterministic CV_TIMINGS updates ONLY inside the CV_TIMINGS declaration block.
	for oid, rng := range timingUpdates {
		var ok bool
		renderedHTML, ok = updateCVTimingsEntry(renderedHTML, oid, rng[0], rng[1])
		if !ok {
			res.FallbackReason = "timing_not_deterministically_editable"
			return res, fmt.Errorf("failed to update CV_TIMINGS entry for %q", oid)
		}
	}

	// Re-wrap with strict CSP & trusted runtime, then verify Layer 1 technical hard-gate.
	finalHTML := motionruntime.SanitizeAndWrapHTML(renderedHTML)
	tech := critic.RunTechnicalCheck(finalHTML, workingSpec)
	res.TechnicalReport = &tech
	if !tech.Passed {
		res.FallbackReason = "patched_html_failed_technical_gate"
		return res, fmt.Errorf("patched HTML failed Layer 1 technical hard-gate (score=%.0f)", tech.Score)
	}

	postAudit := critic.AuditHTMLObjectBindings(finalHTML, workingSpec)
	affected := make([]string, 0, len(targetSet))
	for oid := range targetSet {
		affected = append(affected, oid)
	}
	sort.Strings(affected)

	res.Applied = true
	res.NewHTML = finalHTML
	res.NewHTMLSHA256 = hashBytes([]byte(finalHTML))
	res.NewSpec = workingSpec
	res.NewSpecSHA256 = HashSpec(workingSpec)
	res.AppliedOps = appliedCount
	res.AffectedObjectIDs = affected
	res.BindingReport = postAudit
	return res, nil
}

func findUniqueObjectNode(doc *html.Node, objectID string) *html.Node {
	var matches []*html.Node
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && strings.TrimSpace(getAttr(n, "data-cv-obj")) == objectID {
			matches = append(matches, n)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	if len(matches) != 1 {
		return nil
	}
	return matches[0]
}

// findOwnedSafeTextSlot locates the unique leaf text slot owned by objectID without
// crossing into any nested child data-cv-obj element.
func findOwnedSafeTextSlot(objRoot *html.Node, objectID string) *html.Node {
	var ownedSlots []*html.Node
	var walk func(n *html.Node, isRoot bool)
	walk = func(n *html.Node, isRoot bool) {
		if n.Type == html.ElementNode {
			if !isRoot && strings.TrimSpace(getAttr(n, "data-cv-obj")) != "" {
				// Ownership boundary: do not descend into child objects.
				return
			}
			if strings.TrimSpace(getAttr(n, "data-cv-text")) == objectID {
				ownedSlots = append(ownedSlots, n)
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, false)
		}
	}
	walk(objRoot, true)
	if len(ownedSlots) == 1 && !hasChildElement(ownedSlots[0]) {
		return ownedSlots[0]
	}
	if len(ownedSlots) == 0 && !hasChildElement(objRoot) {
		return objRoot
	}
	return nil
}

func hasChildElement(n *html.Node) bool {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode {
			return true
		}
	}
	return false
}

func replaceLeafTextContent(n *html.Node, newText string) {
	for c := n.FirstChild; c != nil; {
		next := c.NextSibling
		n.RemoveChild(c)
		c = next
	}
	n.AppendChild(&html.Node{
		Type: html.TextNode,
		Data: newText,
	})
}

func reorderSVGElement(node *html.Node, zIndex int) {
	parent := node.Parent
	if parent == nil {
		return
	}
	parent.RemoveChild(node)
	if zIndex >= 50 {
		parent.AppendChild(node)
	} else if parent.FirstChild != nil {
		parent.InsertBefore(node, parent.FirstChild)
	} else {
		parent.AppendChild(node)
	}
}

func snapshotNonTargetSubtrees(doc *html.Node, targetSet map[string]bool) map[string]string {
	out := make(map[string]string)
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			if oid := strings.TrimSpace(getAttr(n, "data-cv-obj")); oid != "" && !targetSet[oid] {
				var buf bytes.Buffer
				_ = html.Render(&buf, n)
				out[oid] = hashBytes(buf.Bytes())
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return out
}

func collectNonTargetElementIDs(doc, excludeSubtree *html.Node) map[string]bool {
	ids := make(map[string]bool)
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n == excludeSubtree {
			return
		}
		if n.Type == html.ElementNode {
			if id := strings.TrimSpace(getAttr(n, "id")); id != "" {
				ids[id] = true
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return ids
}

func ensureRuleMap(rules map[string]map[string]string, oid string) map[string]string {
	m, ok := rules[oid]
	if !ok {
		m = make(map[string]string)
		rules[oid] = m
	}
	return m
}

var reOverrideRule = regexp.MustCompile(`\[data-cv-obj="([^"]+)"\]\s*\{([^}]*)\}`)

func parseExistingOverrideRules(doc *html.Node) map[string]map[string]string {
	rules := make(map[string]map[string]string)
	styleNode := findElementByID(doc, overrideStyleElementID)
	if styleNode == nil || styleNode.FirstChild == nil {
		return rules
	}
	cssText := styleNode.FirstChild.Data
	for _, m := range reOverrideRule.FindAllStringSubmatch(cssText, -1) {
		oid := strings.TrimSpace(m[1])
		body := strings.TrimSpace(m[2])
		if oid == "" || body == "" {
			continue
		}
		rm := ensureRuleMap(rules, oid)
		for _, decl := range strings.Split(body, ";") {
			parts := strings.SplitN(strings.TrimSpace(decl), ":", 2)
			if len(parts) == 2 {
				k := strings.TrimSpace(parts[0])
				v := strings.TrimSpace(parts[1])
				if k != "" && v != "" {
					rm[k] = v
				}
			}
		}
	}
	return rules
}

func upsertOverrideStyleBlock(doc *html.Node, rules map[string]map[string]string) {
	if len(rules) == 0 {
		return
	}
	oids := make([]string, 0, len(rules))
	for oid, props := range rules {
		if len(props) > 0 {
			oids = append(oids, oid)
		}
	}
	sort.Strings(oids)

	var sb strings.Builder
	for _, oid := range oids {
		props := rules[oid]
		keys := make([]string, 0, len(props))
		for k := range props {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		sb.WriteString(fmt.Sprintf(`[data-cv-obj="%s"] { `, oid))
		for _, k := range keys {
			sb.WriteString(fmt.Sprintf("%s: %s; ", k, props[k]))
		}
		sb.WriteString("}\n")
	}
	cssText := strings.TrimSpace(sb.String())

	styleNode := findElementByID(doc, overrideStyleElementID)
	if styleNode == nil {
		styleNode = &html.Node{
			Type: html.ElementNode,
			Data: "style",
			Attr: []html.Attribute{{Key: "id", Val: overrideStyleElementID}},
		}
		head := findFirstTag(doc, "head")
		if head != nil {
			head.AppendChild(styleNode)
		} else if body := findFirstTag(doc, "body"); body != nil {
			body.AppendChild(styleNode)
		}
	}
	replaceLeafTextContent(styleNode, cssText)
}

func findFirstTag(doc *html.Node, tag string) *html.Node {
	var found *html.Node
	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if found != nil {
			return
		}
		if n.Type == html.ElementNode && strings.EqualFold(n.Data, tag) {
			found = n
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return found
}

func updateCVTimingsEntry(htmlSrc, objectID string, startSec, endSec float64) (string, bool) {
	pat := regexp.MustCompile(`(['"]` + regexp.QuoteMeta(objectID) + `['"]\s*:\s*\{)([^}]*)(\})`)
	loc := pat.FindStringSubmatchIndex(htmlSrc)
	if loc == nil {
		return htmlSrc, false
	}
	inner := htmlSrc[loc[4]:loc[5]]
	reStart := regexp.MustCompile(`(\bstart\s*:\s*)[0-9.]+`)
	reEnd := regexp.MustCompile(`(\bend\s*:\s*)[0-9.]+`)
	if !reStart.MatchString(inner) || !reEnd.MatchString(inner) {
		return htmlSrc, false
	}
	newInner := reStart.ReplaceAllString(inner, fmt.Sprintf("${1}%.2f", startSec))
	newInner = reEnd.ReplaceAllString(newInner, fmt.Sprintf("${1}%.2f", endSec))
	return htmlSrc[:loc[4]] + newInner + htmlSrc[loc[5]:], true
}

func validateTimingDependencies(sp *spec.MotionSpec, oid string, newStart float64) error {
	if sp == nil {
		return nil
	}
	starts := make(map[string]float64)
	var target *spec.SceneObject
	for si := range sp.Scenes {
		for oi := range sp.Scenes[si].Objects {
			o := &sp.Scenes[si].Objects[oi]
			starts[o.ID] = o.Lifecycle[0]
			if o.ID == oid {
				target = o
			}
		}
	}
	if target == nil {
		return nil
	}
	for _, depID := range target.DependsOn {
		if depStart, ok := starts[depID]; ok && newStart+0.05 < depStart {
			return fmt.Errorf("object %q new start %.2fs precedes dependency %q (%.2fs)", oid, newStart, depID, depStart)
		}
	}
	return nil
}

func updateSpecObjectCopyText(sp *spec.MotionSpec, oid, text string) {
	if sp == nil {
		return
	}
	for si := range sp.Scenes {
		for oi := range sp.Scenes[si].Objects {
			if sp.Scenes[si].Objects[oi].ID == oid {
				sp.Scenes[si].Objects[oi].CopyText = text
				return
			}
		}
	}
}

func updateSpecObjectZIndex(sp *spec.MotionSpec, oid string, z int) {
	if sp == nil {
		return
	}
	for si := range sp.Scenes {
		for oi := range sp.Scenes[si].Objects {
			if sp.Scenes[si].Objects[oi].ID == oid {
				sp.Scenes[si].Objects[oi].ZIndex = z
				return
			}
		}
	}
}

func updateSpecObjectLifecycle(sp *spec.MotionSpec, oid string, startS, endS float64) {
	if sp == nil {
		return
	}
	for si := range sp.Scenes {
		for oi := range sp.Scenes[si].Objects {
			if sp.Scenes[si].Objects[oi].ID == oid {
				sp.Scenes[si].Objects[oi].Lifecycle = [2]float64{startS, endS}
				return
			}
		}
	}
}
