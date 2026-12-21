package spec

import (
	"fmt"
	"strings"
)

// NormalizeProductionSemanticRole maps legacy or alias role names onto the canonical M4.5-B vocabulary:
// hero_subject | background | material_texture | decorative_layer | detail_asset.
func NormalizeProductionSemanticRole(role string) string {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "hero_subject", "hero":
		return "hero_subject"
	case "background", "background_texture", "backdrop":
		return "background"
	case "material_texture", "material", "texture":
		return "material_texture"
	case "decorative_layer", "decorative_element", "decorative":
		return "decorative_layer"
	case "detail_asset", "detail", "closeup":
		return "detail_asset"
	default:
		return ""
	}
}

// ValidateAssetChoreography validates an optional AssetChoreographyContract against its parent
// MotionSpec and server-authoritative AssetManifest (Q7 M4.5-B).
// Returns (errors, singleRasterMultiObjectRejected).
// Legacy specs without AssetChoreography return (nil, false).
func ValidateAssetChoreography(s *MotionSpec, authorized []MotionAssetManifestEntry) ([]string, bool) {
	if s == nil || s.AssetChoreography == nil {
		return nil, false
	}
	c := s.AssetChoreography
	var errs []string
	singleRasterMultiObj := false

	authByID := make(map[string]MotionAssetManifestEntry, len(authorized))
	for _, a := range authorized {
		if strings.TrimSpace(a.AssetID) != "" {
			authByID[strings.TrimSpace(a.AssetID)] = a
		}
	}

	sceneIDs := make(map[string]bool, len(s.Scenes))
	allObjIDs := make(map[string]bool)
	for _, sc := range s.Scenes {
		sid := strings.TrimSpace(sc.ID)
		if sid != "" {
			sceneIDs[sid] = true
		}
		for _, obj := range sc.Objects {
			if oid := strings.TrimSpace(obj.ID); oid != "" {
				allObjIDs[oid] = true
			}
		}
	}

	if len(c.Items) == 0 || len(c.Items) > 6 {
		errs = append(errs, fmt.Sprintf("assetChoreography.items must contain 1..6 entries (got %d)", len(c.Items)))
	}
	if note := strings.TrimSpace(c.CameraSynergyNote); note == "" || len(note) > 240 {
		errs = append(errs, "assetChoreography.cameraSynergyNote must be 1..240 chars")
	}
	if bal := strings.TrimSpace(c.ProceduralBalance); bal == "" || len(bal) > 240 {
		errs = append(errs, "assetChoreography.proceduralBalance must be 1..240 chars")
	}

	seenAssetToObj := make(map[string]string)
	seenObjIDs := make(map[string]bool)

	for i, it := range c.Items {
		aid := strings.TrimSpace(it.AssetID)
		oid := strings.TrimSpace(it.ObjectID)
		role := NormalizeProductionSemanticRole(it.SemanticRole)

		entry, ok := authByID[aid]
		if aid == "" || !ok {
			errs = append(errs, fmt.Sprintf("assetChoreography.items[%d].assetId %q is not in server-authoritative AssetManifest", i, it.AssetID))
		} else if !entry.AuthorizedForProduction || entry.UsageClass != "production_asset" {
			errs = append(errs, fmt.Sprintf("assetChoreography.items[%d].assetId %q has usageClass=%q authorized=%v (reference_only cannot enter production choreography)", i, aid, entry.UsageClass, entry.AuthorizedForProduction))
		}

		if role == "" {
			errs = append(errs, fmt.Sprintf("assetChoreography.items[%d].semanticRole %q is invalid", i, it.SemanticRole))
		}
		if oid == "" || len(oid) > 80 {
			errs = append(errs, fmt.Sprintf("assetChoreography.items[%d].objectId must be 1..80 chars", i))
		} else {
			if seenObjIDs[oid] {
				errs = append(errs, fmt.Sprintf("assetChoreography.items[%d].objectId %q is duplicated", i, oid))
			}
			seenObjIDs[oid] = true
			if !allObjIDs[oid] {
				errs = append(errs, fmt.Sprintf("assetChoreography.items[%d].objectId %q does not exist in spec.scenes objects", i, oid))
			}
		}

		// Anti-single-raster forgery guard: a single raster assetId MUST NOT be registered as multiple
		// distinct independent objects pretending sub-regions of one composite bitmap are separate editable layers.
		if aid != "" && oid != "" {
			if prevObj, exists := seenAssetToObj[aid]; exists && prevObj != oid {
				singleRasterMultiObj = true
				errs = append(errs, fmt.Sprintf("assetChoreography.items[%d]: single raster assetId %q cannot be registered as multiple independent objects (%q and %q)", i, aid, prevObj, oid))
			} else {
				seenAssetToObj[aid] = oid
			}
		}

		if it.InternalPixelsEditable {
			errs = append(errs, fmt.Sprintf("assetChoreography.items[%d].internalPixelsEditable must be false for 2D raster bitmaps", i))
		}

		if len(it.SceneIDs) == 0 || len(it.SceneIDs) > 12 {
			errs = append(errs, fmt.Sprintf("assetChoreography.items[%d].sceneIds must contain 1..12 valid scene IDs", i))
		}
		for _, sid := range it.SceneIDs {
			if !sceneIDs[strings.TrimSpace(sid)] {
				errs = append(errs, fmt.Sprintf("assetChoreography.items[%d].sceneIds references unknown sceneId %q", i, sid))
			}
		}
		if mr := strings.TrimSpace(it.MotionRole); mr == "" || len(mr) > 160 {
			errs = append(errs, fmt.Sprintf("assetChoreography.items[%d].motionRole must be 1..160 chars", i))
		}
		for _, cid := range it.ProceduralCompanionIDs {
			cid = strings.TrimSpace(cid)
			if cid == "" {
				continue
			}
			if !allObjIDs[cid] {
				errs = append(errs, fmt.Sprintf("assetChoreography.items[%d].proceduralCompanionIds references unknown objectId %q", i, cid))
			}
		}
	}

	return errs, singleRasterMultiObj
}

