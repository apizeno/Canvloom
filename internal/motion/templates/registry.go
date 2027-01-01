package templates

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/motion/spec"
)

// SyntheticFixtureTags explicitly mark T1/T2 synthetic audio fixtures as non-commercial test placeholders.
var SyntheticFixtureTags = []string{
	"synthetic_test_fixture",
	"not_commercial_audio",
	"not_licensed_bgm",
	"not_final_sound_design",
}

// StrictCSPMetaTag is injected into every template HTML document when Security.StrictCSP == true.
const StrictCSPMetaTag = `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; script-src 'self' 'unsafe-inline'; style-src 'unsafe-inline'; img-src 'self' data: blob:; media-src 'self' data: blob:; font-src 'self' data:; connect-src 'none'; frame-src 'none'; object-src 'none'; base-uri 'none';" />`

// TemplateRendererFunc renders a template given validated, governance-filtered parameters.
type TemplateRendererFunc func(params RenderParams) *RenderResult

type registeredTemplate struct {
	spec     TemplateSpec
	renderer TemplateRendererFunc
}

// TemplateRegistry is the authoritative registry for Canvloom Motion Studio templates.
// Templates are strictly opt-in and never replace Static Compatibility as the default entry.
type TemplateRegistry struct {
	mu      sync.RWMutex
	entries map[string]registeredTemplate
}

var (
	defaultRegistryOnce sync.Once
	defaultRegistry     *TemplateRegistry
)

// NewTemplateRegistry constructs an empty TemplateRegistry.
func NewTemplateRegistry() *TemplateRegistry {
	return &TemplateRegistry{entries: make(map[string]registeredTemplate)}
}

// DefaultRegistry returns the singleton authoritative registry containing verified flagship templates.
func DefaultRegistry() *TemplateRegistry {
	defaultRegistryOnce.Do(func() {
		reg := NewTemplateRegistry()
		_ = reg.Register(NewYearCodeRainFireworksSpec(), RenderNewYearCodeRainFireworks)
		_ = reg.Register(SeasideBirthdayPostcardSpec(), RenderSeasideBirthdayPostcard)
		_ = reg.Register(StarRainNewYearSpec(), RenderStarRainNewYear)
		_ = reg.Register(ChristmasCodeLetterSpec(), RenderChristmasCodeLetter)
		_ = reg.Register(ProductLaunchShowcaseSpec(), RenderProductLaunchShowcase)
		defaultRegistry = reg
	})
	return defaultRegistry
}

// Register validates and registers a template specification and its deterministic renderer.
func (r *TemplateRegistry) Register(ts TemplateSpec, fn TemplateRendererFunc) error {
	if err := ValidateTemplateSpec(ts); err != nil {
		return err
	}
	if fn == nil {
		return &TemplateError{Code: "invalid_renderer", Field: "renderer", Message: "template renderer function is required"}
	}
	// Ensure synthetic fixture tags are always present on placeholder audio plans.
	ts.AudioPlan = normalizeAudioPlanFixtureTags(ts.AudioPlan)

	r.mu.Lock()
	defer r.mu.Unlock()
	r.entries[ts.TemplateID] = registeredTemplate{spec: ts, renderer: fn}
	return nil
}

// List returns all registered TemplateSpecs in deterministic templateId order.
func (r *TemplateRegistry) List() []TemplateSpec {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ids := make([]string, 0, len(r.entries))
	for id := range r.entries {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]TemplateSpec, 0, len(ids))
	for _, id := range ids {
		out = append(out, r.entries[id].spec)
	}
	return out
}

// Get retrieves a registered TemplateSpec by ID.
func (r *TemplateRegistry) Get(templateID string) (TemplateSpec, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	entry, ok := r.entries[strings.TrimSpace(templateID)]
	if !ok {
		return TemplateSpec{}, false
	}
	return entry.spec, true
}

