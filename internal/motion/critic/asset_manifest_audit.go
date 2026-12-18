package critic

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/apizeno/Canvloom/internal/motion/spec"
	"golang.org/x/net/html"
)

// AssetManifestViolation records a deterministic security or authorization breach
// between generated HTML and the server-authoritative AssetManifest.
type AssetManifestViolation struct {
	Code    string `json:"code"` // unauthorized_asset_reference | reference_only_production_violation | external_image_url_forbidden | unsupported_asset_mime
	AssetID string `json:"assetId,omitempty"`
	Detail  string `json:"detail"`
}

// AssetManifestAuditReport summarizes deterministic verification of HTML image/asset references
// against the server-authoritative AssetManifest (Q7 M2).
type AssetManifestAuditReport struct {
	Passed                  bool                     `json:"passed"`
	AuthorizedCount         int                      `json:"authorizedCount"`
	BoundProductionAssetIDs []string                 `json:"boundProductionAssetIds,omitempty"`
	Violations              []AssetManifestViolation `json:"violations,omitempty"`
}

var localAssetURLRe = regexp.MustCompile(`^/api/v1/assets/([a-zA-Z0-9_-]+)/content(?:\?.*)?$`)

// AuditHTMLAssetManifest parses HTML and validates every <img>, SVG <image>, and [data-cv-asset-id]
// against the server-authoritative AssetManifest:
//   - blocks any asset ID not explicitly present in the authoritative manifest
//   - blocks any reference_only or non-production-authorized asset from entering production HTML
//   - blocks external http(s):// image URLs (strict CSP & zero untrusted network fetch)
func AuditHTMLAssetManifest(htmlSrc string, manifest []spec.MotionAssetManifestEntry) *AssetManifestAuditReport {
	rep := &AssetManifestAuditReport{Passed: true}

	byID := make(map[string]spec.MotionAssetManifestEntry, len(manifest))
	for _, entry := range manifest {
		id := strings.TrimSpace(entry.AssetID)
		if id == "" {
			continue
		}
		byID[id] = entry
		if entry.AuthorizedForProduction && entry.UsageClass == "production_asset" {
			rep.AuthorizedCount++
		}
	}

	if strings.TrimSpace(htmlSrc) == "" {
		return rep
	}

	doc, err := html.Parse(strings.NewReader(htmlSrc))
	if err != nil {
		rep.Passed = false
		rep.Violations = append(rep.Violations, AssetManifestViolation{
			Code:   "html_parse_failed",
			Detail: err.Error(),
		})
		return rep
	}

	boundSeen := make(map[string]bool)
	recordViolation := func(code, assetID, detail string) {
		rep.Passed = false
		rep.Violations = append(rep.Violations, AssetManifestViolation{
			Code:    code,
			AssetID: assetID,
			Detail:  detail,
		})
	}

	checkAssetID := func(assetID string) {
		entry, ok := byID[assetID]
		if !ok {
			recordViolation("unauthorized_asset_reference", assetID, fmt.Sprintf("asset %q is not in server-authoritative AssetManifest", assetID))
			return
		}
		if entry.UsageClass == "reference_only" || !entry.AuthorizedForProduction {
			recordViolation("reference_only_production_violation", assetID, fmt.Sprintf("asset %q (usageClass=%q) is not authorized for production HTML binding", assetID, entry.UsageClass))
			return
		}
		if !boundSeen[assetID] {
			boundSeen[assetID] = true
			rep.BoundProductionAssetIDs = append(rep.BoundProductionAssetIDs, assetID)
		}
	}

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
				if key == "data-cv-asset-id" {
					checkAssetID(val)
					continue
				}
				if (tag == "img" && key == "src") || (tag == "image" && (key == "href" || key == "xlink:href")) {
					lower := strings.ToLower(val)
					if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
						recordViolation("external_image_url_forbidden", "", fmt.Sprintf("external image URL %q is forbidden in isolated motion HTML", val))
						continue
					}
					if m := localAssetURLRe.FindStringSubmatch(val); len(m) == 2 {
						checkAssetID(m[1])
					}
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)

	return rep
}
