package router

import (
	"context"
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