// ValidateTemplateSpec enforces structural, layout-lock, audio, provenance, and security invariants.
func ValidateTemplateSpec(ts TemplateSpec) error {
	if strings.TrimSpace(ts.TemplateID) == "" {
		return &TemplateError{Code: "invalid_template_spec", Field: "templateId", Message: "templateId is required"}
	}
	if strings.TrimSpace(ts.Version) == "" {
		return &TemplateError{Code: "invalid_template_spec", Field: "version", Message: "version is required"}
	}
	if strings.TrimSpace(ts.License) == "" {
		return &TemplateError{Code: "invalid_template_spec", Field: "license", Message: "license is required"}
	}
	if len(ts.Renderer.SupportedAspectRatios) == 0 || ts.Renderer.DefaultDurationSec <= 0 {
		return &TemplateError{Code: "invalid_template_spec", Field: "renderer", Message: "supportedAspectRatios and defaultDurationSec are required"}
	}
	if !ts.Security.StrictCSP || ts.Security.Sandbox != "allow-scripts" || !ts.Security.ExternalNetworkForbidden || !ts.Security.DeterministicSeedRequired {
		return &TemplateError{Code: "security_contract_violation", Field: "security", Message: "template must enforce StrictCSP=true, sandbox=allow-scripts, externalNetworkForbidden=true, and deterministicSeedRequired=true"}
	}
	if len(ts.Scenes) == 0 {
		return &TemplateError{Code: "invalid_template_spec", Field: "scenes", Message: "at least one scene declaration is required"}
	}
	seenShots := map[string]bool{}
	for _, sh := range ts.Shots {
		if strings.TrimSpace(sh.ShotID) == "" || seenShots[sh.ShotID] {
			return &TemplateError{Code: "invalid_shot_spec", Field: "shots", Message: fmt.Sprintf("invalid or duplicate shotId %q", sh.ShotID)}
		}
		if sh.EndSec <= sh.StartSec {
			return &TemplateError{Code: "invalid_shot_spec", Field: sh.ShotID, Message: "shot endSec must be greater than startSec"}
		}
		if !sh.SeekSafe || sh.DeterministicSeed <= 0 || len(sh.ObjectIDs) == 0 || strings.TrimSpace(sh.CameraState) == "" || strings.TrimSpace(sh.TransitionType) == "" {
			return &TemplateError{Code: "invalid_shot_spec", Field: sh.ShotID, Message: "shot must declare seekSafe=true, deterministicSeed>0, objectIds, cameraState, and transitionType"}
		}
		seenShots[sh.ShotID] = true
	}
	if len(ts.Shots) > 0 && len(ts.TransitionGraph) == 0 {
		return &TemplateError{Code: "invalid_transition_graph", Field: "transitionGraph", Message: "modular templates with shots must declare causal transitionGraph"}
	}
	for _, edge := range ts.TransitionGraph {
		if !seenShots[edge.FromShotID] || !seenShots[edge.ToShotID] || len(edge.CarryOverObjectIDs) == 0 {
			return &TemplateError{Code: "invalid_transition_graph", Field: "transitionGraph", Message: fmt.Sprintf("invalid causal transition edge %s -> %s", edge.FromShotID, edge.ToShotID)}
		}
	}
	seenScenes := map[string]bool{}
	for _, sc := range ts.Scenes {
		if strings.TrimSpace(sc.SceneID) == "" || seenScenes[sc.SceneID] {
			return &TemplateError{Code: "invalid_template_spec", Field: "scenes", Message: fmt.Sprintf("invalid or duplicate sceneId %q", sc.SceneID)}
		}
		if !sc.LockedLayout {
			return &TemplateError{Code: "layout_lock_violation", Field: "scenes." + sc.SceneID, Message: "template scenes must enforce lockedLayout=true"}
		}
		if sc.EndSec <= sc.StartSec {
			return &TemplateError{Code: "invalid_template_spec", Field: "scenes." + sc.SceneID, Message: "scene endSec must be greater than startSec"}
		}
		seenScenes[sc.SceneID] = true
	}
	if err := ValidateAudioPlan(ts.AudioPlan, float64(ts.Renderer.DefaultDurationSec)); err != nil {
		return err
	}
	for _, am := range ts.AssetManifest {
		if strings.TrimSpace(am.AssetID) == "" || strings.TrimSpace(am.License) == "" || strings.TrimSpace(am.SHA256) == "" {
			return &TemplateError{Code: "invalid_asset_manifest", Field: "assetManifest", Message: fmt.Sprintf("asset %q must declare license and sha256", am.AssetID)}
		}
	}
	return nil
}

