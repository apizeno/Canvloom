package agent

// Q6RequestedFlags captures raw per-request Q6 experimental switches.
// All four switches default to false (Static Compatibility).
type Q6RequestedFlags struct {
	EnableNarrativeDirector  bool `json:"enableNarrativeDirector,omitempty"`
	DisableNarrativeDirector bool `json:"disableNarrativeDirector,omitempty"`
	EnableMotionSpecV2       bool `json:"enableMotionSpecV2,omitempty"`
	DisableMotionSpecV2      bool `json:"disableMotionSpecV2,omitempty"`
	EnableLocalPatchEdit     bool `json:"enableLocalPatchEdit,omitempty"`
	DisableLocalPatchEdit    bool `json:"disableLocalPatchEdit,omitempty"`
	EnableQualityLoopV2      bool `json:"enableQualityLoopV2,omitempty"`
	DisableQualityLoopV2     bool `json:"disableQualityLoopV2,omitempty"`
}

// Q6EffectiveFlags records the resolved effective Q6 capabilities after applying
// strict 4-level precedence (global disable > request disable > explicit opt-in > default false)
// AND enforcing cross-flag dependency rules with honest degradation reasons.
type Q6EffectiveFlags struct {
	Requested                 map[string]bool `json:"requested"`
	NarrativeDirector         bool            `json:"narrativeDirector"`
	MotionSpecV2              bool            `json:"motionSpecV2"`
	LocalPatchEdit            bool            `json:"localPatchEdit"`
	QualityLoopV2             bool            `json:"qualityLoopV2"`
	ObjectLevelCheckAvailable bool            `json:"objectLevelCheckAvailable"`
	DegradedReasons           []string        `json:"degradedReasons,omitempty"`
}

// ResolveNarrativeDirectorEnabled enforces 4-level precedence (default false).
func ResolveNarrativeDirectorEnabled(enableParam, disableParam bool) bool {
	if isTruthyEnv("CANVLOOM_MOTION_DISABLE_NARRATIVE_DIRECTOR") {
		return false
	}
	if disableParam {
		return false
	}
	if enableParam || isTruthyEnv("CANVLOOM_MOTION_ENABLE_NARRATIVE_DIRECTOR") {
		return true
	}
	return false
}

// ResolveMotionSpecV2Enabled enforces 4-level precedence (default false).
func ResolveMotionSpecV2Enabled(enableParam, disableParam bool) bool {
	if isTruthyEnv("CANVLOOM_MOTION_DISABLE_SPEC_V2") {
		return false
	}
	if disableParam {
		return false
	}
	if enableParam || isTruthyEnv("CANVLOOM_MOTION_ENABLE_SPEC_V2") {
		return true
	}
	return false
}

// ResolveLocalPatchEditEnabled enforces 4-level precedence (default false).
func ResolveLocalPatchEditEnabled(enableParam, disableParam bool) bool {
	if isTruthyEnv("CANVLOOM_MOTION_DISABLE_LOCAL_PATCH") {
		return false
	}
	if disableParam {
		return false
	}
	if enableParam || isTruthyEnv("CANVLOOM_MOTION_ENABLE_LOCAL_PATCH") {
		return true
	}
	return false
}

// ResolveQualityLoopV2Enabled enforces 4-level precedence (default false).
func ResolveQualityLoopV2Enabled(enableParam, disableParam bool) bool {
	if isTruthyEnv("CANVLOOM_MOTION_DISABLE_QUALITY_LOOP_V2") {
		return false
	}
	if disableParam {
		return false
	}
	if enableParam || isTruthyEnv("CANVLOOM_MOTION_ENABLE_QUALITY_LOOP_V2") {
		return true
	}
	return false
}

// ResolveQ6Flags computes both requested and effective Q6 flags plus explicit
// dependency degradation notes.
//   - NarrativeDirector and MotionSpecV2 operate independently.
//   - LocalPatchEdit requires MotionSpecV2 AND verified bindings (and M4 patch engine);
//     when dependencies are unmet it degrades to false rather than pretending to be available.
//   - QualityLoopV2 without MotionSpecV2 may still run applicable sampling/critique optimizations
//     (when M5 lands), but ObjectLevelCheckAvailable is explicitly false.
func ResolveQ6Flags(req Q6RequestedFlags, verifiedBindingCount int) Q6EffectiveFlags {
	reqND := ResolveNarrativeDirectorEnabled(req.EnableNarrativeDirector, req.DisableNarrativeDirector)
	reqSpec2 := ResolveMotionSpecV2Enabled(req.EnableMotionSpecV2, req.DisableMotionSpecV2)
	reqPatch := ResolveLocalPatchEditEnabled(req.EnableLocalPatchEdit, req.DisableLocalPatchEdit)
	reqQL2 := ResolveQualityLoopV2Enabled(req.EnableQualityLoopV2, req.DisableQualityLoopV2)

	eff := Q6EffectiveFlags{
		Requested: map[string]bool{
			"narrativeDirector": reqND,
			"motionSpecV2":      reqSpec2,
			"localPatchEdit":    reqPatch,
			"qualityLoopV2":     reqQL2,
		},
		NarrativeDirector:         reqND,
		MotionSpecV2:              reqSpec2,
		LocalPatchEdit:            false,
		QualityLoopV2:             reqQL2,
		ObjectLevelCheckAvailable: reqSpec2 && verifiedBindingCount > 0,
	}

	if reqPatch {
		switch {
		case !reqSpec2:
			eff.DegradedReasons = append(eff.DegradedReasons, "localPatchEdit disabled: requires motionSpecV2 and verified object bindings")
		case verifiedBindingCount <= 0:
			eff.DegradedReasons = append(eff.DegradedReasons, "localPatchEdit disabled: zero deterministically verified object bindings available")
		default:
			// M4 patch engine is not authorized in M1-M3; remain honest rather than faking availability.
			eff.DegradedReasons = append(eff.DegradedReasons, "localPatchEdit deferred: M4 patch engine not enabled in M1-M3 milestone")
		}
	}

	if reqQL2 && !reqSpec2 {
		eff.DegradedReasons = append(eff.DegradedReasons, "qualityLoopV2 degraded: motionSpecV2 disabled, object-level checks unavailable (only sampling/critique optimizations apply)")
	} else if reqQL2 && reqSpec2 && verifiedBindingCount <= 0 {
		eff.DegradedReasons = append(eff.DegradedReasons, "qualityLoopV2 note: no verified object bindings yet; object-level checks deferred until binding audit")
	}

	return eff
}
