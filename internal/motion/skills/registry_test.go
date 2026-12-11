package skills

import "testing"

func TestBuiltinRegistry_LoadsCoreSkillsByStage(t *testing.T) {
	reg := NewBuiltinRegistry()
	all := reg.List()
	if len(all) != 4 {
		t.Fatalf("expected 4 builtin skills, got %d", len(all))
	}
	planSkills := reg.SelectForStage("planning")
	if len(planSkills) != 2 {
		t.Fatalf("expected 2 planning skills, got %d", len(planSkills))
	}
	implSkills := reg.SelectForStage("implementing")
	if len(implSkills) != 2 {
		t.Fatalf("expected 2 implementing skills, got %d", len(implSkills))
	}
	ctx, ids := RenderContext(implSkills)
	if len(ids) != 2 || ctx == "" {
		t.Fatalf("expected non-empty rendered skill context and 2 IDs, got %v", ids)
	}
}