// ValidateAudioPlan checks deterministic timing, fade bounds, asset ID uniqueness,
// loudness/volume limits, provenance, and prevents test fixtures from masquerading as commercial audio.
func ValidateAudioPlan(plan TemplateAudioPlan, videoDurationSec float64) error {
	if videoDurationSec <= 0 {
		videoDurationSec = 10
	}
	seenIDs := map[string]bool{}
	bgmID := strings.TrimSpace(plan.BGMSlot.AssetID)
	checkTrack := func(field string, tr TemplateAudioAssetRef) error {
		id := strings.TrimSpace(tr.AssetID)
		if id == "" {
			return &TemplateError{Code: "invalid_audio_plan", Field: field + ".assetId", Message: "audio assetId is required"}
		}
		if tr.Kind == "sfx" && id == bgmID {
			return &TemplateError{Code: "duplicate_audio_asset_id", Field: field + ".assetId", Message: fmt.Sprintf("duplicate audio assetId %q in audioPlan", id)}
		}
		dedupKey := id
		if tr.Kind == "sfx" && strings.TrimSpace(tr.CueID) != "" && strings.HasPrefix(id, "builtin:") {
			dedupKey = id + "#" + strings.TrimSpace(tr.CueID)
		}
		if seenIDs[dedupKey] {
			return &TemplateError{Code: "duplicate_audio_asset_id", Field: field + ".assetId", Message: fmt.Sprintf("duplicate audio assetId %q in audioPlan", id)}
		}
		seenIDs[dedupKey] = true

		if tr.TimeSec < 0 || tr.TimeSec > videoDurationSec {
			return &TemplateError{Code: "invalid_audio_timing", Field: field + ".timeSec", Message: fmt.Sprintf("timeSec %.2f out of [0, %.2f]", tr.TimeSec, videoDurationSec)}
		}
		if tr.DurationSec < 0 {
			return &TemplateError{Code: "invalid_audio_timing", Field: field + ".durationSec", Message: "durationSec must be non-negative"}
		}
		if tr.Kind == "sfx" && tr.DurationSec > 0 && tr.TimeSec+tr.DurationSec > videoDurationSec+0.05 {
			return &TemplateError{Code: "invalid_audio_timing", Field: field + ".durationSec", Message: fmt.Sprintf("sfx ends at %.2fs, exceeding video duration %.2fs", tr.TimeSec+tr.DurationSec, videoDurationSec)}
		}
		if tr.FadeInSec < 0 || tr.FadeOutSec < 0 {
			return &TemplateError{Code: "invalid_audio_timing", Field: field + ".fade", Message: "fadeInSec and fadeOutSec must be non-negative"}
		}
		trackDur := tr.DurationSec
		if trackDur <= 0 {
			trackDur = videoDurationSec - tr.TimeSec
		}
		if tr.FadeInSec+tr.FadeOutSec > trackDur+0.05 {
			return &TemplateError{Code: "invalid_audio_timing", Field: field + ".fade", Message: fmt.Sprintf("fadeIn+fadeOut (%.2fs) exceeds track duration %.2fs", tr.FadeInSec+tr.FadeOutSec, trackDur)}
		}
		if tr.VolumeDB < -60 || tr.VolumeDB > 6 {
			return &TemplateError{Code: "invalid_audio_volume", Field: field + ".volumeDb", Message: fmt.Sprintf("volumeDb %.1f out of [-60, 6]", tr.VolumeDB)}
		}
		lic := strings.TrimSpace(tr.License)
		if lic == "" || strings.TrimSpace(tr.SHA256) == "" {
			return &TemplateError{Code: "invalid_audio_provenance", Field: field, Message: "audio track must declare license and sha256"}
		}
		isTrackPlaceholder := tr.PlaceholderKind == "synthetic_test_tone" || tr.PlaceholderKind == "silence" || (strings.TrimSpace(tr.PlaceholderKind) == "" && plan.IsTestFixture)
		if isTrackPlaceholder {
			licL := strings.ToLower(lic)
			if !strings.Contains(licL, "synthetic") && !strings.Contains(licL, "placeholder") && !strings.Contains(licL, "test") {
				return &TemplateError{
					Code:    "misleading_audio_fixture_license",
					Field:   field + ".license",
					Message: fmt.Sprintf("synthetic/placeholder audio track %q cannot carry commercial-looking license %q", id, lic),
				}
			}
		}
		return nil
	}
	if err := checkTrack("bgmSlot", plan.BGMSlot); err != nil {
		return err
	}
	for i, cue := range plan.SFXCues {
		if strings.TrimSpace(cue.CueID) == "" {
			return &TemplateError{Code: "invalid_audio_plan", Field: fmt.Sprintf("sfxCues[%d].cueId", i), Message: "cueId is required"}
		}
		if err := checkTrack(fmt.Sprintf("sfxCues[%d]", i), cue); err != nil {
			return err
		}
	}
	return nil
}

