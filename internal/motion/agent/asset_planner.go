package agent

import "strings"

// AssetCategory classifies each planned asset requirement before implementation (Q4-14).
type AssetCategory string

const (
	AssetProceduralSupported AssetCategory = "procedural_supported"
	AssetUserProvided        AssetCategory = "user_provided"
	AssetMissingExternal     AssetCategory = "missing_external"
	AssetUnsupportedCap      AssetCategory = "unsupported_capability"
)

// PlannedAsset describes one material/visual asset need with explicit feasibility
// and degradation strategy. Q4 only plans assets; it never calls Q7 generators or
// external asset services, and never fabricates user-provided assets.
type PlannedAsset struct {
	ID                string        `json:"id"`
	Name              string        `json:"name"`
	Category          AssetCategory `json:"category"`
	Role              string        `json:"role"` // hero_subject | diagram | brand_logo | background_texture | icon | audio_track
	SceneIDs          []string      `json:"sceneIds,omitempty"`
	Necessity         string        `json:"necessity"` // required | optional
	RecommendedEngine string        `json:"recommendedEngine,omitempty"`
	UserAssetRef      string        `json:"userAssetRef,omitempty"`
	Feasibility       string        `json:"feasibility"` // supported | degraded | unavailable
	FallbackStrategy  string        `json:"fallbackStrategy"`
}

// AssetPlan is the lightweight Q4-14 asset planning contract aligned with future Q7 bindings.
type AssetPlan struct {
	SchemaVersion    string         `json:"schemaVersion"` // "1.0"
	HasUserAssets    bool           `json:"hasUserAssets"`
	HasUnmetNeeds    bool           `json:"hasUnmetNeeds"`
	PureTextViable   bool           `json:"pureTextViable"`
	Items            []PlannedAsset `json:"items"`
	DegradationNotes []string       `json:"degradationNotes,omitempty"`
}

