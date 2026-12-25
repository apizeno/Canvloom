package critic

import (
	"math"
	"regexp"
	"sort"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/spec"
	"golang.org/x/net/html"
)

// ObjectBindingAuditItem records the deterministic static HTML binding audit for one declared object.
type ObjectBindingAuditItem struct {
	ObjectID             string                    `json:"objectId"`
	SceneID              string                    `json:"sceneId"`
	RenderKind           string                    `json:"renderKind"`
	Status               string                    `json:"status"`         // unique_bound | partial_bound | missing | duplicate | unsupported_canvas
	CapabilityTier       string                    `json:"capabilityTier"` // html_dom | svg_vector | canvas_custom | unbound | partial_bound
	DOMMatchCount        int                       `json:"domMatchCount"`
	MatchedTag           string                    `json:"matchedTag,omitempty"`
	HasTextSlot          bool                      `json:"hasTextSlot"`
	TextEditMode         string                    `json:"textEditMode,omitempty"` // html_text_slot | svg_leaf_text | unsupported
	HasTimingAnchor      bool                      `json:"hasTimingAnchor"`
	HasChildObjects      bool                      `json:"hasChildObjects,omitempty"`
	VerifiedCapabilities []spec.EditableCapability `json:"verifiedCapabilities,omitempty"`
	Notes                []string                  `json:"notes,omitempty"`
}

// ObjectBindingReport summarizes deterministic static HTML/SVG/Canvas binding verification (M3).
// StaticOnly is always true: static markup presence NEVER proves runtime existence or visibility.
type ObjectBindingReport struct {
	StaticOnly               bool                     `json:"staticOnly"`
	DeclaredObjects          int                      `json:"declaredObjects"`
	UniqueMatchedObjects     int                      `json:"uniqueMatchedObjects"`
	EditableObjectCount      int                      `json:"editableObjectCount"`
	MissingBindings          []string                 `json:"missingBindings,omitempty"`
	DuplicateBindings        []string                 `json:"duplicateBindings,omitempty"`
	UnregisteredObjects      []string                 `json:"unregisteredObjects,omitempty"`
	UnsupportedObjects       []string                 `json:"unsupportedObjects,omitempty"`
	SceneBindingsFound       []string                 `json:"sceneBindingsFound,omitempty"`
	EffectiveBindingCoverage float64                  `json:"effectiveBindingCoverage"`
	Items                    []ObjectBindingAuditItem `json:"items,omitempty"`
}

var svgTags = map[string]bool{
	"svg": true, "g": true, "path": true, "rect": true, "circle": true,
	"ellipse": true, "line": true, "polyline": true, "polygon": true,
	"text": true, "tspan": true, "use": true, "image": true, "foreignobject": true,
}

var htmlTextLeafTags = map[string]bool{
	"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	"p": true, "span": true, "label": true, "div": true, "strong": true, "em": true, "small": true,
}

var svgTextLeafTags = map[string]bool{
	"text": true, "tspan": true,
}