// ValidateRenderParams checks aspect ratio support, required slots, maxChars clamping notes,
// deterministic seed bounds, and rejects external network URLs on asset slots.
func ValidateRenderParams(ts TemplateSpec, p RenderParams) ([]string, error) {
	var notes []string
	if strings.TrimSpace(p.AspectRatio) != "" {
		supported := false
		for _, ar := range ts.Renderer.SupportedAspectRatios {
			if ar == strings.TrimSpace(p.AspectRatio) {
				supported = true
				break
			}
		}
		if !supported {
			return nil, &TemplateError{
				Code:    "unsupported_aspect_ratio",
				Field:   "aspectRatio",
				Message: fmt.Sprintf("aspectRatio %q is not supported by %s (supported: %s)", p.AspectRatio, ts.TemplateID, strings.Join(ts.Renderer.SupportedAspectRatios, ", ")),
			}
		}
	}

	if p.Seed < 0 {
		return nil, &TemplateError{Code: "invalid_seed", Field: "seed", Message: "seed must be non-negative"}
	}

	// Stage 5-A2: Layered hardware mode only supports built-in/compatible layered assets and
	// MUST fail closed if an arbitrary single-image productImageUrl is bound.
	if ts.TemplateID == TemplateIDProductLaunchShowcase &&
		strings.TrimSpace(p.TextSlots["assetMode"]) == ProductLaunchAssetModeLayeredHardware &&
		strings.TrimSpace(p.AssetSlots["productImageUrl"]) != "" {
		return nil, &TemplateError{
			Code:    "layered_mode_incompatible_single_image",
			Field:   "assetSlots.productImageUrl",
			Message: "layered_hardware mode only supports compatible layered assets / built-in SOLIS A1 demo and rejects arbitrary single-image productImageUrl; switch to single_image mode for user product photos",
		}
	}

	for _, slot := range ts.Slots {
		switch slot.Kind {
		case "text":
			if val, ok := p.TextSlots[slot.SlotID]; ok && slot.MaxChars > 0 && utf8.RuneCountInString(strings.TrimSpace(val)) > slot.MaxChars {
				notes = append(notes, fmt.Sprintf("slot %q exceeded maxChars=%d and was deterministically clamped", slot.SlotID, slot.MaxChars))
			}
		case "image_asset":
			raw := strings.TrimSpace(p.AssetSlots[slot.SlotID])
			if raw != "" {
				low := strings.ToLower(raw)
				if strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") || strings.HasPrefix(low, "//") {
					return nil, &TemplateError{
						Code:    "external_asset_forbidden",
						Field:   "assetSlots." + slot.SlotID,
						Message: "external network URLs are strictly forbidden under template CSP/sandbox policy",
					}
				}
			}
		}
	}
	return notes, nil
}

