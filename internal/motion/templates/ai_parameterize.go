package templates

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	// AIParamMaxPromptRunes bounds user prompt size before upstream model invocation.
	AIParamMaxPromptRunes = 1500
	// AIParamMaxOutputTokens caps completion tokens for structured template parameterization.
	AIParamMaxOutputTokens = 700
	// AIParamDefaultTotalTokens bounds combined estimated prompt + output tokens.
	AIParamDefaultTotalTokens = 4000
	// AIParamMaxResponseBytes bounds raw model output bytes accepted by the strict JSON parser.
	AIParamMaxResponseBytes = 32 * 1024
	// AIParamDefaultTimeoutSec is the default wall-clock timeout for a single parameterization call.
	AIParamDefaultTimeoutSec = 30
	// AIParamMaxTimeoutSec is the hard upper bound on wall-clock timeout.
	AIParamMaxTimeoutSec = 45
)

// FieldStateMode distinguishes explicit user inputs, empty/unset fields, user-cleared fields,
// and fields the user explicitly allows AI to rewrite.
type FieldStateMode string

const (
	FieldModeUnset           FieldStateMode = "unset"
	FieldModeUserInput       FieldStateMode = "user_input"
	FieldModeUserCleared     FieldStateMode = "user_cleared"
	FieldModeAllowAIOverride FieldStateMode = "allow_ai_override"
)

// FieldProvenance records where each resolved parameter value originated.
type FieldProvenance string

const (
	ProvenanceUserInput       FieldProvenance = "user_input"
	ProvenanceAISuggestion    FieldProvenance = "ai_suggestion"
	ProvenanceTemplateDefault FieldProvenance = "template_default"
	ProvenanceUserCleared     FieldProvenance = "user_cleared"
	ProvenanceUnresolved      FieldProvenance = "unresolved"
)

// FieldStateInput carries explicit user intent for a single template parameter slot.
type FieldStateInput struct {
	Mode      FieldStateMode `json:"mode"`
	Value     string         `json:"value,omitempty"`
	ListValue []string       `json:"listValue,omitempty"`
	Locked    bool           `json:"locked,omitempty"`
}

// AIParameterizationRequest is the request contract for real AI template parameterization.
type AIParameterizationRequest struct {
	RequestID                string                     `json:"requestId,omitempty"`
	EnableAIParameterization bool                       `json:"enableAiParameterization"`
	ConfirmModelCall         bool                       `json:"confirmModelCall"`
	TemplateID               string                     `json:"templateId"`
	TemplateVersion          string                     `json:"templateVersion,omitempty"`
	Prompt                   string                     `json:"prompt"`
	Language                 string                     `json:"language,omitempty"`
	AspectRatio              string                     `json:"aspectRatio,omitempty"`
	AspectRatioLocked        bool                       `json:"aspectRatioLocked,omitempty"`
	Palette                  string                     `json:"palette,omitempty"`
	PaletteLocked            bool                       `json:"paletteLocked,omitempty"`
	Seed                     int                        `json:"seed,omitempty"`
	FieldStates              map[string]FieldStateInput `json:"fieldStates,omitempty"`
	AuthorizedAssetBindings  map[string]string          `json:"authorizedAssetBindings,omitempty"`
	// Model routing (must be explicit user selection; no silent auto provider switching)
	RouteMode  string `json:"routeMode,omitempty"`
	ProviderID string `json:"providerId,omitempty"`
	ChannelID  string `json:"channelId,omitempty"`
	Model      string `json:"model,omitempty"`
	// Optional tighter budget overrides (can only narrow, never expand hard limits)
	MaxOutputTokens  int      `json:"maxOutputTokens,omitempty"`
	MaxTotalTokens   int      `json:"maxTotalTokens,omitempty"`
	MaxCostUSD       *float64 `json:"maxCostUsd,omitempty"`
	TimeoutSeconds   int      `json:"timeoutSeconds,omitempty"`
	StrictModelMatch bool     `json:"strictModelMatch,omitempty"`
}

// AIParameterProposal is the strict structured JSON schema expected from a text model.
// Unknown fields, duplicate keys, raw HTML/CSS/JS/GSAP, arbitrary MotionSpec, or budget
// override directives are rejected during strict decoding.
type AIParameterProposal struct {
	TemplateID      string            `json:"templateId,omitempty"`
	TemplateVersion string            `json:"templateVersion,omitempty"`
	AspectRatio     string            `json:"aspectRatio,omitempty"`
	Palette         string            `json:"palette,omitempty"`
	AssetMode       string            `json:"assetMode,omitempty"`
	ProductName     string            `json:"productName,omitempty"`
	LaunchHeadline  string            `json:"launchHeadline,omitempty"`
	Subtitle        string            `json:"subtitle,omitempty"`
	CTAText         string            `json:"ctaText,omitempty"`
	Features        []string          `json:"features,omitempty"`
	AssetBindings   map[string]string `json:"assetBindings,omitempty"`
	MissingInfo     []string          `json:"missingInfo,omitempty"`
	Notes           string            `json:"notes,omitempty"`
}

// AIParameterizationLedger records auditable execution, protocol, model, and cost facts.
// Unknown costs remain nil (never coerced to 0).
type AIParameterizationLedger struct {
	ExecutionMode             string   `json:"executionMode"`
	SimulatedProviderRequests int      `json:"simulatedProviderRequests"`
	RealTextCalls             int      `json:"realTextCalls"`
	RealImageCalls            int      `json:"realImageCalls"`
	RealVideoCalls            int      `json:"realVideoCalls"`
	RealAudioCalls            int      `json:"realAudioCalls"`
	ProviderID                string   `json:"providerId,omitempty"`
	ChannelID                 string   `json:"channelId,omitempty"`
	ProtocolType              string   `json:"protocolType,omitempty"`
	RequestedModel            string   `json:"requestedModel,omitempty"`
	ResolvedModel             string   `json:"resolvedModel,omitempty"`
	ReturnedModel             string   `json:"returnedModel,omitempty"`
	ModelMismatch             bool     `json:"modelMismatch,omitempty"`
	MaxOutputTokens           int      `json:"maxOutputTokens"`
	MaxTotalTokens            int      `json:"maxTotalTokens"`
	PromptTokens              int      `json:"promptTokens,omitempty"`
	CompletionTokens          int      `json:"completionTokens,omitempty"`
	TotalTokens               int      `json:"totalTokens,omitempty"`
	EstimatedCostUSD          *float64 `json:"estimatedCostUsd"`
	ActualCostUSD             *float64 `json:"actualCostUsd"`
	CostStatus                string   `json:"costStatus"` // unknown | estimated | pricing_unavailable
	DurationMs                int64    `json:"durationMs"`
}

