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

// Q6EffectiveFlags separates four distinct governance dimensions (M1-M3 review fix):
//   - Requested: raw user request intent
//   - Configured: post-precedence resolution (global disable > request disable > opt-in > default false)
//   - Available: actual runtime capability after dependency checks (e.g. bindings verified)
//   - ActiveInRun: features actually exercised in the current run
//
// Global force-disable env vars ALWAYS override historical/persisted run configs.
type Q6EffectiveFlags struct {
	Requested                 map[string]bool `json:"requested"`
	Configured                map[string]bool `json:"configured"`
	Available                 map[string]bool `json:"available"`
	ActiveInRun               map[string]bool `json:"activeInRun"`
	GlobalDisabled            map[string]bool `json:"globalDisabled,omitempty"`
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

// IsLocalPatchGloballyDisabled returns true when CANVLOOM_MOTION_DISABLE_LOCAL_PATCH is truthy.
// Global force-disable ALWAYS overrides historical/persisted run configs.
func IsLocalPatchGloballyDisabled() bool {
	return isTruthyEnv("CANVLOOM_MOTION_DISABLE_LOCAL_PATCH")
}

// IsQualityLoopV2GloballyDisabled returns true when CANVLOOM_MOTION_DISABLE_QUALITY_LOOP_V2 is truthy.
func IsQualityLoopV2GloballyDisabled() bool {
	return isTruthyEnv("CANVLOOM_MOTION_DISABLE_QUALITY_LOOP_V2")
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

// ResolveQ6Flags computes Requested, Configured, Available, and ActiveInRun Q6 flags
// plus explicit dependency degradation reasons.
//   - NarrativeDirector and MotionSpecV2 operate independently.
//   - LocalPatchEdit requires MotionSpecV2 AND verified editable bindings (> 0)
//     and is blocked if CANVLOOM_MOTION_DISABLE_LOCAL_PATCH=1 is active.
//   - QualityLoopV2 without MotionSpecV2 may run sampling/critique optimizations,
//     while ObjectLevelCheckAvailable stays false.
func ResolveQ6Flags(req Q6RequestedFlags, verifiedBindingCount int) Q6EffectiveFlags {
	globDisND := isTruthyEnv("CANVLOOM_MOTION_DISABLE_NARRATIVE_DIRECTOR")
	globDisSpec2 := isTruthyEnv("CANVLOOM_MOTION_DISABLE_SPEC_V2")
	globDisPatch := isTruthyEnv("CANVLOOM_MOTION_DISABLE_LOCAL_PATCH")
	globDisQL2 := isTruthyEnv("CANVLOOM_MOTION_DISABLE_QUALITY_LOOP_V2")

	cfgND := ResolveNarrativeDirectorEnabled(req.EnableNarrativeDirector, req.DisableNarrativeDirector)
	cfgSpec2 := ResolveMotionSpecV2Enabled(req.EnableMotionSpecV2, req.DisableMotionSpecV2)
	cfgPatch := ResolveLocalPatchEditEnabled(req.EnableLocalPatchEdit, req.DisableLocalPatchEdit)
	cfgQL2 := ResolveQualityLoopV2Enabled(req.EnableQualityLoopV2, req.DisableQualityLoopV2)

	availPatch := cfgPatch && cfgSpec2 && verifiedBindingCount > 0 && !globDisPatch
	availObjCheck := cfgSpec2 && verifiedBindingCount > 0

	eff := Q6EffectiveFlags{
		Requested: map[string]bool{
			"narrativeDirector": req.EnableNarrativeDirector && !req.DisableNarrativeDirector,
			"motionSpecV2":      req.EnableMotionSpecV2 && !req.DisableMotionSpecV2,
			"localPatchEdit":    req.EnableLocalPatchEdit && !req.DisableLocalPatchEdit,
			"qualityLoopV2":     req.EnableQualityLoopV2 && !req.DisableQualityLoopV2,
		},
		Configured: map[string]bool{
			"narrativeDirector": cfgND,
			"motionSpecV2":      cfgSpec2,
			"localPatchEdit":    cfgPatch,
			"qualityLoopV2":     cfgQL2,
		},
		Available: map[string]bool{
			"narrativeDirector": cfgND,
			"motionSpecV2":      cfgSpec2,
			"localPatchEdit":    availPatch,
			"qualityLoopV2":     cfgQL2,
		},
		ActiveInRun: map[string]bool{
			"narrativeDirector": cfgND,
			"motionSpecV2":      cfgSpec2,
			"localPatchEdit":    availPatch,
			"qualityLoopV2":     cfgQL2,
		},
		GlobalDisabled: map[string]bool{
			"narrativeDirector": globDisND,
			"motionSpecV2":      globDisSpec2,
			"localPatchEdit":    globDisPatch,
			"qualityLoopV2":     globDisQL2,
		},
		NarrativeDirector:         cfgND,
		MotionSpecV2:              cfgSpec2,
		LocalPatchEdit:            availPatch,
		QualityLoopV2:             cfgQL2,
		ObjectLevelCheckAvailable: availObjCheck,
	}

	if cfgPatch {
		if !cfgSpec2 {
			eff.DegradedReasons = append(eff.DegradedReasons, "localPatchEdit disabled: requires motionSpecV2 and verified object bindings")
		} else if verifiedBindingCount <= 0 {
			eff.DegradedReasons = append(eff.DegradedReasons, "localPatchEdit disabled: zero deterministically verified object bindings available")
		}
	}

	if cfgQL2 && !cfgSpec2 {
		eff.DegradedReasons = append(eff.DegradedReasons, "qualityLoopV2 degraded: motionSpecV2 disabled, object-level checks unavailable (only sampling/critique optimizations apply)")
	} else if cfgQL2 && cfgSpec2 && verifiedBindingCount <= 0 {
		eff.DegradedReasons = append(eff.DegradedReasons, "qualityLoopV2 note: no verified object bindings yet; object-level checks deferred until binding audit")
	}

	return eff
}
