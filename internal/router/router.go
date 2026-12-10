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

var ErrNoRouteAvailable = errors.New("no enabled model route available for this modality")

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
	wantedProto := protocolForModality(req.Modality)

	if mode == "auto" {
		candidates, err := e.models.List(ctx, req.Modality)
		if err != nil {
			return nil, err
		}
		for _, m := range candidates {
			if !m.Enabled {
				continue
			}
			cfg, protoType, err := e.providers.ResolveChannelByProtocol(ctx, m.ProviderID, m.ChannelID, wantedProto)
			if err != nil {
				// Skip disabled provider/channel and try next priority candidate.
				continue
			}
			return &Decision{
				RouteMode:       "auto",
				ProviderID:      m.ProviderID,
				ChannelID:       m.ChannelID,
				ProviderModelID: m.ProviderModelID,
				LogicalModelID:  m.ID,
				ProtocolType:    protoType,
				ChannelConfig:   cfg,
			}, nil
		}
		return nil, fmt.Errorf("%w: %s (register and enable a %s model in Model Registry)", ErrNoRouteAvailable, req.Modality, req.Modality)
	}

	// Manual route
	if strings.TrimSpace(req.ProviderID) == "" {
		return nil, errors.New("providerId is required in manual route mode")
	}
	if strings.TrimSpace(req.ModelID) == "" {
		return nil, errors.New("model is required in manual route mode")
	}

	cfg, protoType, err := e.providers.ResolveChannelByProtocol(ctx, req.ProviderID, req.ChannelID, wantedProto)
	if err != nil {
		return nil, err
	}

	return &Decision{
		RouteMode:       "manual",
		ProviderID:      req.ProviderID,
		ChannelID:       req.ChannelID,
		ProviderModelID: strings.TrimSpace(req.ModelID),
		ProtocolType:    protoType,
		ChannelConfig:   cfg,
	}, nil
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