// ResolveTemplateInstance is the single authoritative runtime entrypoint for template instantiation.
// It validates TemplateSpec & RenderParams, enforces fail-closed asset governance via verifier,
// injects real Strict CSP meta tags, verifies zero external URLs, validates MotionSpec + HTML bindings,
// and tags template provenance into Spec.ExtraFields.
func (r *TemplateRegistry) ResolveTemplateInstance(
	templateID string,
	params RenderParams,
	verifier AssetGovernanceVerifier,
) (*RenderResult, error) {
	id := strings.TrimSpace(templateID)
	r.mu.RLock()
	entry, ok := r.entries[id]
	r.mu.RUnlock()
	if !ok {
		return nil, &TemplateError{
			Code:    "unknown_template",
			Field:   "templateId",
			Message: fmt.Sprintf("template %q is not registered in TemplateRegistry", id),
		}
	}

	if err := ValidateTemplateSpec(entry.spec); err != nil {
		return nil, err
	}
	paramNotes, err := ValidateRenderParams(entry.spec, params)
	if err != nil {
		return nil, err
	}

	// Copy params so we never mutate caller maps during fail-closed governance filtering.
	safeParams := params
	safeParams.AssetSlots = make(map[string]string, len(params.AssetSlots))
	for k, v := range params.AssetSlots {
		safeParams.AssetSlots[k] = v
	}

	var degraded []string
	degraded = append(degraded, paramNotes...)
	var authorizedManifest []spec.MotionAssetManifestEntry

	declaredAssetSlots := make(map[string]TemplateSlot)
	for _, slot := range entry.spec.Slots {
		if slot.Kind == "image_asset" {
			declaredAssetSlots[slot.SlotID] = slot
		}
	}

	// Reject/strip any undeclared or cross-template asset slots even when /instantiate is called directly.
	for k, v := range safeParams.AssetSlots {
		if strings.TrimSpace(v) == "" {
			delete(safeParams.AssetSlots, k)
			continue
		}
		if _, ok := declaredAssetSlots[k]; !ok {
			delete(safeParams.AssetSlots, k)
			msg := fmt.Sprintf("asset slot %q is not declared in template %s", k, entry.spec.TemplateID)
			if safeParams.StrictAssetGovernance {
				return nil, &TemplateError{Code: "asset_governance_rejected", Field: "assetSlots." + k, Message: msg}
			}
			degraded = append(degraded, fmt.Sprintf("unknown_asset_slot:%s:%s; fail-closed fallback applied", k, msg))
		}
	}

	for _, slot := range entry.spec.Slots {
		if slot.Kind != "image_asset" {
			continue
		}
		rawURL := strings.TrimSpace(safeParams.AssetSlots[slot.SlotID])
		if rawURL == "" {
			continue
		}
		low := strings.ToLower(rawURL)
		if strings.HasPrefix(low, "data:") {
			delete(safeParams.AssetSlots, slot.SlotID)
			msg := "inline data URLs are strictly forbidden in governed production template slots"
			if safeParams.StrictAssetGovernance {
				return nil, &TemplateError{Code: "asset_governance_rejected", Field: "assetSlots." + slot.SlotID, Message: msg}
			}
			degraded = append(degraded, fmt.Sprintf("inline_asset_forbidden:%s:%s; fail-closed fallback applied", slot.SlotID, msg))
			continue
		}
		if assetID, isLocalAPI := extractLocalAssetID(rawURL); isLocalAPI {
			if verifier == nil {
				delete(safeParams.AssetSlots, slot.SlotID)
				msg := "no authoritative governance verifier configured"
				if safeParams.StrictAssetGovernance {
					return nil, &TemplateError{Code: "asset_governance_rejected", Field: "assetSlots." + slot.SlotID, Message: msg}
				}
				degraded = append(degraded, fmt.Sprintf("asset_governance_unverified:%s:%s; fell back to built-in template graphic", slot.SlotID, msg))
				continue
			}
			ev, vErr := verifier(slot.SlotID, assetID)
			if vErr != nil || ev == nil || !ev.Verified || ev.UsageClass != "production_asset" || strings.TrimSpace(ev.License) == "" {
				delete(safeParams.AssetSlots, slot.SlotID)
				reason := "failed governance verification"
				if vErr != nil {
					reason = vErr.Error()
				} else if ev != nil {
					reason = fmt.Sprintf("usageClass=%q verified=%t license=%q", ev.UsageClass, ev.Verified, ev.License)
				}
				if safeParams.StrictAssetGovernance {
					return nil, &TemplateError{Code: "asset_governance_rejected", Field: "assetSlots." + slot.SlotID, Message: reason}
				}
				degraded = append(degraded, fmt.Sprintf("asset_governance_rejected:%s:%s; fail-closed fallback applied", slot.SlotID, reason))
				continue
			}
			// Normalize URL to canonical /api/v1/assets/<id>/content returned by governance verifier.
			safeParams.AssetSlots[slot.SlotID] = ev.URL
			authorizedManifest = append(authorizedManifest, spec.MotionAssetManifestEntry{
				AssetID:                   ev.AssetID,
				URL:                       ev.URL,
				MimeType:                  ev.MimeType,
				SHA256:                    ev.SHA256,
				UsageClass:                ev.UsageClass,
				OriginKind:                ev.OriginKind,
				License:                   ev.License,
				AuthorizationScope:        ev.AuthorizationScope,
				PublicRedistributionAllow: ev.PublicRedistributionAllow,
				SemanticRole:              "hero_subject",
				AuthorizedForProduction:   true,
				Label:                     slot.SlotID,
			})
		} else {
			delete(safeParams.AssetSlots, slot.SlotID)
			msg := fmt.Sprintf("unsupported or malformed asset path %q; must be /api/v1/assets/<id>/content", rawURL)
			if safeParams.StrictAssetGovernance {
				return nil, &TemplateError{Code: "asset_governance_rejected", Field: "assetSlots." + slot.SlotID, Message: msg}
			}
			degraded = append(degraded, fmt.Sprintf("asset_path_rejected:%s:%s; fail-closed fallback applied", slot.SlotID, msg))
		}
	}

	res := entry.renderer(safeParams)
	if res == nil {
		return nil, &TemplateError{Code: "render_failed", Message: "template renderer returned nil result"}
	}

	// Enforce real Strict CSP execution in HTML & verify zero external URLs.
	if entry.spec.Security.StrictCSP {
		securedHTML, cspErr := EnforceStrictCSP(res.HTML)
		if cspErr != nil {
			return nil, cspErr
		}
		res.HTML = securedHTML
		res.HTMLSHA256 = sha256Hex(securedHTML)
		res.StrictCSPEnabled = true
	}

	// Normalize synthetic audio fixture tags honestly.
	res.AudioPlan = normalizeAudioPlanFixtureTags(res.AudioPlan)
	res.AuthorizedAssets = authorizedManifest
	res.DegradedReasons = degraded

	if res.Spec != nil {
		if len(authorizedManifest) > 0 {
			res.Spec.AssetManifest = authorizedManifest
		}
		if res.Spec.ExtraFields == nil {
			res.Spec.ExtraFields = map[string]json.RawMessage{}
		}
		tidB, _ := json.Marshal(res.TemplateID)
		tverB, _ := json.Marshal(res.TemplateVer)
		res.Spec.ExtraFields["templateId"] = tidB
		res.Spec.ExtraFields["templateVersion"] = tverB

		if err := res.Spec.Validate(); err != nil {
			return nil, &TemplateError{Code: "spec_validation_failed", Message: err.Error()}
		}
		bindRep := critic.AuditHTMLObjectBindings(res.HTML, res.Spec)
		if bindRep == nil || bindRep.EditableObjectCount == 0 {
			return nil, &TemplateError{Code: "object_binding_failed", Message: "template HTML has zero verified editable object bindings"}
		}
	}
	return res, nil
}

