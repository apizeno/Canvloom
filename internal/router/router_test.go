package router

import (
	"context"
	"errors"
	"testing"

	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/model"
	"github.com/apizeno/Canvloom/internal/protocol"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

func TestAutoRoutingSelectsHighestPriorityEnabledModel(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	creds, _ := credential.NewStore(db, "", "test-key")
	provSvc := provider.NewService(db, creds)
	modelSvc := model.NewService(db)
	eng := NewEngine(modelSvc, provSvc)

	prov, err := provSvc.Create(ctx, provider.ProviderInput{
		Name:    "Demo Gateway",
		BaseURL: "https://api.example.com",
		APIKey:  "sk-demo",
		Channels: []provider.ChannelInput{
			{ProtocolType: "openai.chat", BaseURLMode: protocol.ModeRoot},
		},
	})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}

	// Lower priority (50)
	_, err = modelSvc.Create(ctx, model.ModelInput{
		DisplayName:     "Fallback Model",
		ProviderID:      prov.ID,
		ChannelID:       prov.Channels[0].ID,
		ProviderModelID: "gpt-4o-mini",
		Modality:        "text",
		Priority:        50,
	})
	if err != nil {
		t.Fatalf("create model 1: %v", err)
	}

	// Higher priority (10)
	_, err = modelSvc.Create(ctx, model.ModelInput{
		DisplayName:     "Primary Model",
		ProviderID:      prov.ID,
		ChannelID:       prov.Channels[0].ID,
		ProviderModelID: "deepseek-chat",
		Modality:        "text",
		Priority:        10,
	})
	if err != nil {
		t.Fatalf("create model 2: %v", err)
	}

	decision, err := eng.Resolve(ctx, Request{
		Modality:  "text",
		RouteMode: "auto",
	})
	if err != nil {
		t.Fatalf("resolve auto route: %v", err)
	}
	if decision.ProviderModelID != "deepseek-chat" || decision.RouteMode != "auto" {
		t.Fatalf("expected deepseek-chat via auto route, got %+v", decision)
	}
}

