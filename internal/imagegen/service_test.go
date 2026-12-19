package imagegen

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/model"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/fal"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/openai"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/apizeno/Canvloom/internal/router"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
	"github.com/apizeno/Canvloom/internal/usage"
)

func encodePNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.NRGBA{R: 20, G: 180, B: 140, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestSharedImageServiceGeneratePersistAndUsage(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate db: %v", err)
	}

	pngBytes := encodePNG(t, 64, 36)
	b64 := base64.StdEncoding.EncodeToString(pngBytes)

	var seenAuth, seenModel string
	mockSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenAuth = r.Header.Get("Authorization")
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		if m, ok := req["model"].(string); ok {
			seenModel = m
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model":         "mock-image-v2-actual",
			"output_format": "png",
			"usage": map[string]any{
				"input_tokens":  120,
				"output_tokens": 800,
				"total_tokens":  920,
			},
			"data": []map[string]any{
				{
					"b64_json":       b64,
					"revised_prompt": "clean studio product silhouette",
				},
			},
		})
	}))
	defer mockSrv.Close()

	dataDir := t.TempDir()
	creds, err := credential.NewStore(db, dataDir, "")
	if err != nil {
		t.Fatalf("new cred store: %v", err)
	}
	provSvc := provider.NewService(db, creds)
	prov, err := provSvc.Create(ctx, provider.ProviderInput{
		Name:    "Mock Image Provider",
		BaseURL: mockSrv.URL,
		APIKey:  "test-key-123",
		Channels: []provider.ChannelInput{
			{ProtocolType: openai.ProtocolImagesGenerate, BaseURLMode: "root", TimeoutMs: 10000},
		},
	})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}

	modelSvc := model.NewService(db)
	routingEng := router.NewEngine(modelSvc, provSvc)
	assetSvc := asset.NewService(db, dataDir)
	usageSvc := usage.NewService(db, modelSvc)
	svc := NewService(routingEng, openai.NewImageAdapter(nil), fal.NewQueueAdapter(nil), assetSvc, usageSvc)

	out, err := svc.Generate(ctx, GenerateInput{
		OwnerType:  "motion_run",
		OwnerID:    "mrun_img_001",
		UsageClass: asset.UsageProductionAsset,
		Source:     "motion_q7_generated",
		RouteMode:  "manual",
		ProviderID: prov.ID,
		Model:      "mock-image-req",
		Prompt:     "Minimal dark metallic camera lens on clean backdrop",
		Size:       "1024x1024",
	})
	if err != nil {
		t.Fatalf("shared image generate failed: %v", err)
	}
	if seenAuth != "Bearer test-key-123" || seenModel != "mock-image-req" {
		t.Fatalf("unexpected upstream request: auth=%q model=%q", seenAuth, seenModel)
	}
	if out.ModelReturned != "mock-image-v2-actual" {
		t.Fatalf("expected honest modelReturned, got %q", out.ModelReturned)
	}
	if out.Usage == nil || !out.Usage.UsageReported || out.Usage.TotalTokens != 920 || out.Usage.ImagesReturned != 1 {
		t.Fatalf("unexpected image usage: %+v", out.Usage)
	}
	if out.Asset == nil || out.Asset.Width != 64 || out.Asset.Height != 36 {
		t.Fatalf("expected persisted 64x36 asset, got %+v", out.Asset)
	}
	if out.LedgerStatus != "succeeded" {
		t.Fatalf("expected ledgerStatus=succeeded, got %q", out.LedgerStatus)
	}

	// Verify asset is transactionally pinned to motion_run (delete blocked with ErrAssetInUse).
	if err := assetSvc.Delete(ctx, out.Asset.ID); err == nil {
		t.Fatalf("expected pinned asset deletion to be blocked")
	}
	gov, err := assetSvc.GetGovernance(ctx, out.Asset.ID)
	if err != nil || gov.OriginKind != asset.OriginAIGenerated || gov.UsageClass != asset.UsageProductionAsset || !gov.Verified {
		t.Fatalf("unexpected asset governance: %+v err=%v", gov, err)
	}
}

func TestSharedImageServiceRejectsNonImageAndKeepsUsageLedger(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate db: %v", err)
	}

	// Upstream image API returns malicious SVG disguised as b64_json.
	svgB64 := base64.StdEncoding.EncodeToString([]byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`))
	mockSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model": "mock-img-bad",
			"usage": map[string]any{"input_tokens": 10, "output_tokens": 100, "total_tokens": 110},
			"data":  []map[string]any{{"b64_json": svgB64}},
		})
	}))
	defer mockSrv.Close()

	dataDir := t.TempDir()
	creds, err := credential.NewStore(db, dataDir, "")
	if err != nil {
		t.Fatalf("cred store: %v", err)
	}
	provSvc := provider.NewService(db, creds)
	prov, err := provSvc.Create(ctx, provider.ProviderInput{
		Name:    "Mock Bad Image Provider",
		BaseURL: mockSrv.URL,
		APIKey:  "k",
		Channels: []provider.ChannelInput{
			{ProtocolType: openai.ProtocolImagesGenerate, BaseURLMode: "root", TimeoutMs: 10000},
		},
	})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}
	modelSvc := model.NewService(db)
	routingEng := router.NewEngine(modelSvc, provSvc)
	assetSvc := asset.NewService(db, dataDir)
	usageSvc := usage.NewService(db, modelSvc)
	svc := NewService(routingEng, openai.NewImageAdapter(nil), fal.NewQueueAdapter(nil), assetSvc, usageSvc)

	out, err := svc.Generate(ctx, GenerateInput{
		OwnerType:  "motion_run",
		OwnerID:    "mrun_bad_001",
		UsageClass: asset.UsageProductionAsset,
		RouteMode:  "manual",
		ProviderID: prov.ID,
		Model:      "mock-img-bad",
		Prompt:     "test bad payload",
	})
	if err == nil {
		t.Fatalf("expected non-raster SVG image response to be rejected")
	}
	if out == nil || out.Asset != nil || out.LedgerStatus != "rejected_by_gate" {
		t.Fatalf("expected nil asset and ledgerStatus=rejected_by_gate, got %+v", out)
	}
	// Verify usage ledger still recorded the upstream call (never disguised as unbilled).
	sum, recs, err := usageSvc.ListAndSummarize(ctx, 10)
	if err != nil || sum.TotalRequests != 1 || len(recs) != 1 || recs[0].Status != "rejected_by_gate" {
		t.Fatalf("expected 1 usage record with status=rejected_by_gate, got sum=%+v recs=%+v err=%v", sum, recs, err)
	}
}
