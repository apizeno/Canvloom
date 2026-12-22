package critic

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/spec"
	"golang.org/x/net/html"
)

// AssetManifestViolation records a deterministic security or authorization breach
// between generated HTML and the server-authoritative AssetManifest.
type AssetManifestViolation struct {
	Code    string `json:"code"` // unauthorized_asset_reference | reference_only_production_violation | external_image_url_forbidden | non_image_asset_binding | asset_id_url_mismatch | object_id_mismatch | unsupported_css_asset_reference
	AssetID string `json:"assetId,omitempty"`
	Detail  string `json:"detail"`
}

// AssetManifestAuditReport summarizes deterministic STATIC verification of HTML image/asset references
// against the server-authoritative AssetManifest (Q7 M2).
// StaticOnly is always true: static HTML binding NEVER proves runtime decoding or animation.
type AssetManifestAuditReport struct {
	StaticOnly              bool                     `json:"staticOnly"`
	EvidenceStage           string                   `json:"evidenceStage"` // static_bound_pending_runtime | static_unbound | static_violation
	Passed                  bool                     `json:"passed"`
	AuthorizedCount         int                      `json:"authorizedCount"`
	BoundProductionAssetIDs []string                 `json:"boundProductionAssetIds,omitempty"`
	Violations              []AssetManifestViolation `json:"violations,omitempty"`
}

var (
	localAssetURLRe       = regexp.MustCompile(`^/api/v1/assets/([a-zA-Z0-9_-]+)/content(?:\?.*)?$`)
	scriptLocalAssetURLRe = regexp.MustCompile(`/api/v1/assets/([a-zA-Z0-9_-]+)/content`)
	cssAssetURLRe         = regexp.MustCompile(`(?i)\burl\(\s*["']?[^)"']*/api/v1/assets/([a-zA-Z0-9_-]+)/content[^)"']*["']?\s*\)`)
)

