package imagegen

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/protocol"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/fal"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/openai"
	"github.com/apizeno/Canvloom/internal/router"
	"github.com/apizeno/Canvloom/internal/usage"
)

// GenerateInput is the unified, provider-agnostic image generation / editing request
// shared by Canvas Image Nodes and Motion Agent Q7 tools.
type GenerateInput struct {
	ProjectID   string
	NodeID      string
	OwnerType   string // project_node | motion_run | motion_revision
	OwnerID     string
	UsageClass  string // production_asset | reference_only
	Source      string // generated | motion_q7_generated
	RouteMode   string // manual | auto
	ProviderID  string
	ChannelID   string
	Model       string
	Prompt      string
	Size        string
	Quality     string
	Count       int
	Background  string // auto | opaque | transparent
	InputImages []protocol.ImageInput
	MaskImage   *protocol.ImageInput
}

// GenerateOutput captures persisted local assets, honest model identity, usage, and ledger state.
type GenerateOutput struct {
	Decision       *router.Decision
	Asset          *asset.Asset
	Assets         []*asset.Asset
	RevisedPrompt  string
	ModelRequested string
	ModelReturned  string // Empty when upstream did not report model identity
	Usage          *protocol.ImageUsage
	LedgerStatus   string // succeeded | failed | rejected_by_gate | canceled | unknown | submission_uncertain
	DurationMs     int64
}

// Service provides shared image generation, SSRF-safe persistence, governance metadata,
// and unified usage accounting across Canvas and Motion Studio.
type Service struct {
	routing *router.Engine
	images  *openai.ImageAdapter
	fal     *fal.QueueAdapter
	assets  *asset.Service
	usage   *usage.Service
}

func NewService(
	routing *router.Engine,
	images *openai.ImageAdapter,
	falAdapter *fal.QueueAdapter,
	assets *asset.Service,
	usageSvc *usage.Service,
) *Service {
	return &Service{
		routing: routing,
		images:  images,
		fal:     falAdapter,
		assets:  assets,
		usage:   usageSvc,
	}
}

