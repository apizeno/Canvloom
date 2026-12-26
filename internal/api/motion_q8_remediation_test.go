package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/openai"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

func TestQ8P0RemediationBackendGovernanceRecipeImageRoutingAndModePolicy(t *testing.T) {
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

	var mu sync.Mutex
	var capturedTextBodies []string
	var capturedImageCount int

	validSpecJSON := `{"schemaVersion":"1.0","title":"Q8 Remediation","intent":{"type":"showcase","objective":"test"},"canvas":{"width":960,"height":540,"fps":24,"duration":6},"seed":11,"artDirection":{"concept":"clean","palette":["#0f172a","#38bdf8","#f8fafc"],"typography":"sans","composition":"centered","motionLanguage":"smooth"},"visualStyleContract":{"paletteHex":["#0f172a","#38bdf8","#f8fafc"],"lightingMood":"studio","surfaceFinish":"matte","focalStructure":"centered"},"scenes":[{"id":"s1","start":0,"end":6,"purpose":"hero","visual":"main"}]}`
	validHTML := `<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;width:100vw;height:100vh;overflow:hidden;background:#0f172a;color:#f8fafc}#hero{position:absolute;left:20%;top:25%;width:60%;height:50%;background:#38bdf8;border-radius:16px}</style></head><body><div data-cv-scene="s1"><div id="hero" data-cv-obj="obj-hero">OK</div></div><script>const tl=gsap.timeline({paused:true});tl.to('#hero',{x:100,duration:6,ease:'none'},0);CanvloomMotion.registerTimeline(tl,6);</script></body></html>`

	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/images/generations") {
			mu.Lock()
			capturedImageCount++
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model": "mock-img-v1",
				"data":  []map[string]any{{"b64_json": b64PNG}},
			})
			return
		}

		var rawBody bytes.Buffer
		_, _ = rawBody.ReadFrom(r.Body)
		bodyStr := rawBody.String()
		mu.Lock()
		capturedTextBodies = append(capturedTextBodies, bodyStr)
		mu.Unlock()

		var req struct {
			Model          string `json:"model"`
			ResponseFormat *struct {
				Type string `json:"type"`
			} `json:"response_format"`
		}
		_ = json.Unmarshal(rawBody.Bytes(), &req)

		content := validHTML
		if (req.ResponseFormat != nil && (req.ResponseFormat.Type == "json_object" || req.ResponseFormat.Type == "json_schema")) ||
			(strings.Contains(bodyStr, "MotionSpec") && !strings.Contains(bodyStr, "HTML")) {
			content = validSpecJSON
		}

		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"id":    "chatcmpl-q8-rem",
			"model": req.Model,
			"choices": []map[string]any{
				{"delta": map[string]any{"content": content}, "finish_reason": "stop"},
			},
			"usage": map[string]any{"prompt_tokens": 110, "completion_tokens": 220, "total_tokens": 330},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", chunk)
	}))
	defer mockUpstream.Close()

	provSvc := provider.NewService(db, creds)
	prov, err := provSvc.Create(ctx, provider.ProviderInput{
		Name:    "Q8 Remediation Mock Provider",
		BaseURL: mockUpstream.URL,
		APIKey:  "sk-mock-q8-rem",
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

	uploadMultipart := func(endpoint, filename string, data []byte) (int, map[string]any) {
		t.Helper()
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		fw, err := mw.CreateFormFile("file", filename)
		if err != nil {
			t.Fatalf("create form file: %v", err)
		}
		_, _ = fw.Write(data)
		_ = mw.Close()
		req := httptest.NewRequest(http.MethodPost, endpoint, &buf)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}

	postGenerate := func(payload map[string]any) (int, map[string]any) {
		t.Helper()
		b, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}

	// --- Q8-P0-02: Upload regular production asset vs verified reference_only styleframe ---
	codeProd, prodAsset := uploadMultipart("/api/v1/assets", "product.png", pngBytes)
	if codeProd != http.StatusCreated {
		t.Fatalf("regular upload failed: %d %v", codeProd, prodAsset)
	}
	prodID := prodAsset["id"].(string)
	if prodAsset["usageClass"] != asset.UsageProductionAsset {
		t.Fatalf("expected regular upload usageClass=production_asset, got %v", prodAsset["usageClass"])
	}

	// Upload IDENTICAL bytes via dedicated styleframe endpoint -> creates independent reference_only record.
	codeSF, sfAsset := uploadMultipart("/api/v1/motion/styleframes/upload", "styleframe.png", pngBytes)
	if codeSF != http.StatusCreated {
		t.Fatalf("styleframe upload failed: %d %v", codeSF, sfAsset)
	}
	sfID := sfAsset["id"].(string)
	if sfID == prodID {
		t.Fatalf("styleframe upload MUST create independent asset ID, got same %s", sfID)
	}
	if sfAsset["usageClass"] != asset.UsageReferenceOnly || sfAsset["verified"] != true {
		t.Fatalf("expected verified reference_only styleframe, got %v", sfAsset)
	}

	// Verify GET /api/v1/assets exposes governance and did NOT mutate prodID.
	wList := httptest.NewRecorder()
	routerEng.ServeHTTP(wList, httptest.NewRequest(http.MethodGet, "/api/v1/assets", nil))
	var listRes struct {
		Assets []asset.Asset `json:"assets"`
	}
	_ = json.Unmarshal(wList.Body.Bytes(), &listRes)
	foundProd, foundSF := false, false
	for _, item := range listRes.Assets {
		if item.ID == prodID && item.UsageClass == asset.UsageProductionAsset {
			foundProd = true
		}
		if item.ID == sfID && item.UsageClass == asset.UsageReferenceOnly && item.Verified != nil && *item.Verified {
			foundSF = true
		}
	}
	if !foundProd || !foundSF {
		t.Fatalf("expected both intact production_asset and verified reference_only in list: prod=%v sf=%v", foundProd, foundSF)
	}

	// Strict reuse of production_asset as styleframe MUST return 422 with 0 image calls & 0 text calls.
	mu.Lock()
	capturedTextBodies = nil
	capturedImageCount = 0
	mu.Unlock()
	code422, _ := postGenerate(map[string]any{
		"prompt": "Brand intro", "mode": "standard", "durationSec": 6,
		"routeMode": "manual", "providerId": prov.ID, "model": "gpt-4o",
		"enableNativeStyleframe": true, "styleframeAssetId": prodID, "strictStyleframeReuse": true,
	})
	if code422 != http.StatusUnprocessableEntity {
		t.Fatalf("expected HTTP 422 on strict reuse of production_asset, got %d", code422)
	}
	if len(capturedTextBodies) != 0 || capturedImageCount != 0 {
		t.Fatalf("strict reuse rejection must make 0 calls, got text=%d image=%d", len(capturedTextBodies), capturedImageCount)
	}

	// Non-strict reuse failure (using production_asset as styleframeAssetId) MUST NOT fall back to paid image gen
	// AND MUST mark modePolicy.styleframePolicy="degraded" & modePolicy.degraded=true (Q8-P0-05).
	codeDeg, degRes := postGenerate(map[string]any{
		"prompt": "Brand intro", "mode": "standard", "durationSec": 6,
		"routeMode": "manual", "providerId": prov.ID, "model": "gpt-4o",
		"enableNativeStyleframe": true, "styleframeAssetId": prodID,
		"authorizeImageGeneration": true, "imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-img",
	})
	if codeDeg != http.StatusOK || capturedImageCount != 0 {
		t.Fatalf("non-strict reuse failure must not call image API: code=%d imageCalls=%d", codeDeg, capturedImageCount)
	}
	degPolicy := mustMap(t, degRes, "modePolicy")
	if degPolicy["styleframePolicy"] != "degraded" || degPolicy["degraded"] != true {
		t.Fatalf("expected styleframePolicy=degraded & degraded=true on failed reuse, got %v", degPolicy)
	}

	// Verified reference_only reuse succeeds with real vision image attachment in BOTH planning & implementing & 0 image calls.
	mu.Lock()
	capturedTextBodies = nil
	capturedImageCount = 0
	mu.Unlock()
	codeOK, sfRes := postGenerate(map[string]any{
		"prompt": "Minimal luxury brand reveal", "mode": "standard", "durationSec": 6,
		"routeMode": "manual", "providerId": prov.ID, "model": "gpt-4o",
		"enableNativeStyleframe": true, "styleframeAssetId": sfID, "strictStyleframeReuse": true,
	})
	if codeOK != http.StatusOK || capturedImageCount != 0 {
		t.Fatalf("verified styleframe reuse failed: code=%d imageCalls=%d res=%v", codeOK, capturedImageCount, sfRes)
	}
	if len(capturedTextBodies) < 2 || !strings.Contains(capturedTextBodies[0], "image_url") || !strings.Contains(capturedTextBodies[1], "image_url") {
		t.Fatalf("expected vision image_url attached to both planning and implementing calls, got %d calls", len(capturedTextBodies))
	}
	sfPolicy := mustMap(t, sfRes, "modePolicy")
	sfActive := mustMap(t, sfPolicy, "activeInRun")
	if sfActive["nativeStyleframe"] != true {
		t.Fatalf("expected modePolicy.activeInRun.nativeStyleframe=true, got %v", sfPolicy)
	}

	// --- Q8-P0-03: Explicit authorized image generation with manual image routing & cap=1 ---
	mu.Lock()
	capturedTextBodies = nil
	capturedImageCount = 0
	mu.Unlock()
	maxOne := 1
	codeImg, imgRes := postGenerate(map[string]any{
		"prompt": "Luxury headphones showcase with dramatic rim lighting", "mode": "standard", "durationSec": 6,
		"routeMode": "manual", "providerId": prov.ID, "model": "gpt-4o",
		"enableNativeStyleframe": true, "authorizeImageGeneration": true, "maxImageCalls": maxOne,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-img-v1",
	})
	if codeImg != http.StatusOK {
		t.Fatalf("authorized image gen failed: code=%d res=%v", codeImg, imgRes)
	}
	if capturedImageCount != 1 {
		t.Fatalf("expected exactly 1 mock image call under maxImageCalls=1, got %d", capturedImageCount)
	}
	imgRunRep := mustMap(t, imgRes, "runReport")
	if _, hasCost := imgRunRep["estimatedCostUsd"]; hasCost && imgRunRep["estimatedCostUsd"] != nil {
		t.Fatalf("unknown cost must remain nil, got %v", imgRunRep["estimatedCostUsd"])
	}

	// --- Q8-P0-04: Explicit Recipe selection produces distinct backend recipe & LLM context ---
	mu.Lock()
	capturedTextBodies = nil
	mu.Unlock()
	samePrompt := "Showcase our next-generation modular audio processor"
	_, rec1Res := postGenerate(map[string]any{
		"prompt": samePrompt, "mode": "standard", "entryMode": "template",
		"recipeId": "recipe-3d-product-explainer", "durationSec": 6,
		"routeMode": "manual", "providerId": prov.ID, "model": "gpt-4o",
	})
	mu.Lock()
	rec1Prompts := strings.Join(capturedTextBodies, "\n")
	capturedTextBodies = nil
	mu.Unlock()

	_, rec2Res := postGenerate(map[string]any{
		"prompt": samePrompt, "mode": "standard", "entryMode": "template",
		"recipeId": "recipe-card-product-show", "durationSec": 6,
		"routeMode": "manual", "providerId": prov.ID, "model": "gpt-4o",
	})
	mu.Lock()
	rec2Prompts := strings.Join(capturedTextBodies, "\n")
	mu.Unlock()

	if rec1Res["recipeId"] != "recipe-3d-product-explainer" || rec2Res["recipeId"] != "recipe-card-product-show" {
		t.Fatalf("expected distinct explicit recipeIds, got %v vs %v", rec1Res["recipeId"], rec2Res["recipeId"])
	}
	rt1 := mustMap(t, rec1Res, "retrievalTrace")
	rt2 := mustMap(t, rec2Res, "retrievalTrace")
	if rt1["recipeSource"] != "explicit_template" || rt2["recipeSource"] != "explicit_template" {
		t.Fatalf("expected explicit_template recipeSource, got %v / %v", rt1["recipeSource"], rt2["recipeSource"])
	}
	if !strings.Contains(rec1Prompts, samePrompt) || !strings.Contains(rec2Prompts, samePrompt) {
		t.Fatalf("user prompt must be preserved verbatim")
	}
	if !strings.Contains(rec1Prompts, "recipe-3d-product-explainer") || !strings.Contains(rec2Prompts, "recipe-card-product-show") || rec1Prompts == rec2Prompts {
		t.Fatalf("expected distinct LLM prompt context for two different templates")
	}

	// --- Q8-P0-05: Fast mode + enableThreeHybrid=true + authorizeImageGeneration=true ---
	// MUST NOT inject Three.js contract into LLM request AND MUST make 0 image calls!
	mu.Lock()
	capturedTextBodies = nil
	capturedImageCount = 0
	mu.Unlock()
	codeFast, fastRes := postGenerate(map[string]any{
		"prompt": "Fast 3D test", "mode": "fast", "durationSec": 6,
		"routeMode": "manual", "providerId": prov.ID, "model": "gpt-4o",
		"enableThreeHybrid": true, "enableNativeStyleframe": true,
		"authorizeImageGeneration": true, "maxImageCalls": 2,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-img-v1",
	})
	if codeFast != http.StatusOK {
		t.Fatalf("fast mode failed: %d %v", codeFast, fastRes)
	}
	if capturedImageCount != 0 {
		t.Fatalf("fast mode MUST make 0 image calls, got %d", capturedImageCount)
	}
	if len(capturedTextBodies) != 1 {
		t.Fatalf("fast mode MUST make 1 text call, got %d", len(capturedTextBodies))
	}
	if strings.Contains(capturedTextBodies[0], "canvloom-three-bridge.js") {
		t.Fatalf("fast mode MUST NOT inject Three.js contract into implementing prompt")
	}
	fastPolicy := mustMap(t, fastRes, "modePolicy")
	fastSampling := mustMap(t, fastRes, "samplingPlan")
	if fastPolicy["threeHybridPolicy"] != "disabled" || fastPolicy["degraded"] != true {
		t.Fatalf("expected fast modePolicy threeHybridPolicy=disabled & degraded=true, got %v", fastPolicy)
	}
	if fastPolicy["autoCritiqueMaxFrames"] != float64(0) || fastPolicy["manualSamplingMaxFrames"] != fastSampling["maxFrames"] {
		t.Fatalf("expected fast autoCritiqueMaxFrames=0 and manualSamplingMaxFrames==samplingPlan.maxFrames, got policy=%v sampling=%v", fastPolicy, fastSampling)
	}
}
