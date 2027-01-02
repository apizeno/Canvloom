package templates

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

// TemplateAudioBindingInput carries structured audio asset bindings proposed for a template.
type TemplateAudioBindingInput struct {
	BGMAssetID string            `json:"bgmAssetId,omitempty"`
	BGMSHA256  string            `json:"bgmSha256,omitempty"`
	SFXAssets  map[string]string `json:"sfxAssets,omitempty"`  // cueId -> assetId
	SFXSHA256s map[string]string `json:"sfxSha256s,omitempty"` // cueId -> sha256
}

// TemplateValidationIssue records a structured validation, clamp, or fail-closed rejection event.
type TemplateValidationIssue struct {
	Code     string `json:"code"`
	Field    string `json:"field,omitempty"`
	Severity string `json:"severity"` // error | warning
	Message  string `json:"message"`
	Action   string `json:"action"` // rejected | clamped | fallback_default | stripped
}

// TemplateLockedConstraints documents the immutable template guarantees AI cannot override.
type TemplateLockedConstraints struct {
	SceneCount               int      `json:"sceneCount"`
	SceneIDs                 []string `json:"sceneIds"`
	LockedLayout             bool     `json:"lockedLayout"`
	StrictCSP                bool     `json:"strictCsp"`
	Sandbox                  string   `json:"sandbox"`
	ExternalNetworkForbidden bool     `json:"externalNetworkForbidden"`
	SupportedAspectRatios    []string `json:"supportedAspectRatios"`
	DefaultFPS               int      `json:"defaultFps"`
	DefaultDurationSec       int      `json:"defaultDurationSec"`
}

// TemplateSelectionRequest is the input to the T3 template selection & parameterization contract.
// In T3 zero-paid engineering mode, execution uses deterministic keyword matching or fixed MockProposalJSON (0 LLM calls).
type TemplateSelectionRequest struct {
	Prompt              string                     `json:"prompt"`
	PreferredTemplateID string                     `json:"preferredTemplateId,omitempty"`
	TemplateVersion     string                     `json:"templateVersion,omitempty"`
	AspectRatio         string                     `json:"aspectRatio,omitempty"`
	Palette             string                     `json:"palette,omitempty"`
	Seed                int                        `json:"seed,omitempty"`
	FieldValues         map[string]string          `json:"fieldValues,omitempty"`
	Keywords            []string                   `json:"keywords,omitempty"`
	AssetBindings       map[string]string          `json:"assetBindings,omitempty"`
	AudioBindings       *TemplateAudioBindingInput `json:"audioBindings,omitempty"`
	MockProposalJSON    string                     `json:"mockProposalJson,omitempty"`
	StrictMode          bool                       `json:"strictMode,omitempty"`
}

// TemplateSelectionProposal represents the structured JSON returned by a Mock or future AI template selector.
// Any raw HTML/CSS/GSAP/unknown object fields are explicitly forbidden and rejected.
type TemplateSelectionProposal struct {
	TemplateID            string                     `json:"templateId"`
	TemplateVersion       string                     `json:"templateVersion,omitempty"`
	Confidence            float64                    `json:"confidence"`
	Reason                string                     `json:"reason"`
	AspectRatio           string                     `json:"aspectRatio,omitempty"`
	Palette               string                     `json:"palette,omitempty"`
	Seed                  int                        `json:"seed,omitempty"`
	FieldValues           map[string]string          `json:"fieldValues,omitempty"`
	Keywords              []string                   `json:"keywords,omitempty"`
	AssetBindings         map[string]string          `json:"assetBindings,omitempty"`
	AudioBindings         *TemplateAudioBindingInput `json:"audioBindings,omitempty"`
	RawHTML               string                     `json:"rawHtml,omitempty"`
	RawCSS                string                     `json:"rawCss,omitempty"`
	RawGSAP               string                     `json:"rawGsap,omitempty"`
	UnknownObjectBindings []string                   `json:"unknownObjectBindings,omitempty"`
}

