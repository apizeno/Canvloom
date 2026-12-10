package protocol

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// URLMode defines how a protocol path is combined with a provider's Base URL.
type URLMode string

const (
	ModeRoot   URLMode = "root"   // Append full versioned path (e.g., /v1/chat/completions)
	ModePrefix URLMode = "prefix" // Base URL already contains version prefix (e.g., /v1); append relative path
	ModeCustom URLMode = "custom" // Use Base URL directly as the final endpoint URL
)

// EndpointSpec describes a protocol operation's full and relative paths.
type EndpointSpec struct {
	FullPath     string
	RelativePath string
}

var (
	OpenAIChatEndpoint        = EndpointSpec{FullPath: "/v1/chat/completions", RelativePath: "/chat/completions"}
	OpenAIResponsesEndpoint   = EndpointSpec{FullPath: "/v1/responses", RelativePath: "/responses"}
	OpenAIModelsEndpoint      = EndpointSpec{FullPath: "/v1/models", RelativePath: "/models"}
	OpenAIImagesEndpoint      = EndpointSpec{FullPath: "/v1/images/generations", RelativePath: "/images/generations"}
	OpenAIImageEditsEndpoint  = EndpointSpec{FullPath: "/v1/images/edits", RelativePath: "/images/edits"}
	OpenAIAudioSpeechEndpoint = EndpointSpec{FullPath: "/v1/audio/speech", RelativePath: "/audio/speech"}
	OpenAIVideosEndpoint      = EndpointSpec{FullPath: "/v1/videos", RelativePath: "/videos"}

	AnthropicMessagesEndpoint = EndpointSpec{FullPath: "/v1/messages", RelativePath: "/messages"}
	GeminiStreamEndpoint      = EndpointSpec{FullPath: "/v1beta/models/{model}:streamGenerateContent", RelativePath: "/models/{model}:streamGenerateContent"}
	GeminiModelsEndpoint      = EndpointSpec{FullPath: "/v1beta/models", RelativePath: "/models"}
	FalQueueEndpoint          = EndpointSpec{FullPath: "/{model}", RelativePath: "/{model}"}
)

// EndpointSpecForProtocol returns the primary endpoint spec for a known protocol type.
func EndpointSpecForProtocol(protocolType string) EndpointSpec {
	switch protocolType {
	case "openai.chat":
		return OpenAIChatEndpoint
	case "openai.responses":
		return OpenAIResponsesEndpoint
	case "openai.images.generate":
		return OpenAIImagesEndpoint
	case "openai.audio.speech":
		return OpenAIAudioSpeechEndpoint
	case "openai.videos":
		return OpenAIVideosEndpoint
	case "anthropic.messages":
		return AnthropicMessagesEndpoint
	case "gemini.generate":
		return GeminiStreamEndpoint
	case "fal.queue":
		return FalQueueEndpoint
	default:
		return OpenAIChatEndpoint
	}
}

// BuildModelEndpointURL resolves an endpoint template containing `{model}` with safe path escaping.
func BuildModelEndpointURL(rawBaseURL string, mode URLMode, spec EndpointSpec, model string) (string, error) {
	escaped := url.PathEscape(strings.TrimSpace(model))
	// Preserve slashes inside fal.ai model slugs like "fal-ai/flux/dev" while escaping unsafe chars.
	if strings.Contains(model, "/") {
		parts := strings.Split(strings.Trim(strings.TrimSpace(model), "/"), "/")
		for i, p := range parts {
			parts[i] = url.PathEscape(p)
		}
		escaped = strings.Join(parts, "/")
	}
	resolvedSpec := EndpointSpec{
		FullPath:     strings.ReplaceAll(spec.FullPath, "{model}", escaped),
		RelativePath: strings.ReplaceAll(spec.RelativePath, "{model}", escaped),
	}
	return BuildEndpointURL(rawBaseURL, mode, resolvedSpec)
}

// BuildEndpointURL resolves the final request URL using structured URL parsing.
func BuildEndpointURL(rawBaseURL string, mode URLMode, spec EndpointSpec) (string, error) {
	trimmed := strings.TrimSpace(rawBaseURL)
	if trimmed == "" {
		return "", errors.New("base URL is required")
	}

	u, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("invalid base URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("unsupported URL scheme %q (must be http or https)", u.Scheme)
	}
	if u.Host == "" {
		return "", errors.New("base URL must include a host")
	}

	if mode == "" {
		mode = ModeRoot
	}

	switch mode {
	case ModeCustom:
		return u.String(), nil
	case ModePrefix:
		u.Path = joinURLPath(u.Path, spec.RelativePath)
		return u.String(), nil
	case ModeRoot:
		u.Path = joinURLPath(u.Path, spec.FullPath)
		return u.String(), nil
	default:
		return "", fmt.Errorf("unsupported baseUrlMode %q", mode)
	}
}

func joinURLPath(basePath, suffix string) string {
	b := strings.TrimRight(basePath, "/")
	s := "/" + strings.TrimLeft(suffix, "/")
	if b == "" {
		return s
	}
	return b + s
}
