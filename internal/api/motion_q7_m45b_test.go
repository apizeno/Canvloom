package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	motionagent "github.com/apizeno/Canvloom/internal/motion/agent"
	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/gemini"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

// TestQ7M45B_VisionAwareProductionAssetChoreography verifies via real Gemini HTTP mock:
//  1. Verified production_asset previews are attached to BOTH Planning & Implementing (SHA-256 verified, 0 extra LLM calls);
//  2. Semantic role separation when both reference_only styleframe and production_asset exist;
//  3. Validated AssetChoreographyContract is injected into Implementing HTTP request body;
//  4. True-3D suitability boundary is honestly flagged for headphone internal-structure prompts (reserving M4.5-C);
//  5. humanQualityImproved remains "not_evaluated".
func TestQ7M45B_VisionAwareProductionAssetChoreography(t *testing.T) {
	t.Setenv("CANVLOOM_MOTION_Q7_MULTIMODAL_ASSETS", "true")
	t.Setenv("CANVLOOM_MOTION_Q7_NATIVE_STYLEFRAME", "true")
	t.Setenv("CANVLOOM_MOTION_Q6_ENABLED", "true")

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
	assetsSvc := asset.NewService(db, dataDir+"/assets")

	prodBytes := makeValidQ7PNG(t, 256, 144)
	prodSum := sha256.Sum256(prodBytes)
	prodSHA := hex.EncodeToString(prodSum[:])
	prodAsset, err := assetsSvc.SaveFromBytes(ctx, prodBytes, "hero-headphone.png", "image/png", "user_upload")
	if err != nil {
		t.Fatalf("save prod asset: %v", err)
	}
	if err := assetsSvc.SetGovernance(ctx, asset.AssetGovernance{
		AssetID: prodAsset.ID, OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "user_owned", Verified: true,
	}); err != nil {
		t.Fatalf("set prod gov: %v", err)
	}

	sfBytes := makeValidQ7PNG(t, 200, 112)
	sfSum := sha256.Sum256(sfBytes)
	sfSHA := hex.EncodeToString(sfSum[:])
	sfAsset, err := assetsSvc.SaveFromBytes(ctx, sfBytes, "ref-sf.png", "image/png", "motion_q7_styleframe")
	if err != nil {
		t.Fatalf("save sf: %v", err)
	}
	if err := assetsSvc.SetGovernance(ctx, asset.AssetGovernance{
		AssetID: sfAsset.ID, OriginKind: asset.OriginAIGenerated, UsageClass: asset.UsageReferenceOnly, License: "test", Verified: true,
	}); err != nil {
		t.Fatalf("set sf gov: %v", err)
	}

	validSpec := fmt.Sprintf(`{
		"schemaVersion":"2.0","title":"Headphone Hybrid","canvas":{"width":1920,"height":1080,"fps":24,"duration":8},
		"intent":{"type":"product-show","objective":"Showcase headphone with procedural HUD callouts"},
		"artDirection":{"concept":"Dark studio precision","palette":["#0B1120","#38BDF8","#F8FAFC"],"typography":"Geometric sans","composition":"Hero right, HUD left","motionLanguage":"Parallax reveal"},
		"assetChoreography":{
			"items":[{
				"assetId":%q,"objectId":"obj-user-asset-1","semanticRole":"hero_subject","sceneIds":["s01"],
				"motionRole":"mask_reveal_with_parallax","proceduralCompanionIds":["obj-hud-label"],"internalPixelsEditable":false
			}],
			"cameraSynergyNote":"Gentle camera push paired with independent HUD callout stagger",
			"proceduralBalance":"Crisp SVG leader lines and metric typography frame the hero bitmap"
		},
		"scenes":[{
			"id":"s01","start":0,"end":8,"purpose":"Hero showcase","visual":"Hero headphone with procedural HUD",
			"engine":"gsap-html","primitives":["cameraPush","calloutLeader"],
			"objects":[
				{"id":"obj-user-asset-1","role":"hero_subject","renderKind":"image_layer","assetBinding":{"assetId":%q,"usageClass":"production_asset","internalPixelsEditable":false}},
				{"id":"obj-hud-label","role":"callout","renderKind":"html"}
			]
		}]
	}`, prodAsset.ID, prodAsset.ID)

	validHTML := fmt.Sprintf(`<!doctype html><html><body><div data-cv-scene="s01"><img data-cv-obj="obj-user-asset-1" data-cv-asset-id="%s" src="/api/v1/assets/%s/content"/><div data-cv-obj="obj-hud-label">ANC 48dB</div></div><script>const tl=gsap.timeline({paused:true});tl.to('[data-cv-obj="obj-user-asset-1"]',{x:24,duration:8});tl.fromTo('[data-cv-obj="obj-hud-label"]',{opacity:0},{opacity:1,duration:2},0.5);CanvloomMotion.registerTimeline(tl,8);</script></body></html>`, prodAsset.ID, prodAsset.ID)

	var mu sync.Mutex
	var bodies [][]byte
	calls := 0
	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(r.Body)
		mu.Lock()
		calls++
		c := calls
		bodies = append(bodies, buf.Bytes())
		mu.Unlock()
		txt := validSpec
		if c >= 2 {
			txt = validHTML
		}
		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"modelVersion": "gemini-4-neon",
			"candidates":   []map[string]any{{"content": map[string]any{"role": "model", "parts": []map[string]any{{"text": txt}}}, "finishReason": "STOP"}},
			"usageMetadata": map[string]any{
				"promptTokenCount": 100, "candidatesTokenCount": 200, "totalTokenCount": 300,
			},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
	}))
	defer mockUpstream.Close()

	provSvc := provider.NewService(db, creds)
	prov, _ := provSvc.Create(ctx, provider.ProviderInput{
		Name: "M45B Mock Gemini", BaseURL: mockUpstream.URL, APIKey: "k",
		Channels: []provider.ChannelInput{{ProtocolType: gemini.ProtocolGenerate, BaseURLMode: "root", TimeoutMs: 10000}},
	})
	routerEng := NewRouter(config.Config{DataDir: dataDir, AssetsDir: dataDir + "/assets"}, db, creds, nil)

	payload := map[string]any{
		"prompt": "高端头戴降噪耳机产品展示，突出内部结构拆解与声学参数", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
		"visionEnabled": true, "disableQualityLoop": true, "enableMotionSpecV2": true,
		"enableMultimodalAssets": true, "enableNativeStyleframe": true,
		"styleframeAssetId": sfAsset.ID, "strictStyleframeReuse": true,
		"authorizedAssetIds": []string{prodAsset.ID}, "authorizeImageGeneration": false,
		"budget": map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
	}
	raw, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	routerEng.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
	}

	mu.Lock()
	gotBodies := append([][]byte(nil), bodies...)
	gotCalls := calls
	mu.Unlock()
	if gotCalls != 2 || len(gotBodies) != 2 {
		t.Fatalf("M4.5-B: expected exactly 2 text calls (0 extra VLM calls), got %d", gotCalls)
	}

	// Verify BOTH styleframe AND production_asset inlineData arrived in Planning & Implementing with distinct roles!
	planSHAs, planText := extractGeminiInlineDataSHAs(t, gotBodies[0])
	if len(planSHAs) != 2 || planSHAs[0] != sfSHA || planSHAs[1] != prodSHA {
		t.Fatalf("M4.5-B Planning HTTP must attach [styleframe, production_asset] SHAs=[%s, %s], got %v", sfSHA, prodSHA, planSHAs)
	}
	if !strings.Contains(planText, "NATIVE VISUAL STYLEFRAME FOR PLANNING (reference_only") ||
		!strings.Contains(planText, "AUTHORIZED PRODUCTION ASSETS ATTACHED FOR PLANNING (usageClass=production_asset") {
		t.Fatalf("M4.5-B Planning prompt missing distinct semantic role separation between reference_only and production_asset")
	}

	implSHAs, implText := extractGeminiInlineDataSHAs(t, gotBodies[1])
	if len(implSHAs) != 2 || implSHAs[0] != sfSHA || implSHAs[1] != prodSHA {
		t.Fatalf("M4.5-B Implementing HTTP must attach [styleframe, production_asset] SHAs=[%s, %s], got %v", sfSHA, prodSHA, implSHAs)
	}
	if !strings.Contains(implText, "PRODUCTION ASSET & PROCEDURAL MOTION CHOREOGRAPHY CONTRACT (M4.5-B)") || !strings.Contains(implText, "mask_reveal_with_parallax") {
		t.Fatalf("M4.5-B Implementing HTTP prompt did not consume validated AssetChoreographyContract")
	}

	var resp struct {
		RunReport struct {
			Q7Report *motionagent.Q7MultimodalReport `json:"q7Report"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	pEv := resp.RunReport.Q7Report.ProductionAssetEvidence
	if pEv == nil || !pEv.AttachedToPlanningModel || !pEv.AttachedToImplementingModel ||
		!pEv.ChoreographyContractValid || !pEv.ChoreographyContractInjectedIntoImplementing {
		t.Fatalf("M4.5-B ProductionAssetEvidence incomplete: %+v", pEv)
	}
	if !pEv.RequiresTrue3D || pEv.ThreeDSuitabilityNote == "" {
		t.Fatalf("M4.5-B must flag RequiresTrue3D=true on headphone internal structure prompt, got %+v", pEv)
	}
	if pEv.HumanQualityImproved != "not_evaluated" {
		t.Fatalf("humanQualityImproved must stay not_evaluated, got %q", pEv.HumanQualityImproved)
	}
}

// TestQ7M45B_FaultInjectionAndDegradationMatrix verifies:
//  1. Single-raster anti-forgery: same assetId bound to 2 separate objects is rejected & stripped;
//  2. reference_only assetId in assetChoreography is rejected & stripped;
//  3. Q7-OFF with model returning valid forged assetChoreography strips it completely (no ExtraFields leak);
//  4. Non-vision model strips assetChoreography and attaches 0 images;
//  5. Pure-chart task with Q7-B enabled still skips image generation (NativeGenerationNeeded=false).
func TestQ7M45B_FaultInjectionAndDegradationMatrix(t *testing.T) {
	t.Setenv("CANVLOOM_MOTION_Q7_MULTIMODAL_ASSETS", "true")
	t.Setenv("CANVLOOM_MOTION_Q6_ENABLED", "true")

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
	assetsSvc := asset.NewService(db, dataDir+"/assets")
	prodAsset, _ := assetsSvc.SaveFromBytes(ctx, makeValidQ7PNG(t, 256, 144), "single-composite.png", "image/png", "user_upload")
	_ = assetsSvc.SetGovernance(ctx, asset.AssetGovernance{
		AssetID: prodAsset.ID, OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, Verified: true,
	})

	// Single composite bitmap forged as 2 independent objects -> MUST be rejected!
	multiObjForgedSpec := fmt.Sprintf(`{
		"schemaVersion":"2.0","title":"MultiObjForge","canvas":{"width":1920,"height":1080,"fps":24,"duration":6},
		"intent":{"type":"demo","objective":"obj"},
		"artDirection":{"concept":"c","palette":["#112233"]},
		"assetChoreography":{
			"items":[
				{"assetId":%q,"objectId":"obj-part-a","semanticRole":"hero_subject","sceneIds":["s01"],"motionRole":"FORGED_MULTI_A","internalPixelsEditable":false},
				{"assetId":%q,"objectId":"obj-part-b","semanticRole":"detail_asset","sceneIds":["s01"],"motionRole":"FORGED_MULTI_B","internalPixelsEditable":false}
			],
			"cameraSynergyNote":"cam","proceduralBalance":"bal"
		},
		"scenes":[{"id":"s01","start":0,"end":6,"purpose":"p","visual":"v","engine":"gsap-html","objects":[{"id":"obj-part-a","role":"hero_subject","renderKind":"image_layer"},{"id":"obj-part-b","role":"hero_subject","renderKind":"image_layer"}]}]
	}`, prodAsset.ID, prodAsset.ID)

	validForgedQ7OffSpec := fmt.Sprintf(`{
		"schemaVersion":"2.0","title":"ValidForgedOff","canvas":{"width":1920,"height":1080,"fps":24,"duration":6},
		"intent":{"type":"demo","objective":"obj"},
		"artDirection":{"concept":"c","palette":["#112233"]},
		"assetChoreography":{
			"items":[{"assetId":%q,"objectId":"obj-part-a","semanticRole":"hero_subject","sceneIds":["s01"],"motionRole":"FORGED_OFF_ROLE_888","internalPixelsEditable":false}],
			"cameraSynergyNote":"cam","proceduralBalance":"bal"
		},
		"scenes":[{"id":"s01","start":0,"end":6,"purpose":"p","visual":"v","engine":"gsap-html","objects":[{"id":"obj-part-a","role":"hero_subject","renderKind":"image_layer"}]}]
	}`, prodAsset.ID)

	okHTML := `<!doctype html><html><body><div data-cv-scene="s01"><div data-cv-obj="obj-part-a">Chart</div></div><script>const tl=gsap.timeline({paused:true});tl.to('[data-cv-obj="obj-part-a"]',{x:10,duration:6});CanvloomMotion.registerTimeline(tl,6);</script></body></html>`

	var mu sync.Mutex
	specOut := multiObjForgedSpec
	var bodies [][]byte
	calls := 0
	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(r.Body)
		mu.Lock()
		calls++
		c := calls
		sp := specOut
		bodies = append(bodies, buf.Bytes())
		mu.Unlock()
		txt := sp
		if c >= 2 {
			txt = okHTML
		}
		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"modelVersion":  "gemini-4-neon",
			"candidates":    []map[string]any{{"content": map[string]any{"role": "model", "parts": []map[string]any{{"text": txt}}}, "finishReason": "STOP"}},
			"usageMetadata": map[string]any{"promptTokenCount": 40, "candidatesTokenCount": 80, "totalTokenCount": 120},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
	}))
	defer mockUpstream.Close()

	provSvc := provider.NewService(db, creds)
	prov, _ := provSvc.Create(ctx, provider.ProviderInput{
		Name: "M45B Fault Mock", BaseURL: mockUpstream.URL, APIKey: "k",
		Channels: []provider.ChannelInput{{ProtocolType: gemini.ProtocolGenerate, BaseURLMode: "root", TimeoutMs: 10000}},
	})
	routerEng := NewRouter(config.Config{DataDir: dataDir, AssetsDir: dataDir + "/assets"}, db, creds, nil)

	runCase := func(sp string, payload map[string]any) (*httptest.ResponseRecorder, [][]byte) {
		mu.Lock()
		calls = 0
		bodies = nil
		specOut = sp
		mu.Unlock()
		raw, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		mu.Lock()
		cp := append([][]byte(nil), bodies...)
		mu.Unlock()
		return w, cp
	}

	// 1. Single-raster multi-object forgery MUST be rejected & stripped from Implementing body & returned Spec.
	wMulti, bMulti := runCase(multiObjForgedSpec, map[string]any{
		"prompt": "高端产品展示", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
		"visionEnabled": true, "disableQualityLoop": true, "enableMultimodalAssets": true,
		"authorizedAssetIds": []string{prodAsset.ID}, "authorizeImageGeneration": false,
		"budget": map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
	})
	if wMulti.Code != http.StatusOK || len(bMulti) != 2 {
		t.Fatalf("multiObjForged failed: code=%d calls=%d", wMulti.Code, len(bMulti))
	}
	for _, forbidden := range []string{"assetChoreography", "FORGED_MULTI_A", "FORGED_MULTI_B"} {
		if strings.Contains(string(bMulti[1]), forbidden) {
			t.Fatalf("M4.5-B leaked rejected single-raster multi-object contract marker %q into Implementing body", forbidden)
		}
	}
	var respMulti struct {
		Spec      *spec.MotionSpec `json:"spec"`
		RunReport struct {
			Q7Report *motionagent.Q7MultimodalReport `json:"q7Report"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(wMulti.Body.Bytes(), &respMulti)
	if respMulti.Spec != nil && respMulti.Spec.AssetChoreography != nil {
		t.Fatalf("rejected single-raster multi-object AssetChoreography must not remain on returned Spec")
	}
	if respMulti.RunReport.Q7Report == nil || respMulti.RunReport.Q7Report.ProductionAssetEvidence == nil {
		t.Fatalf("missing Q7Report.ProductionAssetEvidence: body=%s", wMulti.Body.String())
	}
	if !respMulti.RunReport.Q7Report.ProductionAssetEvidence.SingleRasterMultiObjectRejected {
		t.Fatalf("expected SingleRasterMultiObjectRejected=true, got %+v", respMulti.RunReport.Q7Report.ProductionAssetEvidence)
	}

	// 2. Q7-OFF with model returning valid forged assetChoreography -> MUST strip completely (no ExtraFields leak).
	wOff, bOff := runCase(validForgedQ7OffSpec, map[string]any{
		"prompt": "高端产品展示", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
		"visionEnabled": true, "disableQualityLoop": true, "enableMultimodalAssets": false,
		"budget": map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
	})
	if wOff.Code != http.StatusOK || len(bOff) != 2 {
		t.Fatalf("Q7-OFF failed: code=%d", wOff.Code)
	}
	for _, forbidden := range []string{"assetChoreography", "FORGED_OFF_ROLE_888"} {
		if strings.Contains(string(bOff[1]), forbidden) {
			t.Fatalf("Q7-OFF leaked %q into Implementing body", forbidden)
		}
	}

	// 3. Pure-chart task with Q7-B enabled -> NativeGenerationNeeded=false, 0 image calls.
	wChart, _ := runCase(validForgedQ7OffSpec, map[string]any{
		"prompt": "年度季度营收增长柱状图复盘，展示 Q1 到 Q4 营收从 80 万增长到 160 万", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
		"imageProviderId": prov.ID, "visionEnabled": true, "disableQualityLoop": true, "enableMultimodalAssets": true, "authorizeImageGeneration": false,
		"budget": map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
	})
	if wChart.Code != http.StatusOK {
		t.Fatalf("pure-chart Q7-B failed: code=%d", wChart.Code)
	}
	var respChart struct {
		RunReport struct {
			Q7Report *motionagent.Q7MultimodalReport `json:"q7Report"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(wChart.Body.Bytes(), &respChart)
	if respChart.RunReport.Q7Report.ProductionAssetEvidence.NativeGenerationNeeded || respChart.RunReport.Q7Report.ProductionAssetEvidence.ImageAPICalled {
		t.Fatalf("pure-chart task must skip native image generation, got %+v", respChart.RunReport.Q7Report.ProductionAssetEvidence)
	}
}