// Generate resolves the image route via existing router.Engine, invokes the protocol adapter,
// persists all returned images safely via asset.Service, writes governance metadata,
// registers transactional asset_refs when OwnerID is provided, and logs usage honestly.
func (s *Service) Generate(ctx context.Context, in GenerateInput) (*GenerateOutput, error) {
	if strings.TrimSpace(in.Prompt) == "" {
		return nil, errors.New("prompt is required")
	}
	if s.routing == nil || s.assets == nil {
		return nil, errors.New("image generation service is not fully configured")
	}

	decision, err := s.routing.Resolve(ctx, router.Request{
		Modality:   "image",
		RouteMode:  in.RouteMode,
		ProviderID: in.ProviderID,
		ChannelID:  in.ChannelID,
		ModelID:    in.Model,
	})
	if err != nil {
		return nil, err
	}

	usageClass := strings.TrimSpace(in.UsageClass)
	if usageClass == "" {
		usageClass = asset.UsageProductionAsset
	}
	source := strings.TrimSpace(in.Source)
	if source == "" {
		source = "generated"
	}

	imgReq := protocol.ImageRequest{
		Model:       decision.ProviderModelID,
		Prompt:      in.Prompt,
		Size:        in.Size,
		Quality:     in.Quality,
		Count:       in.Count,
		Background:  in.Background,
		InputImages: in.InputImages,
		MaskImage:   in.MaskImage,
	}

	start := time.Now()
	var imgRes *protocol.ImageResult
	switch decision.ProtocolType {
	case fal.ProtocolQueue:
		if s.fal == nil {
			return nil, errors.New("fal queue adapter unavailable")
		}
		imgRes, err = s.fal.GenerateImage(ctx, decision.ChannelConfig, imgReq)
	default:
		if s.images == nil {
			return nil, errors.New("openai image adapter unavailable")
		}
		imgRes, err = s.images.Generate(ctx, decision.ChannelConfig, imgReq)
	}
	durationMs := time.Since(start).Milliseconds()

	out := &GenerateOutput{
		Decision:       decision,
		ModelRequested: decision.ProviderModelID,
		DurationMs:     durationMs,
	}

	if err != nil {
		status := classifyFailureStatus(ctx, err)
		out.LedgerStatus = status
		out.Usage = &protocol.ImageUsage{
			ImagesReturned: 0,
			UsageReported:  false,
			BillingStatus:  status,
		}
		if s.usage != nil {
			s.usage.Log(ctx, usage.Input{
				ProjectID:  in.ProjectID,
				NodeID:     in.NodeID,
				ProviderID: decision.ProviderID,
				ChannelID:  decision.ChannelID,
				ModelID:    decision.ProviderModelID,
				Modality:   "image",
				RouteMode:  decision.RouteMode,
				Status:     status,
				DurationMs: durationMs,
			})
		}
		return out, err
	}

	out.RevisedPrompt = imgRes.RevisedPrompt
	out.ModelReturned = strings.TrimSpace(imgRes.Model)
	if imgRes.Usage != nil {
		out.Usage = imgRes.Usage
	} else {
		out.Usage = &protocol.ImageUsage{
			ImagesReturned: 1 + len(imgRes.Additional),
			UsageReported:  false,
			BillingStatus:  "unknown",
		}
	}

	persistOne := func(r protocol.ImageResult) (*asset.Asset, error) {
		var saved *asset.Asset
		var pErr error
		if len(r.Bytes) > 0 {
			saved, pErr = s.assets.SaveFromBytes(ctx, r.Bytes, "image.png", r.MimeType, source)
		} else if strings.TrimSpace(r.UpstreamURL) != "" {
			saved, pErr = s.assets.SaveFromURLForProvider(ctx, r.UpstreamURL, decision.ChannelConfig.BaseURL, ".png", source, nil)
		} else {
			return nil, errors.New("upstream image result had neither bytes nor url")
		}
		if pErr != nil {
			return nil, pErr
		}
		provBytes, _ := json.Marshal(map[string]any{
			"providerId":     decision.ProviderID,
			"channelId":      decision.ChannelID,
			"protocolType":   decision.ProtocolType,
			"modelRequested": decision.ProviderModelID,
			"modelReturned":  out.ModelReturned,
			"size":           in.Size,
			"quality":        in.Quality,
			"background":     in.Background,
			"revisedPrompt":  r.RevisedPrompt,
		})
		_ = s.assets.SetGovernance(ctx, asset.AssetGovernance{
			AssetID:        saved.ID,
			OriginKind:     asset.OriginAIGenerated,
			UsageClass:     usageClass,
			License:        "provider_generated_terms",
			HasAlpha:       saved.HasAlpha,
			PixelCount:     int64(saved.Width) * int64(saved.Height),
			Verified:       saved.Width > 0 && saved.Height > 0,
			ProvenanceJSON: string(provBytes),
		})
		if strings.TrimSpace(in.OwnerID) != "" || strings.TrimSpace(in.ProjectID) != "" {
			refType := strings.TrimSpace(in.OwnerType)
			if refType == "" {
				refType = "project_node"
			}
			ownerID := strings.TrimSpace(in.OwnerID)
			if ownerID == "" {
				ownerID = strings.TrimSpace(in.ProjectID)
			}
			_, _ = s.assets.AddRef(ctx, asset.AssetRef{
				AssetID:    saved.ID,
				ProjectID:  in.ProjectID,
				NodeID:     in.NodeID,
				RefType:    refType,
				OwnerID:    ownerID,
				UsageClass: usageClass,
			})
		}
		return saved, nil
	}

	firstAsset, err := persistOne(*imgRes)
	if err != nil {
		out.LedgerStatus = "rejected_by_gate"
		if s.usage != nil {
			s.usage.Log(ctx, usage.Input{
				ProjectID:        in.ProjectID,
				NodeID:           in.NodeID,
				ProviderID:       decision.ProviderID,
				ChannelID:        decision.ChannelID,
				ModelID:          decision.ProviderModelID,
				Modality:         "image",
				RouteMode:        decision.RouteMode,
				Status:           "rejected_by_gate",
				DurationMs:       durationMs,
				PromptTokens:     out.Usage.InputTokens,
				CompletionTokens: out.Usage.OutputTokens,
				TotalTokens:      out.Usage.TotalTokens,
			})
		}
		return out, fmt.Errorf("persist generated image: %w", err)
	}

	savedAssets := []*asset.Asset{firstAsset}
	for _, extra := range imgRes.Additional {
		if extraAsset, extraErr := persistOne(extra); extraErr == nil {
			savedAssets = append(savedAssets, extraAsset)
		}
	}

	out.Asset = firstAsset
	out.Assets = savedAssets
	out.LedgerStatus = "succeeded"

	if s.usage != nil {
		s.usage.Log(ctx, usage.Input{
			ProjectID:        in.ProjectID,
			NodeID:           in.NodeID,
			ProviderID:       decision.ProviderID,
			ChannelID:        decision.ChannelID,
			ModelID:          decision.ProviderModelID,
			Modality:         "image",
			RouteMode:        decision.RouteMode,
			Status:           "succeeded",
			DurationMs:       durationMs,
			PromptTokens:     out.Usage.InputTokens,
			CompletionTokens: out.Usage.OutputTokens,
			TotalTokens:      out.Usage.TotalTokens,
		})
	}
	return out, nil
}

func classifyFailureStatus(ctx context.Context, err error) string {
	if errors.Is(ctx.Err(), context.Canceled) {
		return "canceled"
	}
	var unc *protocol.UncertainSubmissionError
	if errors.As(err, &unc) || errors.Is(err, context.DeadlineExceeded) || strings.Contains(strings.ToLower(err.Error()), "timeout") {
		return "submission_uncertain"
	}
	return "failed"
}
