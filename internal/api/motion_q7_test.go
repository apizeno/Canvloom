package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/openai"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

func makeValidQ7PNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.NRGBA{R: uint8((x * 4) % 255), G: uint8((y * 4) % 255), B: 180, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestQ7M1M2EndToEndProductionSliceAndSecurityGuards(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate db: %v", err)
	}

	dataDir := t.TempDir()
	creds, err := credential.NewStore(db, dataDir, "")
	if err != nil {
		t.Fatalf("cred store: %v", err)
	}

	pngBytes := makeValidQ7PNG(t, 128, 72)
	b64PNG := base64.StdEncoding.EncodeToString(pngBytes)

	imageCalls := 0
	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/images/generations") {
			imageCalls++
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model":         "mock-img-actual-v1",
				"output_format": "png",
				"usage": map[string]any{
					"input_tokens":  45,
					"output_tokens": 512,
					"total_tokens":  557,
				},
				"data": []map[string]any{{"b64_json": b64PNG}},
			})
			return
		}
		// Extract authorized assetId & URL from the user prompt so the mock LLM binds the real server-issued asset.
		var req struct {
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		joined := ""
		for _, m := range req.Messages {
			joined += m.Content + "\n"
		}
		assetID := ""
		assetURL := ""
		if idx := strings.Index(joined, `assetId="ast_`); idx >= 0 {
			rest := joined[idx+len(`assetId="`):]
			if end := strings.Index(rest, `"`); end > 0 {
				assetID = rest[:end]
				assetURL = "/api/v1/assets/" + assetID + "/content"
			}
		}

		imgTag := ""
		if assetID != "" {
			imgTag = fmt.Sprintf(`<img id="hero-img" data-cv-obj="obj-hero-asset-1" data-cv-asset-id="%s" src="%s" style="position:absolute;left:120px;top:90px;width:320px;height:180px;" />`, assetID, assetURL)
		}
		htmlDoc := fmt.Sprintf(`<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;width:100%%;height:100%%;background:#0f172a;overflow:hidden;}</style></head><body><div data-cv-scene="s01">%s<div id="title" style="position:absolute;left:500px;top:160px;color:#fff;font-size:36px;">Q7 Production Slice</div></div><script>const tl=gsap.timeline({paused:true});tl.fromTo('#hero-img',{x:-40,opacity:0.2},{x:80,opacity:1,duration:4});CanvloomMotion.registerTimeline(tl,4);</script></body></html>`, imgTag)

		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"id":    "chatcmpl-q7-test",
			"model": "mock-text-actual",
			"choices": []map[string]any{
				{"delta": map[string]any{"content": htmlDoc}, "finish_reason": "stop"},
			},
			"usage": map[string]any{"prompt_tokens": 100, "completion_tokens": 200, "total_tokens": 300},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", chunk)
	}))
	defer mockUpstream.Close()

	provSvc := provider.NewService(db, creds)
	prov, err := provSvc.Create(ctx, provider.ProviderInput{
		Name:    "Mock Q7 Provider",
		BaseURL: mockUpstream.URL,
		APIKey:  "mock-secret",
		Channels: []provider.ChannelInput{
			{ProtocolType: openai.ProtocolChat, BaseURLMode: "root", TimeoutMs: 10000},
			{ProtocolType: openai.ProtocolImagesGenerate, BaseURLMode: "root", TimeoutMs: 10000},
		},
	})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}

	routerEng := NewRouter(config.Config{
		Env:       "test",
		DataDir:   dataDir,
		AssetsDir: dataDir + "/assets",
	}, db, creds, nil)

	// 1. Default OFF (Static Compatibility): zero image calls.
	reqDefaultBody, _ := json.Marshal(map[string]any{
		"prompt":             "测试默认关闭 Q7 零图像调用",
		"mode":               "fast",
		"durationSec":        4,
		"aspectRatio":        "16:9",
		"routeMode":          "manual",
		"providerId":         prov.ID,
		"model":              "mock-text",
		"disableQualityLoop": true,
	})
	wDef := httptest.NewRecorder()
	reqDef := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(reqDefaultBody))
	reqDef.Header.Set("Content-Type", "application/json")
	routerEng.ServeHTTP(wDef, reqDef)
	if wDef.Code != http.StatusOK {
		t.Fatalf("default generate failed (%d): %s", wDef.Code, wDef.Body.String())
	}
	if imageCalls != 0 {
		t.Fatalf("expected 0 image calls when Q7 disabled by default, got %d", imageCalls)
	}

	// 2. Explicit Q7-B opt-in: ImageService -> asset.Service -> authoritative AssetManifest -> bound HTML.
	reqQ7Body, _ := json.Marshal(map[string]any{
		"prompt":                 "测试 Q7 生产素材垂直切片",
		"mode":                   "fast",
		"durationSec":            4,
		"aspectRatio":            "16:9",
		"routeMode":              "manual",
		"providerId":             prov.ID,
		"model":                  "mock-text",
		"disableQualityLoop":     true,
		"enableMultimodalAssets": true,
		"imageRouteMode":         "manual",
		"imageProviderId":        prov.ID,
		"imageModel":             "mock-img",
	})
	wQ7 := httptest.NewRecorder()
	reqQ7 := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(reqQ7Body))
	reqQ7.Header.Set("Content-Type", "application/json")
	routerEng.ServeHTTP(wQ7, reqQ7)
	if wQ7.Code != http.StatusOK {
		t.Fatalf("Q7 generate failed (%d): %s", wQ7.Code, wQ7.Body.String())
	}
	if imageCalls != 1 {
		t.Fatalf("expected exactly 1 image call when Q7-B enabled, got %d", imageCalls)
	}

	var respQ7 struct {
		HTML               string                           `json:"html"`
		AssetManifest      []spec.MotionAssetManifestEntry  `json:"assetManifest"`
		AssetManifestAudit *critic.AssetManifestAuditReport `json:"assetManifestAudit"`
		Q7Flags            struct {
			ActiveInRun map[string]bool `json:"activeInRun"`
		} `json:"q7Flags"`
	}
	if err := json.Unmarshal(wQ7.Body.Bytes(), &respQ7); err != nil {
		t.Fatalf("unmarshal Q7 response: %v", err)
	}
	if len(respQ7.AssetManifest) != 1 || !respQ7.AssetManifest[0].AuthorizedForProduction {
		t.Fatalf("expected 1 authorized asset in manifest, got: %+v", respQ7.AssetManifest)
	}
	if respQ7.AssetManifestAudit == nil || !respQ7.AssetManifestAudit.Passed || len(respQ7.AssetManifestAudit.BoundProductionAssetIDs) != 1 {
		t.Fatalf("expected passed asset manifest audit with 1 bound asset, got: %+v", respQ7.AssetManifestAudit)
	}
	if !respQ7.Q7Flags.ActiveInRun["multimodalAssets"] {
		t.Fatalf("expected q7Flags.activeInRun.multimodalAssets=true")
	}

	// 3. Attempting to DELETE the pinned production asset MUST return 409 Conflict.
	assetID := respQ7.AssetManifest[0].AssetID
	wDel := httptest.NewRecorder()
	reqDel := httptest.NewRequest(http.MethodDelete, "/api/v1/assets/"+assetID, nil)
	routerEng.ServeHTTP(wDel, reqDel)
	if wDel.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict when deleting pinned asset %s, got %d (%s)", assetID, wDel.Code, wDel.Body.String())
	}

	// 4. SVG active-content isolation header test on GetAssetContent.
	assetSvc := asset.NewService(db, dataDir+"/assets")
	svgAsset, err := assetSvc.SaveFromBytes(ctx, []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), "evil.svg", "image/svg+xml", "upload")
	if err != nil {
		t.Fatalf("save svg: %v", err)
	}
	wSVG := httptest.NewRecorder()
	reqSVG := httptest.NewRequest(http.MethodGet, "/api/v1/assets/"+svgAsset.ID+"/content", nil)
	routerEng.ServeHTTP(wSVG, reqSVG)
	if wSVG.Code != http.StatusOK {
		t.Fatalf("get svg asset failed: %d", wSVG.Code)
	}
	if wSVG.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("expected nosniff header, got %q", wSVG.Header().Get("X-Content-Type-Options"))
	}
	if !strings.Contains(wSVG.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Fatalf("expected sandbox CSP header on SVG, got %q", wSVG.Header().Get("Content-Security-Policy"))
	}
	if !strings.Contains(wSVG.Header().Get("Content-Disposition"), "attachment") {
		t.Fatalf("expected Content-Disposition: attachment on SVG, got %q", wSVG.Header().Get("Content-Disposition"))
	}
}

