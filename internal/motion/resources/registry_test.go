package resources

import (
	"strings"
	"testing"
)

func TestCatalogCompleteness(t *testing.T) {
	reg := DefaultRegistry()
	cat := reg.Catalog()
	if len(cat.Knowledge) < 6 {
		t.Fatalf("expected >= 6 knowledge topics, got %d", len(cat.Knowledge))
	}
	if len(cat.Cases) < 12 {
		t.Fatalf("expected >= 12 reference cases, got %d", len(cat.Cases))
	}
	if len(cat.Profiles) != 8 {
		t.Fatalf("expected 8 style profiles, got %d", len(cat.Profiles))
	}
	if len(cat.Primitives) < 12 {
		t.Fatalf("expected >= 12 registered primitives, got %d", len(cat.Primitives))
	}
}

func TestResolveProfileByIDAndLabel(t *testing.T) {
	reg := DefaultRegistry()
	p := reg.ResolveProfile("3d-product-explainer")
	if p == nil || p.ID != "3d-product-explainer" {
		t.Fatalf("expected 3d-product-explainer profile, got %+v", p)
	}
	p2 := reg.ResolveProfile("Editorial Ink Explainer (墨印知识科普)")
	if p2 == nil || p2.ID != "ink-knowledge" {
		t.Fatalf("expected ink-knowledge profile from display label, got %+v", p2)
	}
	if reg.ResolveProfile("totally custom freeform") != nil {
		t.Fatalf("expected nil profile for unmatched custom prompt")
	}
}

func TestSelectForTaskAndContextRender(t *testing.T) {
	reg := DefaultRegistry()
	sel := reg.SelectForTask("用3D分层拆解展示智能相机镜头和芯片结构", "3d-product-explainer", "16:9")
	if sel.ProfileID() != "3d-product-explainer" {
		t.Fatalf("expected profile 3d-product-explainer, got %q", sel.ProfileID())
	}
	if len(sel.Knowledge) == 0 || len(sel.Cases) == 0 || len(sel.Primitives) == 0 {
		t.Fatalf("expected non-empty knowledge, cases, and primitives: %+v", sel)
	}
	foundExploded := false
	for _, p := range sel.Primitives {
		if p.ID == "explodeLayers" {
			foundExploded = true
			break
		}
	}
	if !foundExploded {
		t.Fatalf("expected explodeLayers primitive to be ranked for hardware prompt, got %v", sel.PrimitiveIDs())
	}
	planCtx := sel.RenderPlanningContext()
	if !strings.Contains(planCtx, "User Intent, Colors & Assets Always Override") {
		t.Fatalf("expected explicit user-intent override rule in planning context")
	}
	implCtx := sel.RenderImplementationContext()
	if !strings.Contains(implCtx, "window.CanvloomPrimitives") {
		t.Fatalf("expected primitives signature block in implementation context")
	}
}
