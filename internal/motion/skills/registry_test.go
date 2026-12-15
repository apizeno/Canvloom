package skills

import (
	"slices"
	"testing"
)

func TestBuiltinRegistry_LoadsCoreAndDomainSkills(t *testing.T) {
	reg := NewBuiltinRegistry()
	all := reg.List()
	if len(all) != 7 {
		t.Fatalf("expected 7 builtin skills (4 core + 3 domain), got %d", len(all))
	}
	legacy := reg.ListLegacyBaseline()
	if len(legacy) != 4 {
		t.Fatalf("expected 4 legacy baseline core skills, got %d", len(legacy))
	}
	// SelectForStage remains backward-compatible with Q2 core stage skills
	planSkills := reg.SelectForStage("planning")
	if len(planSkills) != 2 {
		t.Fatalf("expected 2 planning core skills, got %d", len(planSkills))
	}
	implSkills := reg.SelectForStage("implementing")
	if len(implSkills) != 2 {
		t.Fatalf("expected 2 implementing core skills, got %d", len(implSkills))
	}
	ctx, ids := RenderContext(implSkills)
	if len(ids) != 2 || ctx == "" {
		t.Fatalf("expected non-empty rendered skill context and 2 IDs, got %v", ids)
	}
}

func TestSelectForTask_DifferentiatesTasksAndRespectsBudgetAndAblation(t *testing.T) {
	reg := NewBuiltinRegistry()

	// 1. Industrial hardware breakdown selects industrial-breakdown domain skill
	hw := reg.SelectForTask(TaskContext{
		Stage:               "planning",
		Intent:              "用3D分层爆炸动画讲清智能相机光学镜头与芯片结构",
		WorkType:            "3d-product-explainer",
		RecipeID:            "recipe-3d-product-explainer",
		RecipeSkills:        []string{"industrial-breakdown"},
		AvailableTools:      []string{"gsap-svg", "gsap-html", "gsap-canvas"},
		ContextBudgetTokens: 2000,
	})
	if !slices.Contains(hw.SelectedIDs, "industrial-breakdown") {
		t.Fatalf("expected industrial-breakdown for hardware task, got %v", hw.SelectedIDs)
	}
	if slices.Contains(hw.SelectedIDs, "brand-typography") {
		t.Fatalf("anti_trigger should prevent brand-typography on hardware cutaway, got %v", hw.SelectedIDs)
	}

	// 2. Historical map explainer selects editorial-explainer
	hist := reg.SelectForTask(TaskContext{
		Stage:               "planning",
		Intent:              "历史丝绸之路地图航线科普讲解",
		WorkType:            "knowledge-explainer",
		RecipeID:            "recipe-knowledge-explainer",
		RecipeSkills:        []string{"editorial-explainer"},
		AvailableTools:      []string{"gsap-svg", "gsap-html", "gsap-canvas"},
		ContextBudgetTokens: 2000,
	})
	if !slices.Contains(hist.SelectedIDs, "editorial-explainer") {
		t.Fatalf("expected editorial-explainer for historical map task, got %v", hist.SelectedIDs)
	}

	// 3. Generic unrelated task selects ONLY core stage skills (no domain noise)
	generic := reg.SelectForTask(TaskContext{
		Stage:               "planning",
		Intent:              "做一个简单的渐变背景和居中问候语",
		WorkType:            "general",
		AvailableTools:      []string{"gsap-svg", "gsap-html", "gsap-canvas"},
		ContextBudgetTokens: 2000,
	})
	if len(generic.SelectedIDs) != 2 {
		t.Fatalf("unrelated generic task should not pull optional domain skills, got %v", generic.SelectedIDs)
	}

	// 4. Tiny budget preserves mandatory required skills and flags BudgetOverflow instead of silently dropping them
	tiny := reg.SelectForTask(TaskContext{
		Stage:               "implementing",
		Intent:              "3D hardware cutaway",
		WorkType:            "3d-product-explainer",
		RecipeID:            "recipe-3d-product-explainer",
		RecipeSkills:        []string{"industrial-breakdown"},
		AvailableTools:      []string{"gsap-svg", "gsap-html", "gsap-canvas"},
		ContextBudgetTokens: 50,
	})
	if !slices.Contains(tiny.SelectedIDs, "motion-engineering") {
		t.Fatalf("mandatory motion-engineering skill must never be dropped under tight budget, got %v", tiny.SelectedIDs)
	}
	if !tiny.BudgetOverflow {
		t.Fatalf("expected BudgetOverflow=true when mandatory skills exceed 50-token cap")
	}

	// 5. DisableTaskRouting ablation switch reverts strictly to Q2 2-skill stage selection
	ablation := reg.SelectForTask(TaskContext{
		Stage:               "planning",
		Intent:              "用3D分层爆炸动画讲清智能相机光学镜头与芯片结构",
		WorkType:            "3d-product-explainer",
		RecipeID:            "recipe-3d-product-explainer",
		RecipeSkills:        []string{"industrial-breakdown"},
		ContextBudgetTokens: 2000,
		DisableTaskRouting:  true,
	})
	if slices.Contains(ablation.SelectedIDs, "industrial-breakdown") || len(ablation.SelectedIDs) != 2 {
		t.Fatalf("DisableTaskRouting=true must exclude Q3 domain skills, got %v", ablation.SelectedIDs)
	}
}
