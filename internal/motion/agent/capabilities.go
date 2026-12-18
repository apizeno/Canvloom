package agent

import "strings"

// ModelCapabilities describes provider/model limits and feature support used by
// BudgetPlanner to intersect requested budgets with real provider capabilities (Q1-02).
// Unknown capabilities are handled conservatively rather than assuming universal high limits.
type ModelCapabilities struct {
	ModelID                  string `json:"modelId"`
	ProtocolType             string `json:"protocolType,omitempty"`
	ContextWindow            int    `json:"contextWindow"`
	MaxOutputTokens          int    `json:"maxOutputTokens"`
	SupportsStructuredOutput bool   `json:"supportsStructuredOutput"`
	SupportsTools            bool   `json:"supportsTools"`
	SupportsStreaming        bool   `json:"supportsStreaming"`
	SupportsVision           bool   `json:"supportsVision"`
	VisionEnabled            *bool  `json:"visionEnabled,omitempty"` // explicit true/false override (allows disabling vision on inferred VLM)
	SupportsVideoInput       bool   `json:"supportsVideoInput"`
	SupportsImageGen         bool   `json:"supportsImageGen"`
	SupportsAudioGen         bool   `json:"supportsAudioGen"`
	SupportsReasoning        bool   `json:"supportsReasoning"`
	ReasoningControlMode     string `json:"reasoningControlMode,omitempty"` // "level" | "budget" | "" (unsupported)
	SharedReasoningOutputCap bool   `json:"sharedReasoningOutputCap,omitempty"`
	BillingObservable        bool   `json:"billingObservable"`
	Source                   string `json:"source"` // explicit | inferred | conservative_default
}

// ResolveModelCapabilities returns a conservative capability profile for the model/protocol,
// applying any explicit caller overrides.
func ResolveModelCapabilities(modelID, protocolType string, override *ModelCapabilities) ModelCapabilities {
	m := strings.ToLower(strings.TrimSpace(modelID))
	p := strings.ToLower(strings.TrimSpace(protocolType))

	// Conservative default for unknown OpenAI-compatible or local models.
	caps := ModelCapabilities{
		ModelID:                  strings.TrimSpace(modelID),
		ProtocolType:             strings.TrimSpace(protocolType),
		ContextWindow:            32768,
		MaxOutputTokens:          16384,
		SupportsStructuredOutput: true,
		SupportsTools:            true,
		SupportsStreaming:        true,
		SupportsVision:           false,
		SupportsVideoInput:       false,
		SupportsImageGen:         false,
		SupportsAudioGen:         false,
		SupportsReasoning:        false,
		BillingObservable:        false,
		Source:                   "conservative_default",
	}

	switch {
	case strings.Contains(m, "gpt-6") || strings.Contains(m, "gpt-5") || strings.Contains(m, "o3") || strings.Contains(m, "o4"):
		caps.ContextWindow = 200000
		caps.MaxOutputTokens = 32768
		caps.SupportsVision = true
		caps.SupportsReasoning = true
		caps.Source = "inferred"
	case strings.Contains(m, "gpt-4.1") || strings.Contains(m, "gpt-4o"):
		caps.ContextWindow = 128000
		caps.MaxOutputTokens = 16384
		caps.SupportsVision = true
		caps.Source = "inferred"
	case strings.Contains(m, "claude-4") || strings.Contains(m, "claude-3-7") || strings.Contains(m, "claude-sonnet-4") || strings.Contains(m, "claude-opus-4"):
		caps.ContextWindow = 200000
		caps.MaxOutputTokens = 32768
		caps.SupportsVision = true
		caps.SupportsReasoning = true
		caps.Source = "inferred"
	case strings.Contains(m, "claude-3"):
		caps.ContextWindow = 200000
		caps.MaxOutputTokens = 8192
		caps.SupportsVision = true
		caps.Source = "inferred"
	case strings.Contains(m, "gemini-3") || strings.Contains(m, "gemini-4"):
		caps.ContextWindow = 1000000
		caps.MaxOutputTokens = 32768
		caps.SupportsVision = true
		caps.SupportsVideoInput = true
		caps.SupportsReasoning = true
		caps.ReasoningControlMode = "level"
		caps.SharedReasoningOutputCap = true
		caps.Source = "inferred"
	case strings.Contains(m, "gemini-2.5"):
		caps.ContextWindow = 1000000
		caps.MaxOutputTokens = 32768
		caps.SupportsVision = true
		caps.SupportsVideoInput = true
		caps.SupportsReasoning = true
		caps.ReasoningControlMode = "budget"
		caps.SharedReasoningOutputCap = true
		caps.Source = "inferred"
	case strings.Contains(m, "gemini-2.0") || strings.Contains(m, "gemini-1.5"):
		caps.ContextWindow = 1000000
		caps.MaxOutputTokens = 8192
		caps.SupportsVision = true
		caps.SupportsVideoInput = true
		caps.Source = "inferred"
	case strings.Contains(m, "deepseek-r1") || strings.Contains(m, "deepseek-reasoner"):
		caps.ContextWindow = 64000
		caps.MaxOutputTokens = 16384
		caps.SupportsReasoning = true
		caps.Source = "inferred"
	case strings.Contains(m, "deepseek"):
		caps.ContextWindow = 64000
		caps.MaxOutputTokens = 8192
		caps.Source = "inferred"
	}

	if p == "openai.responses" {
		caps.SupportsStreaming = true
		caps.SupportsStructuredOutput = true
	}

	if override != nil {
		if override.ContextWindow > 0 {
			caps.ContextWindow = override.ContextWindow
		}
		if override.MaxOutputTokens > 0 {
			caps.MaxOutputTokens = override.MaxOutputTokens
		}
		caps.SupportsStructuredOutput = override.SupportsStructuredOutput || caps.SupportsStructuredOutput
		caps.SupportsTools = override.SupportsTools || caps.SupportsTools
		if override.VisionEnabled != nil {
			caps.SupportsVision = *override.VisionEnabled
		} else if override.SupportsVision {
			caps.SupportsVision = true
		}
		caps.SupportsVideoInput = override.SupportsVideoInput || caps.SupportsVideoInput
		caps.SupportsReasoning = override.SupportsReasoning || caps.SupportsReasoning
		if strings.TrimSpace(override.ReasoningControlMode) != "" {
			caps.ReasoningControlMode = strings.ToLower(strings.TrimSpace(override.ReasoningControlMode))
		}
		if override.SharedReasoningOutputCap {
			caps.SharedReasoningOutputCap = true
		}
		caps.BillingObservable = override.BillingObservable || caps.BillingObservable
		caps.Source = "explicit"
	}

	return caps
}