// TemplateSelectionResult is the validated, bounded output of T3 template selection & parameterization.
type TemplateSelectionResult struct {
	Accepted          bool                       `json:"accepted"`
	TemplateID        string                     `json:"templateId"`
	TemplateVersion   string                     `json:"templateVersion"`
	Confidence        float64                    `json:"confidence"`
	Reason            string                     `json:"reason"`
	AspectRatio       string                     `json:"aspectRatio"`
	Palette           string                     `json:"palette"`
	FieldValues       map[string]string          `json:"fieldValues"`
	Keywords          []string                   `json:"keywords,omitempty"`
	AssetBindings     map[string]string          `json:"assetBindings"`
	AudioBindings     *TemplateAudioBindingInput `json:"audioBindings,omitempty"`
	FallbackUsed      bool                       `json:"fallbackUsed"`
	ValidationIssues  []TemplateValidationIssue  `json:"validationIssues"`
	RenderParams      RenderParams               `json:"renderParams"`
	LockedConstraints TemplateLockedConstraints  `json:"lockedConstraints"`
	SelectorMode      string                     `json:"selectorMode"`
	ModelCalls        int                        `json:"modelCalls"`
}

// SelectAndValidateTemplate runs deterministic zero-paid template selection and strict parameterization
// validation against the authoritative TemplateRegistry. It never calls any external LLM.
func SelectAndValidateTemplate(reg *TemplateRegistry, req TemplateSelectionRequest) TemplateSelectionResult {
	if reg == nil {
		reg = DefaultRegistry()
	}

	res := TemplateSelectionResult{
		Accepted:         true,
		FieldValues:      map[string]string{},
		AssetBindings:    map[string]string{},
		ValidationIssues: []TemplateValidationIssue{},
		SelectorMode:     "deterministic_keyword_matcher",
		ModelCalls:       0,
	}

	var prop TemplateSelectionProposal
	hasProposal := false

	// 1. Parse optional fixed Mock JSON proposal (zero-paid replay adapter).
	if raw := strings.TrimSpace(req.MockProposalJSON); raw != "" {
		res.SelectorMode = "deterministic_mock_replay"
		if err := json.Unmarshal([]byte(raw), &prop); err != nil {
			res.FallbackUsed = true
			res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
				Code:     "invalid_selection_json",
				Field:    "mockProposalJson",
				Severity: "error",
				Message:  "selection proposal JSON could not be parsed: " + err.Error(),
				Action:   "fallback_default",
			})
			if req.StrictMode {
				res.Accepted = false
			}
		} else {
			hasProposal = true
		}
	}

	// 2. Reject any attempt by AI/Mock proposal to inject raw HTML/CSS/GSAP or arbitrary object bindings.
	if hasProposal {
		if strings.TrimSpace(prop.RawHTML) != "" || strings.TrimSpace(prop.RawCSS) != "" || strings.TrimSpace(prop.RawGSAP) != "" || len(prop.UnknownObjectBindings) > 0 {
			res.Accepted = false
			res.FallbackUsed = true
			res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
				Code:     "raw_layout_override_forbidden",
				Field:    "proposal",
				Severity: "error",
				Message:  "AI/selector is forbidden from submitting raw HTML, CSS, GSAP timelines, or arbitrary object bindings; template layout is locked",
				Action:   "rejected",
			})
		}
	}

	// 3. Determine candidate templateId strictly following T3 priority:
	//    1. User's explicit registered template selection (PreferredTemplateID)
	//    2. Valid fixed Mock Proposal (MockProposalJSON)
	//    3. Deterministic keyword matching
	//    4. Safe default template
	candidateID := ""
	if strings.TrimSpace(req.PreferredTemplateID) != "" {
		candidateID = strings.TrimSpace(req.PreferredTemplateID)
		res.Confidence = 1.0
		res.Reason = "explicitly selected registered template"
		res.SelectorMode = "explicit_user_selection"
	} else if hasProposal && strings.TrimSpace(prop.TemplateID) != "" {
		candidateID = strings.TrimSpace(prop.TemplateID)
		res.Confidence = prop.Confidence
		res.Reason = strings.TrimSpace(prop.Reason)
	} else {
		candidateID, res.Confidence, res.Reason = matchTemplateByPrompt(req.Prompt)
		if res.Confidence < 0.5 {
			res.FallbackUsed = true
			res.SelectorMode = "fallback_default"
			res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
				Code:     "ambiguous_template_intent",
				Field:    "prompt",
				Severity: "warning",
				Message:  "prompt did not clearly match a registered template; fell back to safe default template",
				Action:   "fallback_default",
			})
		}
	}

	// 4. Enforce authoritative registry membership: unknown template IDs MUST be rejected.
	ts, exists := reg.Get(candidateID)
	if !exists {
		res.Accepted = false
		res.FallbackUsed = true
		res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
			Code:     "unknown_template_id",
			Field:    "templateId",
			Severity: "error",
			Message:  fmt.Sprintf("templateId %q is not registered in TemplateRegistry; execution rejected", candidateID),
			Action:   "rejected",
		})
		// Provide safe fallback template metadata without marking unknown ID accepted.
		fallbackSpec, ok := reg.Get(TemplateIDNewYearCodeRainFireworks)
		if ok {
			ts = fallbackSpec
			res.TemplateID = fallbackSpec.TemplateID
			res.TemplateVersion = fallbackSpec.Version
			res.LockedConstraints = buildLockedConstraints(fallbackSpec)
		}
		res.Confidence = 0
		res.Reason = "rejected unknown templateId and reverted to safe fallback state"
		return res
	}

	res.TemplateID = ts.TemplateID
	res.TemplateVersion = ts.Version
	res.LockedConstraints = buildLockedConstraints(ts)
	if res.Reason == "" {
		res.Reason = "matched registered template " + ts.TemplateID
	}

	// Experimental candidate isolation: templates in experimental_product_launch MUST ONLY be selected
	// when explicitly requested via PreferredTemplateID (never auto-recommended by prompt heuristics
	// or unrequested mock proposals before formal Stage 5 curated admission).
	if ts.Category == "experimental_product_launch" && strings.TrimSpace(req.PreferredTemplateID) != ts.TemplateID {
		res.Accepted = false
		res.FallbackUsed = true
		res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
			Code:     "experimental_template_requires_explicit_selection",
			Field:    "templateId",
			Severity: "error",
			Message:  fmt.Sprintf("templateId %q is an experimental candidate pending curated admission and cannot be auto-recommended without explicit preferredTemplateId", ts.TemplateID),
			Action:   "rejected",
		})
		if fallbackSpec, ok := reg.Get(TemplateIDNewYearCodeRainFireworks); ok {
			res.TemplateID = fallbackSpec.TemplateID
			res.TemplateVersion = fallbackSpec.Version
			res.LockedConstraints = buildLockedConstraints(fallbackSpec)
		}
		res.Confidence = 0
		res.Reason = "experimental candidate requires explicit user selection; blocked from automatic recommendation"
		return res
	}

	// 5. Template version compatibility check.
	reqVer := strings.TrimSpace(req.TemplateVersion)
	if hasProposal && strings.TrimSpace(prop.TemplateVersion) != "" {
		reqVer = strings.TrimSpace(prop.TemplateVersion)
	}
	if reqVer != "" && reqVer != ts.Version {
		res.FallbackUsed = true
		res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
			Code:     "incompatible_template_version",
			Field:    "templateVersion",
			Severity: "error",
			Message:  fmt.Sprintf("requested templateVersion %q does not match registered version %q", reqVer, ts.Version),
			Action:   "rejected",
		})
		if req.StrictMode {
			res.Accepted = false
		}
	}

	// 6. AspectRatio validation (must be in ts.Renderer.SupportedAspectRatios).
	wantAR := strings.TrimSpace(req.AspectRatio)
	if hasProposal && strings.TrimSpace(prop.AspectRatio) != "" {
		wantAR = strings.TrimSpace(prop.AspectRatio)
	}
	if wantAR == "" {
		wantAR = "16:9"
	}
	if !containsString(ts.Renderer.SupportedAspectRatios, wantAR) {
		res.FallbackUsed = true
		res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
			Code:     "invalid_aspect_ratio",
			Field:    "aspectRatio",
			Severity: "warning",
			Message:  fmt.Sprintf("aspectRatio %q is unsupported by %s; reverted to 16:9", wantAR, ts.TemplateID),
			Action:   "fallback_default",
		})
		if req.StrictMode {
			res.Accepted = false
		}
		wantAR = "16:9"
	}
	res.AspectRatio = wantAR

	// 7. Palette validation (must be in ts.StyleTokens.PalettePresets).
	wantPalette := strings.TrimSpace(req.Palette)
	if hasProposal && strings.TrimSpace(prop.Palette) != "" {
		wantPalette = strings.TrimSpace(prop.Palette)
	}
	defaultPalette := ""
	if len(ts.StyleTokens.PalettePresets) > 0 {
		defaultPalette = ts.StyleTokens.PalettePresets[0]
	}
	if wantPalette == "" {
		wantPalette = defaultPalette
	} else if !containsString(ts.StyleTokens.PalettePresets, wantPalette) {
		res.FallbackUsed = true
		res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
			Code:     "invalid_palette",
			Field:    "palette",
			Severity: "warning",
			Message:  fmt.Sprintf("palette %q is not an approved preset for %s; reverted to %q", wantPalette, ts.TemplateID, defaultPalette),
			Action:   "fallback_default",
		})
		if req.StrictMode {
			res.Accepted = false
		}
		wantPalette = defaultPalette
	}
	res.Palette = wantPalette

	// 8. Seed validation.
	seed := req.Seed
	if hasProposal && prop.Seed != 0 {
		seed = prop.Seed
	}
	if seed < 0 {
		res.FallbackUsed = true
		res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
			Code:     "invalid_seed",
			Field:    "seed",
			Severity: "warning",
			Message:  "negative seed rejected; reverted to deterministic template default",
			Action:   "fallback_default",
		})
		seed = 0
	}

	// Build lookup maps for declared slots.
	textSlots := map[string]TemplateSlot{}
	assetSlots := map[string]TemplateSlot{}
	for _, s := range ts.Slots {
		switch s.Kind {
		case "text":
			textSlots[s.SlotID] = s
		case "image_asset":
			assetSlots[s.SlotID] = s
		}
	}

	// Merge input FieldValues (proposal takes precedence over req defaults).
	incomingFields := map[string]string{}
	for k, v := range req.FieldValues {
		incomingFields[k] = v
	}
	if hasProposal {
		for k, v := range prop.FieldValues {
			incomingFields[k] = v
		}
	}

	// Reject unknown text slots.
	for k := range incomingFields {
		if _, ok := textSlots[k]; !ok {
			res.FallbackUsed = true
			res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
				Code:     "unknown_slot",
				Field:    "fieldValues." + k,
				Severity: "warning",
				Message:  fmt.Sprintf("slot %q is not declared in template %s and was stripped", k, ts.TemplateID),
				Action:   "stripped",
			})
			if req.StrictMode {
				res.Accepted = false
			}
		}
	}

	// Validate declared text slots: required defaults, enum constraints & maxChars clamping.
	for _, s := range ts.Slots {
		if s.Kind != "text" {
			continue
		}
		val := strings.TrimSpace(incomingFields[s.SlotID])
		if val == "" {
			if s.Required {
				res.FallbackUsed = true
				res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
					Code:     "missing_required_field_fallback",
					Field:    "fieldValues." + s.SlotID,
					Severity: "warning",
					Message:  fmt.Sprintf("required slot %q was empty; populated template default", s.SlotID),
					Action:   "fallback_default",
				})
			}
			res.FieldValues[s.SlotID] = s.DefaultValue
			continue
		}
		// Enforce constrained enum for product launch assetMode slot.
		if ts.TemplateID == TemplateIDProductLaunchShowcase && s.SlotID == "assetMode" &&
			val != ProductLaunchAssetModeSingleImage && val != ProductLaunchAssetModeLayeredHardware {
			res.FallbackUsed = true
			res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
				Code:     "invalid_asset_mode",
				Field:    "fieldValues.assetMode",
				Severity: "error",
				Message:  fmt.Sprintf("assetMode %q is unsupported; allowed values are %q or %q", val, ProductLaunchAssetModeSingleImage, ProductLaunchAssetModeLayeredHardware),
				Action:   "fallback_default",
			})
			if req.StrictMode {
				res.Accepted = false
			}
			res.FieldValues[s.SlotID] = ProductLaunchAssetModeSingleImage
			continue
		}
		if s.MaxChars > 0 && utf8.RuneCountInString(val) > s.MaxChars {
			res.FallbackUsed = true
			clamped := clampText(val, s.DefaultValue, s.MaxChars)
			res.FieldValues[s.SlotID] = clamped
			res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
				Code:     "text_clamped_max_chars",
				Field:    "fieldValues." + s.SlotID,
				Severity: "warning",
				Message:  fmt.Sprintf("slot %q exceeded maxChars=%d and was deterministically clamped", s.SlotID, s.MaxChars),
				Action:   "clamped",
			})
			continue
		}
		res.FieldValues[s.SlotID] = val
	}

	// Structured list slot bounds:
	// - tpl-product-launch-showcase uses `features` (max 3 items, max 28 runes each), never generic 5x16 Keywords.
	// - Historical templates preserve the legacy Keywords list (max 5 items, max 16 runes each).
	kw := req.Keywords
	if hasProposal && len(prop.Keywords) > 0 {
		kw = prop.Keywords
	}
	if ts.TemplateID == TemplateIDProductLaunchShowcase {
		maxItems, maxRunes := 3, 28
		for _, s := range ts.Slots {
			if s.SlotID == "features" && s.MaxChars > 0 {
				maxRunes = s.MaxChars
				break
			}
		}
		if kw != nil {
			res.Keywords = make([]string, 0, minInt(len(kw), maxItems))
			if len(kw) > maxItems {
				res.FallbackUsed = true
				res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
					Code:     "features_clamped_max_3",
					Field:    "features",
					Severity: "warning",
					Message:  fmt.Sprintf("features list had %d items; clamped to template max %d", len(kw), maxItems),
					Action:   "clamped",
				})
			}
			for _, item := range kw {
				if len(res.Keywords) >= maxItems {
					break
				}
				rawItem := strings.TrimSpace(item)
				if rawItem == "" {
					continue
				}
				cleaned, trunc := clampTextWithFlag(rawItem, "", maxRunes)
				if trunc {
					res.FallbackUsed = true
					res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
						Code:     "text_clamped_max_chars",
						Field:    "features",
						Severity: "warning",
						Message:  fmt.Sprintf("feature item exceeded maxChars=%d and was clamped", maxRunes),
						Action:   "clamped",
					})
				}
				res.Keywords = append(res.Keywords, cleaned)
			}
		}
	} else {
		for i, item := range kw {
			if i >= 5 {
				break
			}
			cleaned := clampText(item, "", 16)
			if cleaned != "" {
				res.Keywords = append(res.Keywords, cleaned)
			}
		}
	}

	// 9. Validate image asset bindings (prevent logoUrl <-> photoUrl cross-contamination & external URLs).
	incomingAssets := map[string]string{}
	for k, v := range req.AssetBindings {
		if strings.TrimSpace(v) != "" {
			incomingAssets[k] = strings.TrimSpace(v)
		}
	}
	if hasProposal {
		for k, v := range prop.AssetBindings {
			if strings.TrimSpace(v) != "" {
				incomingAssets[k] = strings.TrimSpace(v)
			}
		}
	}
	for slotKey, rawURL := range incomingAssets {
		if _, declared := assetSlots[slotKey]; !declared {
			code := "unknown_asset_slot"
			msg := fmt.Sprintf("asset slot %q is not declared in template %s and was rejected", slotKey, ts.TemplateID)
			if (slotKey == "logoUrl" && ts.TemplateID == TemplateIDSeasideBirthdayPostcard) ||
				(slotKey == "photoUrl" && ts.TemplateID == TemplateIDNewYearCodeRainFireworks) {
				code = "invalid_asset_slot_reuse"
				msg = fmt.Sprintf("cross-slot reuse forbidden: %q cannot be bound to template %s", slotKey, ts.TemplateID)
			}
			sev := "warning"
			act := "stripped"
			if req.StrictMode {
				sev = "error"
				act = "rejected"
			}
			res.FallbackUsed = true
			res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
				Code:     code,
				Field:    "assetBindings." + slotKey,
				Severity: sev,
				Message:  msg,
				Action:   act,
			})
			if req.StrictMode {
				res.Accepted = false
			}
			continue
		}
		low := strings.ToLower(rawURL)
		if strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") || strings.HasPrefix(low, "//") {
			res.FallbackUsed = true
			res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
				Code:     "external_asset_forbidden",
				Field:    "assetBindings." + slotKey,
				Severity: "error",
				Message:  "external network URLs are strictly forbidden in template asset bindings",
				Action:   "rejected",
			})
			if req.StrictMode {
				res.Accepted = false
			}
			continue
		}
		if strings.HasPrefix(low, "data:") {
			res.FallbackUsed = true
			res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
				Code:     "inline_asset_forbidden",
				Field:    "assetBindings." + slotKey,
				Severity: "error",
				Message:  "inline data URLs are forbidden in governed template asset slots; upload via /api/v1/assets first",
				Action:   "rejected",
			})
			if req.StrictMode {
				res.Accepted = false
			}
			continue
		}
		if sanitizeLocalAssetURL(rawURL) == "" {
			res.FallbackUsed = true
			res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
				Code:     "invalid_asset_url",
				Field:    "assetBindings." + slotKey,
				Severity: "error",
				Message:  fmt.Sprintf("asset binding %q is not a valid governed /api/v1/assets/<id>/content path", rawURL),
				Action:   "rejected",
			})
			if req.StrictMode {
				res.Accepted = false
			}
			continue
		}
		res.AssetBindings[slotKey] = rawURL
	}

	// 10. Carry structured audio bindings if supplied (governed & SHA-256 verified at export time).
	if hasProposal && prop.AudioBindings != nil {
		res.AudioBindings = prop.AudioBindings
	} else if req.AudioBindings != nil {
		res.AudioBindings = req.AudioBindings
	}

	res.RenderParams = RenderParams{
		AspectRatio: res.AspectRatio,
		Seed:        seed,
		Palette:     res.Palette,
		TextSlots:   res.FieldValues,
		Keywords:    res.Keywords,
		AssetSlots:  res.AssetBindings,
	}
	return res
}