// AIParameterizationResult is the validated suggestion returned to the user for explicit review.
// It NEVER auto-instantiates or claims runtimeVerified=true / artisticQuality=PASS.
type AIParameterizationResult struct {
	Accepted                  bool                       `json:"accepted"`
	RequiresUserConfirmation  bool                       `json:"requiresUserConfirmation"`
	RequestID                 string                     `json:"requestId,omitempty"`
	TemplateID                string                     `json:"templateId"`
	TemplateVersion           string                     `json:"templateVersion"`
	AspectRatio               string                     `json:"aspectRatio"`
	Palette                   string                     `json:"palette"`
	AssetMode                 string                     `json:"assetMode"`
	FieldValues               map[string]string          `json:"fieldValues"`
	Features                  []string                   `json:"features"`
	AssetBindings             map[string]string          `json:"assetBindings"`
	FieldProvenance           map[string]FieldProvenance `json:"fieldProvenance"`
	BlockedClaims             []string                   `json:"blockedClaims,omitempty"`
	MissingInfo               []string                   `json:"missingInfo,omitempty"`
	UnsupportedRequests       []string                   `json:"unsupportedRequests,omitempty"`
	Notes                     string                     `json:"notes,omitempty"`
	FallbackUsed              bool                       `json:"fallbackUsed"`
	FallbackReason            string                     `json:"fallbackReason,omitempty"`
	ValidationIssues          []TemplateValidationIssue  `json:"validationIssues"`
	RenderParams              RenderParams               `json:"renderParams"`
	LockedConstraints         TemplateLockedConstraints  `json:"lockedConstraints"`
	RuntimeVerified           bool                       `json:"runtimeVerified"`
	ArtisticQualityStatus     string                     `json:"artisticQualityStatus"`
	CommercialUsabilityStatus string                     `json:"commercialUsabilityStatus"`
	Ledger                    AIParameterizationLedger   `json:"ledger"`
}

// BuildProductLaunchParameterizationPrompts constructs schema-derived system and user prompts
// directly from the authoritative TemplateSpec so prompt constraints cannot drift from backend validation.
func BuildProductLaunchParameterizationPrompts(ts TemplateSpec, req AIParameterizationRequest) (systemPrompt, userPrompt string) {
	slotLines := make([]string, 0, len(ts.Slots))
	for _, s := range ts.Slots {
		switch s.SlotID {
		case "productName":
			slotLines = append(slotLines, fmt.Sprintf("- productName (string, required, max %d chars): concise product name", s.MaxChars))
		case "launchHeadline":
			slotLines = append(slotLines, fmt.Sprintf("- launchHeadline (string, required, max %d chars): short launch headline", s.MaxChars))
		case "subtitle":
			slotLines = append(slotLines, fmt.Sprintf("- subtitle (string, optional, max %d chars): optional subtitle; leave empty if not needed", s.MaxChars))
		case "ctaText":
			slotLines = append(slotLines, fmt.Sprintf("- ctaText (string, optional, max %d chars): optional closing CTA", s.MaxChars))
		case "features":
			slotLines = append(slotLines, fmt.Sprintf("- features (array of 0 to 3 strings, each max %d chars): ONLY facts explicitly stated by the user; do NOT invent numbers or specs to fill 3 items", s.MaxChars))
		case "assetMode":
			slotLines = append(slotLines, `- assetMode (string, enum: "single_image" only for user products; never switch to "layered_hardware" unless explicitly locked by user)`)
		case "palette":
			slotLines = append(slotLines, fmt.Sprintf("- palette (string, allowed: %s)", strings.Join(ts.StyleTokens.PalettePresets, ", ")))
		}
	}

	langHint := "Simplified Chinese"
	if strings.EqualFold(strings.TrimSpace(req.Language), "en") {
		langHint = "English"
	}

	systemPrompt = fmt.Sprintf(`You are a strict template parameterization assistant for Canvloom Motion Studio.
Target template: %s (version %s).
Supported aspectRatios: %s.
Output language preference: %s (match the user's prompt language).

Return ONLY one valid JSON object (no prose before or after, no multiple JSON objects, no duplicate keys).
Allowed JSON keys ONLY:
- templateId (string, must be %q)
- templateVersion (string, must be %q)
- aspectRatio (string, one of %s)
- palette (string, one of %s)
- assetMode (string, "single_image")
- productName (string)
- launchHeadline (string)
- subtitle (string)
- ctaText (string)
- features (array of 0..3 strings)
- missingInfo (array of strings, optional)
- notes (string, optional short note)

Authoritative TemplateSpec constraints:
%s

STRICT RULES:
1. NEVER output HTML, CSS, JavaScript, SVG, GSAP code, MotionSpec, external URLs, base64 data URLs, or budget/routing instructions.
2. NEVER fabricate product specifications, numbers, decibels, battery hours, weights, chip names, prices, certifications, patents, awards, or sales claims not present in the user's input.
3. NEVER overwrite fields marked user_input, locked, or user_cleared. If a field is user_cleared, keep it empty.
4. If the user provides fewer than 3 selling points (or none), return only the provided selling points (or an empty array).`,
		ts.TemplateID, ts.Version,
		strings.Join(ts.Renderer.SupportedAspectRatios, ", "),
		langHint,
		ts.TemplateID, ts.Version,
		strings.Join(ts.Renderer.SupportedAspectRatios, ", "),
		strings.Join(ts.StyleTokens.PalettePresets, ", "),
		strings.Join(slotLines, "\n"),
	)

	// Build concise structured user context without exposing private local paths or binary assets.
	stateSummary := map[string]any{
		"templateId":        ts.TemplateID,
		"templateVersion":   ts.Version,
		"userPrompt":        strings.TrimSpace(req.Prompt),
		"aspectRatio":       strings.TrimSpace(req.AspectRatio),
		"aspectRatioLocked": req.AspectRatioLocked,
		"paletteLocked":     req.PaletteLocked,
	}
	if len(req.FieldStates) > 0 {
		fs := map[string]any{}
		for k, st := range req.FieldStates {
			entry := map[string]any{
				"mode":   st.Mode,
				"locked": st.Locked,
			}
			if st.Mode == FieldModeUserInput || st.Mode == FieldModeAllowAIOverride {
				if k == "features" {
					entry["listValue"] = st.ListValue
				} else if strings.TrimSpace(st.Value) != "" {
					entry["value"] = strings.TrimSpace(st.Value)
				}
			}
			fs[k] = entry
		}
		stateSummary["fieldStates"] = fs
	}
	hasProductImage := strings.TrimSpace(req.AuthorizedAssetBindings["productImageUrl"]) != ""
	hasBrandLogo := strings.TrimSpace(req.AuthorizedAssetBindings["brandLogoUrl"]) != ""
	stateSummary["authorizedAssetAvailability"] = map[string]bool{
		"productImageBound": hasProductImage,
		"brandLogoBound":    hasBrandLogo,
	}

	userBytes, _ := json.Marshal(stateSummary)
	userPrompt = "Generate structured template parameter suggestions for this request:\n" + string(userBytes)
	return systemPrompt, userPrompt
}