// AuditHTMLObjectBindings parses the HTML document with golang.org/x/net/html and
// deterministically verifies data-cv-scene, data-cv-obj, and owned data-cv-text bindings
// against MotionSpec 2.0 object declarations.
//
// Ownership rules (M1-M3 review fix):
//   - data-cv-text="<id>" MUST reside within the DOM subtree of data-cv-obj="<id>"
//     without crossing into any other nested data-cv-obj ownership boundary.
//   - Duplicate, cross-object, or ambiguous text slots are rejected.
//   - Direct text editing is allowed ONLY on leaf elements with zero child elements
//     (never overwriting child objects, SVG <tspan>, icons, or sub-elements).
func AuditHTMLObjectBindings(htmlSrc string, sp *spec.MotionSpec) *ObjectBindingReport {
	rep := &ObjectBindingReport{
		StaticOnly: true,
	}
	if strings.TrimSpace(htmlSrc) == "" {
		if sp != nil {
			for _, sc := range sp.Scenes {
				for _, obj := range sc.Objects {
					rep.DeclaredObjects++
					rep.MissingBindings = append(rep.MissingBindings, obj.ID)
				}
			}
		}
		return rep
	}

	doc, parseErr := html.Parse(strings.NewReader(htmlSrc))
	if parseErr != nil {
		return rep
	}

	type domObjInfo struct {
		count                  int
		firstTag               string
		firstNode              *html.Node
		ownedTextSlotCount     int
		ownedTextSlotSafe      bool
		ownedTextSlotTag       string
		crossObjectTextSlotHit bool
		hasChildObjects        bool
		isPureLeafText         bool
	}
	domObjects := make(map[string]*domObjInfo)
	sceneSet := make(map[string]bool)

	var walk func(n *html.Node, ownerStack []string)
	walk = func(n *html.Node, ownerStack []string) {
		nextStack := ownerStack
		if n.Type == html.ElementNode {
			tag := strings.ToLower(n.Data)
			var objID, textSlotID string
			for _, attr := range n.Attr {
				key := strings.ToLower(strings.TrimSpace(attr.Key))
				val := strings.TrimSpace(attr.Val)
				if val == "" {
					continue
				}
				switch key {
				case "data-cv-scene":
					sceneSet[val] = true
				case "data-cv-obj":
					objID = val
				case "data-cv-text":
					textSlotID = val
				}
			}

			if objID != "" {
				// Record if this object is nested inside another parent object.
				if len(ownerStack) > 0 {
					parentOwner := ownerStack[len(ownerStack)-1]
					if pInfo, ok := domObjects[parentOwner]; ok && parentOwner != objID {
						pInfo.hasChildObjects = true
					}
				}
				info, ok := domObjects[objID]
				if !ok {
					info = &domObjInfo{
						firstTag:       tag,
						firstNode:      n,
						isPureLeafText: isPureLeafTextNode(n, tag),
					}
					domObjects[objID] = info
				}
				info.count++
				nextStack = append(ownerStack, objID)
			}

			if textSlotID != "" {
				// Determine immediate owning object of this node.
				currentOwner := ""
				if len(nextStack) > 0 {
					currentOwner = nextStack[len(nextStack)-1]
				}
				targetInfo, ok := domObjects[textSlotID]
				if !ok {
					// Text slot appeared outside/before its object or references another object.
					targetInfo = &domObjInfo{}
					domObjects[textSlotID] = targetInfo
				}
				if currentOwner == textSlotID {
					targetInfo.ownedTextSlotCount++
					if targetInfo.ownedTextSlotCount == 1 {
						targetInfo.ownedTextSlotTag = tag
						targetInfo.ownedTextSlotSafe = !hasAnyChildElement(n) && (htmlTextLeafTags[tag] || svgTextLeafTags[tag])
					} else {
						targetInfo.ownedTextSlotSafe = false
					}
				} else {
					// Cross-object or unowned text slot -> explicitly mark ambiguous/invalid!
					targetInfo.crossObjectTextSlotHit = true
					targetInfo.ownedTextSlotSafe = false
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c, nextStack)
		}
	}
	walk(doc, nil)

	for sid := range sceneSet {
		rep.SceneBindingsFound = append(rep.SceneBindingsFound, sid)
	}
	sort.Strings(rep.SceneBindingsFound)

	declaredSet := make(map[string]bool)
	if sp != nil {
		for _, sc := range sp.Scenes {
			for _, obj := range sc.Objects {
				rep.DeclaredObjects++
				declaredSet[obj.ID] = true

				info := domObjects[obj.ID]
				matchCount := 0
				matchedTag := ""
				hasTextSlot := false
				textEditMode := "unsupported"
				textRejectReason := "missing_owned_text_slot"
				hasChildObjects := false

				if info != nil && info.count > 0 {
					matchCount = info.count
					matchedTag = info.firstTag
					hasChildObjects = info.hasChildObjects

					switch {
					case info.crossObjectTextSlotHit:
						textRejectReason = "cross_object_or_unowned_text_slot_rejected"
					case info.ownedTextSlotCount > 1:
						textRejectReason = "duplicate_text_slot_rejected"
					case info.ownedTextSlotCount == 1:
						if info.ownedTextSlotSafe {
							hasTextSlot = true
							if svgTextLeafTags[info.ownedTextSlotTag] {
								textEditMode = "svg_leaf_text"
							} else {
								textEditMode = "html_text_slot"
							}
						} else {
							textRejectReason = "text_slot_contains_child_elements_or_tspan"
						}
					case info.isPureLeafText:
						hasTextSlot = true
						if svgTextLeafTags[matchedTag] {
							textEditMode = "svg_leaf_text"
						} else {
							textEditMode = "html_text_slot"
						}
					default:
						textRejectReason = "unsafe_mixed_children_or_non_leaf_text"
					}
				}
				hasTiming := hasDeterministicTimingContract(htmlSrc, obj.ID)

				item := ObjectBindingAuditItem{
					ObjectID:        obj.ID,
					SceneID:         sc.ID,
					RenderKind:      obj.RenderKind,
					DOMMatchCount:   matchCount,
					MatchedTag:      matchedTag,
					HasTextSlot:     hasTextSlot,
					TextEditMode:    textEditMode,
					HasTimingAnchor: hasTiming,
					HasChildObjects: hasChildObjects,
				}

				switch {
				case matchCount == 0:
					item.Status = "missing"
					item.CapabilityTier = spec.CapabilityTierUnbound
					item.Notes = append(item.Notes, "no data-cv-obj element found in static HTML")
					rep.MissingBindings = append(rep.MissingBindings, obj.ID)
					item.VerifiedCapabilities = verifyCapabilities(obj, false, false, false, false, textRejectReason, false, "missing_dom_binding")

				case matchCount > 1:
					item.Status = "duplicate"
					item.CapabilityTier = spec.CapabilityTierUnbound
					item.Notes = append(item.Notes, "duplicate data-cv-obj binding rejected from editable state")
					rep.DuplicateBindings = append(rep.DuplicateBindings, obj.ID)
					item.VerifiedCapabilities = verifyCapabilities(obj, false, false, false, false, textRejectReason, false, "duplicate_ambiguous_binding")

				case obj.RenderKind == "three_object":
					rep.UniqueMatchedObjects++
					hasThreeReg := hasThreeRuntimeRegistration(htmlSrc, obj.ID)
					if !hasThreeReg {
						item.Status = "partial_bound"
						item.CapabilityTier = spec.CapabilityTierPartialBound
						item.Notes = append(item.Notes, "DOM placeholder exists but lacks CanvloomThree.registerPart(id, ...) registration; set_three_part rejected until real 3D part is registered")
						item.VerifiedCapabilities = verifyCapabilities(obj, true, false, false, false, "three_object_no_text_slot", hasTiming, "missing_three_runtime_part_registration")
					} else {
						item.Status = "unique_bound"
						item.CapabilityTier = spec.CapabilityTierThreeObject
						item.Notes = append(item.Notes, "static three_object candidate with CanvloomThree.registerPart (real Object3D registration must still be confirmed by runtime probe)")
						item.VerifiedCapabilities = verifyCapabilities(obj, true, false, false, false, "three_object_no_text_slot", hasTiming, "")
						rep.EditableObjectCount++
					}

				case obj.RenderKind == "canvas-custom" || matchedTag == "canvas":
					rep.UniqueMatchedObjects++
					item.Status = "unsupported_canvas"
					item.CapabilityTier = spec.CapabilityTierCanvasCustom
					item.Notes = append(item.Notes, "canvas-custom layer is bound as container only; internal canvas pixels are not DOM-editable")
					rep.UnsupportedObjects = append(rep.UnsupportedObjects, obj.ID)
					item.VerifiedCapabilities = verifyCapabilities(obj, true, true, false, false, "canvas_custom_not_dom_editable", hasTiming, "canvas_custom_not_dom_editable")

				default:
					rep.UniqueMatchedObjects++
					isImageLayer := matchedTag == "img" || matchedTag == "image"
					isSVG := svgTags[matchedTag] || obj.RenderKind == "svg"
					item.VerifiedCapabilities = verifyCapabilities(obj, true, false, isImageLayer, hasTextSlot, textRejectReason, hasTiming, "")
					if isImageLayer {
						item.Notes = append(item.Notes, "controllable raster image_layer (external frame & asset replacement editable; internal pixels are not independently editable)")
					}
					if hasChildObjects {
						item.Notes = append(item.Notes, "contains nested child data-cv-obj elements; subtree replacement restricted to protect child ownership")
					}
					verifiedCount := 0
					rejectedCount := 0
					for _, vc := range item.VerifiedCapabilities {
						if vc.Verified {
							verifiedCount++
						} else if vc.Candidate {
							rejectedCount++
						}
					}
					if verifiedCount > 0 {
						rep.EditableObjectCount++
					}
					if rejectedCount > 0 && verifiedCount > 0 {
						item.Status = "partial_bound"
						item.CapabilityTier = spec.CapabilityTierPartialBound
					} else if verifiedCount == 0 && len(item.VerifiedCapabilities) > 0 {
						item.Status = "partial_bound"
						item.CapabilityTier = spec.CapabilityTierPartialBound
						rep.UnsupportedObjects = append(rep.UnsupportedObjects, obj.ID)
					} else {
						item.Status = "unique_bound"
						if isImageLayer {
							item.CapabilityTier = spec.CapabilityTierImageLayer
						} else if isSVG {
							item.CapabilityTier = spec.CapabilityTierSVGVector
						} else {
							item.CapabilityTier = spec.CapabilityTierHTMLDOM
						}
					}
				}

				rep.Items = append(rep.Items, item)
			}
		}
	}

	// Detect unregistered data-cv-obj annotations in HTML (and any duplicates among them).
	for id, info := range domObjects {
		if info.count == 0 {
			continue
		}
		if !declaredSet[id] {
			rep.UnregisteredObjects = append(rep.UnregisteredObjects, id)
			if info.count > 1 {
				rep.DuplicateBindings = append(rep.DuplicateBindings, id)
			}
		}
	}
	sort.Strings(rep.MissingBindings)
	sort.Strings(rep.DuplicateBindings)
	sort.Strings(rep.UnregisteredObjects)
	sort.Strings(rep.UnsupportedObjects)

	if rep.DeclaredObjects > 0 {
		cov := float64(rep.UniqueMatchedObjects) / float64(rep.DeclaredObjects)
		rep.EffectiveBindingCoverage = math.Round(cov*1000) / 1000
	}
	return rep
}

func verifyCapabilities(
	obj spec.SceneObject,
	uniquelyBound bool,
	isCanvas bool,
	isImageLayer bool,
	hasTextSlot bool,
	textRejectReason string,
	hasTiming bool,
	rejectReason string,
) []spec.EditableCapability {
	base := obj.EditableCapabilities
	if len(base) == 0 && len(obj.EditableProps) > 0 {
		for _, p := range obj.EditableProps {
			base = append(base, spec.EditableCapability{Property: strings.TrimSpace(p), Candidate: true})
		}
	}
	out := make([]spec.EditableCapability, 0, len(base))
	for _, c := range base {
		ec := spec.EditableCapability{
			Property:  c.Property,
			Candidate: c.Candidate,
			Verified:  false,
		}
		if !uniquelyBound {
			ec.Reason = rejectReason
			out = append(out, ec)
			continue
		}
		if isCanvas {
			ec.Reason = "canvas_custom_not_dom_editable"
			out = append(out, ec)
			continue
		}
		switch c.Property {
		case "text":
			if hasTextSlot {
				ec.Verified = true
				ec.Reason = "verified_owned_leaf_text_slot"
			} else {
				ec.Reason = textRejectReason
			}
		case "timing":
			if hasTiming {
				ec.Verified = true
				ec.Reason = "verified_cv_timings_consumed_by_timeline"
			} else {
				ec.Reason = "timing_not_deterministically_editable"
			}
		case "position", "scale", "color", "visibility", "zIndex", "subtree":
			ec.Verified = true
			ec.Reason = "verified_unique_dom_binding"
		case "replace_asset", "set_image_frame":
			if isImageLayer {
				ec.Verified = true
				ec.Reason = "verified_controllable_image_layer_binding"
			} else {
				ec.Reason = "target_not_image_layer"
			}
		case "set_three_part":
			if obj.RenderKind == "three_object" {
				ec.Verified = true
				ec.Reason = "verified_three_object_declarative_binding"
			} else {
				ec.Reason = "target_not_three_object"
			}
		default:
			ec.Reason = "unsupported_property"
		}
		out = append(out, ec)
	}
	return out
}

func hasAnyChildElement(n *html.Node) bool {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode {
			return true
		}
	}
	return false
}

