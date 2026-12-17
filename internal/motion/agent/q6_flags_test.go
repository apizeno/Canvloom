package agent

import (
	"strings"
	"testing"
)

func TestQ6FlagsPrecedenceAndDependencyMatrix(t *testing.T) {
	// 1. Default all off (Static Compatibility).
	def := ResolveQ6Flags(Q6RequestedFlags{}, 0)
	if def.NarrativeDirector || def.MotionSpecV2 || def.LocalPatchEdit || def.QualityLoopV2 || def.ObjectLevelCheckAvailable {
		t.Fatalf("expected all Q6 flags default false, got %+v", def)
	}

	// 2. NarrativeDirector independent of MotionSpecV2.
	ndOnly := ResolveQ6Flags(Q6RequestedFlags{EnableNarrativeDirector: true}, 0)
	if !ndOnly.NarrativeDirector || ndOnly.MotionSpecV2 {
		t.Fatalf("expected NarrativeDirector independent of SpecV2, got %+v", ndOnly)
	}

	// 3. MotionSpecV2 independent of NarrativeDirector.
	specOnly := ResolveQ6Flags(Q6RequestedFlags{EnableMotionSpecV2: true}, 3)
	if specOnly.NarrativeDirector || !specOnly.MotionSpecV2 || !specOnly.ObjectLevelCheckAvailable {
		t.Fatalf("expected SpecV2 independent and object checks available with bindings, got %+v", specOnly)
	}

	// 4. LocalPatchEdit requested without SpecV2 must degrade to false with explicit reason.
	patchNoSpec := ResolveQ6Flags(Q6RequestedFlags{EnableLocalPatchEdit: true}, 0)
	if patchNoSpec.LocalPatchEdit {
		t.Fatalf("localPatchEdit must not be true without SpecV2")
	}
	if !strings.Contains(strings.Join(patchNoSpec.DegradedReasons, " "), "requires motionSpecV2") {
		t.Fatalf("expected missing SpecV2 degradation reason, got %v", patchNoSpec.DegradedReasons)
	}

	// 5. LocalPatchEdit requested with SpecV2 but zero verified bindings must degrade to false.
	patchNoBind := ResolveQ6Flags(Q6RequestedFlags{EnableMotionSpecV2: true, EnableLocalPatchEdit: true}, 0)
	if patchNoBind.LocalPatchEdit {
		t.Fatalf("localPatchEdit must not be true with zero verified bindings")
	}
	if !strings.Contains(strings.Join(patchNoBind.DegradedReasons, " "), "zero deterministically verified") {
		t.Fatalf("expected zero bindings degradation reason, got %v", patchNoBind.DegradedReasons)
	}

	// 6. QualityLoopV2 without SpecV2 keeps sampling/critique optimization eligible, but object checks false.
	qlNoSpec := ResolveQ6Flags(Q6RequestedFlags{EnableQualityLoopV2: true}, 0)
	if !qlNoSpec.QualityLoopV2 || qlNoSpec.ObjectLevelCheckAvailable {
		t.Fatalf("expected QualityLoopV2=true with ObjectLevelCheckAvailable=false, got %+v", qlNoSpec)
	}

	// 7. Strict 4-level precedence: global disable env > request disable > explicit opt-in > default false.
	t.Setenv("CANVLOOM_MOTION_ENABLE_NARRATIVE_DIRECTOR", "1")
	if !ResolveNarrativeDirectorEnabled(false, false) {
		t.Fatalf("expected env opt-in to enable NarrativeDirector")
	}
	if ResolveNarrativeDirectorEnabled(true, true) {
		t.Fatalf("expected request disable to override request & env enable")
	}
	t.Setenv("CANVLOOM_MOTION_DISABLE_NARRATIVE_DIRECTOR", "1")
	if ResolveNarrativeDirectorEnabled(true, false) {
		t.Fatalf("expected global disable env to override request enable")
	}
}
