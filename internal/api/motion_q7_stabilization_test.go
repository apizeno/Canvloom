package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/model"
	motionagent "github.com/apizeno/Canvloom/internal/motion/agent"
	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/gemini"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/openai"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

func makeLargeNoisyPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	// Pseudo-random LCG noise ensures PNG > 1.2 MiB to trigger P1-21 conditional downsampling.
	var seed uint32 = 0x12345678
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			seed = seed*1664525 + 1013904223
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8(seed >> 24),
				G: uint8(seed >> 16),
				B: uint8(seed >> 8),
				A: 255,
			})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode noisy png: %v", err)
	}
	return buf.Bytes()
}

func TestQ7Stabilization_P010_MultiChannelRoutingAndGeminiInlineData(t *testing.T) {
	t.Setenv("CANVLOOM_MOTION_Q7_NATIVE_STYLEFRAME", "true")
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	dataDir := t.TempDir()
	creds, err := credential.NewStore(db, dataDir, "")
	if err != nil {
		t.Fatalf("creds: %v", err)
	}

	largePNG := makeLargeNoisyPNG(t, 1672, 941)
	if len(largePNG) <= motionagent.StyleframeMaxDirectBytes {
		t.Fatalf("expected test PNG > %d bytes, got %d", motionagent.StyleframeMaxDirectBytes, len(largePNG))
	}
	largeB64 := base64.StdEncoding.EncodeToString(largePNG)

	var seenPaths []string
	var geminiInlineBytes []byte
	var geminiInlineMime string
	geminiCalls := 0
	imageCalls := 0

	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenPaths = append(seenPaths, r.URL.Path)
		if strings.Contains(r.URL.Path, "/images/generations") {
			imageCalls++
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model": "gpt-image-2-codex",
				"data":  []map[string]any{{"b64_json": largeB64}},
				"usage": map[string]any{"input_tokens": 50, "output_tokens": 500, "total_tokens": 550},
			})
			return
		}
		if strings.Contains(r.URL.Path, "/chat/completions") {
			t.Errorf("P0-10 regression: request routed to openai.chat (%s) instead of registered gemini.generate channel", r.URL.Path)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		geminiCalls++
		var rawReq map[string]any
		_ = json.NewDecoder(r.Body).Decode(&rawReq)
		if contents, ok := rawReq["contents"].([]any); ok {
			for _, cAny := range contents {
				cMap, _ := cAny.(map[string]any)
				if parts, ok := cMap["parts"].([]any); ok {
					for _, pAny := range parts {
						pMap, _ := pAny.(map[string]any)
						if inline, ok := pMap["inlineData"].(map[string]any); ok {
							if d, ok := inline["data"].(string); ok && d != "" {
								if raw, decErr := base64.StdEncoding.DecodeString(d); decErr == nil {
									geminiInlineBytes = raw
								}
							}
							if m, ok := inline["mimeType"].(string); ok {
								geminiInlineMime = m
							}
						}
					}
				}
			}
		}
		var textOut string
		if geminiCalls%2 == 1 {
			textOut = `{"schemaVersion":"2.0","title":"Brand","intent":{"type":"brand","objective":"story"},"canvas":{"width":960,"height":540,"fps":24,"duration":8},"seed":7,"artDirection":{"concept":"minimal","palette":["#0f172a","#38bdf8"],"typography":"sans","composition":"geometric","motionLanguage":"crisp"},"scenes":[{"id":"s01","start":0,"end":8,"purpose":"brand","visual":"morph","objects":[{"id":"obj-title","label":"Title","role":"headline","renderKind":"html","lifecycle":[0,8],"copyText":"Brand"}]}]}`
		} else {
			textOut = `<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;width:100%;height:100%;background:#0f172a;overflow:hidden;}</style></head><body><div data-cv-scene="s01"><div id="t" data-cv-obj="obj-title" style="position:absolute;left:100px;top:200px;color:#38bdf8;font-size:40px;">Brand</div></div><script>const tl=gsap.timeline({paused:true});tl.fromTo('#t',{opacity:0},{opacity:1,duration:8});CanvloomMotion.registerTimeline(tl,8);</script></body></html>`
		}
		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"modelVersion": "gemini-4-neon",
			"candidates":   []map[string]any{{"content": map[string]any{"role": "model", "parts": []map[string]any{{"text": textOut}}}, "finishReason": "STOP"}},
			"usageMetadata": map[string]any{
				"promptTokenCount": 100, "candidatesTokenCount": 200, "thoughtsTokenCount": 50, "totalTokenCount": 350,
			},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
	}))
	defer mockUpstream.Close()

	provSvc := provider.NewService(db, creds)
	prov, err := provSvc.Create(ctx, provider.ProviderInput{
		Name:    "Multi-Channel Gateway",
		BaseURL: mockUpstream.URL,
		APIKey:  "mock-key",
		Channels: []provider.ChannelInput{
			{ProtocolType: openai.ProtocolChat, BaseURLMode: "root", TimeoutMs: 10000},
			{ProtocolType: gemini.ProtocolGenerate, BaseURLMode: "root", TimeoutMs: 10000},
			{ProtocolType: openai.ProtocolImagesGenerate, BaseURLMode: "root", TimeoutMs: 10000},
		},
	})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}
	var chGemini string
	for _, ch := range prov.Channels {
		if ch.ProtocolType == gemini.ProtocolGenerate {
			chGemini = ch.ID
		}
	}
	modelSvc := model.NewService(db)
	_, err = modelSvc.Create(ctx, model.ModelInput{
		DisplayName: "gemini-4-neon", ProviderID: prov.ID, ChannelID: chGemini,
		ProviderModelID: "gemini-4-neon", Modality: "text", Priority: 10,
	})
	if err != nil {
		t.Fatalf("register model: %v", err)
	}

	routerEng := NewRouter(config.Config{DataDir: dataDir, AssetsDir: dataDir + "/assets"}, db, creds, nil)
	postGen := func(payload map[string]any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		return w
	}

	// Call WITHOUT channelId: must automatically route to gemini.generate AND downsample >1.2 MiB PNG to JPEG.
	w1 := postGen(map[string]any{
		"prompt": "把品牌故事画成极简几何叙事动画", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "gemini-4-neon", "disableQualityLoop": true,
		"enableMotionSpecV2": true, "enableLocalPatchEdit": true,
		"enableNativeStyleframe": true, "authorizeImageGeneration": true, "maxImageCalls": 1,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "gpt-image-2", "imageSize": "1536x1024",
	})
	if w1.Code != http.StatusOK {
		t.Fatalf("P0-10/P1-21 generate failed (%d): %s", w1.Code, w1.Body.String())
	}
	var resp1 struct {
		ResolvedChannelID    string `json:"resolvedChannelId"`
		ResolvedProtocolType string `json:"resolvedProtocolType"`
		Q7Report             struct {
			StyleframeEvidence motionagent.Q7AStyleframeEvidence `json:"styleframeEvidence"`
		} `json:"q7Report"`
	}
	_ = json.Unmarshal(w1.Body.Bytes(), &resp1)
	if resp1.ResolvedChannelID != chGemini || resp1.ResolvedProtocolType != gemini.ProtocolGenerate {
		t.Fatalf("expected resolved gemini channel %s, got ch=%s proto=%s", chGemini, resp1.ResolvedChannelID, resp1.ResolvedProtocolType)
	}
	sf := resp1.Q7Report.StyleframeEvidence
	if !sf.DerivedAttachmentUsed || sf.DerivedAttachmentMime != "image/jpeg" || sf.DerivedAttachmentBytes >= len(largePNG) {
		t.Fatalf("expected P1-21 conditional JPEG downsampling for >1.2MiB PNG, got %+v", sf)
	}
	if geminiInlineMime != "image/jpeg" || len(geminiInlineBytes) != sf.DerivedAttachmentBytes {
		t.Fatalf("expected Gemini inlineData JPEG (%d bytes), got mime=%s bytes=%d", sf.DerivedAttachmentBytes, geminiInlineMime, len(geminiInlineBytes))
	}
	sum := sha256.Sum256(geminiInlineBytes)
	if hex.EncodeToString(sum[:]) != sf.DerivedAttachmentSHA256 {
		t.Fatalf("Gemini inlineData SHA mismatch: got %s want %s", hex.EncodeToString(sum[:]), sf.DerivedAttachmentSHA256)
	}

	// Section 7 S03 reuse: reuse the existing persisted reference_only styleframeAssetId with 0 new image calls!
	// First verify P1-23: derived attachment is NOT a fake DB asset in AssetManifest, and derived bytes are still blocked from inline smuggling!
	var resp1Full struct {
		AssetManifest []spec.MotionAssetManifestEntry `json:"assetManifest"`
	}
	_ = json.Unmarshal(w1.Body.Bytes(), &resp1Full)
	for _, me := range resp1Full.AssetManifest {
		if strings.HasSuffix(me.AssetID, "-derived-ref") {
			t.Fatalf("P1-23 violation: fake derived asset ID %q leaked into AssetManifest", me.AssetID)
		}
	}
	if sf.DerivedAttachment == nil || sf.DerivedAttachment.PersistedInDB || sf.DerivedAttachment.SourceAssetID != sf.AssetID {
		t.Fatalf("P1-23: expected dedicated non-persisted DerivedAttachment evidence, got %+v", sf.DerivedAttachment)
	}
	smuggledHTML := fmt.Sprintf(`<img src="data:image/jpeg;base64,%s"/>`, base64.StdEncoding.EncodeToString(geminiInlineBytes))
	smuggleAudit := critic.AuditHTMLAssetManifest(smuggledHTML, resp1Full.AssetManifest)
	if smuggleAudit.Passed {
		t.Fatalf("P1-23 violation: inline copy of derived styleframe JPEG bytes was not blocked by AuditHTMLAssetManifest")
	}

	// Simulate orphaned historical failed-run styleframe (0 existing refs before reuse).
	assetSvc := asset.NewService(db, dataDir+"/assets")
	orphanPNG := makeValidQ7PNG(t, 256, 144)
	orphanAsset, err := assetSvc.SaveFromBytes(ctx, orphanPNG, "orphan-sf.png", "image/png", "motion_q7_styleframe")
	if err != nil {
		t.Fatalf("save orphan sf: %v", err)
	}
	if err := assetSvc.SetGovernance(ctx, asset.AssetGovernance{
		AssetID: orphanAsset.ID, OriginKind: asset.OriginAIGenerated, UsageClass: asset.UsageReferenceOnly, Verified: true,
	}); err != nil {
		t.Fatalf("set orphan gov: %v", err)
	}

	prevImageCalls := imageCalls
	geminiInlineBytes = nil
	wReuse := postGen(map[string]any{
		"prompt": "把品牌故事画成极简几何叙事动画", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "gemini-4-neon", "disableQualityLoop": true,
		"enableMotionSpecV2": true, "enableLocalPatchEdit": true,
		"enableNativeStyleframe": true, "styleframeAssetId": orphanAsset.ID,
	})
	if wReuse.Code != http.StatusOK {
		t.Fatalf("P0-13 orphan styleframe reuse failed (%d): %s", wReuse.Code, wReuse.Body.String())
	}
	if imageCalls != prevImageCalls {
		t.Fatalf("P0-13: expected 0 new image calls when reusing styleframeAssetId, got delta=%d", imageCalls-prevImageCalls)
	}
	if len(geminiInlineBytes) == 0 {
		t.Fatalf("P0-13: expected reused styleframe to attach real Gemini inlineData")
	}
	var reuseResp struct {
		Q7Report struct {
			StyleframeEvidence motionagent.Q7AStyleframeEvidence `json:"styleframeEvidence"`
		} `json:"q7Report"`
	}
	_ = json.Unmarshal(wReuse.Body.Bytes(), &reuseResp)
	rsf := reuseResp.Q7Report.StyleframeEvidence
	if rsf.ImageAPICalled || rsf.ImageGenerated || !rsf.ReusedExistingStyleframe || !rsf.ReuseRefPinned || rsf.ReusedFromAssetID != orphanAsset.ID {
		t.Fatalf("P0-13: reuse evidence must distinguish reuse from new generation and pin ref, got %+v", rsf)
	}
	// Verify committed run now protects orphanAsset from deletion (409 Conflict).
	wDel := httptest.NewRecorder()
	routerEng.ServeHTTP(wDel, httptest.NewRequest(http.MethodDelete, "/api/v1/assets/"+orphanAsset.ID, nil))
	if wDel.Code != http.StatusConflict {
		t.Fatalf("P0-13: reused styleframe must be 409-protected by committed run ref, got %d", wDel.Code)
	}

	// P0-13 & P1-23 negative: corrupt disk file (SHA mismatch / undecodable) must be rejected with 0 new image calls!
	corruptAsset, _ := assetSvc.SaveFromBytes(ctx, makeValidQ7PNG(t, 64, 64), "corrupt-sf.png", "image/png", "motion_q7_styleframe")
	_ = assetSvc.SetGovernance(ctx, asset.AssetGovernance{
		AssetID: corruptAsset.ID, OriginKind: asset.OriginAIGenerated, UsageClass: asset.UsageReferenceOnly, Verified: true,
	})
	if dp, dpErr := assetSvc.FilePath(corruptAsset); dpErr == nil {
		_ = os.WriteFile(dp, []byte("not-a-valid-png-corrupted"), 0o600)
	}
	geminiInlineBytes = nil
	wCorrupt := postGen(map[string]any{
		"prompt": "把品牌故事画成极简几何叙事动画", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "gemini-4-neon", "disableQualityLoop": true,
		"enableMotionSpecV2": true, "enableLocalPatchEdit": true,
		"enableNativeStyleframe": true, "styleframeAssetId": corruptAsset.ID,
	})
	if wCorrupt.Code != http.StatusOK {
		t.Fatalf("expected graceful degradation on corrupt reused styleframe, got %d: %s", wCorrupt.Code, wCorrupt.Body.String())
	}
	if imageCalls != prevImageCalls {
		t.Fatalf("P0-13: corrupt reuse MUST NEVER fall back to generating a new image")
	}
	if len(geminiInlineBytes) != 0 {
		t.Fatalf("P1-23: corrupt styleframe bytes MUST NEVER be sent as attachment")
	}

	// Gate 1 (Strict Styleframe Reuse): with strictStyleframeReuse=true, corrupt/missing/ref-fail
	// MUST abort with HTTP 422 BEFORE any text or image model call (0 text calls, 0 image calls)!
	textBeforeStrict := geminiCalls
	imgBeforeStrict := imageCalls
	wStrictCorrupt := postGen(map[string]any{
		"prompt": "把品牌故事画成极简几何叙事动画", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "gemini-4-neon", "disableQualityLoop": true,
		"enableMotionSpecV2": true, "enableLocalPatchEdit": true,
		"enableNativeStyleframe": true, "styleframeAssetId": corruptAsset.ID, "strictStyleframeReuse": true,
	})
	if wStrictCorrupt.Code != http.StatusUnprocessableEntity {
		t.Fatalf("Gate 1: expected 422 on strictStyleframeReuse with corrupt asset, got %d: %s", wStrictCorrupt.Code, wStrictCorrupt.Body.String())
	}
	wStrictMissing := postGen(map[string]any{
		"prompt": "把品牌故事画成极简几何叙事动画", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "gemini-4-neon", "disableQualityLoop": true,
		"enableMotionSpecV2": true, "enableLocalPatchEdit": true,
		"enableNativeStyleframe": true, "styleframeAssetId": "ast_does_not_exist", "strictStyleframeReuse": true,
	})
	if wStrictMissing.Code != http.StatusUnprocessableEntity {
		t.Fatalf("Gate 1: expected 422 on strictStyleframeReuse with missing asset, got %d: %s", wStrictMissing.Code, wStrictMissing.Body.String())
	}
	if geminiCalls != textBeforeStrict || imageCalls != imgBeforeStrict {
		t.Fatalf("Gate 1 violation: strictStyleframeReuse failure must invoke 0 text and 0 image calls, got deltaText=%d deltaImg=%d",
			geminiCalls-textBeforeStrict, imageCalls-imgBeforeStrict)
	}
}