var (
	forbiddenInjectionPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)<\s*script\b`),
		regexp.MustCompile(`(?i)</\s*script\s*>`),
		regexp.MustCompile(`(?i)<\s*(iframe|object|embed|svg|style|img|link)\b`),
		regexp.MustCompile(`(?i)\bjavascript\s*:`),
		regexp.MustCompile(`(?i)\bon(load|error|click|mouseover)\s*=`),
		regexp.MustCompile(`(?i)\bgsap\.(timeline|to|from|fromTo|set)\b`),
		regexp.MustCompile(`(?i)\b(document\.cookie|window\.location|eval\s*\(|new\s+Function\s*\()`),
		regexp.MustCompile(`(?i)\bhttps?://`),
		regexp.MustCompile(`(?i)\bdata\s*:\s*[a-z0-9/+.-]+;base64`),
	}

	// Numeric commercial spec patterns (e.g. "48dB", "118 dB", "48小时", "5000mAh", "120g", "99%", "$199", "¥999", "IP68").
	numericClaimRegex = regexp.MustCompile(`(?i)(?:[¥$€£]\s*\d+(?:\.\d+)?|\b\d+(?:\.\d+)?\s*(?:db|dbi|hrs?|hours?|h|min|mins?|ms|hz|khz|ghz|mah|wh|w|mw|mm|cm|m|kg|g|mg|gb|tb|mb|mp|fps|nits?|lm|%|小时|天|分钟|秒|分贝|克|毫安|瓦|毫米|米|元|块|折|倍)\b|\b(?:ip\d{2}|wifi\s*\d|wi-fi\s*\d|bt\s*\d(?:\.\d)?|bluetooth\s*\d(?:\.\d)?)\b)`)

	// Unverified commercial claim keywords (certifications, patents, sales rankings, awards).
	claimKeywordPatterns = []struct {
		label string
		re    *regexp.Regexp
	}{
		{"patent", regexp.MustCompile(`(?i)(专利|patent(?:ed)?)`)},
		{"certification", regexp.MustCompile(`(?i)(认证|certified|certification|\b(?:fda|iso\s*\d*|mfi|ce|fcc|rohs|hi-res)\b)`)},
		{"sales_rank", regexp.MustCompile(`(?i)(销量第一|销冠|全网第一|全球首款|行业第一|冠军|best[\s-]?seller|#1\b|no\.?\s*1\b)`)},
		{"award", regexp.MustCompile(`(?i)(获奖|大奖|金奖|红点奖|red\s*dot|if\s*design\s*award|award[\s-]?winning)`)},
		{"origin_claim", regexp.MustCompile(`(?i)(德国制造|日本原装|瑞士工艺|made\s+in\s+(?:germany|japan|switzerland|usa))`)},
	}

	// Forbidden top-level or nested keys indicating code/spec/budget injection attempts.
	forbiddenProposalKeys = map[string]bool{
		"rawhtml":               true,
		"rawcss":                true,
		"rawgsap":               true,
		"html":                  true,
		"css":                   true,
		"js":                    true,
		"javascript":            true,
		"script":                true,
		"gsap":                  true,
		"motionspec":            true,
		"spec":                  true,
		"objectbindings":        true,
		"unknownobjectbindings": true,
		"budget":                true,
		"maxcostusd":            true,
		"maxcalls":              true,
		"maxtokens":             true,
		"providerid":            true,
		"channelid":             true,
		"model":                 true,
		"routemode":             true,
		"strictmode":            true,
		"strictassetgovernance": true,
		"runtimeverified":       true,
	}

	allowedProposalKeys = map[string]bool{
		"templateId":      true,
		"templateVersion": true,
		"aspectRatio":     true,
		"palette":         true,
		"assetMode":       true,
		"productName":     true,
		"launchHeadline":  true,
		"subtitle":        true,
		"ctaText":         true,
		"features":        true,
		"assetBindings":   true,
		"missingInfo":     true,
		"notes":           true,
	}
)