// NormalizeAndVerify deterministically audits an AssetPlan against real user inputs
// and local runtime capabilities. Never trusts LLM claims of user_provided assets
// when no asset was actually supplied, and always records capability gaps honestly.
func (p *AssetPlan) NormalizeAndVerify(in GenerateInput, analysis TaskAnalysis) {
	if p == nil {
		return
	}
	if strings.TrimSpace(p.SchemaVersion) == "" {
		p.SchemaVersion = "1.0"
	}

	logoURL := strings.TrimSpace(in.LogoURL)
	p.HasUserAssets = logoURL != ""
	p.HasUnmetNeeds = false
	p.PureTextViable = true

	hasLogoItem := false
	cleaned := make([]PlannedAsset, 0, len(p.Items)+2)
	for i, item := range p.Items {
		item.ID = strings.TrimSpace(item.ID)
		if item.ID == "" {
			item.ID = "asset-" + itoa(i+1)
		}
		item.Name = strings.TrimSpace(item.Name)
		if item.Name == "" {
			item.Name = item.ID
		}
		item.Role = strings.TrimSpace(item.Role)
		if item.Role == "" {
			item.Role = "hero_subject"
		}
		if item.Necessity != "optional" {
			item.Necessity = "required"
		}

		// Normalize category and enforce anti-fabrication guards.
		switch item.Category {
		case AssetProceduralSupported:
			if item.Feasibility == "" {
				item.Feasibility = "supported"
			}
			if item.RecommendedEngine == "" {
				item.RecommendedEngine = "gsap-svg"
			}
			if item.FallbackStrategy == "" {
				item.FallbackStrategy = "simplify procedural SVG/Canvas geometry while preserving key silhouette"
			}
		case AssetUserProvided:
			if logoURL == "" {
				// Model claimed a user-provided asset when none exists: downgrade honestly.
				item.Category = AssetMissingExternal
				item.UserAssetRef = ""
				item.Feasibility = "degraded"
				if strings.TrimSpace(item.FallbackStrategy) == "" {
					item.FallbackStrategy = "render clean procedural geometric emblem/typography placeholder without external image fetch"
				}
				p.HasUnmetNeeds = true
				p.DegradationNotes = appendUnique(p.DegradationNotes, "no user asset supplied for "+item.Name+"; using procedural fallback")
			} else {
				item.UserAssetRef = logoURL
				item.Feasibility = "supported"
				hasLogoItem = true
				if item.FallbackStrategy == "" {
					item.FallbackStrategy = "embed user-provided asset with object-fit:contain inside safe margin"
				}
			}
		case AssetMissingExternal:
			item.UserAssetRef = ""
			if item.Feasibility == "" || item.Feasibility == "supported" {
				item.Feasibility = "degraded"
			}
			if item.FallbackStrategy == "" {
				item.FallbackStrategy = "replace missing external media with clean procedural vector illustration"
			}
			p.HasUnmetNeeds = true
		case AssetUnsupportedCap:
			item.UserAssetRef = ""
			item.Feasibility = "unavailable"
			if item.FallbackStrategy == "" {
				item.FallbackStrategy = "approximate with layered 2.5D SVG/Canvas within supported local runtime"
			}
			p.HasUnmetNeeds = true
			p.DegradationNotes = appendUnique(p.DegradationNotes, item.Name+" requires unsupported capability; using documented 2D/2.5D fallback")
		default:
			item.Category = AssetProceduralSupported
			item.Feasibility = "supported"
			if item.RecommendedEngine == "" {
				item.RecommendedEngine = "gsap-svg"
			}
			if item.FallbackStrategy == "" {
				item.FallbackStrategy = "procedural SVG/HTML rendering"
			}
		}

		cleaned = append(cleaned, item)
	}

	if logoURL != "" && !hasLogoItem {
		cleaned = append(cleaned, PlannedAsset{
			ID:                "asset-user-logo",
			Name:              "User Brand Logo",
			Category:          AssetUserProvided,
			Role:              "brand_logo",
			Necessity:         "required",
			RecommendedEngine: "gsap-html",
			UserAssetRef:      logoURL,
			Feasibility:       "supported",
			FallbackStrategy:  "render via <img src> with object-fit:contain inside safe margin",
		})
	}

	// Ensure deterministic capability gaps from TaskAnalysis are surfaced honestly.
	for _, gap := range analysis.CapabilityGaps {
		if gap == "webgl-3d-engine-unavailable" {
			found := false
			for _, it := range cleaned {
				if it.Category == AssetUnsupportedCap && strings.Contains(strings.ToLower(it.Name+it.FallbackStrategy), "3d") {
					found = true
					break
				}
			}
			if !found {
				cleaned = append(cleaned, PlannedAsset{
					ID:               "asset-gap-webgl-3d",
					Name:             "Real-time WebGL/3D Mesh",
					Category:         AssetUnsupportedCap,
					Role:             "hero_subject",
					Necessity:        "optional",
					Feasibility:      "unavailable",
					FallbackStrategy: "use coordinated isometric 2.5D SVG cutaway with layered depth & shadows",
				})
				p.HasUnmetNeeds = true
				p.DegradationNotes = appendUnique(p.DegradationNotes, "WebGL 3D engine unavailable; using 2.5D isometric SVG fallback")
			}
		}
		if gap == "real-time-audio-analysis-unavailable" {
			p.HasUnmetNeeds = true
			p.DegradationNotes = appendUnique(p.DegradationNotes, "real-time audio FFT unavailable; using deterministic rhythmic procedural choreography")
		}
	}

	if len(cleaned) == 0 {
		cleaned = append(cleaned, PlannedAsset{
			ID:                "asset-hero-procedural",
			Name:              "Primary Procedural Visual Subject",
			Category:          AssetProceduralSupported,
			Role:              "hero_subject",
			Necessity:         "required",
			RecommendedEngine: recommendedSingleEngine(analysis.RecommendedEngine),
			Feasibility:       "supported",
			FallbackStrategy:  "self-contained SVG/HTML/Canvas vector geometry",
		})
	}

	p.Items = cleaned
}

func recommendedSingleEngine(eng string) string {
	switch strings.ToLower(strings.TrimSpace(eng)) {
	case "gsap-html", "gsap-canvas", "gsap-svg":
		return strings.ToLower(strings.TrimSpace(eng))
	default:
		return "gsap-svg"
	}
}