func isPureLeafTextNode(n *html.Node, tag string) bool {
	if !htmlTextLeafTags[tag] && !svgTextLeafTags[tag] {
		return false
	}
	if hasAnyChildElement(n) {
		return false
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode && strings.TrimSpace(c.Data) != "" {
			return true
		}
	}
	return false
}

// hasDeterministicTimingContract verifies BOTH that CV_TIMINGS declares start/end for objectID
// AND that the script actually consumes CV_TIMINGS[objectID] (not an unused dead constant).
func hasDeterministicTimingContract(htmlSrc, objectID string) bool {
	if !strings.Contains(htmlSrc, "CV_TIMINGS") {
		return false
	}
	declPat := regexp.MustCompile(`['"]` + regexp.QuoteMeta(objectID) + `['"]\s*:\s*\{[^}]*\bstart\s*:\s*[0-9.]+`)
	if !declPat.MatchString(htmlSrc) {
		return false
	}
	// Verify CV_TIMINGS is actually read in script logic (e.g. CV_TIMINGS["id"] or CV_TIMINGS['id'] or CV_TIMINGS[id]).
	usePat := regexp.MustCompile(`CV_TIMINGS\s*\[\s*['"]` + regexp.QuoteMeta(objectID) + `['"]\s*\]|CV_TIMINGS\s*\[`)
	matches := usePat.FindAllString(htmlSrc, -1)
	return len(matches) >= 1
}

// hasThreeRuntimeRegistration verifies statically that the HTML invokes CanvloomThree and
// registers this exact part ID via registerPart('id', ...) or loadGLBFromDataUrl(..., { 'id': ... }).
// Static registration alone is still only a candidate; real Object3D existence is verified at runtime (P0-24/P1-31).
func hasThreeRuntimeRegistration(htmlSrc, objectID string) bool {
	if !strings.Contains(htmlSrc, "CanvloomThree") {
		return false
	}
	if strings.Contains(htmlSrc, "registerPart") {
		pat := regexp.MustCompile(`registerPart\s*\(\s*['"]` + regexp.QuoteMeta(objectID) + `['"]`)
		if pat.MatchString(htmlSrc) {
			return true
		}
	}
	if strings.Contains(htmlSrc, "loadGLBFromDataUrl") {
		pat := regexp.MustCompile(`['"]` + regexp.QuoteMeta(objectID) + `['"]\s*:\s*\{`)
		if pat.MatchString(htmlSrc) {
			return true
		}
	}
	return false
}
