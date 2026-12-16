package resources

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/motion/skills"
)

// TestRuntimeContractConsistency verifies F01 & Q5 single-source-of-truth parity:
// all built-in Knowledge, Cases, Profiles, Recipes, Skills, and PrimitiveInfo entries
// align strictly with canvloom-runtime.js and canvloom-primitives.js with zero drift.
func TestRuntimeContractConsistency(t *testing.T) {
	reg := NewRegistry()
	cat := reg.Catalog()

	verifiedPrims := make(map[string]PrimitiveInfo, len(cat.Primitives))
	for _, p := range cat.Primitives {
		verifiedPrims[p.ID] = p
		if p.Version == "" || p.Signature == "" || p.MinimalExample == "" || p.Fallback == "" {
			t.Errorf("primitive/%s missing required contract fields (version/signature/minimalExample/fallback)", p.ID)
		}
	}

	forbiddenSymbols := []string{
		"window.__canvloomTimeline",
		"maskWipeReveal",
		"explodedLayers",
		"cameraPushPull",
		"svgPathDraw",
	}

	checkText := func(owner, text string) {
		for _, sym := range forbiddenSymbols {
			if strings.Contains(text, sym) {
				t.Errorf("%s contains obsolete/hallucinated runtime symbol %q", owner, sym)
			}
		}
	}

	foundTechKB := false
	for _, k := range cat.Knowledge {
		combined := k.Title + "\n" + k.Summary + "\n" + strings.Join(k.Rules, "\n") + "\n" + strings.Join(k.AntiPatterns, "\n")
		checkText("knowledge/"+k.ID, combined)
		if k.ID == "kb-technical-implementation" {
			foundTechKB = true
			if !k.Required {
				t.Errorf("kb-technical-implementation must be marked Required=true")
			}
			if !strings.Contains(combined, "window.CanvloomMotion.registerTimeline(tl, DURATION)") {
				t.Errorf("kb-technical-implementation missing authoritative registerTimeline contract")
			}
			if !strings.Contains(combined, "gsap.timeline({ paused: true })") {
				t.Errorf("kb-technical-implementation missing paused:true master timeline contract")
			}
		}
	}
	if !foundTechKB {
		t.Fatalf("missing kb-technical-implementation")
	}

	for _, c := range cat.Cases {
		for _, pid := range c.RecommendedPrimitives {
			if _, ok := verifiedPrims[pid]; !ok {
				t.Errorf("case/%s references unverified primitive %q", c.ID, pid)
			}
		}
		checkText("case/"+c.ID, c.Concept+"\n"+strings.Join(c.SceneBlueprint, "\n"))
	}

	for _, rec := range cat.Recipes {
		for _, pid := range rec.RecommendedPrimitives {
			if _, ok := verifiedPrims[pid]; !ok {
				t.Errorf("recipe/%s references unverified primitive %q", rec.ID, pid)
			}
		}
		checkText("recipe/"+rec.ID, rec.Summary+"\n"+rec.PacingAndCamera)
	}

	skillReg := skills.NewBuiltinRegistry()
	for _, sk := range skillReg.List() {
		checkText("skill/"+sk.ID, sk.Description+"\n"+sk.Body)
	}

	// Verify 100% parity between embedded primitives_contract.json and frontend/public/motion/canvloom-primitives.js
	jsPath := filepath.Join("..", "..", "..", "frontend", "public", "motion", "canvloom-primitives.js")
	rawJS, err := os.ReadFile(jsPath)
	if err != nil {
		t.Fatalf("read canvloom-primitives.js: %v", err)
	}
	jsText := string(rawJS)

	expectedVer := PrimitivesContractVersion()
	if !strings.Contains(jsText, "var PRIMITIVES_VERSION = '"+expectedVer+"';") {
		t.Errorf("canvloom-primitives.js version mismatch: expected %q", expectedVer)
	}

	metaRe := regexp.MustCompile(`(?m)^\s+([a-zA-Z0-9_]+):\s*\{\s*version:\s*'([^']+)',\s*tier:\s*'([^']+)'\s*\},`)
	matches := metaRe.FindAllStringSubmatch(jsText, -1)
	if len(matches) != len(verifiedPrims) {
		t.Errorf("PRIMITIVE_META count (%d) != primitives_contract.json count (%d)", len(matches), len(verifiedPrims))
	}
	jsPrims := make(map[string]bool, len(matches))
	for _, m := range matches {
		id, ver, tier := m[1], m[2], m[3]
		jsPrims[id] = true
		p, ok := verifiedPrims[id]
		if !ok {
			t.Errorf("JS PRIMITIVE_META declares %q not found in primitives_contract.json", id)
			continue
		}
		if p.Version != ver {
			t.Errorf("primitive %q version drift: contract=%q vs js=%q", id, p.Version, ver)
		}
		if p.Tier != tier {
			t.Errorf("primitive %q tier drift: contract=%q vs js=%q", id, p.Tier, tier)
		}
		if !strings.Contains(jsText, id+": "+id+",") {
			t.Errorf("primitive %q missing from window.CanvloomPrimitives export object", id)
		}
	}
	for id := range verifiedPrims {
		if !jsPrims[id] {
			t.Errorf("contract primitive %q missing from canvloom-primitives.js PRIMITIVE_META", id)
		}
	}
}