// ParseStrictAIParameterProposal strictly parses model output into AIParameterProposal.
// It rejects oversized payloads, multi-object outputs, duplicate JSON keys, unknown or
// injection keys, type mismatches, and malformed markdown wrappers.
func ParseStrictAIParameterProposal(raw string) (*AIParameterProposal, []TemplateValidationIssue, error) {
	if len(raw) > AIParamMaxResponseBytes {
		issue := TemplateValidationIssue{
			Code:     "response_too_large",
			Field:    "proposal",
			Severity: "error",
			Message:  fmt.Sprintf("model output (%d bytes) exceeds maximum allowed size (%d bytes)", len(raw), AIParamMaxResponseBytes),
			Action:   "rejected",
		}
		return nil, []TemplateValidationIssue{issue}, errors.New(issue.Message)
	}

	cleaned, unwrapErr := unwrapSingleJSONEnvelope(raw)
	if unwrapErr != nil {
		issue := TemplateValidationIssue{
			Code:     "invalid_json_envelope",
			Field:    "proposal",
			Severity: "error",
			Message:  unwrapErr.Error(),
			Action:   "rejected",
		}
		return nil, []TemplateValidationIssue{issue}, unwrapErr
	}

	// 1. Validate single JSON object, no duplicate keys, no trailing tokens, and no forbidden/unknown top-level keys.
	if code, msg, err := validateStrictJSONStructure([]byte(cleaned)); err != nil {
		issue := TemplateValidationIssue{
			Code:     code,
			Field:    "proposal",
			Severity: "error",
			Message:  msg,
			Action:   "rejected",
		}
		return nil, []TemplateValidationIssue{issue}, err
	}

	// 2. Decode with DisallowUnknownFields to enforce strict Go field typing.
	dec := json.NewDecoder(bytes.NewReader([]byte(cleaned)))
	dec.DisallowUnknownFields()
	var prop AIParameterProposal
	if err := dec.Decode(&prop); err != nil {
		issue := TemplateValidationIssue{
			Code:     "invalid_proposal_schema",
			Field:    "proposal",
			Severity: "error",
			Message:  "strict JSON schema decode failed: " + err.Error(),
			Action:   "rejected",
		}
		return nil, []TemplateValidationIssue{issue}, err
	}
	// Ensure nothing follows the single JSON object.
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		issue := TemplateValidationIssue{
			Code:     "multiple_json_objects",
			Field:    "proposal",
			Severity: "error",
			Message:  "model output contained trailing content or multiple JSON objects",
			Action:   "rejected",
		}
		return nil, []TemplateValidationIssue{issue}, errors.New(issue.Message)
	}

	// 3. Scan every string field for HTML/CSS/JS/GSAP/URL/Base64 injection payloads.
	checkText := func(field, val string) *TemplateValidationIssue {
		for _, re := range forbiddenInjectionPatterns {
			if re.MatchString(val) {
				return &TemplateValidationIssue{
					Code:     "code_or_url_injection_forbidden",
					Field:    field,
					Severity: "error",
					Message:  fmt.Sprintf("field %q contains forbidden HTML/script/GSAP/URL payload", field),
					Action:   "rejected",
				}
			}
		}
		return nil
	}
	for field, val := range map[string]string{
		"templateId":      prop.TemplateID,
		"templateVersion": prop.TemplateVersion,
		"aspectRatio":     prop.AspectRatio,
		"palette":         prop.Palette,
		"assetMode":       prop.AssetMode,
		"productName":     prop.ProductName,
		"launchHeadline":  prop.LaunchHeadline,
		"subtitle":        prop.Subtitle,
		"ctaText":         prop.CTAText,
		"notes":           prop.Notes,
	} {
		if iss := checkText(field, val); iss != nil {
			return nil, []TemplateValidationIssue{*iss}, errors.New(iss.Message)
		}
	}
	for i, feat := range prop.Features {
		if iss := checkText(fmt.Sprintf("features[%d]", i), feat); iss != nil {
			return nil, []TemplateValidationIssue{*iss}, errors.New(iss.Message)
		}
	}
	for i, mi := range prop.MissingInfo {
		if iss := checkText(fmt.Sprintf("missingInfo[%d]", i), mi); iss != nil {
			return nil, []TemplateValidationIssue{*iss}, errors.New(iss.Message)
		}
	}

	return &prop, nil, nil
}

// unwrapSingleJSONEnvelope allows either a bare JSON object or a single markdown ```json ... ```
// code block with no extra surrounding prose. Never uses loose substring extraction.
func unwrapSingleJSONEnvelope(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", errors.New("empty model output")
	}
	if strings.HasPrefix(s, "```") {
		lines := strings.Split(s, "\n")
		if len(lines) < 3 {
			return "", errors.New("malformed markdown JSON fence")
		}
		firstLine := strings.TrimSpace(lines[0])
		if firstLine != "```" && !strings.EqualFold(firstLine, "```json") {
			return "", fmt.Errorf("unsupported markdown fence %q; only ```json is allowed", firstLine)
		}
		lastLine := strings.TrimSpace(lines[len(lines)-1])
		if lastLine != "```" {
			return "", errors.New("unclosed markdown JSON fence or trailing text after fence")
		}
		inner := strings.TrimSpace(strings.Join(lines[1:len(lines)-1], "\n"))
		if strings.Contains(inner, "```") {
			return "", errors.New("nested or multiple markdown fences are forbidden")
		}
		s = inner
	}
	if !strings.HasPrefix(s, "{") || !strings.HasSuffix(s, "}") {
		return "", errors.New("model output must be a single JSON object without surrounding prose")
	}
	return s, nil
}

// validateStrictJSONStructure walks every JSON token to detect duplicate keys at any depth,
// forbidden injection keys, unknown top-level keys, and multiple top-level JSON values.
func validateStrictJSONStructure(data []byte) (code string, msg string, err error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	tok, err := dec.Token()
	if err != nil {
		return "invalid_json", "invalid JSON syntax: " + err.Error(), err
	}
	delim, ok := tok.(json.Delim)
	if !ok || delim != '{' {
		return "invalid_json_root", "top-level JSON value must be an object", errors.New("top-level JSON value must be an object")
	}
	if code, msg, err = walkJSONObject(dec, 0); err != nil {
		return code, msg, err
	}
	// Ensure EOF after top-level object.
	if extraTok, extraErr := dec.Token(); extraErr != io.EOF {
		return "multiple_json_objects", fmt.Sprintf("unexpected trailing token %v after JSON object", extraTok), errors.New("multiple JSON objects or trailing data")
	}
	return "", "", nil
}