// EnforceStrictCSP injects the strict CSP <meta> policy into <head> and rejects any external network URLs.
func EnforceStrictCSP(htmlDoc string) (string, error) {
	stripped := strings.ReplaceAll(htmlDoc, "http://www.w3.org/2000/svg", "")
	stripped = strings.ReplaceAll(stripped, "http://www.w3.org/1999/xhtml", "")
	stripped = strings.ReplaceAll(stripped, "http://www.w3.org/1999/xlink", "")
	if strings.Contains(stripped, "http://") || strings.Contains(stripped, "https://") {
		return "", &TemplateError{
			Code:    "external_network_forbidden",
			Field:   "html",
			Message: "template HTML contains external network URL forbidden under Strict CSP",
		}
	}
	if strings.Contains(htmlDoc, "Content-Security-Policy") {
		return htmlDoc, nil
	}
	idx := strings.Index(strings.ToLower(htmlDoc), "<head>")
	if idx < 0 {
		return "", &TemplateError{Code: "invalid_html", Field: "html", Message: "missing <head> tag for Strict CSP injection"}
	}
	insertAt := idx + len("<head>")
	return htmlDoc[:insertAt] + "\n" + StrictCSPMetaTag + htmlDoc[insertAt:], nil
}

func extractLocalAssetID(rawURL string) (string, bool) {
	const prefix = "/api/v1/assets/"
	if !strings.HasPrefix(rawURL, prefix) {
		return "", false
	}
	rest := strings.TrimPrefix(rawURL, prefix)
	rest = strings.TrimSuffix(rest, "/content")
	rest = strings.Trim(rest, "/")
	if rest == "" || strings.Contains(rest, "/") || strings.Contains(rest, "..") {
		return "", false
	}
	return rest, true
}

func normalizeAudioPlanFixtureTags(plan TemplateAudioPlan) TemplateAudioPlan {
	isFixture := false
	if plan.BGMSlot.PlaceholderKind == "synthetic_test_tone" || plan.BGMSlot.PlaceholderKind == "silence" {
		isFixture = true
		plan.BGMSlot.FixtureTags = append([]string(nil), SyntheticFixtureTags...)
	}
	for i := range plan.SFXCues {
		if plan.SFXCues[i].PlaceholderKind == "synthetic_test_tone" || plan.SFXCues[i].PlaceholderKind == "silence" {
			isFixture = true
			plan.SFXCues[i].FixtureTags = append([]string(nil), SyntheticFixtureTags...)
		}
	}
	if isFixture {
		plan.IsTestFixture = true
		plan.FixtureTags = append([]string(nil), SyntheticFixtureTags...)
	}
	return plan
}

// CloneRenderParams creates a deep copy of RenderParams so Local Patch & Undo never mutate prior snapshots.
func CloneRenderParams(src RenderParams) RenderParams {
	out := RenderParams{
		AspectRatio: src.AspectRatio,
		Seed:        src.Seed,
		Palette:     src.Palette,
		TextSlots:   make(map[string]string, len(src.TextSlots)),
		Keywords:    append([]string(nil), src.Keywords...),
		AssetSlots:  make(map[string]string, len(src.AssetSlots)),
	}
	for k, v := range src.TextSlots {
		out.TextSlots[k] = v
	}
	for k, v := range src.AssetSlots {
		out.AssetSlots[k] = v
	}
	return out
}