func TestQ7M2AssetManifestAuditBlocksUnauthorizedAndReferenceOnly(t *testing.T) {
	manifest := []spec.MotionAssetManifestEntry{
		{
			AssetID:                 "ast_prod_ok",
			URL:                     "/api/v1/assets/ast_prod_ok/content",
			UsageClass:              "production_asset",
			AuthorizedForProduction: true,
		},
		{
			AssetID:                 "ast_ref_only",
			URL:                     "/api/v1/assets/ast_ref_only/content",
			UsageClass:              "reference_only",
			AuthorizedForProduction: false,
		},
	}

	// Valid production binding passes.
	okRep := critic.AuditHTMLAssetManifest(`<html><body><img data-cv-asset-id="ast_prod_ok" src="/api/v1/assets/ast_prod_ok/content" /></body></html>`, manifest)
	if !okRep.Passed || len(okRep.BoundProductionAssetIDs) != 1 {
		t.Fatalf("expected valid binding to pass, got %+v", okRep)
	}

	// reference_only binding MUST fail.
	refRep := critic.AuditHTMLAssetManifest(`<html><body><img data-cv-asset-id="ast_ref_only" src="/api/v1/assets/ast_ref_only/content" /></body></html>`, manifest)
	if refRep.Passed || len(refRep.Violations) == 0 || refRep.Violations[0].Code != "reference_only_production_violation" {
		t.Fatalf("expected reference_only_production_violation, got %+v", refRep)
	}

	// Forged/unauthorized asset ID MUST fail.
	forgedRep := critic.AuditHTMLAssetManifest(`<html><body><img src="/api/v1/assets/ast_forged_999/content" /></body></html>`, manifest)
	if forgedRep.Passed || len(forgedRep.Violations) == 0 || forgedRep.Violations[0].Code != "unauthorized_asset_reference" {
		t.Fatalf("expected unauthorized_asset_reference, got %+v", forgedRep)
	}

	// External HTTP image URL MUST fail.
	extRep := critic.AuditHTMLAssetManifest(`<html><body><img src="https://evil.example/a.png" /></body></html>`, manifest)
	if extRep.Passed || len(extRep.Violations) == 0 || extRep.Violations[0].Code != "external_image_url_forbidden" {
		t.Fatalf("expected external_image_url_forbidden, got %+v", extRep)
	}
}