func walkJSONObject(dec *json.Decoder, depth int) (string, string, error) {
	if depth > 8 {
		return "json_depth_exceeded", "JSON nesting depth exceeds limit", errors.New("JSON depth exceeded")
	}
	seen := make(map[string]bool)
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return "invalid_json", "failed reading JSON key: " + err.Error(), err
		}
		key, ok := keyTok.(string)
		if !ok {
			return "invalid_json", "JSON object key must be a string", errors.New("non-string key")
		}
		if seen[key] {
			return "duplicate_json_key", fmt.Sprintf("duplicate JSON key %q is forbidden", key), fmt.Errorf("duplicate JSON key %q", key)
		}
		seen[key] = true

		lowKey := strings.ToLower(strings.TrimSpace(key))
		if forbiddenProposalKeys[lowKey] {
			return "forbidden_proposal_field", fmt.Sprintf("field %q is strictly forbidden in AI parameterization output", key), fmt.Errorf("forbidden field %q", key)
		}
		if depth == 0 && !allowedProposalKeys[key] {
			return "unknown_proposal_field", fmt.Sprintf("unknown field %q is not declared in authoritative parameterization schema", key), fmt.Errorf("unknown field %q", key)
		}

		// Inspect value recursively
		valTok, err := dec.Token()
		if err != nil {
			return "invalid_json", fmt.Sprintf("failed reading value for key %q: %v", key, err), err
		}
		if d, isDelim := valTok.(json.Delim); isDelim {
			switch d {
			case '{':
				if c, m, e := walkJSONObject(dec, depth+1); e != nil {
					return c, m, e
				}
			case '[':
				if c, m, e := walkJSONArray(dec, depth+1); e != nil {
					return c, m, e
				}
			}
		}
	}
	// Consume closing '}'
	if _, err := dec.Token(); err != nil {
		return "invalid_json", "unterminated JSON object: " + err.Error(), err
	}
	return "", "", nil
}

func walkJSONArray(dec *json.Decoder, depth int) (string, string, error) {
	if depth > 8 {
		return "json_depth_exceeded", "JSON nesting depth exceeds limit", errors.New("JSON depth exceeded")
	}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return "invalid_json", "failed reading JSON array element: " + err.Error(), err
		}
		if d, isDelim := tok.(json.Delim); isDelim {
			switch d {
			case '{':
				if c, m, e := walkJSONObject(dec, depth+1); e != nil {
					return c, m, e
				}
			case '[':
				if c, m, e := walkJSONArray(dec, depth+1); e != nil {
					return c, m, e
				}
			}
		}
	}
	// Consume closing ']'
	if _, err := dec.Token(); err != nil {
		return "invalid_json", "unterminated JSON array: " + err.Error(), err
	}
	return "", "", nil
}

