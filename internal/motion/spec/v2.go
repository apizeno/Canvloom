package spec

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

const (
	SchemaVersionV1 = "1.0"
	SchemaVersionV2 = "2.0"

	// Structured declaration caps apply ONLY to editable/tracked object declarations,
	// NEVER to actual DOM nodes, SVG paths, particles, or decorative elements in HTML.
	MaxDeclaredScenes          = 8
	MaxDeclaredObjectsPerScene = 12
	MaxDeclaredObjectsTotal    = 48

	// Object capability tiers distinguish DOM/SVG editability from custom Canvas, raster image layers, and unbound items.
	CapabilityTierHTMLDOM      = "html_dom"
	CapabilityTierSVGVector    = "svg_vector"
	CapabilityTierImageLayer   = "image_layer"
	CapabilityTierThreeObject  = "three_object"
	CapabilityTierCanvasCustom = "canvas_custom"
	CapabilityTierUnbound      = "unbound"
	CapabilityTierPartialBound = "partial_bound"
)

// UserExplicitConstraint captures a non-negotiable requirement explicitly stated by the user.
type UserExplicitConstraint struct {
	Field     string `json:"field"`
	Value     string `json:"value"`
	Source    string `json:"source"`    // always "user_explicit"
	Immutable bool   `json:"immutable"` // always true
}

// DirectorInference records an adaptive inference made by Narrative Director that
// MUST remain distinguishable from explicit user requirements and overridable by the user.
type DirectorInference struct {
	Field            string `json:"field"`
	Value            string `json:"value"`
	Confidence       string `json:"confidence,omitempty"` // high | medium | low
	Overridable      bool   `json:"overridable"`          // always true
	OverriddenByUser bool   `json:"overriddenByUser,omitempty"`
}

// FactBoundaryItem explicitly classifies factual provenance to prevent fabricated claims.
// Note: this is a planning guardrail, NOT external fact verification.
type FactBoundaryItem struct {
	Kind      string `json:"kind"` // user_provided_fact | director_inference | general_knowledge | conceptual_illustration | unverified_claim_forbidden
	Statement string `json:"statement"`
	Note      string `json:"note,omitempty"`
}

// TerminologyGloss pairs a domain term with a plain-language analogy and optional visual entity.
type TerminologyGloss struct {
	Term           string `json:"term"`
	PlainAnalogy   string `json:"plainAnalogy"`
	VisualEntityID string `json:"visualEntityId,omitempty"`
}

// SemanticBinding maps a communicated concept directly to a concrete visual entity and motion behavior.
type SemanticBinding struct {
	Concept         string `json:"concept"`
	VisualEntityID  string `json:"visualEntityId,omitempty"`
	VisualForm      string `json:"visualForm"`
	MotionBehavior  string `json:"motionBehavior"`
	VisualRationale string `json:"visualRationale,omitempty"`
}

// Narrative captures Q6-A Narrative Director decisions consumed by Planning, Implementing, and UI.
type Narrative struct {
	ContentCategory        string                   `json:"contentCategory"`                  // explainer_science | product_showcase | industrial_breakdown | data_story | brand_narrative | emotional_mood | abstract_visual | festive_ceremonial | general
	NarrativeMode          string                   `json:"narrativeMode"`                    // progressive_explanation | structural_reveal | data_progression | emotional_montage | non_linear_visual | pure_visual
	Audience               string                   `json:"audience,omitempty"`               // inferred or user-overridden
	AudienceKnowledgeLevel string                   `json:"audienceKnowledgeLevel,omitempty"` // novice | general | domain_familiar | expert
	CommunicationPurpose   string                   `json:"communicationPurpose,omitempty"`   // inform_mechanism | persuade_product | evoke_emotion | celebrate_ritual | aesthetic_exploration | general
	CoreThesis             string                   `json:"coreThesis,omitempty"`             // optional for multi-theme, non-linear, or pure-visual works
	ViewerTakeaway         string                   `json:"viewerTakeaway,omitempty"`
	AllowMultiTheme        bool                     `json:"allowMultiTheme,omitempty"`
	AllowTextless          bool                     `json:"allowTextless,omitempty"`
	TerminologyGloss       []TerminologyGloss       `json:"terminologyGloss,omitempty"`
	FactBoundaries         []FactBoundaryItem       `json:"factBoundaries,omitempty"`
	FactGuardrails         []string                 `json:"factGuardrails,omitempty"`
	ExternalFactChecked    bool                     `json:"externalFactChecked"` // always false; never misrepresents guardrails as external verification
	UserConstraints        []UserExplicitConstraint `json:"userConstraints,omitempty"`
	DirectorInferences     []DirectorInference      `json:"directorInferences,omitempty"`
}