// ApplyTemplatePatch applies an object/slot-level Local Patch to RenderParams, validates against TemplateSpec,
// prevents cross-slot contamination, and returns both the patched params and an immutable undo snapshot.
func ApplyTemplatePatch(ts TemplateSpec, base RenderParams, patch TemplatePatch) (patched RenderParams, undoSnapshot RenderParams, err error) {
	undoSnapshot = CloneRenderParams(base)
	patched = CloneRenderParams(base)

	if patch.Year != nil {
		patched.TextSlots["year"] = strings.TrimSpace(*patch.Year)
	}
	if len(patch.Keywords) > 0 {
		clean := make([]string, 0, len(patch.Keywords))
		for _, kw := range patch.Keywords {
			if s := strings.TrimSpace(kw); s != "" {
				clean = append(clean, s)
			}
		}
		patched.Keywords = clean
		patched.TextSlots["keywords"] = strings.Join(clean, "|")
	}
	if patch.Greeting != nil {
		patched.TextSlots["greeting"] = strings.TrimSpace(*patch.Greeting)
	}
	if len(patch.Greetings) > 0 {
		clean := make([]string, 0, len(patch.Greetings))
		for _, g := range patch.Greetings {
			if s := strings.TrimSpace(g); s != "" {
				clean = append(clean, s)
			}
		}
		if len(clean) > 0 {
			patched.TextSlots["greetings"] = strings.Join(clean, "|")
			if patch.Greeting == nil {
				patched.TextSlots["greeting"] = clean[0]
			}
		}
	}
	if patch.DateText != nil {
		patched.TextSlots["dateText"] = strings.TrimSpace(*patch.DateText)
	}
	if patch.Subtitle != nil {
		patched.TextSlots["subtitle"] = strings.TrimSpace(*patch.Subtitle)
	}
	if patch.Palette != nil {
		patched.Palette = strings.TrimSpace(*patch.Palette)
	}
	if patch.RainColor != nil {
		patched.TextSlots["rainColor"] = strings.TrimSpace(*patch.RainColor)
	}
	if patch.TextColor != nil {
		patched.TextSlots["textColor"] = strings.TrimSpace(*patch.TextColor)
	}
	if patch.CodeCharset != nil {
		patched.TextSlots["codeCharset"] = strings.TrimSpace(*patch.CodeCharset)
	}
	if patch.FireworkColors != nil {
		patched.TextSlots["fireworkColors"] = strings.TrimSpace(*patch.FireworkColors)
	}
	if patch.CountdownBeatSec != nil {
		patched.TextSlots["countdownBeat"] = strings.TrimSpace(*patch.CountdownBeatSec)
	}
	if patch.CountdownEnabled != nil {
		if *patch.CountdownEnabled {
			patched.TextSlots["countdownEnabled"] = "true"
		} else {
			patched.TextSlots["countdownEnabled"] = "false"
		}
	}
	if patch.ParticleTextEnabled != nil {
		if *patch.ParticleTextEnabled {
			patched.TextSlots["particleTextEnabled"] = "true"
		} else {
			patched.TextSlots["particleTextEnabled"] = "false"
		}
	}
	if patch.ParticleDensity != nil {
		patched.TextSlots["particleDensity"] = strings.TrimSpace(*patch.ParticleDensity)
	}
	if patch.ParticleSpeed != nil {
		patched.TextSlots["particleSpeed"] = strings.TrimSpace(*patch.ParticleSpeed)
	}
	if patch.VisualIntensity != nil {
		patched.TextSlots["visualIntensity"] = strings.TrimSpace(*patch.VisualIntensity)
	}
	// Star Rain New Year slots (strictly isolated to templates declaring those slots)
	hasSlot := func(id string) bool {
		for _, sl := range ts.Slots {
			if sl.SlotID == id {
				return true
			}
		}
		return false
	}
	setIsolatedSlot := func(slotID, val string) error {
		if !hasSlot(slotID) {
			return &TemplateError{
				Code:    "cross_template_slot_forbidden",
				Field:   slotID,
				Message: fmt.Sprintf("slot %q is not declared by template %s", slotID, ts.TemplateID),
			}
		}
		patched.TextSlots[slotID] = strings.TrimSpace(val)
		return nil
	}
	if patch.Greeting1 != nil {
		if err := setIsolatedSlot("greeting1", *patch.Greeting1); err != nil {
			return RenderParams{}, undoSnapshot, err
		}
	}
	if patch.Greeting2 != nil {
		if err := setIsolatedSlot("greeting2", *patch.Greeting2); err != nil {
			return RenderParams{}, undoSnapshot, err
		}
	}
	if patch.Greeting3 != nil {
		if err := setIsolatedSlot("greeting3", *patch.Greeting3); err != nil {
			return RenderParams{}, undoSnapshot, err
		}
	}
	if patch.Duration != nil {
		if err := setIsolatedSlot("duration", *patch.Duration); err != nil {
			return RenderParams{}, undoSnapshot, err
		}
	}
	if patch.FPS != nil {
		if err := setIsolatedSlot("fps", *patch.FPS); err != nil {
			return RenderParams{}, undoSnapshot, err
		}
	}
	if patch.AudioAsset != nil {
		if err := setIsolatedSlot("audioAsset", *patch.AudioAsset); err != nil {
			return RenderParams{}, undoSnapshot, err
		}
	}
	if patch.Recipient != nil {
		if err := setIsolatedSlot("recipient", *patch.Recipient); err != nil {
			return RenderParams{}, undoSnapshot, err
		}
	}
	if len(patch.CodeLines) > 0 {
		if err := setIsolatedSlot("codeLines", strings.Join(patch.CodeLines, "|")); err != nil {
			return RenderParams{}, undoSnapshot, err
		}
	}
	if len(patch.GreetingLines) > 0 {
		if err := setIsolatedSlot("greetingLines", strings.Join(patch.GreetingLines, "|")); err != nil {
			return RenderParams{}, undoSnapshot, err
		}
	}
	if patch.ParticleColor != nil {
		if err := setIsolatedSlot("particleColor", *patch.ParticleColor); err != nil {
			return RenderParams{}, undoSnapshot, err
		}
	}
	if patch.BackgroundColor != nil {
		if err := setIsolatedSlot("backgroundColor", *patch.BackgroundColor); err != nil {
			return RenderParams{}, undoSnapshot, err
		}
	}
	if patch.HeartColor != nil {
		if err := setIsolatedSlot("heartColor", *patch.HeartColor); err != nil {
			return RenderParams{}, undoSnapshot, err
		}
	}
	if patch.ReplayEnabled != nil {
		v := "true"
		if !*patch.ReplayEnabled {
			v = "false"
		}
		if err := setIsolatedSlot("replayEnabled", v); err != nil {
			return RenderParams{}, undoSnapshot, err
		}
	}
	if patch.LogoURL != nil {
		val := strings.TrimSpace(*patch.LogoURL)
		logoKey := "logoUrl"
		if hasSlot("brandLogoUrl") {
			logoKey = "brandLogoUrl"
		}
		if val == "" {
			delete(patched.AssetSlots, logoKey)
		} else {
			patched.AssetSlots[logoKey] = val
		}
	}
	if patch.ProductName != nil {
		if err := setIsolatedSlot("productName", *patch.ProductName); err != nil {
			return RenderParams{}, undoSnapshot, err
		}
	}
	if patch.LaunchHeadline != nil {
		if err := setIsolatedSlot("launchHeadline", *patch.LaunchHeadline); err != nil {
			return RenderParams{}, undoSnapshot, err
		}
	}
	if patch.AssetMode != nil {
		modeVal := strings.TrimSpace(*patch.AssetMode)
		if modeVal != ProductLaunchAssetModeSingleImage && modeVal != ProductLaunchAssetModeLayeredHardware {
			return RenderParams{}, undoSnapshot, &TemplateError{
				Code:    "invalid_asset_mode",
				Field:   "assetMode",
				Message: fmt.Sprintf("unsupported assetMode %q (allowed: single_image, layered_hardware)", modeVal),
			}
		}
		if err := setIsolatedSlot("assetMode", modeVal); err != nil {
			return RenderParams{}, undoSnapshot, err
		}
	}
	if patch.CTAText != nil {
		if err := setIsolatedSlot("ctaText", *patch.CTAText); err != nil {
			return RenderParams{}, undoSnapshot, err
		}
	}
	if patch.ProductImageURL != nil {
		if !hasSlot("productImageUrl") {
			return RenderParams{}, undoSnapshot, &TemplateError{
				Code:    "cross_template_slot_forbidden",
				Field:   "productImageUrl",
				Message: fmt.Sprintf("slot productImageUrl is not declared by template %s", ts.TemplateID),
			}
		}
		val := strings.TrimSpace(*patch.ProductImageURL)
		if val == "" {
			delete(patched.AssetSlots, "productImageUrl")
		} else {
			patched.AssetSlots["productImageUrl"] = val
		}
	}
	if patch.AudioPlan != nil {
		if err := ValidateAudioPlan(*patch.AudioPlan, float64(ts.Renderer.DefaultDurationSec)); err != nil {
			return RenderParams{}, undoSnapshot, err
		}
	}
	if _, err := ValidateRenderParams(ts, patched); err != nil {
		return RenderParams{}, undoSnapshot, err
	}
	return patched, undoSnapshot, nil
}