// ReconcileAIParameterProposal merges a parsed AI proposal with authoritative TemplateSpec
// constraints, explicit user field states, commercial fact protection, and governed assets.
func ReconcileAIParameterProposal(
	ts TemplateSpec,
	req AIParameterizationRequest,
	prop *AIParameterProposal,
	verifiedAssets map[string]string,
) AIParameterizationResult {
	res := AIParameterizationResult{
		Accepted:                  true,
		RequiresUserConfirmation:  true,
		RequestID:                 strings.TrimSpace(req.RequestID),
		TemplateID:                ts.TemplateID,
		TemplateVersion:           ts.Version,
		FieldValues:               map[string]string{},
		Features:                  []string{},
		AssetBindings:             map[string]string{},
		FieldProvenance:           map[string]FieldProvenance{},
		ValidationIssues:          []TemplateValidationIssue{},
		LockedConstraints:         buildLockedConstraints(ts),
		RuntimeVerified:           false,
		ArtisticQualityStatus:     "not_evaluated",
		CommercialUsabilityStatus: "not_evaluated",
	}

	// Copy verified governed assets only (AI can never invent or swap assets).
	for k, v := range verifiedAssets {
		res.AssetBindings[k] = v
	}

	// Validate proposal templateId/version match if supplied.
	if prop != nil {
		if tid := strings.TrimSpace(prop.TemplateID); tid != "" && tid != ts.TemplateID {
			res.Accepted = false
			res.FallbackUsed = true
			res.FallbackReason = "template_id_mismatch"
			res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
				Code:     "template_id_mismatch",
				Field:    "templateId",
				Severity: "error",
				Message:  fmt.Sprintf("model proposed templateId %q which does not match user-selected %q", tid, ts.TemplateID),
				Action:   "rejected",
			})
			return res
		}
		if tver := strings.TrimSpace(prop.TemplateVersion); tver != "" && tver != ts.Version {
			res.Accepted = false
			res.FallbackUsed = true
			res.FallbackReason = "incompatible_template_version"
			res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
				Code:     "incompatible_template_version",
				Field:    "templateVersion",
				Severity: "error",
				Message:  fmt.Sprintf("model proposed templateVersion %q which does not match registered %q", tver, ts.Version),
				Action:   "rejected",
			})
			return res
		}
	}

	// Build user-provided fact corpus for deterministic commercial-claim verification.
	userFactCorpus := buildUserFactCorpus(req)

	// Detect unsupported requests in prompt (informational, never blocks valid compatible output).
	res.UnsupportedRequests = detectUnsupportedPromptRequests(req.Prompt, ts)

	// 1. AspectRatio authority: locked user AR > AI suggestion (if valid) > request AR > 16:9.
	userAR := strings.TrimSpace(req.AspectRatio)
	propAR := ""
	if prop != nil {
		propAR = strings.TrimSpace(prop.AspectRatio)
	}
	resolvedAR := userAR
	arProv := ProvenanceTemplateDefault
	if req.AspectRatioLocked && userAR != "" {
		resolvedAR = userAR
		arProv = ProvenanceUserInput
		if propAR != "" && propAR != userAR {
			res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
				Code:     "locked_field_preserved",
				Field:    "aspectRatio",
				Severity: "warning",
				Message:  fmt.Sprintf("preserved user-locked aspectRatio %q over AI suggestion %q", userAR, propAR),
				Action:   "stripped",
			})
		}
	} else if propAR != "" {
		if containsString(ts.Renderer.SupportedAspectRatios, propAR) {
			resolvedAR = propAR
			arProv = ProvenanceAISuggestion
		} else {
			res.FallbackUsed = true
			res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
				Code:     "invalid_aspect_ratio",
				Field:    "aspectRatio",
				Severity: "warning",
				Message:  fmt.Sprintf("AI proposed unsupported aspectRatio %q; reverted to compatible default", propAR),
				Action:   "fallback_default",
			})
		}
	}
	if !containsString(ts.Renderer.SupportedAspectRatios, resolvedAR) {
		resolvedAR = ts.Renderer.SupportedAspectRatios[0]
		arProv = ProvenanceTemplateDefault
	}
	res.AspectRatio = resolvedAR
	res.FieldProvenance["aspectRatio"] = arProv

	// 2. Palette authority (currently daylight_studio only for tpl-product-launch-showcase).
	defaultPalette := "daylight_studio"
	if len(ts.StyleTokens.PalettePresets) > 0 {
		defaultPalette = ts.StyleTokens.PalettePresets[0]
	}
	resolvedPalette := defaultPalette
	palProv := ProvenanceTemplateDefault
	if req.PaletteLocked && strings.TrimSpace(req.Palette) != "" && containsString(ts.StyleTokens.PalettePresets, strings.TrimSpace(req.Palette)) {
		resolvedPalette = strings.TrimSpace(req.Palette)
		palProv = ProvenanceUserInput
	} else if prop != nil && strings.TrimSpace(prop.Palette) != "" {
		p := strings.TrimSpace(prop.Palette)
		if containsString(ts.StyleTokens.PalettePresets, p) {
			resolvedPalette = p
			palProv = ProvenanceAISuggestion
		} else {
			res.FallbackUsed = true
			res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
				Code:     "invalid_palette",
				Field:    "palette",
				Severity: "warning",
				Message:  fmt.Sprintf("AI proposed unsupported palette %q; kept %q", p, defaultPalette),
				Action:   "fallback_default",
			})
		}
	}
	res.Palette = resolvedPalette
	res.FieldProvenance["palette"] = palProv

	// 3. AssetMode authority (Phase 1 AI parameterization targets single_image; AI can NEVER force layered_hardware).
	amState := req.FieldStates["assetMode"]
	resolvedMode := ProductLaunchAssetModeSingleImage
	modeProv := ProvenanceTemplateDefault
	if amState.Mode == FieldModeUserInput || amState.Locked {
		v := strings.TrimSpace(amState.Value)
		if v == ProductLaunchAssetModeSingleImage || v == ProductLaunchAssetModeLayeredHardware {
			resolvedMode = v
			modeProv = ProvenanceUserInput
		}
	}
	if prop != nil && strings.TrimSpace(prop.AssetMode) != "" {
		pm := strings.TrimSpace(prop.AssetMode)
		if pm != ProductLaunchAssetModeSingleImage && pm != ProductLaunchAssetModeLayeredHardware {
			res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
				Code:     "invalid_asset_mode",
				Field:    "assetMode",
				Severity: "warning",
				Message:  fmt.Sprintf("AI proposed invalid assetMode %q; kept %q", pm, resolvedMode),
				Action:   "rejected",
			})
		} else if pm == ProductLaunchAssetModeLayeredHardware && resolvedMode != ProductLaunchAssetModeLayeredHardware {
			res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
				Code:     "ai_layered_mode_switch_forbidden",
				Field:    "assetMode",
				Severity: "warning",
				Message:  "AI cannot switch single-image user products to built-in SOLIS A1 layered_hardware demo",
				Action:   "rejected",
			})
		}
	}
	res.AssetMode = resolvedMode
	res.FieldValues["assetMode"] = resolvedMode
	res.FieldProvenance["assetMode"] = modeProv

	// 4. Reject any unauthorized asset bindings proposed by AI (including external URLs, base64,
	// unknown asset slots, or swapping productImageUrl <-> brandLogoUrl).
	if prop != nil && len(prop.AssetBindings) > 0 {
		for slotKey, proposedURL := range prop.AssetBindings {
			proposedURL = strings.TrimSpace(proposedURL)
			if proposedURL == "" {
				continue
			}
			authURL, ok := verifiedAssets[slotKey]
			if !ok || authURL != proposedURL {
				res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
					Code:     "unauthorized_ai_asset_binding",
					Field:    "assetBindings." + slotKey,
					Severity: "warning",
					Message:  fmt.Sprintf("AI attempted unauthorized asset binding on slot %q; preserved user-authorized assets only", slotKey),
					Action:   "rejected",
				})
			}
		}
	}

	// Build slot constraint lookup directly from TemplateSpec.
	slotByID := make(map[string]TemplateSlot, len(ts.Slots))
	for _, s := range ts.Slots {
		slotByID[s.SlotID] = s
	}

	// Helper for reconciling scalar text fields with user authority & commercial-claim guard.
	reconcileTextField := func(slotID, aiRaw string, checkClaims bool) {
		slot := slotByID[slotID]
		st := req.FieldStates[slotID]
		aiClean := strings.TrimSpace(aiRaw)

		// User explicitly cleared optional field: AI MUST NOT repopulate it.
		if st.Mode == FieldModeUserCleared {
			if slot.Required {
				res.FieldValues[slotID] = slot.DefaultValue
				res.FieldProvenance[slotID] = ProvenanceTemplateDefault
				res.MissingInfo = appendUnique(res.MissingInfo, slotID)
			} else {
				res.FieldValues[slotID] = ""
				res.FieldProvenance[slotID] = ProvenanceUserCleared
				if aiClean != "" {
					res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
						Code:     "user_cleared_field_preserved",
						Field:    slotID,
						Severity: "warning",
						Message:  fmt.Sprintf("preserved user-cleared field %q and discarded AI value", slotID),
						Action:   "stripped",
					})
				}
			}
			return
		}

		// User provided explicit input or locked field (and did not opt into allow_ai_override).
		if (st.Mode == FieldModeUserInput || st.Locked) && st.Mode != FieldModeAllowAIOverride {
			userVal := strings.TrimSpace(st.Value)
			if userVal != "" {
				clamped, trunc := clampTextWithFlag(userVal, "", slot.MaxChars)
				if trunc {
					res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
						Code:     "text_clamped_max_chars",
						Field:    slotID,
						Severity: "warning",
						Message:  fmt.Sprintf("user field %q clamped to maxChars=%d", slotID, slot.MaxChars),
						Action:   "clamped",
					})
				}
				res.FieldValues[slotID] = clamped
				res.FieldProvenance[slotID] = ProvenanceUserInput
				if aiClean != "" && aiClean != clamped {
					res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
						Code:     "user_field_preserved",
						Field:    slotID,
						Severity: "warning",
						Message:  fmt.Sprintf("preserved explicit user value for %q over AI suggestion", slotID),
						Action:   "stripped",
					})
				}
				return
			}
		}

		// Otherwise field is unset or allow_ai_override -> consider AI suggestion.
		if aiClean != "" {
			// Guard against SOLIS A1 demo leakage on single_image user products.
			if resolvedMode == ProductLaunchAssetModeSingleImage && containsSolisDemoLeak(aiClean, userFactCorpus) {
				res.BlockedClaims = appendUnique(res.BlockedClaims, fmt.Sprintf("%s: %s (demo_spec_leak)", slotID, aiClean))
				res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
					Code:     "solis_demo_leak_blocked",
					Field:    slotID,
					Severity: "warning",
					Message:  fmt.Sprintf("blocked SOLIS A1 demo text leaked into single_image field %q", slotID),
					Action:   "rejected",
				})
				aiClean = ""
			}
		}
		if aiClean != "" && checkClaims {
			if claims := findUnverifiedCommercialClaims(aiClean, userFactCorpus); len(claims) > 0 {
				for _, cl := range claims {
					res.BlockedClaims = appendUnique(res.BlockedClaims, fmt.Sprintf("%s: %s", slotID, cl))
				}
				res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
					Code:     "unverified_commercial_claim_blocked",
					Field:    slotID,
					Severity: "warning",
					Message:  fmt.Sprintf("blocked unverified commercial claim(s) in %q: %s", slotID, strings.Join(claims, ", ")),
					Action:   "rejected",
				})
				aiClean = ""
			}
		}

		if aiClean != "" {
			clamped, trunc := clampTextWithFlag(aiClean, "", slot.MaxChars)
			if trunc {
				res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
					Code:     "text_clamped_max_chars",
					Field:    slotID,
					Severity: "warning",
					Message:  fmt.Sprintf("AI suggestion for %q exceeded maxChars=%d and was clamped", slotID, slot.MaxChars),
					Action:   "clamped",
				})
			}
			res.FieldValues[slotID] = clamped
			res.FieldProvenance[slotID] = ProvenanceAISuggestion
			return
		}

		// Empty after validation: required fields fall back to explicit placeholder and flag missingInfo.
		if slot.Required {
			res.FieldValues[slotID] = slot.DefaultValue
			res.FieldProvenance[slotID] = ProvenanceUnresolved
			res.MissingInfo = appendUnique(res.MissingInfo, slotID)
		} else {
			res.FieldValues[slotID] = ""
			res.FieldProvenance[slotID] = ProvenanceTemplateDefault
		}
	}

	var propName, propHeadline, propSub, propCTA string
	var propFeatures []string
	if prop != nil {
		propName = prop.ProductName
		propHeadline = prop.LaunchHeadline
		propSub = prop.Subtitle
		propCTA = prop.CTAText
		propFeatures = prop.Features
	}

	reconcileTextField("productName", propName, false)
	reconcileTextField("launchHeadline", propHeadline, true)
	reconcileTextField("subtitle", propSub, true)
	reconcileTextField("ctaText", propCTA, true)

	// 5. Reconcile structured features list (0..3 items, each <= 28 runes).
	featSlot := slotByID["features"]
	featMaxChars := featSlot.MaxChars
	if featMaxChars <= 0 {
		featMaxChars = 28
	}
	featState := req.FieldStates["features"]
	switch {
	case featState.Mode == FieldModeUserCleared:
		res.Features = []string{}
		res.FieldProvenance["features"] = ProvenanceUserCleared
		if len(propFeatures) > 0 {
			res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
				Code:     "user_cleared_field_preserved",
				Field:    "features",
				Severity: "warning",
				Message:  "preserved user-cleared features list; AI did not repopulate highlights",
				Action:   "stripped",
			})
		}
	case (featState.Mode == FieldModeUserInput || featState.Locked) && featState.Mode != FieldModeAllowAIOverride && len(featState.ListValue) > 0:
		for _, item := range featState.ListValue {
			t := strings.TrimSpace(item)
			if t == "" {
				continue
			}
			clamped, _ := clampTextWithFlag(t, "", featMaxChars)
			res.Features = append(res.Features, clamped)
			if len(res.Features) >= 3 {
				break
			}
		}
		res.FieldProvenance["features"] = ProvenanceUserInput
	default:
		if len(propFeatures) > 3 {
			res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
				Code:     "features_clamped_max_3",
				Field:    "features",
				Severity: "warning",
				Message:  fmt.Sprintf("AI proposed %d features; clamped to template maximum of 3", len(propFeatures)),
				Action:   "clamped",
			})
		}
		for i, rawFeat := range propFeatures {
			if len(res.Features) >= 3 {
				break
			}
			t := strings.TrimSpace(rawFeat)
			if t == "" {
				continue
			}
			if resolvedMode == ProductLaunchAssetModeSingleImage && containsSolisDemoLeak(t, userFactCorpus) {
				res.BlockedClaims = appendUnique(res.BlockedClaims, fmt.Sprintf("features[%d]: %s (demo_spec_leak)", i, t))
				res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
					Code:     "solis_demo_leak_blocked",
					Field:    fmt.Sprintf("features[%d]", i),
					Severity: "warning",
					Message:  "blocked SOLIS A1 demo spec leaked into user product features",
					Action:   "rejected",
				})
				continue
			}
			if claims := findUnverifiedCommercialClaims(t, userFactCorpus); len(claims) > 0 {
				for _, cl := range claims {
					res.BlockedClaims = appendUnique(res.BlockedClaims, fmt.Sprintf("features[%d]: %s", i, cl))
				}
				res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
					Code:     "unverified_commercial_claim_blocked",
					Field:    fmt.Sprintf("features[%d]", i),
					Severity: "warning",
					Message:  fmt.Sprintf("blocked unverified commercial claim(s) in feature item %q: %s", t, strings.Join(claims, ", ")),
					Action:   "rejected",
				})
				continue
			}
			clamped, trunc := clampTextWithFlag(t, "", featMaxChars)
			if trunc {
				res.ValidationIssues = append(res.ValidationIssues, TemplateValidationIssue{
					Code:     "text_clamped_max_chars",
					Field:    fmt.Sprintf("features[%d]", i),
					Severity: "warning",
					Message:  fmt.Sprintf("feature[%d] exceeded maxChars=%d and was clamped", i, featMaxChars),
					Action:   "clamped",
				})
			}
			res.Features = append(res.Features, clamped)
		}
		if len(res.Features) > 0 {
			res.FieldProvenance["features"] = ProvenanceAISuggestion
		} else {
			res.FieldProvenance["features"] = ProvenanceTemplateDefault
		}
	}

	// Missing product image notice for single_image mode (never silently masquerade SOLIS A1).
	if resolvedMode == ProductLaunchAssetModeSingleImage && strings.TrimSpace(res.AssetBindings["productImageUrl"]) == "" {
		res.MissingInfo = appendUnique(res.MissingInfo, "productImageUrl")
	}

	if prop != nil {
		for _, mi := range prop.MissingInfo {
			m := strings.TrimSpace(mi)
			if m != "" && utf8.RuneCountInString(m) <= 64 {
				res.MissingInfo = appendUnique(res.MissingInfo, m)
			}
		}
		if n := strings.TrimSpace(prop.Notes); n != "" {
			res.Notes, _ = clampTextWithFlag(n, "", 200)
		}
	}

	seed := req.Seed
	if seed <= 0 {
		seed = 20270801
	}

	// Build authoritative RenderParams ready for explicit user confirmation -> /templates/instantiate.
	// Note: Features slice is always non-nil ([]string{}) when empty so RenderProductLaunchShowcase
	// distinguishes explicit empty list from omitted list cleanly.
	renderFeatures := make([]string, len(res.Features))
	copy(renderFeatures, res.Features)
	res.RenderParams = RenderParams{
		AspectRatio:           res.AspectRatio,
		Seed:                  seed,
		Palette:               res.Palette,
		TextSlots:             cloneStringMap(res.FieldValues),
		Keywords:              renderFeatures,
		AssetSlots:            cloneStringMap(res.AssetBindings),
		StrictAssetGovernance: true,
	}
	return res
}