func TestQ7Stabilization_P011_PlanningContractReconciliationAndM4(t *testing.T) {
	t.Setenv("CANVLOOM_MOTION_Q7_MULTIMODAL_ASSETS", "true")
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	dataDir := t.TempDir()
	creds, err := credential.NewStore(db, dataDir, "")
	if err != nil {
		t.Fatalf("creds: %v", err)
	}

	pngHero := makeValidQ7PNG(t, 200, 120)
	b64Hero := base64.StdEncoding.EncodeToString(pngHero)
	var planningBody, implementingBody string
	var observedImgSize string
	textCalls := 0

	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/images/generations") {
			var reqBody map[string]any
			_ = json.NewDecoder(r.Body).Decode(&reqBody)
			observedImgSize, _ = reqBody["size"].(string)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model": "gpt-image-2-codex",
				"data":  []map[string]any{{"b64_json": b64Hero}},
				"usage": map[string]any{"input_tokens": 100, "output_tokens": 500, "total_tokens": 600},
			})
			return
		}
		textCalls++
		var rawReq map[string]any
		_ = json.NewDecoder(r.Body).Decode(&rawReq)
		joined := ""
		if msgs, ok := rawReq["messages"].([]any); ok {
			for _, mAny := range msgs {
				m, _ := mAny.(map[string]any)
				if s, ok := m["content"].(string); ok {
					joined += s + "\n"
				}
			}
		}
		var content string
		if textCalls == 1 {
			planningBody = joined
			// Simulate REAL S02 failure mode: Planner OMITS obj-hero-asset-1 despite receiving contract!
			content = `{"schemaVersion":"2.0","title":"Headphone","intent":{"type":"showcase","objective":"ad"},"canvas":{"width":960,"height":540,"fps":24,"duration":8},"seed":1,"artDirection":{"concept":"studio","palette":["#0b1220","#fff"],"typography":"sans","composition":"hero","motionLanguage":"smooth"},"scenes":[{"id":"s01","start":0,"end":8,"purpose":"hero","visual":"product","objects":[{"id":"obj-title","label":"Title","role":"headline","renderKind":"html","lifecycle":[0,8],"copyText":"AETHER ONE"}]}]}`
		} else {
			implementingBody = joined
			assetID := ""
			if idx := strings.Index(joined, `assetId="ast_`); idx >= 0 {
				rest := joined[idx+len(`assetId="`):]
				if end := strings.Index(rest, `"`); end > 0 {
					assetID = rest[:end]
				}
			}
			// Implementer binds the authorized asset cleanly inside declared scene s01.
			content = fmt.Sprintf(`<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;width:100%%;height:100%%;background:#0b1220;overflow:hidden;}</style></head><body><div data-cv-scene="s01"><img data-cv-obj="obj-hero-asset-1" data-cv-asset-id="%s" src="/api/v1/assets/%s/content" style="position:absolute;left:80px;top:90px;width:400px;height:240px;" /><div data-cv-obj="obj-title" style="position:absolute;left:520px;top:200px;color:#fff;font-size:36px;">AETHER ONE</div></div><script>const tl=gsap.timeline({paused:true});tl.fromTo('[data-cv-obj=obj-hero-asset-1]',{x:-20},{x:20,duration:8});CanvloomMotion.registerTimeline(tl,8);</script></body></html>`, assetID, assetID)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"id": "cmpl", "model": "mock-text",
			"choices": []map[string]any{{"delta": map[string]any{"content": content}, "finish_reason": "stop"}},
			"usage":   map[string]any{"prompt_tokens": 100, "completion_tokens": 200, "total_tokens": 300},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", chunk)
	}))
	defer mockUpstream.Close()

	provSvc := provider.NewService(db, creds)
	prov, _ := provSvc.Create(ctx, provider.ProviderInput{
		Name: "Mock P011", BaseURL: mockUpstream.URL, APIKey: "k",
		Channels: []provider.ChannelInput{
			{ProtocolType: openai.ProtocolChat, BaseURLMode: "root", TimeoutMs: 10000},
			{ProtocolType: openai.ProtocolImagesGenerate, BaseURLMode: "root", TimeoutMs: 10000},
		},
	})
	routerEng := NewRouter(config.Config{DataDir: dataDir, AssetsDir: dataDir + "/assets"}, db, creds, nil)
	postJSON := func(path string, payload map[string]any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		return w
	}

	wGen := postJSON("/api/v1/motion/generate", map[string]any{
		"prompt": "高端无线头戴式耳机产品宣传动效", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-text", "disableQualityLoop": true,
		"enableMotionSpecV2": true, "enableLocalPatchEdit": true,
		"enableMultimodalAssets": true, "authorizeImageGeneration": true, "maxImageCalls": 1,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "gpt-image-2", "imageSize": "1536x1024",
	})
	if wGen.Code != http.StatusOK {
		t.Fatalf("P0-11 generate failed (%d): %s", wGen.Code, wGen.Body.String())
	}
	if observedImgSize != "1536x1024" {
		t.Fatalf("expected Q7-B imageSize passthrough 1536x1024, got %q", observedImgSize)
	}
	if !strings.Contains(planningBody, "AUTHORIZED PRODUCTION ASSETS FOR PLANNING") || !strings.Contains(planningBody, `objectId="obj-hero-asset-1"`) {
		t.Fatalf("P0-11: Planning prompt missing authoritative production asset contract")
	}
	if !strings.Contains(implementingBody, "AUTHORIZED PRODUCTION ASSETS") {
		t.Fatalf("P0-11: Implementing prompt missing authoritative production asset contract")
	}

	var genResp struct {
		RunID      string `json:"runId"`
		RevisionID string `json:"revisionId"`
		HTMLSHA256 string `json:"htmlSha256"`
		SpecSHA256 string `json:"specSha256"`
		Q7Report   struct {
			ProductionAssetEvidence motionagent.Q7BProductionAssetEvidence `json:"productionAssetEvidence"`
		} `json:"q7Report"`
	}
	_ = json.Unmarshal(wGen.Body.Bytes(), &genResp)
	pe := genResp.Q7Report.ProductionAssetEvidence
	if pe.PlannedInSpec || !pe.ReconciledIntoSpec || !pe.EditableImageLayerReady || pe.ModelReturned != "gpt-image-2-codex" || pe.ActualWidth != 200 {
		t.Fatalf("unexpected P0-11/P1-21 evidence: %+v", pe)
	}

	// Verify M4 replace_asset + set_image_frame + undo now work with 0 LLM calls on the reconciled object!
	assetSvc := asset.NewService(db, dataDir+"/assets")
	replAsset, _ := assetSvc.SaveFromBytes(ctx, makeValidQ7JPEG(t, 180, 100), "repl.jpg", "image/jpeg", "upload")
	callsBefore := textCalls
	wPatch := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/patch", map[string]any{
		"baseRevisionId": genResp.RevisionID, "baseHtmlSha256": genResp.HTMLSHA256, "baseSpecSha256": genResp.SpecSHA256,
		"ops": []map[string]any{
			{"op": "replace_asset", "objectId": "obj-hero-asset-1", "assetId": replAsset.ID},
			{"op": "set_image_frame", "objectId": "obj-hero-asset-1", "fit": "cover", "zoom": 1.1, "posX": 55},
		},
	})
	if wPatch.Code != http.StatusOK || textCalls != callsBefore {
		t.Fatalf("P0-11 M4 patch failed (%d) or invoked LLM: %s", wPatch.Code, wPatch.Body.String())
	}
}

