package agent

// Q7RequestedFlags captures raw per-request Q7 experimental switches.
// Both switches default to false (Static Compatibility).
type Q7RequestedFlags struct {
	EnableNativeStyleframe  bool `json:"enableNativeStyleframe,omitempty"`
	DisableNativeStyleframe bool `json:"disableNativeStyleframe,omitempty"`
	EnableMultimodalAssets  bool `json:"enableMultimodalAssets,omitempty"`
	DisableMultimodalAssets bool `json:"disableMultimodalAssets,omitempty"`
}

// Q7EffectiveFlags separates four honest governance dimensions (matching Q6 discipline):
//   - Requested: raw caller intent
//   - Configured: post-precedence resolution (global disable > request disable > opt-in > default false)
//   - Available: actual runtime capability (e.g. image model/service available)
//   - ActiveInRun: features actually exercised in the current run
type Q7EffectiveFlags struct {
	Requested        map[string]bool `json:"requested"`
	Configured       map[string]bool `json:"configured"`
	Available        map[string]bool `json:"available"`
	ActiveInRun      map[string]bool `json:"activeInRun"`
	GlobalDisabled   map[string]bool `json:"globalDisabled,omitempty"`
	NativeStyleframe bool            `json:"nativeStyleframe"`
	MultimodalAssets bool            `json:"multimodalAssets"`
	DegradedReasons  []string        `json:"degradedReasons,omitempty"`
}

// ResolveNativeStyleframeEnabled enforces 4-level precedence (default false).
func ResolveNativeStyleframeEnabled(enableParam, disableParam bool) bool {
	if isTruthyEnv("CANVLOOM_MOTION_DISABLE_NATIVE_STYLEFRAME") {
		return false
	}
	if disableParam {
		return false
	}
	if enableParam || isTruthyEnv("CANVLOOM_MOTION_ENABLE_NATIVE_STYLEFRAME") {
		return true
	}
	return false
}

// ResolveMultimodalAssetsEnabled enforces 4-level precedence (default false).
func ResolveMultimodalAssetsEnabled(enableParam, disableParam bool) bool {
	if isTruthyEnv("CANVLOOM_MOTION_DISABLE_MULTIMODAL_ASSETS") {
		return false
	}
	if disableParam {
		return false
	}
	if enableParam || isTruthyEnv("CANVLOOM_MOTION_ENABLE_MULTIMODAL_ASSETS") {
		return true
	}
	return false
}

// ResolveQ7Flags computes Requested, Configured, Available, and ActiveInRun Q7 flags
// plus explicit degradation reasons.
func ResolveQ7Flags(req Q7RequestedFlags, imageServiceAvailable bool) Q7EffectiveFlags {
	globDisSF := isTruthyEnv("CANVLOOM_MOTION_DISABLE_NATIVE_STYLEFRAME")
	globDisMA := isTruthyEnv("CANVLOOM_MOTION_DISABLE_MULTIMODAL_ASSETS")

	cfgSF := ResolveNativeStyleframeEnabled(req.EnableNativeStyleframe, req.DisableNativeStyleframe)
	cfgMA := ResolveMultimodalAssetsEnabled(req.EnableMultimodalAssets, req.DisableMultimodalAssets)

	availSF := cfgSF && imageServiceAvailable && !globDisSF
	availMA := cfgMA && imageServiceAvailable && !globDisMA

	eff := Q7EffectiveFlags{
		Requested: map[string]bool{
			"nativeStyleframe": req.EnableNativeStyleframe && !req.DisableNativeStyleframe,
			"multimodalAssets": req.EnableMultimodalAssets && !req.DisableMultimodalAssets,
		},
		Configured: map[string]bool{
			"nativeStyleframe": cfgSF,
			"multimodalAssets": cfgMA,
		},
		Available: map[string]bool{
			"nativeStyleframe": availSF,
			"multimodalAssets": availMA,
		},
		ActiveInRun: map[string]bool{
			"nativeStyleframe": false,
			"multimodalAssets": false,
		},
		GlobalDisabled: map[string]bool{
			"nativeStyleframe": globDisSF,
			"multimodalAssets": globDisMA,
		},
		NativeStyleframe: availSF,
		MultimodalAssets: availMA,
	}

	if cfgSF && !imageServiceAvailable {
		eff.DegradedReasons = append(eff.DegradedReasons, "nativeStyleframe degraded: no image generation service/route available")
	}
	if cfgMA && !imageServiceAvailable {
		eff.DegradedReasons = append(eff.DegradedReasons, "multimodalAssets degraded: no image generation service/route available")
	}

	return eff
}