// EditableCapability separates model-declared candidate editability from
// deterministically verified editability.
type EditableCapability struct {
	Property  string `json:"property"`         // text | position | scale | color | visibility | zIndex | timing | subtree
	Candidate bool   `json:"candidate"`        // declared by model/planner
	Verified  bool   `json:"verified"`         // true ONLY after deterministic HTML binding check
	Reason    string `json:"reason,omitempty"` // explanation when unverified or restricted
}

// MotionAnchor marks a key timed animation event on an object.
type MotionAnchor struct {
	TimeSec    float64 `json:"timeSec"`
	Action     string  `json:"action"` // enter | exit | transform | highlight | draw | morph | explode | custom
	TargetProp string  `json:"targetProp,omitempty"`
	Note       string  `json:"note,omitempty"`
}

// ThreeObjectProps holds strictly typed, declarative 3D part overrides (Q7 M4.5-C1).
type ThreeObjectProps struct {
	Color        string   `json:"color,omitempty"`
	ExplodeScale *float64 `json:"explodeScale,omitempty"`
	Scale        *float64 `json:"scale,omitempty"`
	RotationYDeg *float64 `json:"rotationYDeg,omitempty"`
	Visible      *bool    `json:"visible,omitempty"`
}

// SceneObject declares a semantically meaningful, optionally editable object within a scene.
// Models remain free to author additional unregistered DOM/SVG/Canvas elements freely.
type SceneObject struct {
	ID                   string               `json:"id"`
	Label                string               `json:"label"`
	Role                 string               `json:"role"`                     // headline | subtitle | hero_subject | callout | label | diagram_part | background | decoration | custom
	RenderKind           string               `json:"renderKind"`               // html | svg | image_layer | three_object | canvas-custom | hybrid
	CapabilityTier       string               `json:"capabilityTier,omitempty"` // html_dom | svg_vector | image_layer | three_object | canvas_custom | unbound | partial_bound
	AssetBinding         *ObjectAssetBinding  `json:"assetBinding,omitempty"`
	ThreeProps           *ThreeObjectProps    `json:"threeProps,omitempty"`
	ParentID             string               `json:"parentId,omitempty"`
	ZIndex               int                  `json:"zIndex,omitempty"`
	Lifecycle            [2]float64           `json:"lifecycle"`
	PersistsAcrossScenes bool                 `json:"persistsAcrossScenes,omitempty"`
	CrossSceneID         string               `json:"crossSceneId,omitempty"`
	CopyText             string               `json:"copyText,omitempty"`
	SemanticMeaning      string               `json:"semanticMeaning,omitempty"`
	DependsOn            []string             `json:"dependsOn,omitempty"`
	EditableProps        []string             `json:"editableProps,omitempty"`
	EditableCapabilities []EditableCapability `json:"editableCapabilities,omitempty"`
	MotionAnchors        []MotionAnchor       `json:"motionAnchors,omitempty"`
}

// ObjectRelation describes spatial, structural, or causal relationships between declared objects.
type ObjectRelation struct {
	From string `json:"from"`
	To   string `json:"to"`
	Kind string `json:"kind"` // spatial_above | spatial_below | spatial_left | spatial_right | parent_child | causal_triggers | assembly_part | callout_targets | sync_with
	Note string `json:"note,omitempty"`
}

