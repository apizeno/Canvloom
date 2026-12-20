package router

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/apizeno/Canvloom/internal/model"
	"github.com/apizeno/Canvloom/internal/protocol"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/openai"
	"github.com/apizeno/Canvloom/internal/provider"
)

var (
	ErrNoRouteAvailable = errors.New("no enabled model route available for this modality")
	ErrAmbiguousRoute   = errors.New("ambiguous model route: multiple enabled channels match")
)

// Request describes a node's routing requirements.
type Request struct {
	Modality   string // text | image | audio | video
	RouteMode  string // manual | auto
	ProviderID string
	ChannelID  string
	ModelID    string
}

// Decision captures the resolved concrete provider, channel, model ID, and decrypted config.
type Decision struct {
	RouteMode       string
	ProviderID      string
	ChannelID       string
	ProviderModelID string
	LogicalModelID  string
	ProtocolType    string
	ChannelConfig   protocol.ChannelConfig
}

// Engine resolves Manual and Priority AUTO routes across registered models and provider channels.
type Engine struct {
	models    *model.Service
	providers *provider.Service
}

func NewEngine(models *model.Service, providers *provider.Service) *Engine {
	return &Engine{
		models:    models,
		providers: providers,
	}
}

// Resolve selects an authorized provider channel and concrete model ID.
func (e *Engine) Resolve(ctx context.Context, req Request) (*Decision, error) {
	mode := strings.ToLower(strings.TrimSpace(req.RouteMode))
	if mode == "" {
		mode = "manual"
	}
	modality := strings.ToLower(strings.TrimSpace(req.Modality))
	if modality == "" {
		modality = "text"
	}
	wantedProto := protocolForModality(modality)

	if mode == "auto" {
		candidates, err := e.models.List(ctx, modality)
		if err != nil {
			return nil, err
		}
		for _, m := range candidates {
			if !m.Enabled {
				continue
			}
			resolvedChID, cfg, protoType, err := e.providers.ResolveChannelWithID(ctx, m.ProviderID, m.ChannelID, wantedProto)
			if err != nil || !isProtocolCompatibleWithModality(protoType, modality) {
				// Skip disabled or incompatible provider/channel and try next priority candidate.
				continue
			}
			return &Decision{
				RouteMode:       "auto",
				ProviderID:      m.ProviderID,
				ChannelID:       resolvedChID,
				ProviderModelID: m.ProviderModelID,
				LogicalModelID:  m.ID,
				ProtocolType:    protoType,
				ChannelConfig:   cfg,
			}, nil
		}
		return nil, fmt.Errorf("%w: %s (register and enable a %s model in Model Registry)", ErrNoRouteAvailable, modality, modality)
	}

	// Manual route
	provID := strings.TrimSpace(req.ProviderID)
	modelID := strings.TrimSpace(req.ModelID)
	chID := strings.TrimSpace(req.ChannelID)
	if provID == "" {
		return nil, errors.New("providerId is required in manual route mode")
	}
	if modelID == "" {
		return nil, errors.New("model is required in manual route mode")
	}

	// 1. Explicit channelId takes precedence and validates ownership, enabled status, and modality compatibility.
	if chID != "" {
		resolvedChID, cfg, protoType, err := e.providers.ResolveChannelWithID(ctx, provID, chID, wantedProto)
		if err != nil {
			return nil, err
		}
		if !isProtocolCompatibleWithModality(protoType, modality) {
			return nil, fmt.Errorf("channel %s protocol %q is incompatible with modality %q", resolvedChID, protoType, modality)
		}
		return &Decision{
			RouteMode:       "manual",
			ProviderID:      provID,
			ChannelID:       resolvedChID,
			ProviderModelID: modelID,
			ProtocolType:    protoType,
			ChannelConfig:   cfg,
		}, nil
	}

	// 2. P0-10 & P1-22: When channelId is omitted, prefer enabled registered models matching (providerId, modality, model)
	// so models bound to non-default channels route to their actual channel.
	// If the model registry lookup fails, or if the model IS registered under this provider/modality but disabled or
	// bound to a disabled/unavailable channel, fail closed instead of silently switching protocols.
	if e.models != nil {
		candidates, listErr := e.models.List(ctx, modality)
		if listErr != nil {
			return nil, fmt.Errorf("model registry lookup failed: %w", listErr)
		}
		type resolvedMatch struct {
			model        model.Model
			resolvedChID string
			protoType    string
			cfg          protocol.ChannelConfig
		}
		var matches []resolvedMatch
		seenCh := map[string]bool{}
		registeredMatched := 0
		var lastRegisteredErr error
		for _, m := range candidates {
			if m.ProviderID != provID {
				continue
			}
			if !strings.EqualFold(strings.TrimSpace(m.ProviderModelID), modelID) &&
				m.ID != modelID &&
				!strings.EqualFold(strings.TrimSpace(m.DisplayName), modelID) {
				continue
			}
			registeredMatched++
			if !m.Enabled {
				lastRegisteredErr = fmt.Errorf("registered model %q is disabled", m.ProviderModelID)
				continue
			}
			resolvedChID, cfg, protoType, chErr := e.providers.ResolveChannelWithID(ctx, provID, m.ChannelID, wantedProto)
			if chErr != nil {
				lastRegisteredErr = chErr
				continue
			}
			if !isProtocolCompatibleWithModality(protoType, modality) {
				lastRegisteredErr = fmt.Errorf("channel %s protocol %q is incompatible with modality %q", resolvedChID, protoType, modality)
				continue
			}
			if seenCh[resolvedChID] {
				continue
			}
			seenCh[resolvedChID] = true
			matches = append(matches, resolvedMatch{
				model:        m,
				resolvedChID: resolvedChID,
				protoType:    protoType,
				cfg:          cfg,
			})
		}
		if len(matches) == 1 {
			hit := matches[0]
			return &Decision{
				RouteMode:       "manual",
				ProviderID:      provID,
				ChannelID:       hit.resolvedChID,
				ProviderModelID: hit.model.ProviderModelID,
				LogicalModelID:  hit.model.ID,
				ProtocolType:    hit.protoType,
				ChannelConfig:   hit.cfg,
			}, nil
		}
		if len(matches) > 1 {
			// Candidates are ordered by priority ASC; if the top match has strictly higher priority
			// (smaller priority number), pick it deterministically; if tied across distinct protocols, fail closed.
			topPriority := matches[0].model.Priority
			tiedProtos := map[string]bool{matches[0].protoType: true}
			tiedCount := 1
			for _, m := range matches[1:] {
				if m.model.Priority == topPriority {
					tiedCount++
					tiedProtos[m.protoType] = true
				}
			}
			if tiedCount == 1 || len(tiedProtos) == 1 {
				hit := matches[0]
				return &Decision{
					RouteMode:       "manual",
					ProviderID:      provID,
					ChannelID:       hit.resolvedChID,
					ProviderModelID: hit.model.ProviderModelID,
					LogicalModelID:  hit.model.ID,
					ProtocolType:    hit.protoType,
					ChannelConfig:   hit.cfg,
				}, nil
			}
			return nil, fmt.Errorf("%w for provider %s model %q across protocols (specify channelId explicitly)", ErrAmbiguousRoute, provID, modelID)
		}
		if registeredMatched > 0 {
			if lastRegisteredErr == nil {
				lastRegisteredErr = ErrNoRouteAvailable
			}
			return nil, fmt.Errorf("registered model %q cannot route to its bound channel (refusing silent protocol fallback): %w", modelID, lastRegisteredErr)
		}
	}

	// 3. Unregistered BYOK model fallback: resolve by default modality protocol and record actual resolved channelId.
	resolvedChID, cfg, protoType, err := e.providers.ResolveChannelWithID(ctx, provID, "", wantedProto)
	if err != nil {
		return nil, err
	}
	if !isProtocolCompatibleWithModality(protoType, modality) {
		return nil, fmt.Errorf("resolved channel %s protocol %q is incompatible with modality %q", resolvedChID, protoType, modality)
	}

	return &Decision{
		RouteMode:       "manual",
		ProviderID:      provID,
		ChannelID:       resolvedChID,
		ProviderModelID: modelID,
		ProtocolType:    protoType,
		ChannelConfig:   cfg,
	}, nil
}

func isProtocolCompatibleWithModality(protoType, modality string) bool {
	p := strings.ToLower(strings.TrimSpace(protoType))
	switch strings.ToLower(strings.TrimSpace(modality)) {
	case "image":
		return p == openai.ProtocolImagesGenerate || p == "fal.queue"
	case "audio":
		return p == openai.ProtocolAudioSpeech
	case "video":
		return p == openai.ProtocolVideos || p == "fal.queue"
	default: // text
		return p == openai.ProtocolChat || p == openai.ProtocolResponses || p == "anthropic.messages" || p == "gemini.generate"
	}
}

func protocolForModality(modality string) string {
	switch strings.ToLower(strings.TrimSpace(modality)) {
	case "image":
		return openai.ProtocolImagesGenerate
	case "audio":
		return openai.ProtocolAudioSpeech
	case "video":
		return openai.ProtocolVideos
	default:
		return openai.ProtocolChat
	}
}