// AuditHTMLAssetManifest parses HTML and deterministically validates every image element
// (<img>, SVG <image>), [data-cv-asset-id], and CSS url() against the server-authoritative AssetManifest:
//   - ONLY actual image elements (<img> / <image>) with a matching src/href count as bound production assets
//   - non-image elements carrying data-cv-asset-id are rejected (non_image_asset_binding)
//   - mismatched data-cv-asset-id vs src URL or objectId are rejected
//   - CSS background-image url(/api/v1/assets/...) is explicitly rejected as unsupported in M1-M2
//   - unauthorized asset IDs, reference_only assets, and external http(s):// image URLs are blocked
func AuditHTMLAssetManifest(htmlSrc string, manifest []spec.MotionAssetManifestEntry) *AssetManifestAuditReport {
	rep := &AssetManifestAuditReport{
		StaticOnly:    true,
		EvidenceStage: "static_unbound",
		Passed:        true,
	}

	byID := make(map[string]spec.MotionAssetManifestEntry, len(manifest))
	refOnlyBySHA := make(map[string]string)
	for _, entry := range manifest {
		id := strings.TrimSpace(entry.AssetID)
		if id == "" {
			continue
		}
		byID[id] = entry
		if entry.AuthorizedForProduction && entry.UsageClass == "production_asset" {
			rep.AuthorizedCount++
		}
		if entry.UsageClass == "reference_only" {
			if strings.TrimSpace(entry.SHA256) != "" {
				refOnlyBySHA[strings.ToLower(strings.TrimSpace(entry.SHA256))] = id
			}
			for _, dSHA := range entry.DerivedAttachmentSHA256s {
				if clean := strings.ToLower(strings.TrimSpace(dSHA)); clean != "" {
					refOnlyBySHA[clean] = id
				}
			}
		}
	}

	if strings.TrimSpace(htmlSrc) == "" {
		return rep
	}

	doc, err := html.Parse(strings.NewReader(htmlSrc))
	if err != nil {
		rep.Passed = false
		rep.EvidenceStage = "static_violation"
		rep.Violations = append(rep.Violations, AssetManifestViolation{
			Code:   "html_parse_failed",
			Detail: err.Error(),
		})
		return rep
	}

	boundSeen := make(map[string]bool)
	recordViolation := func(code, assetID, detail string) {
		rep.Passed = false
		rep.EvidenceStage = "static_violation"
		rep.Violations = append(rep.Violations, AssetManifestViolation{
			Code:    code,
			AssetID: assetID,
			Detail:  detail,
		})
	}

	// Check CSS url(/api/v1/assets/...) inside <style> or inline style attributes (explicitly unsupported in M1-M2).
	for _, m := range cssAssetURLRe.FindAllStringSubmatch(htmlSrc, -1) {
		aid := ""
		if len(m) >= 2 {
			aid = m[1]
		}
		recordViolation("unsupported_css_asset_reference", aid, "CSS url(/api/v1/assets/...) is unsupported in M1-M2; bind assets via <img> or SVG <image>")
	}

	checkAuthorizedEntry := func(assetID string) (spec.MotionAssetManifestEntry, bool) {
		entry, ok := byID[assetID]
		if !ok {
			recordViolation("unauthorized_asset_reference", assetID, fmt.Sprintf("asset %q is not in server-authoritative AssetManifest", assetID))
			return spec.MotionAssetManifestEntry{}, false
		}
		if entry.UsageClass == "reference_only" || !entry.AuthorizedForProduction {
			recordViolation("reference_only_production_violation", assetID, fmt.Sprintf("asset %q (usageClass=%q) is not authorized for production HTML binding", assetID, entry.UsageClass))
			return spec.MotionAssetManifestEntry{}, false
		}
		return entry, true
	}

	var walk func(n *html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			tag := strings.ToLower(n.Data)
			isImgEl := tag == "img" || tag == "image"

			var attrAssetID, attrObjID, imgSrc string
			for _, attr := range n.Attr {
				key := strings.ToLower(strings.TrimSpace(attr.Key))
				val := strings.TrimSpace(attr.Val)
				if val == "" {
					continue
				}
				switch key {
				case "data-cv-asset-id":
					attrAssetID = val
				case "data-cv-obj":
					attrObjID = val
				case "src":
					if tag == "img" {
						imgSrc = val
					}
				case "href", "xlink:href":
					if tag == "image" && imgSrc == "" {
						imgSrc = val
					}
				}
			}

			if !isImgEl && attrAssetID != "" {
				// P0-31: Distinguish raster assets (MUST bind via <img> or SVG <image>, preserving P1-1)
				// from authorized 3D GLB assemblies (model/gltf-binary), which legitimately attach
				// data-cv-asset-id to declarative Three.js part anchors (<span|div data-cv-obj="...">) or <canvas>.
				// Forged, unauthorized, or reference_only IDs remain strictly fail-closed.
				if entry, ok := checkAuthorizedEntry(attrAssetID); ok {
					isGLB := strings.EqualFold(strings.TrimSpace(entry.MimeType), "model/gltf-binary")
					isValid3DAnchor := (tag == "canvas") || ((tag == "span" || tag == "div") && attrObjID != "")
					if !isGLB || !isValid3DAnchor {
						recordViolation("non_image_asset_binding", attrAssetID, fmt.Sprintf("element <%s> carries data-cv-asset-id=%q but is not an <img> or SVG <image>", tag, attrAssetID))
					}
				}
			}

			if isImgEl {
				urlAssetID := ""
				if imgSrc != "" {
					lower := strings.ToLower(imgSrc)
					if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
						recordViolation("external_image_url_forbidden", attrAssetID, fmt.Sprintf("external image URL %q is forbidden in isolated motion HTML", imgSrc))
					} else if strings.HasPrefix(lower, "data:image/") && len(refOnlyBySHA) > 0 {
						// P1-16: Intercept direct base64 inline copy of known reference_only styleframe bytes by SHA-256.
						if commaIdx := strings.Index(imgSrc, ";base64,"); commaIdx >= 0 {
							b64Payload := strings.TrimSpace(imgSrc[commaIdx+len(";base64,"):])
							if decoded, decErr := base64.StdEncoding.DecodeString(b64Payload); decErr == nil && len(decoded) > 0 {
								sum := sha256.Sum256(decoded)
								hexSum := strings.ToLower(hex.EncodeToString(sum[:]))
								if refID, matched := refOnlyBySHA[hexSum]; matched {
									recordViolation("reference_only_inline_copy_violation", refID, fmt.Sprintf("inline data URI matches reference_only asset %q (sha256=%s) and is forbidden in production HTML", refID, hexSum[:16]))
								}
							}
						}
					} else if m := localAssetURLRe.FindStringSubmatch(imgSrc); len(m) == 2 {
						urlAssetID = m[1]
					}
				}

				// P1-2: Verify consistency between data-cv-asset-id, src URL, and objectId.
				if attrAssetID != "" && urlAssetID != "" && attrAssetID != urlAssetID {
					recordViolation("asset_id_url_mismatch", attrAssetID, fmt.Sprintf("data-cv-asset-id=%q does not match image URL asset %q", attrAssetID, urlAssetID))
				}

				resolvedID := urlAssetID
				if resolvedID == "" {
					resolvedID = attrAssetID
				}
				if resolvedID != "" {
					if entry, ok := checkAuthorizedEntry(resolvedID); ok {
						if strings.EqualFold(strings.TrimSpace(entry.MimeType), "model/gltf-binary") {
							recordViolation("non_image_asset_binding", resolvedID, fmt.Sprintf("3D GLB asset %q (model/gltf-binary) cannot be bound via <%s>", resolvedID, tag))
						} else if urlAssetID == "" {
							recordViolation("asset_id_url_mismatch", resolvedID, fmt.Sprintf("image element with data-cv-asset-id=%q is missing matching local asset src/href", resolvedID))
						} else if entry.ObjectID != "" && attrObjID != "" && attrObjID != entry.ObjectID {
							recordViolation("object_id_mismatch", resolvedID, fmt.Sprintf("image element data-cv-obj=%q does not match manifest objectId=%q", attrObjID, entry.ObjectID))
						} else if !boundSeen[resolvedID] {
							boundSeen[resolvedID] = true
							rep.BoundProductionAssetIDs = append(rep.BoundProductionAssetIDs, resolvedID)
						}
					}
				}
			}
		}
		if n.Type == html.ElementNode && strings.EqualFold(n.Data, "script") {
			// P0-27: Audit local /api/v1/assets/<id>/content references inside <script> (e.g., loadGLBFromDataUrl).
			var scriptText strings.Builder
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == html.TextNode {
					scriptText.WriteString(c.Data)
				}
			}
			for _, m := range scriptLocalAssetURLRe.FindAllStringSubmatch(scriptText.String(), -1) {
				if len(m) < 2 {
					continue
				}
				aid := m[1]
				if entry, ok := checkAuthorizedEntry(aid); ok {
					if !strings.EqualFold(strings.TrimSpace(entry.MimeType), "model/gltf-binary") {
						recordViolation("non_glb_script_asset_reference", aid, fmt.Sprintf("script references non-GLB asset %q (mime=%q); bind raster images via <img> or SVG <image>", aid, entry.MimeType))
					} else if !boundSeen[aid] {
						boundSeen[aid] = true
						rep.BoundProductionAssetIDs = append(rep.BoundProductionAssetIDs, aid)
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)

	if rep.Passed && len(rep.BoundProductionAssetIDs) > 0 {
		rep.EvidenceStage = "static_bound_pending_runtime"
	}
	return rep
}