func TestQ7Stabilization_P011_ReconcileRejectsUnsafeCasesAndRealS02Offline(t *testing.T) {
	// 1. Negative cases: reference_only promotion forbidden, unauthorized asset flagged, undeclared scene refused.
	manifest := []spec.MotionAssetManifestEntry{
		{AssetID: "ast_ref", URL: "/api/v1/assets/ast_ref/content", UsageClass: "reference_only", AuthorizedForProduction: false, ObjectID: "obj-ref"},
		{AssetID: "ast_prod", URL: "/api/v1/assets/ast_prod/content", UsageClass: "production_asset", AuthorizedForProduction: true, ObjectID: "obj-prod", Width: 100, Height: 100},
	}
	badSpec := &spec.MotionSpec{
		SchemaVersion: "2.0",
		Scenes: []spec.Scene{
			{
				ID: "s01", Start: 0, End: 8,
				Objects: []spec.SceneObject{
					{ID: "obj-bad-ref", RenderKind: "image_layer", AssetBinding: &spec.ObjectAssetBinding{AssetID: "ast_ref"}},
					{ID: "obj-dup", RenderKind: "html"},
					{ID: "obj-dup", RenderKind: "html"},
				},
			},
		},
	}
	// HTML places ast_prod in an UNDECLARED scene s99 -> must NOT be reconciled!
	badHTML := `<div data-cv-scene="s99"><img data-cv-obj="obj-prod" data-cv-asset-id="ast_prod" src="/api/v1/assets/ast_prod/content"/></div>`
	res := motionagent.ReconcileProductionAssetObjects(badSpec, badHTML, manifest)
	if res.PlannedInSpec || res.ReconciledIntoSpec || len(res.Mismatches) < 3 {
		t.Fatalf("expected reconciliation refusal & >=3 mismatches, got %+v", res)
	}

	// P0-14: Declared image_layer in Spec that is NOT actually bound in HTML must NOT mark PlannedInSpec=true.
	specOnly := &spec.MotionSpec{
		SchemaVersion: "2.0",
		Scenes: []spec.Scene{
			{
				ID: "s01", Start: 0, End: 8,
				Objects: []spec.SceneObject{
					{ID: "obj-prod", RenderKind: "image_layer", AssetBinding: &spec.ObjectAssetBinding{AssetID: "ast_prod"}},
				},
			},
		},
	}
	resSpecOnly := motionagent.ReconcileProductionAssetObjects(specOnly, `<div data-cv-scene="s01">no image here</div>`, manifest)
	if resSpecOnly.PlannedInSpec || len(resSpecOnly.Mismatches) == 0 {
		t.Fatalf("P0-14: Spec-only image_layer without actual DOM binding must fail PlannedInSpec, got %+v", resSpecOnly)
	}

	// P1-23: PrepareStyleframeAttachment must reject corrupt/undecodable bytes.
	if _, _, _, _, _, _, attErr := motionagent.PrepareStyleframeAttachment([]byte("corrupt-bytes"), "image/png"); attErr == nil {
		t.Fatalf("P1-23: expected PrepareStyleframeAttachment to reject corrupt bytes")
	}

	// Zero-paid pre-flight check of the real S03 styleframe file if present locally (read-only).
	if s03Raw, errS03 := os.ReadFile("../../data/assets/e9/e9cf4677e381a367cde114b5dfb2e0c82b625575c361e7aafbfbffc289ac7f82.png"); errS03 == nil {
		outB, outMime, outW, outH, derived, outSHA, attErr := motionagent.PrepareStyleframeAttachment(s03Raw, "image/png")
		if attErr != nil {
			t.Fatalf("real S03 styleframe PrepareStyleframeAttachment failed: %v", attErr)
		}
		t.Logf("REAL_S03_STYLEFRAME_PREFLIGHT: origBytes=%d derived=%v outMime=%s outDims=%dx%d outBytes=%d outSha256=%s",
			len(s03Raw), derived, outMime, outW, outH, len(outB), outSHA)
		if !derived || outMime != "image/jpeg" || len(outB) >= len(s03Raw) || outW != 1280 || outH != 720 {
			t.Fatalf("unexpected real S03 derived attachment: derived=%v mime=%s %dx%d bytes=%d", derived, outMime, outW, outH, len(outB))
		}
	}

	// 2. Section 7 Offline Regression on REAL S02 artifact if present locally (read-only copy in memory).
	s02HTMLBytes, err1 := os.ReadFile("../../data/motion-quality/q7-live-smoke-20261219/S02/motion.html")
	s02SpecBytes, err2 := os.ReadFile("../../data/motion-quality/q7-live-smoke-20261219/S02/spec.json")
	s02ManBytes, err3 := os.ReadFile("../../data/motion-quality/q7-live-smoke-20261219/S02/asset_manifest.json")
	if err1 == nil && err2 == nil && err3 == nil {
		var realSpec spec.MotionSpec
		var realMan []spec.MotionAssetManifestEntry
		if err := json.Unmarshal(s02SpecBytes, &realSpec); err != nil {
			t.Fatalf("unmarshal real S02 spec: %v", err)
		}
		if err := json.Unmarshal(s02ManBytes, &realMan); err != nil {
			t.Fatalf("unmarshal real S02 manifest: %v", err)
		}
		rec := motionagent.ReconcileProductionAssetObjects(&realSpec, string(s02HTMLBytes), realMan)
		if rec.PlannedInSpec {
			t.Fatalf("expected original S02 Spec to show PlannedInSpec=false")
		}
		if !rec.ReconciledIntoSpec || len(rec.ReconciledObjectIDs) != 1 || rec.ReconciledObjectIDs[0] != "obj-hero-asset-1" {
			t.Fatalf("expected trusted-contract reconciliation of obj-hero-asset-1 on real S02 copy, got %+v", rec)
		}
	}
}

