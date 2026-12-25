package spec

import (
	"fmt"
	"regexp"
	"strings"
)

var hexColorRe = regexp.MustCompile(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6}|[0-9a-fA-F]{8})$`)

// ValidateVisualStyleContract validates an optional VisualStyleContract against its parent MotionSpec.
// Legacy specs without StyleframeContract return nil (100% backward-compatible).
// Enforces bounded text lengths, valid palette hex+role pairs, core visual motifs,
// and valid scene/object ID references.
func ValidateVisualStyleContract(s *MotionSpec) []string {
	if s == nil || s.StyleframeContract == nil {
		return nil
	}
	c := s.StyleframeContract
	var errs []string

	if len(c.Palette) == 0 || len(c.Palette) > 8 {
		errs = append(errs, fmt.Sprintf("styleframeContract.palette must contain 1..8 entries (got %d)", len(c.Palette)))
	}
	for i, p := range c.Palette {
		hex := strings.TrimSpace(p.Hex)
		role := strings.TrimSpace(p.Role)
		if !hexColorRe.MatchString(hex) {
			errs = append(errs, fmt.Sprintf("styleframeContract.palette[%d].hex %q is not a valid hex color", i, p.Hex))
		}
		if role == "" || len(role) > 64 {
			errs = append(errs, fmt.Sprintf("styleframeContract.palette[%d].role must be 1..64 chars", i))
		}
	}

	comp := strings.TrimSpace(c.Composition)
	if comp == "" || len(comp) > 280 {
		errs = append(errs, "styleframeContract.composition must be 1..280 chars")
	}
	neg := strings.TrimSpace(c.NegativeSpace)
	if neg == "" || len(neg) > 200 {
		errs = append(errs, "styleframeContract.negativeSpace must be 1..200 chars")
	}
	if len(c.PrimaryMotifs) == 0 || len(c.PrimaryMotifs) > 6 {
		errs = append(errs, fmt.Sprintf("styleframeContract.primaryMotifs must contain 1..6 items (got %d)", len(c.PrimaryMotifs)))
	}
	for i, m := range c.PrimaryMotifs {
		mt := strings.TrimSpace(m)
		if mt == "" || len(mt) > 120 {
			errs = append(errs, fmt.Sprintf("styleframeContract.primaryMotifs[%d] must be 1..120 chars", i))
		}
	}
	typo := strings.TrimSpace(c.TypographyHierarchy)
	if typo == "" || len(typo) > 240 {
		errs = append(errs, "styleframeContract.typographyHierarchy must be 1..240 chars")
	}

	sceneIDs := make(map[string]bool, len(s.Scenes))
	sceneObjIDs := make(map[string]map[string]bool, len(s.Scenes))
	allObjIDs := make(map[string]bool)
	for _, sc := range s.Scenes {
		sid := strings.TrimSpace(sc.ID)
		if sid != "" {
			sceneIDs[sid] = true
			objs := make(map[string]bool, len(sc.Objects))
			for _, obj := range sc.Objects {
				oid := strings.TrimSpace(obj.ID)
				if oid != "" {
					objs[oid] = true
					allObjIDs[oid] = true
				}
			}
			sceneObjIDs[sid] = objs
		}
	}

	if len(c.SceneMappings) == 0 || len(c.SceneMappings) > 12 {
		errs = append(errs, fmt.Sprintf("styleframeContract.sceneMappings must contain 1..12 entries (got %d)", len(c.SceneMappings)))
	}
	for i, sm := range c.SceneMappings {
		sid := strings.TrimSpace(sm.SceneID)
		if sid == "" || !sceneIDs[sid] {
			errs = append(errs, fmt.Sprintf("styleframeContract.sceneMappings[%d].sceneId %q does not exist in spec.scenes", i, sm.SceneID))
		}
		if len(sm.ObjectIDs) > 12 {
			errs = append(errs, fmt.Sprintf("styleframeContract.sceneMappings[%d].objectIds exceeds max 12", i))
		}
		for _, oid := range sm.ObjectIDs {
			oid = strings.TrimSpace(oid)
			if oid == "" {
				continue
			}
			// P0-18: Even if MotionSpec declares zero objects, referencing any non-existent objectId MUST fail.
			if !allObjIDs[oid] {
				errs = append(errs, fmt.Sprintf("styleframeContract.sceneMappings[%d].objectIds references unknown objectId %q", i, oid))
			} else if len(sceneObjIDs[sid]) > 0 && !sceneObjIDs[sid][oid] {
				// Allow persistent cross-scene objects declared in another scene, only reject unknown IDs above.
			}
		}
		if mref := strings.TrimSpace(sm.MotifRef); mref == "" || len(mref) > 140 {
			errs = append(errs, fmt.Sprintf("styleframeContract.sceneMappings[%d].motifRef must be 1..140 chars", i))
		}
		if mi := strings.TrimSpace(sm.MotionIntent); mi == "" || len(mi) > 220 {
			errs = append(errs, fmt.Sprintf("styleframeContract.sceneMappings[%d].motionIntent must be 1..220 chars", i))
		}
	}

	return errs
}

// FormatVisualStyleContractForPrompt builds a concise, bounded, authoritative visual contract block
// for the Implementing stage so it translates the Planner's styleframe observations consistently
// without overriding user hard constraints, AssetManifest, or CSP/security rules.
func FormatVisualStyleContractForPrompt(c *VisualStyleContract) string {
	if c == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\nUNIFIED VISUAL STYLE CONTRACT (derived by vision-aware Planner from reference_only native styleframe):\n")
	if c.SourceStyleframeAssetID != "" {
		fmt.Fprintf(&b, "- Source Styleframe (reference_only, DO NOT embed as <img>): assetId=%s sha256=%s\n", c.SourceStyleframeAssetID, c.SourceStyleframeSHA256)
	}
	if len(c.Palette) > 0 {
		parts := make([]string, 0, len(c.Palette))
		for _, p := range c.Palette {
			parts = append(parts, fmt.Sprintf("%s (%s)", strings.TrimSpace(p.Hex), strings.TrimSpace(p.Role)))
		}
		fmt.Fprintf(&b, "- Palette & Roles: %s\n", strings.Join(parts, ", "))
	}
	if strings.TrimSpace(c.Composition) != "" {
		fmt.Fprintf(&b, "- Composition: %s\n", strings.TrimSpace(c.Composition))
	}
	if strings.TrimSpace(c.NegativeSpace) != "" {
		fmt.Fprintf(&b, "- Negative Space: %s\n", strings.TrimSpace(c.NegativeSpace))
	}
	if len(c.PrimaryMotifs) > 0 {
		fmt.Fprintf(&b, "- Primary Visual Motifs: %s\n", strings.Join(c.PrimaryMotifs, " | "))
	}
	if strings.TrimSpace(c.TypographyHierarchy) != "" {
		fmt.Fprintf(&b, "- Typography & Info Hierarchy: %s\n", strings.TrimSpace(c.TypographyHierarchy))
	}
	if len(c.SceneMappings) > 0 {
		b.WriteString("- Scene-to-Motif & Motion Intent Mapping:\n")
		for _, sm := range c.SceneMappings {
			objPart := ""
			if len(sm.ObjectIDs) > 0 {
				objPart = fmt.Sprintf(" [objects: %s]", strings.Join(sm.ObjectIDs, ", "))
			}
			fmt.Fprintf(&b, "  * %s%s: motif=%q -> motion=%q\n", sm.SceneID, objPart, strings.TrimSpace(sm.MotifRef), strings.TrimSpace(sm.MotionIntent))
		}
	}
	b.WriteString("- PRIORITY BOUNDARY: Honor this visual contract faithfully in CSS variables, SVG geometry, and choreography, while NEVER overriding explicit user hard constraints, server-authoritative AssetManifest rules, or StrictCSP/sandbox isolation. NEVER embed the reference_only styleframe image itself.")
	return b.String()
}
