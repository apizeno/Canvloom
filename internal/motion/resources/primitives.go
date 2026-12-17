package resources

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

//go:embed primitives_contract.json
var primitivesContractRaw []byte

// PrimitiveContractDoc is the single source of truth for all CanvloomPrimitives.
type PrimitiveContractDoc struct {
	SchemaVersion     string          `json:"schemaVersion"`
	PrimitivesVersion string          `json:"primitivesVersion"`
	Primitives        []PrimitiveInfo `json:"primitives"`
}

// PrimitiveInfo documents a deterministic GSAP 3 primitive exposed on window.CanvloomPrimitives.
type PrimitiveInfo struct {
	ID             string   `json:"id"`
	Version        string   `json:"version"`
	Tier           string   `json:"tier,omitempty"` // base | q5_pro
	Category       string   `json:"category"`       // typography | graphics | camera | transition | data | fx | rhythm | layout
	Description    string   `json:"description"`
	Engine         string   `json:"engine"`
	Signature      string   `json:"signature"`
	DefaultParams  string   `json:"defaultParams"`
	MinimalExample string   `json:"minimalExample,omitempty"`
	Fallback       string   `json:"fallback,omitempty"`
	Constraints    []string `json:"constraints"`
	Tags           []string `json:"tags"`
	TestStatus     string   `json:"testStatus"`
}

// IsQ5Pro returns true for experimental Q5 primitives gated by enableQ5Primitives.
func (p PrimitiveInfo) IsQ5Pro() bool {
	return p.Tier == "q5_pro"
}

// PrimitivesContractVersion returns the canonical CanvloomPrimitives version string.
func PrimitivesContractVersion() string {
	var doc PrimitiveContractDoc
	if err := json.Unmarshal(primitivesContractRaw, &doc); err != nil {
		return ""
	}
	return doc.PrimitivesVersion
}

func builtinPrimitives() []PrimitiveInfo {
	var doc PrimitiveContractDoc
	if err := json.Unmarshal(primitivesContractRaw, &doc); err != nil {
		panic(fmt.Sprintf("invalid embedded primitives_contract.json: %v", err))
	}
	return doc.Primitives
}