// FormatAssetChoreographyForPrompt produces a concise, bounded choreography block for Implementing
// so raster production assets integrate with procedural typography, Q5 primitives, and camera motion
// without degenerating into a static photo slideshow.
func FormatAssetChoreographyForPrompt(c *AssetChoreographyContract) string {
	if c == nil || len(c.Items) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\nPRODUCTION ASSET & PROCEDURAL MOTION CHOREOGRAPHY CONTRACT (M4.5-B):\n")
	for _, it := range c.Items {
		role := NormalizeProductionSemanticRole(it.SemanticRole)
		comp := ""
		if len(it.ProceduralCompanionIDs) > 0 {
			comp = fmt.Sprintf(" | proceduralCompanions=[%s]", strings.Join(it.ProceduralCompanionIDs, ", "))
		}
		fmt.Fprintf(&b, "- objectId=%s assetId=%s role=%s scenes=[%s] motionRole=%q%s (internalPixelsEditable=false)\n",
			strings.TrimSpace(it.ObjectID), strings.TrimSpace(it.AssetID), role, strings.Join(it.SceneIDs, ","), strings.TrimSpace(it.MotionRole), comp)
	}
	if strings.TrimSpace(c.CameraSynergyNote) != "" {
		fmt.Fprintf(&b, "- Camera & Layer Synergy: %s\n", strings.TrimSpace(c.CameraSynergyNote))
	}
	if strings.TrimSpace(c.ProceduralBalance) != "" {
		fmt.Fprintf(&b, "- Procedural Graphics Balance: %s\n", strings.TrimSpace(c.ProceduralBalance))
	}
	b.WriteString("- CHOREOGRAPHY RULES: Pair raster production assets with crisp procedural typography, HUD callouts, mask reveals, and independent foreground/background lifecycles. Do NOT degenerate into a simple single-image Ken Burns zoom/fade slideshow. Do NOT pretend a 2D bitmap has rotatable 3D internal geometry. Keep every image_layer bound via data-cv-obj and data-cv-asset-id for zero-call M4 replace_asset/set_image_frame.")
	return b.String()
}