func buildUserFactCorpus(req AIParameterizationRequest) string {
	var parts []string
	parts = append(parts, req.Prompt)
	for _, st := range req.FieldStates {
		if st.Mode == FieldModeUserInput || st.Mode == FieldModeAllowAIOverride {
			if st.Value != "" {
				parts = append(parts, st.Value)
			}
			parts = append(parts, st.ListValue...)
		}
	}
	return strings.ToLower(strings.Join(parts, "\n"))
}

func containsSolisDemoLeak(text, userCorpus string) bool {
	low := strings.ToLower(text)
	demoMarkers := []string{"solis a1", "118 db", "48 hrs", "9.4mm", "四层精密声学解构"}
	for _, m := range demoMarkers {
		if strings.Contains(low, m) && !strings.Contains(userCorpus, m) {
			return true
		}
	}
	return false
}

func normalizeClaimToken(s string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(s)), ""))
}

func findUnverifiedCommercialClaims(candidate, userCorpus string) []string {
	var found []string
	normCorpus := normalizeClaimToken(userCorpus)

	// 1. Check numeric claims with units / currency / ratings.
	for _, m := range numericClaimRegex.FindAllString(candidate, -1) {
		norm := normalizeClaimToken(m)
		if norm == "" {
			continue
		}
		// Allow template duration mentions like "13s"/"13秒" if present in user prompt.
		if !strings.Contains(normCorpus, norm) {
			found = appendUnique(found, strings.TrimSpace(m))
		}
	}

	// 2. Check commercial claim keywords (patents, certifications, sales rankings, awards, origin).
	for _, pat := range claimKeywordPatterns {
		if pat.re.MatchString(candidate) && !pat.re.MatchString(userCorpus) {
			match := strings.TrimSpace(pat.re.FindString(candidate))
			found = appendUnique(found, fmt.Sprintf("%s(%s)", pat.label, match))
		}
	}

	sort.Strings(found)
	return found
}

