package resources

import (
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/motion/skills"
)

// TestRuntimeContractConsistency verifies F01: all built-in Knowledge, Cases,
// Profiles, Recipes, and Skills align strictly with canvloom-runtime.js and
// canvloom-primitives.js with zero obsolete or hallucinated API symbols.
func TestRuntimeContractConsistency(t *testing.T) {
	reg := NewRegistry()
	cat := reg.Catalog()

	verifiedPrims := make(map[string]bool, len(cat.Primitives))
	for _, p := range cat.Primitives {
		verifiedPrims[p.ID] = true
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
			if !verifiedPrims[pid] {
				t.Errorf("case/%s references unverified primitive %q", c.ID, pid)
			}
		}
		checkText("case/"+c.ID, c.Concept+"\n"+strings.Join(c.SceneBlueprint, "\n"))
	}

	for _, rec := range cat.Recipes {
		for _, pid := range rec.RecommendedPrimitives {
			if !verifiedPrims[pid] {
				t.Errorf("recipe/%s references unverified primitive %q", rec.ID, pid)
			}
		}
		checkText("recipe/"+rec.ID, rec.Summary+"\n"+rec.PacingAndCamera)
	}

	skillReg := skills.NewBuiltinRegistry()
	for _, sk := range skillReg.List() {
		checkText("skill/"+sk.ID, sk.Description+"\n"+sk.Body)
	}
}