func TestQ7Stabilization_P016_DisableRetriesAndFailureQ7Evidence(t *testing.T) {
	t.Setenv("CANVLOOM_MOTION_Q7_NATIVE_STYLEFRAME", "true")
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	dataDir := t.TempDir()
	creds, err := credential.NewStore(db, dataDir, "")
	if err != nil {
		t.Fatalf("creds: %v", err)
	}

	assetSvc := asset.NewService(db, dataDir+"/assets")
	sfAsset, err := assetSvc.SaveFromBytes(ctx, makeValidQ7PNG(t, 256, 144), "p016-sf.png", "image/png", "motion_q7_styleframe")
	if err != nil {
		t.Fatalf("save sf: %v", err)
	}
	if err := assetSvc.SetGovernance(ctx, asset.AssetGovernance{
		AssetID: sfAsset.ID, OriginKind: asset.OriginAIGenerated, UsageClass: asset.UsageReferenceOnly, Verified: true,
	}); err != nil {
		t.Fatalf("gov sf: %v", err)
	}

	validSpec := `{"schemaVersion":"2.0","title":"Brand","intent":{"type":"brand","objective":"story"},"canvas":{"width":960,"height":540,"fps":24,"duration":8},"seed":7,"artDirection":{"concept":"minimal","palette":["#0f172a","#38bdf8"],"typography":"sans","composition":"geometric","motionLanguage":"crisp"},"scenes":[{"id":"s01","start":0,"end":8,"purpose":"brand","visual":"morph","objects":[{"id":"obj-title","label":"Title","role":"headline","renderKind":"html","lifecycle":[0,8],"copyText":"Brand"}]}]}`
	validHTML := `<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;width:100%;height:100%;background:#0f172a;overflow:hidden;}</style></head><body><div data-cv-scene="s01"><div id="t" data-cv-obj="obj-title" style="position:absolute;left:100px;top:200px;color:#38bdf8;font-size:40px;">Brand</div></div><script>const tl=gsap.timeline({paused:true});tl.fromTo('#t',{opacity:0},{opacity:1,duration:8});CanvloomMotion.registerTimeline(tl,8);</script></body></html>`

	var mu sync.Mutex
	scenario := ""
	textCalls := 0
	imageCalls := 0
	setScenario := func(s string) {
		mu.Lock()
		scenario = s
		textCalls = 0
		imageCalls = 0
		mu.Unlock()
	}
	getCounts := func() (int, int) {
		mu.Lock()
		defer mu.Unlock()
		return textCalls, imageCalls
	}
	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/images/generations") {
			mu.Lock()
			imageCalls++
			mu.Unlock()
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		mu.Lock()
		textCalls++
		curCall := textCalls
		curScenario := scenario
		mu.Unlock()
		writeGemini := func(txt string) {
			w.Header().Set("Content-Type", "text/event-stream")
			chunk, _ := json.Marshal(map[string]any{
				"modelVersion": "gemini-4-neon",
				"candidates":   []map[string]any{{"content": map[string]any{"role": "model", "parts": []map[string]any{{"text": txt}}}, "finishReason": "STOP"}},
				"usageMetadata": map[string]any{
					"promptTokenCount": 80, "candidatesTokenCount": 120, "totalTokenCount": 200,
				},
			})
			_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
		}

		switch curScenario {
		case "plan_eof":
			hj, ok := w.(http.Hijacker)
			if ok {
				conn, _, _ := hj.Hijack()
				if conn != nil {
					_ = conn.Close()
				}
				return
			}
			w.WriteHeader(http.StatusBadGateway)
		case "plan_invalid_json":
			writeGemini("{not valid json at all")
		case "impl_broken_html":
			if curCall == 1 {
				writeGemini(validSpec)
			} else {
				writeGemini("<div>broken incomplete html without closing tags or gsap</div>")
			}
		case "ok":
			if curCall == 1 {
				writeGemini(validSpec)
			} else {
				writeGemini(validHTML)
			}
		case "default_retry_plan":
			if curCall == 1 {
				writeGemini("{broken json on first attempt")
			} else if curCall == 2 {
				writeGemini(validSpec)
			} else {
				writeGemini(validHTML)
			}
		}
	}))
	defer mockUpstream.Close()

	provSvc := provider.NewService(db, creds)
	prov, _ := provSvc.Create(ctx, provider.ProviderInput{
		Name: "P016 Mock Gemini", BaseURL: mockUpstream.URL, APIKey: "k",
		Channels: []provider.ChannelInput{
			{ProtocolType: gemini.ProtocolGenerate, BaseURLMode: "root", TimeoutMs: 10000},
		},
	})
	routerEng := NewRouter(config.Config{DataDir: dataDir, AssetsDir: dataDir + "/assets"}, db, creds, nil)
	postGen := func(disableRetries bool) *httptest.ResponseRecorder {
		payload := map[string]any{
			"prompt": "把品牌故事画成极简几何叙事动画", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9",
			"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
			"disableQualityLoop": true, "enableMotionSpecV2": true, "enableLocalPatchEdit": true,
			"enableNativeStyleframe": true, "styleframeAssetId": sfAsset.ID, "strictStyleframeReuse": true,
			"budget": map[string]any{
				"maxCalls": 4, "disableQualityLoop": true, "disableRetries": disableRetries,
			},
		}
		raw, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		return w
	}

	// 1. Planning EOF with disableRetries=true: MUST make exactly 1 text call, 0 image calls, and preserve q7Report!
	setScenario("plan_eof")
	w1 := postGen(true)
	tc1, ic1 := getCounts()
	if w1.Code != http.StatusBadGateway || tc1 != 1 || ic1 != 0 {
		t.Fatalf("P0-16 plan_eof: expected 502 with textCalls=1 imgCalls=0, got code=%d text=%d img=%d body=%s", w1.Code, tc1, ic1, w1.Body.String())
	}
	var eofResp struct {
		Q7Report  *motionagent.Q7MultimodalReport `json:"q7Report"`
		RunReport struct {
			Q7Report *motionagent.Q7MultimodalReport `json:"q7Report"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(w1.Body.Bytes(), &eofResp)
	if eofResp.Q7Report == nil || eofResp.RunReport.Q7Report == nil || eofResp.RunReport.Q7Report.StyleframeEvidence == nil {
		t.Fatalf("Failure-state q7Report missing on Planning EOF: %s", w1.Body.String())
	}
	sfEv := eofResp.RunReport.Q7Report.StyleframeEvidence
	if !sfEv.ReusedExistingStyleframe || !sfEv.ReuseRefPinned || !sfEv.GatePassed || sfEv.AttachmentPrepared || sfEv.SentToTextModel || sfEv.AttachedToTextModel {
		t.Fatalf("Failure-state q7Report evidence inaccurate: %+v", sfEv)
	}

	// 2. Planning invalid JSON with disableRetries=true: MUST make exactly 1 text call (no second Planning attempt).
	setScenario("plan_invalid_json")
	w2 := postGen(true)
	tc2, ic2 := getCounts()
	if w2.Code != http.StatusBadGateway || tc2 != 1 || ic2 != 0 {
		t.Fatalf("P0-16 plan_invalid_json: expected 502 with textCalls=1 imgCalls=0, got code=%d text=%d img=%d", w2.Code, tc2, ic2)
	}

	// 3. Planning succeeds, Implementing returns broken HTML with disableRetries=true: MUST make <=2 text calls (NO technical repair!).
	setScenario("impl_broken_html")
	w3 := postGen(true)
	tc3, ic3 := getCounts()
	if w3.Code != http.StatusBadGateway || tc3 != 2 || ic3 != 0 {
		t.Fatalf("P0-16 impl_broken_html: expected 502 with textCalls=2 (no repair) imgCalls=0, got code=%d text=%d img=%d", w3.Code, tc3, ic3)
	}

	// 4. Normal success path with disableRetries=true: Planning 1 + Implementing 1 = 2 calls, HTTP 200.
	setScenario("ok")
	w4 := postGen(true)
	tc4, ic4 := getCounts()
	if w4.Code != http.StatusOK || tc4 != 2 || ic4 != 0 {
		t.Fatalf("P0-16 ok: expected 200 with textCalls=2 imgCalls=0, got code=%d text=%d img=%d", w4.Code, tc4, ic4)
	}

	// 5. Default non-strict mode (disableRetries=false): Planning retries once on invalid JSON and succeeds (3 calls).
	setScenario("default_retry_plan")
	w5 := postGen(false)
	tc5, ic5 := getCounts()
	if w5.Code != http.StatusOK || tc5 != 3 || ic5 != 0 {
		t.Fatalf("P0-16 default_retry_plan: expected 200 with textCalls=3 imgCalls=0, got code=%d text=%d img=%d", w5.Code, tc5, ic5)
	}
}