func TestManualRoutingHonorsModelRegistryChannelAndBoundaries(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	creds, _ := credential.NewStore(db, "", "test-key")
	provSvc := provider.NewService(db, creds)
	modelSvc := model.NewService(db)
	eng := NewEngine(modelSvc, provSvc)

	prov, err := provSvc.Create(ctx, provider.ProviderInput{
		Name:    "Multi-Protocol Gateway",
		BaseURL: "https://api.example.com",
		APIKey:  "sk-demo",
		Channels: []provider.ChannelInput{
			{ProtocolType: "openai.chat", BaseURLMode: protocol.ModeRoot, Enabled: boolPtr(true)},
			{ProtocolType: "gemini.generate", BaseURLMode: protocol.ModeRoot, Enabled: boolPtr(true)},
			{ProtocolType: "openai.images.generate", BaseURLMode: protocol.ModeRoot, Enabled: boolPtr(true)},
		},
	})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}
	otherProv, err := provSvc.Create(ctx, provider.ProviderInput{
		Name:    "Other Provider",
		BaseURL: "https://other.example.com",
		APIKey:  "sk-other",
		Channels: []provider.ChannelInput{
			{ProtocolType: "openai.chat", BaseURLMode: protocol.ModeRoot, Enabled: boolPtr(true)},
		},
	})
	if err != nil {
		t.Fatalf("create other provider: %v", err)
	}

	var chOpenAI, chGemini, chImage string
	for _, ch := range prov.Channels {
		switch ch.ProtocolType {
		case "openai.chat":
			chOpenAI = ch.ID
		case "gemini.generate":
			chGemini = ch.ID
		case "openai.images.generate":
			chImage = ch.ID
		}
	}

	// Register gemini-4-neon bound to gemini.generate channel.
	_, err = modelSvc.Create(ctx, model.ModelInput{
		DisplayName:     "gemini-4-neon",
		ProviderID:      prov.ID,
		ChannelID:       chGemini,
		ProviderModelID: "gemini-4-neon",
		Modality:        "text",
		Priority:        50,
	})
	if err != nil {
		t.Fatalf("register gemini model: %v", err)
	}

	// 1. Omitting channelId must resolve registered model's actual gemini.generate channel.
	dec, err := eng.Resolve(ctx, Request{
		Modality:   "text",
		RouteMode:  "manual",
		ProviderID: prov.ID,
		ModelID:    "gemini-4-neon",
	})
	if err != nil {
		t.Fatalf("resolve registered model without channelId: %v", err)
	}
	if dec.ProtocolType != "gemini.generate" || dec.ChannelID != chGemini {
		t.Fatalf("expected gemini.generate (%s), got proto=%s ch=%s", chGemini, dec.ProtocolType, dec.ChannelID)
	}

	// 2. Explicit channelId overrides registry binding and records resolved channelId.
	decExplicit, err := eng.Resolve(ctx, Request{
		Modality:   "text",
		RouteMode:  "manual",
		ProviderID: prov.ID,
		ChannelID:  chOpenAI,
		ModelID:    "gemini-4-neon",
	})
	if err != nil {
		t.Fatalf("resolve explicit channelId: %v", err)
	}
	if decExplicit.ProtocolType != "openai.chat" || decExplicit.ChannelID != chOpenAI {
		t.Fatalf("expected explicit openai.chat (%s), got proto=%s ch=%s", chOpenAI, decExplicit.ProtocolType, decExplicit.ChannelID)
	}

	// 3. Modality-incompatible explicit channel (image channel for text) must fail.
	if _, err := eng.Resolve(ctx, Request{
		Modality:   "text",
		RouteMode:  "manual",
		ProviderID: prov.ID,
		ChannelID:  chImage,
		ModelID:    "gemini-4-neon",
	}); err == nil {
		t.Fatalf("expected error for modality-incompatible image channel on text request")
	}

	// 4. Cross-provider channel must fail.
	if _, err := eng.Resolve(ctx, Request{
		Modality:   "text",
		RouteMode:  "manual",
		ProviderID: prov.ID,
		ChannelID:  otherProv.Channels[0].ID,
		ModelID:    "gemini-4-neon",
	}); err == nil {
		t.Fatalf("expected error for cross-provider channel")
	}

	// 5. Unregistered BYOK model still falls back cleanly and populates resolved ChannelID.
	decBYOK, err := eng.Resolve(ctx, Request{
		Modality:   "text",
		RouteMode:  "manual",
		ProviderID: prov.ID,
		ModelID:    "custom-unregistered-model",
	})
	if err != nil {
		t.Fatalf("resolve unregistered BYOK model: %v", err)
	}
	if decBYOK.ProtocolType != "openai.chat" || decBYOK.ChannelID != chOpenAI {
		t.Fatalf("expected BYOK fallback to openai.chat (%s), got proto=%s ch=%s", chOpenAI, decBYOK.ProtocolType, decBYOK.ChannelID)
	}

	// 6. Ambiguous duplicate model bound to two protocols at equal priority must fail closed.
	_, err = modelSvc.Create(ctx, model.ModelInput{
		DisplayName:     "dup-model-a",
		ProviderID:      prov.ID,
		ChannelID:       chOpenAI,
		ProviderModelID: "dual-proto-model",
		Modality:        "text",
		Priority:        50,
	})
	if err != nil {
		t.Fatalf("create dup a: %v", err)
	}
	_, err = modelSvc.Create(ctx, model.ModelInput{
		DisplayName:     "dup-model-b",
		ProviderID:      prov.ID,
		ChannelID:       chGemini,
		ProviderModelID: "dual-proto-model",
		Modality:        "text",
		Priority:        50,
	})
	if err != nil {
		t.Fatalf("create dup b: %v", err)
	}
	if _, err := eng.Resolve(ctx, Request{
		Modality:   "text",
		RouteMode:  "manual",
		ProviderID: prov.ID,
		ModelID:    "dual-proto-model",
	}); !errors.Is(err, ErrAmbiguousRoute) {
		t.Fatalf("expected ErrAmbiguousRoute for equal-priority dual-protocol model, got %v", err)
	}

	// 7. P1-22: Registered model with disabled model row must fail closed (no silent fallback to openai.chat).
	disabledModel, err := modelSvc.Create(ctx, model.ModelInput{
		DisplayName:     "disabled-gemini",
		ProviderID:      prov.ID,
		ChannelID:       chGemini,
		ProviderModelID: "disabled-gemini",
		Modality:        "text",
		Priority:        50,
		Enabled:         boolPtr(false),
	})
	if err != nil {
		t.Fatalf("create disabled model: %v", err)
	}
	if _, err := eng.Resolve(ctx, Request{
		Modality:   "text",
		RouteMode:  "manual",
		ProviderID: prov.ID,
		ModelID:    disabledModel.ProviderModelID,
	}); err == nil {
		t.Fatalf("P1-22: expected error when registered model is disabled, refusing silent fallback")
	}

	// 8. P1-22: Registered model whose bound channel is disabled must fail closed (no silent fallback to openai.chat).
	if _, err := db.ExecContext(ctx, `UPDATE provider_channels SET enabled = 0 WHERE id = ?`, chGemini); err != nil {
		t.Fatalf("disable gemini channel: %v", err)
	}
	if _, err := eng.Resolve(ctx, Request{
		Modality:   "text",
		RouteMode:  "manual",
		ProviderID: prov.ID,
		ModelID:    "gemini-4-neon",
	}); err == nil {
		t.Fatalf("P1-22: expected error when registered model's bound channel is disabled, refusing silent fallback")
	}

	// 9. P1-22: Explicit channelId still works for enabled openai.chat channel even when gemini channel is disabled.
	decExplicitStillWorks, err := eng.Resolve(ctx, Request{
		Modality:   "text",
		RouteMode:  "manual",
		ProviderID: prov.ID,
		ChannelID:  chOpenAI,
		ModelID:    "gemini-4-neon",
	})
	if err != nil || decExplicitStillWorks.ChannelID != chOpenAI || decExplicitStillWorks.ProtocolType != "openai.chat" {
		t.Fatalf("P1-22: expected explicit enabled channelId to succeed, got dec=%+v err=%v", decExplicitStillWorks, err)
	}

	// 10. P1-22: Registry read failure must fail closed rather than silently switching protocols.
	if _, err := db.ExecContext(ctx, `DROP TABLE models`); err != nil {
		t.Fatalf("drop models table for fault injection: %v", err)
	}
	if _, err := eng.Resolve(ctx, Request{
		Modality:   "text",
		RouteMode:  "manual",
		ProviderID: prov.ID,
		ModelID:    "gemini-4-neon",
	}); err == nil {
		t.Fatalf("P1-22: expected error on model registry read failure, refusing silent fallback")
	}
}

func boolPtr(b bool) *bool { return &b }