// ShouldPreserveBetterVersion enforces the T3 fallback rule: a failed, rejected, or degraded
// candidate MUST NOT overwrite an existing verified better version.
func ShouldPreserveBetterVersion(existingEligible bool, existingTechnicalScore float64, candidate *RenderResult, sel *TemplateSelectionResult) (bool, string) {
	if !existingEligible {
		return false, ""
	}
	if sel != nil && !sel.Accepted {
		return true, "selection rejected; preserving existing verified version"
	}
	if candidate == nil || candidate.Spec == nil || strings.TrimSpace(candidate.HTML) == "" {
		return true, "candidate render invalid or empty; preserving existing verified version"
	}
	if err := candidate.Spec.Validate(); err != nil {
		return true, "candidate MotionSpec v2 validation failed; preserving existing verified version"
	}
	if existingTechnicalScore >= 90 && candidate.FallbackUsed && len(candidate.DegradedReasons) > 0 {
		return true, "candidate degraded relative to existing high-scoring verified version; preserving existing version"
	}
	return false, ""
}

func matchTemplateByPrompt(prompt string) (templateID string, confidence float64, reason string) {
	p := strings.ToLower(strings.TrimSpace(prompt))
	if p == "" {
		return TemplateIDNewYearCodeRainFireworks, 0.35, "empty prompt defaulted to flagship New Year template"
	}
	christmasSignals := []string{"圣诞", "圣诞树", "圣诞贺卡", "christmas", "merry christmas", "my dear", "拆开贺卡"}
	starRainSignals := []string{"星雨迎新", "star rain", "star-rain", "23:59:57", "岁岁安康", "事事顺意"}
	birthdaySignals := []string{"生日", "海边", "明信片", "海浪", "祝福卡", "birthday", "seaside", "postcard", "ocean", "beach"}
	newYearSignals := []string{"跨年", "新年", "烟花", "代码雨", "倒计时", "2026", "2027", "new year", "firework", "code rain", "countdown"}

	cHits := 0
	for _, kw := range christmasSignals {
		if strings.Contains(p, kw) {
			cHits++
		}
	}
	srHits := 0
	for _, kw := range starRainSignals {
		if strings.Contains(p, kw) {
			srHits++
		}
	}
	if cHits > 0 {
		conf := 0.78 + float64(minInt(cHits, 3))*0.07
		return TemplateIDChristmasCodeLetter, conf, "matched Christmas code-letter template intent keywords"
	}
	if srHits > 0 {
		conf := 0.78 + float64(minInt(srHits, 3))*0.07
		return TemplateIDStarRainNewYear, conf, "matched Star Rain New Year template intent keywords"
	}

	bHits := 0
	for _, kw := range birthdaySignals {
		if strings.Contains(p, kw) {
			bHits++
		}
	}
	nHits := 0
	for _, kw := range newYearSignals {
		if strings.Contains(p, kw) {
			nHits++
		}
	}
	if bHits > nHits && bHits > 0 {
		conf := 0.72 + float64(minInt(bHits, 3))*0.08
		return TemplateIDSeasideBirthdayPostcard, conf, "matched seaside birthday postcard intent keywords"
	}
	if nHits > 0 {
		conf := 0.72 + float64(minInt(nHits, 3))*0.08
		return TemplateIDNewYearCodeRainFireworks, conf, "matched New Year code-rain & fireworks intent keywords"
	}
	return TemplateIDNewYearCodeRainFireworks, 0.40, "no strong template keyword match; defaulted safely to New Year template"
}

func buildLockedConstraints(ts TemplateSpec) TemplateLockedConstraints {
	sceneIDs := make([]string, 0, len(ts.Scenes))
	for _, sc := range ts.Scenes {
		sceneIDs = append(sceneIDs, sc.SceneID)
	}
	return TemplateLockedConstraints{
		SceneCount:               len(ts.Scenes),
		SceneIDs:                 sceneIDs,
		LockedLayout:             true,
		StrictCSP:                ts.Security.StrictCSP,
		Sandbox:                  ts.Security.Sandbox,
		ExternalNetworkForbidden: ts.Security.ExternalNetworkForbidden,
		SupportedAspectRatios:    append([]string(nil), ts.Renderer.SupportedAspectRatios...),
		DefaultFPS:               ts.Renderer.DefaultFPS,
		DefaultDurationSec:       ts.Renderer.DefaultDurationSec,
	}
}

func containsString(list []string, target string) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
