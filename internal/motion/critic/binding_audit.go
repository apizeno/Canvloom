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
	HasTimingAnchor      bool                      `json:"hasTimingAnchor"`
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

var textLeafTags = map[string]bool{
	"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	"p": true, "span": true, "label": true, "text": true, "tspan": true, "div": true,
}

// AuditHTMLObjectBindings parses the HTML document with golang.org/x/net/html and
// deterministically verifies data-cv-scene, data-cv-obj, and data-cv-text bindings
// against MotionSpec 2.0 object declarations.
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
		count        int
		firstTag     string
		hasDirectTxt bool
	}
	domObjects := make(map[string]*domObjInfo)
	textSlots := make(map[string]int)
	sceneSet := make(map[string]bool)

	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			tag := strings.ToLower(n.Data)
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
					info, ok := domObjects[val]
					if !ok {
						info = &domObjInfo{firstTag: tag}
						domObjects[val] = info
					}
					info.count++
					if hasDirectNonEmptyText(n) && textLeafTags[tag] {
						info.hasDirectTxt = true
					}
				case "data-cv-text":
					textSlots[val]++
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)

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
				hasTextSlot := textSlots[obj.ID] == 1
				if info != nil {
					matchCount = info.count
					matchedTag = info.firstTag
					if !hasTextSlot && info.hasDirectTxt {
						hasTextSlot = true
					}
				}
				hasTiming := hasDeterministicTimingEntry(htmlSrc, obj.ID)

				item := ObjectBindingAuditItem{
					ObjectID:        obj.ID,
					SceneID:         sc.ID,
					RenderKind:      obj.RenderKind,
					DOMMatchCount:   matchCount,
					MatchedTag:      matchedTag,
					HasTextSlot:     hasTextSlot,
					HasTimingAnchor: hasTiming,
				}

				switch {
				case matchCount == 0:
					item.Status = "missing"
					item.CapabilityTier = spec.CapabilityTierUnbound
					item.Notes = append(item.Notes, "no data-cv-obj element found in static HTML")
					rep.MissingBindings = append(rep.MissingBindings, obj.ID)
					item.VerifiedCapabilities = verifyCapabilities(obj, false, false, false, false, "missing_dom_binding")

				case matchCount > 1:
					item.Status = "duplicate"
					item.CapabilityTier = spec.CapabilityTierUnbound
					item.Notes = append(item.Notes, "duplicate data-cv-obj binding rejected from editable state")
					rep.DuplicateBindings = append(rep.DuplicateBindings, obj.ID)
					item.VerifiedCapabilities = verifyCapabilities(obj, false, false, false, false, "duplicate_ambiguous_binding")

				case obj.RenderKind == "canvas-custom" || matchedTag == "canvas":
					rep.UniqueMatchedObjects++
					item.Status = "unsupported_canvas"
					item.CapabilityTier = spec.CapabilityTierCanvasCustom
					item.Notes = append(item.Notes, "canvas-custom layer is bound as container only; internal canvas pixels are not DOM-editable")
					rep.UnsupportedObjects = append(rep.UnsupportedObjects, obj.ID)
					item.VerifiedCapabilities = verifyCapabilities(obj, true, true, false, hasTiming, "canvas_custom_not_dom_editable")

				default:
					rep.UniqueMatchedObjects++
					isSVG := svgTags[matchedTag] || obj.RenderKind == "svg"
					item.VerifiedCapabilities = verifyCapabilities(obj, true, false, hasTextSlot, hasTiming, "")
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
						if isSVG {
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
	hasTextSlot bool,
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
			// Canvas-custom layers NEVER expose DOM text/style/subtree editing.
			ec.Reason = "canvas_custom_not_dom_editable"
			out = append(out, ec)
			continue
		}
		switch c.Property {
		case "text":
			if hasTextSlot {
				ec.Verified = true
				ec.Reason = "verified_text_slot"
			} else {
				ec.Reason = "missing_text_slot"
			}
		case "timing":
			if hasTiming {
				ec.Verified = true
				ec.Reason = "verified_cv_timings_entry"
			} else {
				ec.Reason = "timing_not_deterministically_bound"
			}
		case "position", "scale", "color", "visibility", "zIndex", "subtree":
			ec.Verified = true
			ec.Reason = "verified_unique_dom_binding"
		default:
			ec.Reason = "unsupported_property"
		}
		out = append(out, ec)
	}
	return out
}

func hasDirectNonEmptyText(n *html.Node) bool {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode && strings.TrimSpace(c.Data) != "" {
			return true
		}
	}
	return false
}

func hasDeterministicTimingEntry(htmlSrc, objectID string) bool {
	if !strings.Contains(htmlSrc, "CV_TIMINGS") {
		return false
	}
	pat := regexp.MustCompile(`['"]` + regexp.QuoteMeta(objectID) + `['"]\s*:\s*\{`)
	return pat.MatchString(htmlSrc)
}