var (
	objectIDRe = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{1,47}$`)

	allowedRenderKinds = map[string]bool{
		"html":          true,
		"svg":           true,
		"image_layer":   true,
		"three_object":  true,
		"canvas-custom": true,
		"hybrid":        true,
	}

	allowedEditableProps = map[string]bool{
		"text":            true,
		"position":        true,
		"scale":           true,
		"color":           true,
		"visibility":      true,
		"zIndex":          true,
		"timing":          true,
		"set_three_part":  true,
		"subtree":         true,
		"replace_asset":   true,
		"set_image_frame": true,
	}

	allowedFactKinds = map[string]bool{
		"user_provided_fact":         true,
		"director_inference":         true,
		"general_knowledge":          true,
		"conceptual_illustration":    true,
		"unverified_claim_forbidden": true,
	}
)

// IsV2 returns true when the spec declares schemaVersion 2.x or carries structured v2 fields.
func (s *MotionSpec) IsV2() bool {
	if s == nil {
		return false
	}
	v := strings.TrimSpace(s.SchemaVersion)
	if strings.HasPrefix(v, "2.") {
		return true
	}
	if s.Narrative != nil || len(s.SemanticBindings) > 0 {
		return true
	}
	for _, sc := range s.Scenes {
		if len(sc.Objects) > 0 || len(sc.Relations) > 0 || strings.TrimSpace(sc.NarrativeBeat) != "" {
			return true
		}
	}
	return false
}

// DeclaredObjectCount returns the total number of structured SceneObject declarations across scenes.
func (s *MotionSpec) DeclaredObjectCount() int {
	if s == nil {
		return 0
	}
	total := 0
	for _, sc := range s.Scenes {
		total += len(sc.Objects)
	}
	return total
}

// NormalizeV2 normalizes optional MotionSpec 2.0 structures while preserving v1.0 compatibility.
// It never forces a v1.0 spec to upgrade its SchemaVersion.
func (s *MotionSpec) NormalizeV2() {
	if s == nil {
		return
	}
	if s.Narrative != nil {
		s.Narrative.ExternalFactChecked = false
		if strings.TrimSpace(s.Narrative.ContentCategory) == "" {
			s.Narrative.ContentCategory = "general"
		}
		if strings.TrimSpace(s.Narrative.NarrativeMode) == "" {
			s.Narrative.NarrativeMode = "progressive_explanation"
		}
		for i := range s.Narrative.UserConstraints {
			s.Narrative.UserConstraints[i].Source = "user_explicit"
			s.Narrative.UserConstraints[i].Immutable = true
		}
		for i := range s.Narrative.DirectorInferences {
			s.Narrative.DirectorInferences[i].Overridable = true
			if strings.TrimSpace(s.Narrative.DirectorInferences[i].Confidence) == "" {
				s.Narrative.DirectorInferences[i].Confidence = "medium"
			}
		}
	}

	dur := float64(s.Canvas.Duration)
	for si := range s.Scenes {
		sc := &s.Scenes[si]
		for oi := range sc.Objects {
			obj := &sc.Objects[oi]
			obj.ID = strings.TrimSpace(obj.ID)
			obj.ParentID = strings.TrimSpace(obj.ParentID)
			obj.CrossSceneID = strings.TrimSpace(obj.CrossSceneID)
			obj.Role = strings.TrimSpace(obj.Role)
			if obj.Role == "" {
				obj.Role = "custom"
			}
			rk := strings.ToLower(strings.TrimSpace(obj.RenderKind))
			if rk == "" {
				rk = "svg"
			}
			obj.RenderKind = rk

			// Default lifecycle to scene bounds when omitted.
			if obj.Lifecycle[0] == 0 && obj.Lifecycle[1] == 0 {
				obj.Lifecycle = [2]float64{sc.Start, sc.End}
			}
			if obj.Lifecycle[0] < 0 {
				obj.Lifecycle[0] = 0
			}
			if dur > 0 && obj.Lifecycle[1] > dur {
				obj.Lifecycle[1] = dur
			}

			// Assign initial capability tier (unverified until M3 static binding audit).
			if obj.CapabilityTier == "" {
				switch obj.RenderKind {
				case "canvas-custom":
					obj.CapabilityTier = CapabilityTierCanvasCustom
				case "html":
					obj.CapabilityTier = CapabilityTierHTMLDOM
				case "svg":
					obj.CapabilityTier = CapabilityTierSVGVector
				case "image_layer":
					obj.CapabilityTier = CapabilityTierImageLayer
				case "three_object":
					obj.CapabilityTier = CapabilityTierThreeObject
				default:
					obj.CapabilityTier = CapabilityTierPartialBound
				}
			}

			// Merge shorthand editableProps into structured EditableCapabilities.
			// Candidate capabilities always start Verified=false until deterministic HTML audit.
			if len(obj.EditableCapabilities) == 0 && len(obj.EditableProps) > 0 {
				seenProp := make(map[string]bool, len(obj.EditableProps))
				caps := make([]EditableCapability, 0, len(obj.EditableProps))
				for _, rawProp := range obj.EditableProps {
					p := strings.TrimSpace(rawProp)
					if p == "" || seenProp[p] || !allowedEditableProps[p] {
						continue
					}
					seenProp[p] = true
					ec := EditableCapability{
						Property:  p,
						Candidate: true,
						Verified:  false,
					}
					if obj.RenderKind == "canvas-custom" && p != "visibility" && p != "timing" {
						ec.Reason = "canvas_custom_not_dom_editable"
					} else {
						ec.Reason = "pending_deterministic_binding_audit"
					}
					caps = append(caps, ec)
				}
				obj.EditableCapabilities = caps
			} else {
				for ci := range obj.EditableCapabilities {
					// Never trust model-supplied verified=true before deterministic audit.
					obj.EditableCapabilities[ci].Verified = false
					if obj.RenderKind == "canvas-custom" &&
						obj.EditableCapabilities[ci].Property != "visibility" &&
						obj.EditableCapabilities[ci].Property != "timing" {
						obj.EditableCapabilities[ci].Reason = "canvas_custom_not_dom_editable"
					}
				}
			}
		}
	}
	// Safely clamp minor local scene-boundary overlaps (<=1.0s, overlapping owning scene)
	// while leaving structural errors intact for ValidateV2 to reject with structured context.
	if repairs, _ := ClassifyAndRepairV2Lifecycles(s); len(repairs) > 0 {
		s.LifecycleRepairs = append(s.LifecycleRepairs, repairs...)
	}
}

type objectNodeRef struct {
	sceneIdx int
	sceneID  string
	obj      SceneObject
}

// ValidateV2 checks MotionSpec 2.0 object IDs, duplicate bindings, dangling references,
// parent-child cycles, dependency cycles, lifecycle bounds, and cross-scene continuity.
// It returns structured validation errors without rejecting v1.0 specs.
func (s *MotionSpec) ValidateV2() []string {
	if s == nil {
		return nil
	}
	var errs []string
	dur := float64(s.Canvas.Duration)

	if s.Narrative != nil {
		for i, fb := range s.Narrative.FactBoundaries {
			k := strings.TrimSpace(fb.Kind)
			if k != "" && !allowedFactKinds[k] {
				errs = append(errs, fmt.Sprintf("narrative.factBoundaries[%d] has unsupported kind %q", i, fb.Kind))
			}
		}
	}

	// Collect all declared objects and validate IDs, caps, renderKind, and lifecycles.
	allObjs := make(map[string]objectNodeRef)
	totalObjects := 0

	for si, sc := range s.Scenes {
		if len(sc.Objects) > MaxDeclaredObjectsPerScene {
			errs = append(errs, fmt.Sprintf("scene %q declares %d objects (max structured declarations per scene is %d)", sc.ID, len(sc.Objects), MaxDeclaredObjectsPerScene))
		}
		for oi, obj := range sc.Objects {
			totalObjects++
			if strings.TrimSpace(obj.ID) == "" {
				errs = append(errs, fmt.Sprintf("scene %q object[%d] missing id", sc.ID, oi))
				continue
			}
			if !objectIDRe.MatchString(obj.ID) {
				errs = append(errs, fmt.Sprintf("scene %q object %q has invalid id format", sc.ID, obj.ID))
			}
			if prev, exists := allObjs[obj.ID]; exists {
				errs = append(errs, fmt.Sprintf("duplicate object id %q across scenes %q and %q", obj.ID, prev.sceneID, sc.ID))
			} else {
				allObjs[obj.ID] = objectNodeRef{sceneIdx: si, sceneID: sc.ID, obj: obj}
			}

			if !allowedRenderKinds[obj.RenderKind] {
				errs = append(errs, fmt.Sprintf("object %q has unsupported renderKind %q", obj.ID, obj.RenderKind))
			}
			if obj.Lifecycle[0] < 0 || obj.Lifecycle[1] <= obj.Lifecycle[0] {
				errs = append(errs, fmt.Sprintf("object %q has invalid lifecycle [%.2f, %.2f]", obj.ID, obj.Lifecycle[0], obj.Lifecycle[1]))
			}
			if dur > 0 && obj.Lifecycle[1] > dur+0.5 {
				errs = append(errs, fmt.Sprintf("object %q lifecycle end %.2f exceeds canvas duration %.0f", obj.ID, obj.Lifecycle[1], dur))
			}
			// Non-persistent objects should stay within their owning scene bounds (with 0.25s transition tolerance).
			if !obj.PersistsAcrossScenes && obj.CrossSceneID == "" {
				if obj.Lifecycle[0] < sc.Start-0.25 || obj.Lifecycle[1] > sc.End+0.25 {
					errs = append(errs, fmt.Sprintf("object %q lifecycle [%.2f, %.2f] exceeds owning scene %q [%.2f, %.2f] without persistsAcrossScenes (suggestedAction=set_persistsAcrossScenes_true_or_align_lifecycle_to_scene)", obj.ID, obj.Lifecycle[0], obj.Lifecycle[1], sc.ID, sc.Start, sc.End))
				}
			}
			for _, anc := range obj.MotionAnchors {
				if anc.TimeSec < 0 || (dur > 0 && anc.TimeSec > dur+0.5) {
					errs = append(errs, fmt.Sprintf("object %q motion anchor time %.2f out of canvas bounds", obj.ID, anc.TimeSec))
				}
			}
		}
	}

	if totalObjects > MaxDeclaredObjectsTotal {
		errs = append(errs, fmt.Sprintf("spec declares %d total objects (max structured declarations is %d)", totalObjects, MaxDeclaredObjectsTotal))
	}

	// Validate parentId references and cycles.
	for id, ref := range allObjs {
		if ref.obj.ParentID != "" {
			if ref.obj.ParentID == id {
				errs = append(errs, fmt.Sprintf("object %q cannot be its own parent", id))
			} else if _, ok := allObjs[ref.obj.ParentID]; !ok {
				errs = append(errs, fmt.Sprintf("object %q references missing parentId %q", id, ref.obj.ParentID))
			}
		}
	}
	if cycle := detectGraphCycle(allObjs, func(o SceneObject) []string {
		if o.ParentID == "" {
			return nil
		}
		return []string{o.ParentID}
	}); len(cycle) > 0 {
		errs = append(errs, fmt.Sprintf("parent-child cycle detected: %s", strings.Join(cycle, " -> ")))
	}

	// Validate dependsOn references, cycles, and temporal ordering.
	for id, ref := range allObjs {
		for _, depID := range ref.obj.DependsOn {
			depID = strings.TrimSpace(depID)
			if depID == "" {
				continue
			}
			if depID == id {
				errs = append(errs, fmt.Sprintf("object %q cannot depend on itself", id))
				continue
			}
			depRef, ok := allObjs[depID]
			if !ok {
				errs = append(errs, fmt.Sprintf("object %q dependsOn missing object %q", id, depID))
				continue
			}
			if ref.obj.Lifecycle[0]+0.05 < depRef.obj.Lifecycle[0] {
				errs = append(errs, fmt.Sprintf("object %q enters at %.2fs before its dependency %q (%.2fs)", id, ref.obj.Lifecycle[0], depID, depRef.obj.Lifecycle[0]))
			}
		}
	}
	if cycle := detectGraphCycle(allObjs, func(o SceneObject) []string {
		return o.DependsOn
	}); len(cycle) > 0 {
		errs = append(errs, fmt.Sprintf("object dependency cycle detected: %s", strings.Join(cycle, " -> ")))
	}

	// Validate relations and semanticBindings references.
	sceneIDs := make(map[string]bool, len(s.Scenes))
	for _, sc := range s.Scenes {
		sceneIDs[sc.ID] = true
	}
	for _, sc := range s.Scenes {
		for ri, rel := range sc.Relations {
			if _, ok := allObjs[rel.From]; !ok && !sceneIDs[rel.From] {
				errs = append(errs, fmt.Sprintf("scene %q relation[%d] references missing 'from' %q", sc.ID, ri, rel.From))
			}
			if _, ok := allObjs[rel.To]; !ok && !sceneIDs[rel.To] {
				errs = append(errs, fmt.Sprintf("scene %q relation[%d] references missing 'to' %q", sc.ID, ri, rel.To))
			}
		}
	}
	if len(allObjs) > 0 {
		for bi, sb := range s.SemanticBindings {
			if vid := strings.TrimSpace(sb.VisualEntityID); vid != "" {
				if _, ok := allObjs[vid]; !ok {
					errs = append(errs, fmt.Sprintf("semanticBindings[%d] references missing visualEntityId %q", bi, vid))
				}
			}
		}
		if s.Narrative != nil {
			for gi, tg := range s.Narrative.TerminologyGloss {
				if vid := strings.TrimSpace(tg.VisualEntityID); vid != "" {
					if _, ok := allObjs[vid]; !ok {
						errs = append(errs, fmt.Sprintf("narrative.terminologyGloss[%d] references missing visualEntityId %q", gi, vid))
					}
				}
			}
		}
	}

	return errs
}

func detectGraphCycle(nodes map[string]objectNodeRef, edges func(SceneObject) []string) []string {
	// state: 0=unvisited, 1=visiting, 2=done
	state := make(map[string]int, len(nodes))
	var path []string

	var dfs func(id string) []string
	dfs = func(id string) []string {
		state[id] = 1
		path = append(path, id)
		if ref, ok := nodes[id]; ok {
			for _, next := range edges(ref.obj) {
				next = strings.TrimSpace(next)
				if next == "" {
					continue
				}
				if _, exists := nodes[next]; !exists {
					continue
				}
				if state[next] == 1 {
					return append(append([]string(nil), path...), next)
				}
				if state[next] == 0 {
					if cyc := dfs(next); len(cyc) > 0 {
						return cyc
					}
				}
			}
		}
		path = path[:len(path)-1]
		state[id] = 2
		return nil
	}

	for id := range nodes {
		if state[id] == 0 {
			if cyc := dfs(id); len(cyc) > 0 {
				return cyc
			}
		}
	}
	return nil
}

// knownMotionSpecKeys lists all first-class JSON fields of MotionSpec so unknown
// future or extension fields can be preserved verbatim on round-trip.
var knownMotionSpecKeys = map[string]bool{
	"schemaVersion":        true,
	"title":                true,
	"intent":               true,
	"narrative":            true,
	"semanticBindings":     true,
	"canvas":               true,
	"seed":                 true,
	"artDirection":         true,
	"artDirectionHash":     true,
	"creativeBriefVersion": true,
	"styleframeRefs":       true,
	"styleframeContract":   true,
	"assetChoreography":    true,
	"assetManifest":        true,
	"scenes":               true,
	"qualityRequirements":  true,
	"skillRefs":            true,
	"primitiveRefs":        true,
	"lifecycleRepairs":     true,
}

type motionSpecAlias MotionSpec

// UnmarshalJSON preserves unknown top-level fields (e.g. future schema versions or extensions)
// instead of silently dropping them during round-trip serialization.
func (s *MotionSpec) UnmarshalJSON(data []byte) error {
	var alias motionSpecAlias
	if err := json.Unmarshal(data, &alias); err != nil {
		return err
	}
	*s = MotionSpec(alias)

	var rawMap map[string]json.RawMessage
	if err := json.Unmarshal(data, &rawMap); err == nil {
		for k, v := range rawMap {
			if !knownMotionSpecKeys[k] {
				if s.ExtraFields == nil {
					s.ExtraFields = make(map[string]json.RawMessage)
				}
				s.ExtraFields[k] = v
			}
		}
	}
	return nil
}

// MarshalJSON emits all known MotionSpec fields plus any preserved ExtraFields.
func (s MotionSpec) MarshalJSON() ([]byte, error) {
	baseBytes, err := json.Marshal(motionSpecAlias(s))
	if err != nil {
		return nil, err
	}
	if len(s.ExtraFields) == 0 {
		return baseBytes, nil
	}
	var merged map[string]json.RawMessage
	if err := json.Unmarshal(baseBytes, &merged); err != nil {
		return nil, err
	}
	for k, v := range s.ExtraFields {
		if _, exists := merged[k]; !exists {
			merged[k] = v
		}
	}
	return json.Marshal(merged)
}

// LifecycleIssue records a structured MotionSpec v2 object lifecycle diagnostic.
type LifecycleIssue struct {
	Category        string     `json:"category"` // "repairable_local_window" | "structural_error"
	ObjectID        string     `json:"objectId"`
	SceneID         string     `json:"sceneId"`
	ObjectWindow    [2]float64 `json:"objectWindow"`
	SceneWindow     [2]float64 `json:"sceneWindow"`
	RepairedWindow  [2]float64 `json:"repairedWindow,omitempty"`
	SuggestedAction string     `json:"suggestedAction"`
	Message         string     `json:"message"`
}

// ClassifyAndRepairV2Lifecycles distinguishes legal transitions (<=0.25s or persistent),
// safely repairable local scene boundary overlaps (<=1.0s overshoot overlapping the owning scene),
// and structural errors that MUST be rejected with structured diagnostic context.
func ClassifyAndRepairV2Lifecycles(s *MotionSpec) (repairs []LifecycleIssue, structuralErrs []LifecycleIssue) {
	if s == nil {
		return nil, nil
	}
	dur := float64(s.Canvas.Duration)
	for si := range s.Scenes {
		sc := &s.Scenes[si]
		for oi := range sc.Objects {
			obj := &sc.Objects[oi]
			if obj.Lifecycle[0] < 0 || obj.Lifecycle[1] <= obj.Lifecycle[0] {
				structuralErrs = append(structuralErrs, LifecycleIssue{
					Category:        "structural_error",
					ObjectID:        obj.ID,
					SceneID:         sc.ID,
					ObjectWindow:    obj.Lifecycle,
					SceneWindow:     [2]float64{sc.Start, sc.End},
					SuggestedAction: "fix_invalid_lifecycle_order_or_negative_start",
					Message:         fmt.Sprintf("object %q has invalid lifecycle [%.2f, %.2f] in scene %q [%.2f, %.2f]", obj.ID, obj.Lifecycle[0], obj.Lifecycle[1], sc.ID, sc.Start, sc.End),
				})
				continue
			}
			if dur > 0 && obj.Lifecycle[1] > dur+0.5 {
				structuralErrs = append(structuralErrs, LifecycleIssue{
					Category:        "structural_error",
					ObjectID:        obj.ID,
					SceneID:         sc.ID,
					ObjectWindow:    obj.Lifecycle,
					SceneWindow:     [2]float64{sc.Start, sc.End},
					SuggestedAction: "clamp_or_reduce_lifecycle_within_canvas_duration",
					Message:         fmt.Sprintf("object %q lifecycle end %.2f exceeds canvas duration %.0f", obj.ID, obj.Lifecycle[1], dur),
				})
				continue
			}
			if obj.PersistsAcrossScenes || obj.CrossSceneID != "" {
				continue
			}
			// Legal entrance/exit transition tolerance (<=0.25s).
			if obj.Lifecycle[0] >= sc.Start-0.25 && obj.Lifecycle[1] <= sc.End+0.25 {
				continue
			}
			// Safely repairable local boundary overlap (<=1.0s and overlaps owning scene).
			preOvershoot := sc.Start - obj.Lifecycle[0]
			postOvershoot := obj.Lifecycle[1] - sc.End
			clampedStart := obj.Lifecycle[0]
			if clampedStart < sc.Start {
				clampedStart = sc.Start
			}
			clampedEnd := obj.Lifecycle[1]
			if clampedEnd > sc.End {
				clampedEnd = sc.End
			}
			if preOvershoot <= 1.0 && postOvershoot <= 1.0 && clampedEnd > clampedStart {
				orig := obj.Lifecycle
				obj.Lifecycle = [2]float64{clampedStart, clampedEnd}
				repairs = append(repairs, LifecycleIssue{
					Category:        "repairable_local_window",
					ObjectID:        obj.ID,
					SceneID:         sc.ID,
					ObjectWindow:    orig,
					SceneWindow:     [2]float64{sc.Start, sc.End},
					RepairedWindow:  obj.Lifecycle,
					SuggestedAction: "clamped_to_owning_scene_bounds",
					Message:         fmt.Sprintf("object %q local lifecycle [%.2f, %.2f] safely clamped to owning scene %q [%.2f, %.2f]", obj.ID, orig[0], orig[1], sc.ID, clampedStart, clampedEnd),
				})
			} else {
				structuralErrs = append(structuralErrs, LifecycleIssue{
					Category:        "structural_error",
					ObjectID:        obj.ID,
					SceneID:         sc.ID,
					ObjectWindow:    obj.Lifecycle,
					SceneWindow:     [2]float64{sc.Start, sc.End},
					SuggestedAction: "set_persistsAcrossScenes_true_or_align_lifecycle_to_scene",
					Message:         fmt.Sprintf("object %q lifecycle [%.2f, %.2f] exceeds owning scene %q [%.2f, %.2f] without persistsAcrossScenes (suggestedAction=set_persistsAcrossScenes_true_or_align_lifecycle_to_scene)", obj.ID, obj.Lifecycle[0], obj.Lifecycle[1], sc.ID, sc.Start, sc.End),
				})
			}
		}
	}
	return repairs, structuralErrs
}