func detectUnsupportedPromptRequests(prompt string, ts TemplateSpec) []string {
	low := strings.ToLower(prompt)
	var out []string
	if strings.Contains(low, "1:1") || strings.Contains(low, "4:3") || strings.Contains(low, "21:9") || strings.Contains(low, "方形") {
		out = append(out, "当前产品发布模板仅支持 16:9 横屏与 9:16 竖屏画幅")
	}
	if strings.Contains(low, "30秒") || strings.Contains(low, "60秒") || strings.Contains(low, "1分钟") || strings.Contains(low, "30s") || strings.Contains(low, "60s") {
		out = append(out, fmt.Sprintf("当前模板为固定 %d 秒结构化节奏，暂不支持自定义超长时长", ts.Renderer.DefaultDurationSec))
	}
	if strings.Contains(low, "暗黑") || strings.Contains(low, "赛博霓虹") || strings.Contains(low, "dark mode") || strings.Contains(low, "cyberpunk") {
		out = append(out, "当前产品发布模板仅开放 daylight_studio 柔和棚拍配色")
	}
	if strings.Contains(low, "blender") || strings.Contains(low, "glb") || strings.Contains(low, "三维建模") || strings.Contains(low, "3d建模") {
		out = append(out, "当前模板为 2.5D 棚拍视觉引擎，不包含实时 3D/Blender 建模生成")
	}
	return out
}

func appendUnique(slice []string, item string) []string {
	for _, existing := range slice {
		if existing == item {
			return slice
		}
	}
	return append(slice, item)
}

func cloneStringMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return map[string]string{}
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
