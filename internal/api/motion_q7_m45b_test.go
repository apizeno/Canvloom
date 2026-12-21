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
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	motionagent "github.com/apizeno/Canvloom/internal/motion/agent"
	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/gemini"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/openai"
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
				{"id":"obj-user-asset-1","role":"hero_subject","renderKind":"image_layer","lifecycle":[0,8],"assetBinding":{"assetId":%q,"usageClass":"production_asset","internalPixelsEditable":false}},
				{"id":"obj-hud-label","role":"callout","renderKind":"html","lifecycle":[0.5,8]}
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
		!strings.Contains(planText, "AUTHORIZED PRODUCTION ASSETS ATTACHED FOR PLANNING (usageClass=production_asset") ||
		!strings.Contains(planText, fmt.Sprintf("Attachment #1: usageClass=reference_only | assetId=%s | semanticRole=styleframe_reference", sfAsset.ID)) ||
		!strings.Contains(planText, fmt.Sprintf("Attachment #2: usageClass=production_asset | assetId=%s | semanticRole=hero_subject", prodAsset.ID)) {
		t.Fatalf("M4.5-B Planning prompt missing model-readable 1-based visual attachment map: %s", planText)
	}

	implSHAs, implText := extractGeminiInlineDataSHAs(t, gotBodies[1])
	if len(implSHAs) != 2 || implSHAs[0] != sfSHA || implSHAs[1] != prodSHA {
		t.Fatalf("M4.5-B Implementing HTTP must attach [styleframe, production_asset] SHAs=[%s, %s], got %v", sfSHA, prodSHA, implSHAs)
	}
	if !strings.Contains(implText, fmt.Sprintf("Attachment #1: usageClass=reference_only | assetId=%s | semanticRole=styleframe_reference", sfAsset.ID)) ||
		!strings.Contains(implText, fmt.Sprintf("Attachment #2: usageClass=production_asset | assetId=%s | semanticRole=hero_subject", prodAsset.ID)) {
		t.Fatalf("M4.5-B Implementing prompt missing model-readable 1-based visual attachment map: %s", implText)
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
		!pEv.ChoreographyContractValid || !pEv.ChoreographyContractInjectedIntoImplementing ||
		!pEv.FinalChoreographyVerified || pEv.FinalChoreographyCandidateSource != "implementing" {
		t.Fatalf("M4.5-B ProductionAssetEvidence incomplete: %+v", pEv)
	}
	// P1-27: Verify full per-stage attachment provenance (OrderIndex=2 after styleframe at index 1).
	var planProvOK, implProvOK bool
	for _, pv := range pEv.AttachmentProvenance {
		if pv.AssetID == prodAsset.ID && pv.SemanticRole == "hero_subject" && pv.OriginalSHA256 == prodSHA && pv.DerivedSHA256 != "" && pv.Attached && pv.OrderIndex == 2 {
			if pv.Stage == "planning" {
				planProvOK = true
			} else if pv.Stage == "implementing" {
				implProvOK = true
			}
		}
	}
	if !planProvOK || !implProvOK {
		t.Fatalf("P1-27 missing planning/implementing AttachmentProvenance for %s: %+v", prodAsset.ID, pEv.AttachmentProvenance)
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

// TestQ7M45B_P019_ChoreographyAuthorityAndFinalConsistency covers P0-19:
//  1. Rejects wrong RenderKind, mismatched AssetBinding.AssetID, scene mismatch, self-referencing
//     proceduralCompanionIds, raster image_layer masquerading as procedural companion, and role contradiction;
//  2. Permits legitimate cross-scene reuse of the same asset under the same semantic role;
//  3. Verifies post-Technical-Recovery final choreography re-check invalidates stale choreography on out.Spec.
func TestQ7M45B_P019_ChoreographyAuthorityAndFinalConsistency(t *testing.T) {
	auth := []spec.MotionAssetManifestEntry{{
		AssetID: "ast_hero_1", UsageClass: "production_asset", AuthorizedForProduction: true, SemanticRole: "hero_subject",
	}}
	makeBaseSpec := func() *spec.MotionSpec {
		return &spec.MotionSpec{
			SchemaVersion: "2.0",
			Canvas:        spec.CanvasSpec{Width: 1920, Height: 1080, FPS: 24, Duration: 8},
			Scenes: []spec.Scene{
				{
					ID: "s01", Start: 0, End: 4, Purpose: "Intro", Visual: "Hero", Engine: "gsap-html",
					Objects: []spec.SceneObject{
						{ID: "obj-hero", Role: "hero_subject", RenderKind: "image_layer", Lifecycle: [2]float64{0, 4}, AssetBinding: &spec.ObjectAssetBinding{AssetID: "ast_hero_1", UsageClass: "production_asset"}},
						{ID: "obj-hud", Role: "callout", RenderKind: "html", Lifecycle: [2]float64{0.5, 4}},
					},
				},
				{
					ID: "s02", Start: 4, End: 8, Purpose: "Outro", Visual: "Hero reprise", Engine: "gsap-html",
					Objects: []spec.SceneObject{
						{ID: "obj-hero-reprise", Role: "hero_subject", RenderKind: "image_layer", Lifecycle: [2]float64{4, 8}, AssetBinding: &spec.ObjectAssetBinding{AssetID: "ast_hero_1", UsageClass: "production_asset"}},
					},
				},
			},
			AssetChoreography: &spec.AssetChoreographyContract{
				Items: []spec.AssetChoreographyItem{{
					AssetID: "ast_hero_1", ObjectID: "obj-hero", SemanticRole: "hero_subject",
					SceneIDs: []string{"s01"}, MotionRole: "reveal", ProceduralCompanionIDs: []string{"obj-hud"},
				}},
				CameraSynergyNote: "camera push", ProceduralBalance: "hud labels",
			},
		}
	}

	// Positive: legitimate cross-scene reuse with same semantic role is ALLOWED.
	crossScene := makeBaseSpec()
	crossScene.AssetChoreography.Items = append(crossScene.AssetChoreography.Items, spec.AssetChoreographyItem{
		AssetID: "ast_hero_1", ObjectID: "obj-hero-reprise", SemanticRole: "hero_subject",
		SceneIDs: []string{"s02"}, MotionRole: "outro_reprise",
	})
	if errs, multi := spec.ValidateAssetChoreography(crossScene, auth); len(errs) != 0 || multi {
		t.Fatalf("legitimate cross-scene reuse should pass, got errs=%v multi=%v", errs, multi)
	}

	// Negative 1: wrong RenderKind ("html" instead of "image_layer").
	badKind := makeBaseSpec()
	badKind.Scenes[0].Objects[0].RenderKind = "html"
	if errs, _ := spec.ValidateAssetChoreography(badKind, auth); len(errs) == 0 {
		t.Fatalf("expected error for non-image_layer renderKind")
	}

	// Negative 2: AssetBinding.AssetID mismatch.
	badBind := makeBaseSpec()
	badBind.Scenes[0].Objects[0].AssetBinding.AssetID = "ast_other"
	if errs, _ := spec.ValidateAssetChoreography(badBind, auth); len(errs) == 0 {
		t.Fatalf("expected error for mismatched assetBinding.assetId")
	}

	// Negative 3: sceneIds does not include owning scene "s01".
	badScene := makeBaseSpec()
	badScene.AssetChoreography.Items[0].SceneIDs = []string{"s02"}
	if errs, _ := spec.ValidateAssetChoreography(badScene, auth); len(errs) == 0 {
		t.Fatalf("expected error for scene mismatch")
	}

	// Negative 4: proceduralCompanionIds self-reference.
	badSelf := makeBaseSpec()
	badSelf.AssetChoreography.Items[0].ProceduralCompanionIDs = []string{"obj-hero"}
	if errs, _ := spec.ValidateAssetChoreography(badSelf, auth); len(errs) == 0 {
		t.Fatalf("expected error for self-referencing proceduralCompanionIds")
	}

	// Negative 5: raster image_layer masquerading as procedural companion.
	badRasterComp := makeBaseSpec()
	badRasterComp.AssetChoreography.Items[0].ProceduralCompanionIDs = []string{"obj-hero-reprise"}
	if errs, _ := spec.ValidateAssetChoreography(badRasterComp, auth); len(errs) == 0 {
		t.Fatalf("expected error for image_layer used as proceduralCompanionId")
	}

	// Negative 6: model role contradicts server-authoritative manifest role.
	badRole := makeBaseSpec()
	badRole.AssetChoreography.Items[0].SemanticRole = "background"
	if errs, _ := spec.ValidateAssetChoreography(badRole, auth); len(errs) == 0 {
		t.Fatalf("expected error for semanticRole contradicting server manifest")
	}

	// Negative 7: Real HTTP Mock where Technical Recovery drops the bound asset -> FinalChoreographyVerified=false & Spec stripped.
	t.Setenv("CANVLOOM_MOTION_Q7_MULTIMODAL_ASSETS", "true")
	t.Setenv("CANVLOOM_MOTION_Q6_ENABLED", "true")
	ctx := context.Background()
	db, _ := sqlite.Open(ctx, ":memory:")
	defer db.Close()
	_ = sqlite.Migrate(ctx, db)
	dataDir := t.TempDir()
	creds, _ := credential.NewStore(db, dataDir, "")
	assetsSvc := asset.NewService(db, dataDir+"/assets")
	prodAsset, _ := assetsSvc.SaveFromBytes(ctx, makeValidQ7PNG(t, 256, 144), "hero.png", "image/png", "user_upload")
	_ = assetsSvc.SetGovernance(ctx, asset.AssetGovernance{
		AssetID: prodAsset.ID, OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, Verified: true,
	})

	validPlanSpec := fmt.Sprintf(`{
		"schemaVersion":"2.0","title":"TechRecTest","canvas":{"width":1920,"height":1080,"fps":24,"duration":6},
		"intent":{"type":"product-show","objective":"Hero"},
		"artDirection":{"concept":"c","palette":["#112233"]},
		"assetChoreography":{
			"items":[{"assetId":%q,"objectId":"obj-user-asset-1","semanticRole":"hero_subject","sceneIds":["s01"],"motionRole":"reveal","proceduralCompanionIds":["obj-hud"],"internalPixelsEditable":false}],
			"cameraSynergyNote":"cam","proceduralBalance":"hud"
		},
		"scenes":[{"id":"s01","start":0,"end":6,"purpose":"p","visual":"v","engine":"gsap-html","objects":[
			{"id":"obj-user-asset-1","role":"hero_subject","renderKind":"image_layer","lifecycle":[0,6],"assetBinding":{"assetId":%q,"usageClass":"production_asset"}},
			{"id":"obj-hud","role":"callout","renderKind":"html","lifecycle":[0.5,6]}
		]}]
	}`, prodAsset.ID, prodAsset.ID)
	// Attempt 1 (Implementing) fails technical gate (missing registerTimeline); Attempt 2 (tech-repair) passes technical gate
	// but drops the <img> / data-cv-asset-id binding!
	brokenImplHTML := `<!doctype html><html><body><div>broken no timeline</div></body></html>`
	repairedDroppedHTML := `<!doctype html><html><body><div data-cv-scene="s01"><div data-cv-obj="obj-hud">Only HUD</div></div><script>const tl=gsap.timeline({paused:true});tl.to('[data-cv-obj="obj-hud"]',{opacity:1,duration:6});CanvloomMotion.registerTimeline(tl,6);</script></body></html>`

	var mu sync.Mutex
	callIdx := 0
	mockSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		callIdx++
		c := callIdx
		mu.Unlock()
		txt := validPlanSpec
		if c == 2 {
			txt = brokenImplHTML
		} else if c >= 3 {
			txt = repairedDroppedHTML
		}
		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"modelVersion":  "gemini-4-neon",
			"candidates":    []map[string]any{{"content": map[string]any{"role": "model", "parts": []map[string]any{{"text": txt}}}, "finishReason": "STOP"}},
			"usageMetadata": map[string]any{"promptTokenCount": 50, "candidatesTokenCount": 100, "totalTokenCount": 150},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
	}))
	defer mockSrv.Close()

	provSvc := provider.NewService(db, creds)
	prov, _ := provSvc.Create(ctx, provider.ProviderInput{
		Name: "P019 TechRec Mock", BaseURL: mockSrv.URL, APIKey: "k",
		Channels: []provider.ChannelInput{{ProtocolType: gemini.ProtocolGenerate, BaseURLMode: "root", TimeoutMs: 10000}},
	})
	routerEng := NewRouter(config.Config{DataDir: dataDir, AssetsDir: dataDir + "/assets"}, db, creds, nil)
	raw, _ := json.Marshal(map[string]any{
		"prompt": "产品展示", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
		"visionEnabled": true, "disableQualityLoop": true, "enableMultimodalAssets": true,
		"authorizedAssetIds": []string{prodAsset.ID}, "authorizeImageGeneration": false,
		"budget": map[string]any{"maxCalls": 4, "disableQualityLoop": true},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	routerEng.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("P0-19 tech-repair case failed: code=%d body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Spec      *spec.MotionSpec `json:"spec"`
		RunReport struct {
			Q7Report *motionagent.Q7MultimodalReport `json:"q7Report"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	pEv := resp.RunReport.Q7Report.ProductionAssetEvidence
	if pEv == nil || !pEv.ChoreographyContractValid || pEv.FinalChoreographyVerified || pEv.FinalChoreographyCandidateSource != "technical_recovery" || len(pEv.FinalChoreographyErrors) == 0 {
		t.Fatalf("P0-19 expected planning valid + final technical_recovery verification failed, got %+v", pEv)
	}
	if resp.Spec != nil && resp.Spec.AssetChoreography != nil {
		t.Fatalf("P0-19 expected stale AssetChoreography stripped from final Spec after tech-repair dropped asset")
	}
}

// TestQ7M45B_P020_PatchSyncChoreographyAndUndo verifies P0-20 via official API:
//  1. replace_asset updates target AssetBinding, AssetManifest, AND AssetChoreography without mutating non-target companions;
//  2. set_image_frame preserves asset identity in both AssetBinding and AssetChoreography;
//  3. Reject/Undo restores rev-000 HTML, MotionSpec, AssetManifest, and original AssetChoreography identically.
func TestQ7M45B_P020_PatchSyncChoreographyAndUndo(t *testing.T) {
	t.Setenv("CANVLOOM_MOTION_Q6_ENABLED", "true")
	t.Setenv("CANVLOOM_MOTION_Q7_MULTIMODAL_ASSETS", "true")
	ctx := context.Background()
	db, _ := sqlite.Open(ctx, ":memory:")
	defer db.Close()
	_ = sqlite.Migrate(ctx, db)
	dataDir := t.TempDir()
	creds, _ := credential.NewStore(db, dataDir, "")
	assetsSvc := asset.NewService(db, dataDir+"/assets")

	assetA, _ := assetsSvc.SaveFromBytes(ctx, makeValidQ7PNG(t, 240, 160), "hero-a.png", "image/png", "user_upload")
	_ = assetsSvc.SetGovernance(ctx, asset.AssetGovernance{AssetID: assetA.ID, OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, Verified: true})
	assetB, _ := assetsSvc.SaveFromBytes(ctx, makeValidQ7PNG(t, 240, 160), "hero-b.png", "image/png", "user_upload")
	_ = assetsSvc.SetGovernance(ctx, asset.AssetGovernance{AssetID: assetB.ID, OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, Verified: true})

	htmlV0 := fmt.Sprintf(`<!doctype html><html><body><div data-cv-scene="s01"><img data-cv-obj="obj-user-asset-1" data-cv-asset-id="%s" src="%s"/><div data-cv-obj="obj-hud-1" data-cv-text="obj-hud-1">HUD</div></div><script>const tl=gsap.timeline({paused:true});tl.to('[data-cv-obj="obj-user-asset-1"]',{x:10,duration:6});CanvloomMotion.registerTimeline(tl,6);</script></body></html>`, assetA.ID, assetA.URL)
	specV0JSON := fmt.Sprintf(`{
		"schemaVersion":"2.0","title":"P020","canvas":{"width":960,"height":540,"fps":24,"duration":6},
		"intent":{"type":"demo","objective":"patch sync"},
		"artDirection":{"concept":"c","palette":["#0B1120"]},
		"assetChoreography":{
			"items":[{
				"assetId":%q,"objectId":"obj-user-asset-1","semanticRole":"hero_subject",
				"sceneIds":["s01"],"motionRole":"reveal","proceduralCompanionIds":["obj-hud-1"],"internalPixelsEditable":false
			}],
			"cameraSynergyNote":"push","proceduralBalance":"hud"
		},
		"scenes":[{
			"id":"s01","start":0,"end":6,"purpose":"p","visual":"v","engine":"gsap-html",
			"objects":[
				{"id":"obj-user-asset-1","role":"hero_subject","renderKind":"image_layer","capabilityTier":"image_layer","lifecycle":[0,6],"editableProps":["replace_asset","set_image_frame"],"assetBinding":{"assetId":%q,"usageClass":"production_asset","url":%q,"layerKind":"html_img","fitMode":"cover","internalPixelsEditable":false}},
				{"id":"obj-hud-1","role":"callout","renderKind":"html","lifecycle":[0,6],"copyText":"HUD","editableProps":["text"]}
			]
		}]
	}`, assetA.ID, assetA.ID, assetA.URL)

	var genMu sync.Mutex
	genCalls := 0
	mockGen := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		genMu.Lock()
		genCalls++
		c := genCalls
		genMu.Unlock()
		txt := specV0JSON
		if c >= 2 {
			txt = htmlV0
		}
		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"modelVersion":  "gemini-4-neon",
			"candidates":    []map[string]any{{"content": map[string]any{"role": "model", "parts": []map[string]any{{"text": txt}}}, "finishReason": "STOP"}},
			"usageMetadata": map[string]any{"promptTokenCount": 50, "candidatesTokenCount": 100, "totalTokenCount": 150},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
	}))
	defer mockGen.Close()

	provSvc := provider.NewService(db, creds)
	prov, _ := provSvc.Create(ctx, provider.ProviderInput{
		Name: "P020 Mock Gen", BaseURL: mockGen.URL, APIKey: "k",
		Channels: []provider.ChannelInput{{ProtocolType: gemini.ProtocolGenerate, BaseURLMode: "root", TimeoutMs: 10000}},
	})
	routerEng := NewRouter(config.Config{DataDir: dataDir, AssetsDir: dataDir + "/assets"}, db, creds, nil)

	postJSON := func(path string, body any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		return w
	}

	wGen := postJSON("/api/v1/motion/generate", map[string]any{
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
		"prompt": "高端产品展示", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"visionEnabled": true, "disableQualityLoop": true, "enableMotionSpecV2": true, "enableLocalPatchEdit": true,
		"enableMultimodalAssets": true, "authorizedAssetIds": []string{assetA.ID}, "authorizeImageGeneration": false,
		"budget": map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
	})
	if wGen.Code != http.StatusOK {
		t.Fatalf("generate failed: %d %s", wGen.Code, wGen.Body.String())
	}
	var auditResp struct {
		RunID      string `json:"runId"`
		RevisionID string `json:"revisionId"`
		HTMLSHA256 string `json:"htmlSha256"`
		SpecSHA256 string `json:"specSha256"`
	}
	_ = json.Unmarshal(wGen.Body.Bytes(), &auditResp)

	// Step 1: replace_asset (A -> B) + set_image_frame (0 model calls).
	wPatch := postJSON("/api/v1/motion/runs/"+auditResp.RunID+"/patch", map[string]any{
		"baseRevisionId": auditResp.RevisionID, "baseHtmlSha256": auditResp.HTMLSHA256, "baseSpecSha256": auditResp.SpecSHA256,
		"ops": []map[string]any{
			{"op": "replace_asset", "objectId": "obj-user-asset-1", "assetId": assetB.ID},
			{"op": "set_image_frame", "objectId": "obj-user-asset-1", "fit": "contain", "zoom": 1.2, "posX": 40, "posY": 60},
		},
	})
	if wPatch.Code != http.StatusOK {
		t.Fatalf("patch failed: %d %s", wPatch.Code, wPatch.Body.String())
	}
	var patchResp struct {
		RevisionID    string                          `json:"revisionId"`
		HTMLSHA256    string                          `json:"htmlSha256"`
		SpecSHA256    string                          `json:"specSha256"`
		HTML          string                          `json:"html"`
		Spec          *spec.MotionSpec                `json:"spec"`
		AssetManifest []spec.MotionAssetManifestEntry `json:"assetManifest"`
	}
	_ = json.Unmarshal(wPatch.Body.Bytes(), &patchResp)
	if patchResp.Spec == nil || patchResp.Spec.AssetChoreography == nil || len(patchResp.Spec.AssetChoreography.Items) != 1 {
		t.Fatalf("P0-20 expected synchronized AssetChoreography after replace_asset, got %+v", patchResp.Spec)
	}
	if patchResp.Spec.AssetChoreography.Items[0].AssetID != assetB.ID {
		t.Fatalf("P0-20 choreography assetId=%q, want %q", patchResp.Spec.AssetChoreography.Items[0].AssetID, assetB.ID)
	}
	if len(patchResp.Spec.AssetChoreography.Items[0].ProceduralCompanionIDs) != 1 || patchResp.Spec.AssetChoreography.Items[0].ProceduralCompanionIDs[0] != "obj-hud-1" {
		t.Fatalf("P0-20 procedural companions disturbed: %+v", patchResp.Spec.AssetChoreography.Items[0].ProceduralCompanionIDs)
	}
	if len(patchResp.AssetManifest) != 1 || patchResp.AssetManifest[0].AssetID != assetB.ID || patchResp.AssetManifest[0].SemanticRole != "hero_subject" {
		t.Fatalf("P0-20 manifest did not update assetId or preserve semanticRole: %+v", patchResp.AssetManifest)
	}
	if strings.Contains(patchResp.HTML, assetA.ID) || !strings.Contains(patchResp.HTML, assetB.ID) {
		t.Fatalf("P0-20 patched HTML still contains stale assetA or lacks assetB")
	}

	// Promote rev-001 before chaining a subsequent set_image_frame patch (Q6/M4 optimistic lock).
	wVer1 := postJSON("/api/v1/motion/runs/"+auditResp.RunID+"/patch/verify", map[string]any{
		"revisionId": patchResp.RevisionID, "htmlSha256": patchResp.HTMLSHA256, "specSha256": patchResp.SpecSHA256,
		"action": "accept_unverified",
	})
	if wVer1.Code != http.StatusOK {
		t.Fatalf("verify rev-001 failed: %d %s", wVer1.Code, wVer1.Body.String())
	}

	// Step 2: Subsequent set_image_frame alone MUST NOT change asset identity.
	wFrame := postJSON("/api/v1/motion/runs/"+auditResp.RunID+"/patch", map[string]any{
		"baseRevisionId": patchResp.RevisionID, "baseHtmlSha256": patchResp.HTMLSHA256, "baseSpecSha256": patchResp.SpecSHA256,
		"ops": []map[string]any{
			{"op": "set_image_frame", "objectId": "obj-user-asset-1", "posX": 55},
		},
	})
	if wFrame.Code != http.StatusOK {
		t.Fatalf("set_image_frame failed: %d %s", wFrame.Code, wFrame.Body.String())
	}
	var frameResp struct {
		RevisionID string           `json:"revisionId"`
		HTMLSHA256 string           `json:"htmlSha256"`
		SpecSHA256 string           `json:"specSha256"`
		Spec       *spec.MotionSpec `json:"spec"`
	}
	_ = json.Unmarshal(wFrame.Body.Bytes(), &frameResp)
	if frameResp.Spec == nil || frameResp.Spec.AssetChoreography == nil || frameResp.Spec.AssetChoreography.Items[0].AssetID != assetB.ID {
		t.Fatalf("P0-20 set_image_frame mutated asset identity: %+v", frameResp.Spec)
	}

	// Step 3: Rollback/Undo explicitly back to rev-000 -> must restore Asset A across HTML, Spec, AssetChoreography, and AssetManifest.
	wUndo := postJSON("/api/v1/motion/runs/"+auditResp.RunID+"/rollback", map[string]any{
		"targetRevisionId": auditResp.RevisionID, "reason": "p020_undo_test",
	})
	if wUndo.Code != http.StatusOK {
		t.Fatalf("undo failed: %d %s", wUndo.Code, wUndo.Body.String())
	}
	var undoResp struct {
		HTML          string                          `json:"html"`
		Spec          *spec.MotionSpec                `json:"spec"`
		AssetManifest []spec.MotionAssetManifestEntry `json:"assetManifest"`
	}
	_ = json.Unmarshal(wUndo.Body.Bytes(), &undoResp)
	if undoResp.Spec == nil || undoResp.Spec.AssetChoreography == nil || undoResp.Spec.AssetChoreography.Items[0].AssetID != assetA.ID {
		t.Fatalf("P0-20 undo did not restore original choreography assetA=%q: %+v", assetA.ID, undoResp.Spec)
	}
	if len(undoResp.AssetManifest) != 1 || undoResp.AssetManifest[0].AssetID != assetA.ID {
		t.Fatalf("P0-20 undo did not restore original manifest assetA=%q: %+v", assetA.ID, undoResp.AssetManifest)
	}
	if !strings.Contains(undoResp.HTML, assetA.ID) || strings.Contains(undoResp.HTML, assetB.ID) {
		t.Fatalf("P0-20 undo HTML mismatch")
	}
}

// TestQ7M45B_P128_RealHTTPMockFaultInjectionMatrix verifies all 6 required P1-28 fault-injection scenarios
// against real HTTP request bodies and final API responses (0 paid calls).
func TestQ7M45B_P128_RealHTTPMockFaultInjectionMatrix(t *testing.T) {
	t.Setenv("CANVLOOM_MOTION_Q7_MULTIMODAL_ASSETS", "true")
	t.Setenv("CANVLOOM_MOTION_Q6_ENABLED", "true")

	ctx := context.Background()
	db, _ := sqlite.Open(ctx, ":memory:")
	defer db.Close()
	_ = sqlite.Migrate(ctx, db)
	dataDir := t.TempDir()
	creds, _ := credential.NewStore(db, dataDir, "")
	assetsSvc := asset.NewService(db, dataDir+"/assets")

	makeAsset := func(name string, w, h int, usage string) (*asset.Asset, string) {
		b := makeValidQ7PNG(t, w, h)
		s := sha256.Sum256(b)
		a, err := assetsSvc.SaveFromBytes(ctx, b, name, "image/png", "user_upload")
		if err != nil {
			t.Fatalf("save %s: %v", name, err)
		}
		if err := assetsSvc.SetGovernance(ctx, asset.AssetGovernance{
			AssetID: a.ID, OriginKind: asset.OriginUserUpload, UsageClass: usage, Verified: true,
		}); err != nil {
			t.Fatalf("gov %s: %v", name, err)
		}
		return a, hex.EncodeToString(s[:])
	}

	valid1, sha1 := makeAsset("v1.png", 200, 120, asset.UsageProductionAsset)
	valid2, sha2 := makeAsset("v2.png", 210, 120, asset.UsageProductionAsset)
	valid3, _ := makeAsset("v3.png", 220, 120, asset.UsageProductionAsset)
	corruptAsset, _ := makeAsset("corrupt.png", 204, 120, asset.UsageProductionAsset)
	if fp, err := assetsSvc.FilePath(corruptAsset); err == nil {
		_ = os.WriteFile(fp, []byte("corrupted-not-a-valid-png"), 0600)
	}
	refOnlyAsset, _ := makeAsset("refonly.png", 208, 120, asset.UsageReferenceOnly)

	simpleSpec := `{"schemaVersion":"2.0","title":"Matrix","canvas":{"width":1920,"height":1080,"fps":24,"duration":6},"intent":{"type":"demo","objective":"m"},"artDirection":{"concept":"c","palette":["#112233"]},"scenes":[{"id":"s01","start":0,"end":6,"purpose":"p","visual":"v","engine":"gsap-html","objects":[{"id":"obj-t","role":"headline","renderKind":"html","lifecycle":[0,6]}]}]}`
	simpleHTML := `<!doctype html><html><body><div data-cv-scene="s01"><div data-cv-obj="obj-t">OK</div></div><script>const tl=gsap.timeline({paused:true});tl.to('[data-cv-obj="obj-t"]',{opacity:1,duration:6});CanvloomMotion.registerTimeline(tl,6);</script></body></html>`

	var mu sync.Mutex
	var textBodies [][]byte
	textCalls := 0
	imgCalls := 0
	mockSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(r.Body)
		if strings.Contains(r.URL.Path, "/images/generations") {
			mu.Lock()
			imgCalls++
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":[{"b64_json":""}]}`))
			return
		}
		mu.Lock()
		textCalls++
		c := textCalls
		textBodies = append(textBodies, buf.Bytes())
		mu.Unlock()
		txt := simpleSpec
		if c >= 2 {
			txt = simpleHTML
		}
		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"modelVersion":  "gemini-4-neon",
			"candidates":    []map[string]any{{"content": map[string]any{"role": "model", "parts": []map[string]any{{"text": txt}}}, "finishReason": "STOP"}},
			"usageMetadata": map[string]any{"promptTokenCount": 40, "candidatesTokenCount": 80, "totalTokenCount": 120},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
	}))
	defer mockSrv.Close()

	provSvc := provider.NewService(db, creds)
	prov, _ := provSvc.Create(ctx, provider.ProviderInput{
		Name: "P128 Mock", BaseURL: mockSrv.URL, APIKey: "k",
		Channels: []provider.ChannelInput{
			{ProtocolType: gemini.ProtocolGenerate, BaseURLMode: "root", TimeoutMs: 10000},
			{ProtocolType: openai.ProtocolImagesGenerate, BaseURLMode: "root", TimeoutMs: 10000},
		},
	})
	routerEng := NewRouter(config.Config{DataDir: dataDir, AssetsDir: dataDir + "/assets"}, db, creds, nil)

	runReq := func(payload map[string]any) (*httptest.ResponseRecorder, [][]byte, int) {
		mu.Lock()
		textCalls = 0
		imgCalls = 0
		textBodies = nil
		mu.Unlock()
		raw, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		mu.Lock()
		cp := append([][]byte(nil), textBodies...)
		ic := imgCalls
		mu.Unlock()
		return w, cp, ic
	}

	// Case 1: Q7-OFF + explicit authorizedAssetIds -> 0 inlineData images in Planning & Implementing.
	w1, b1, _ := runReq(map[string]any{
		"prompt": "高端产品展示", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
		"visionEnabled": true, "disableQualityLoop": true, "enableMultimodalAssets": false,
		"authorizedAssetIds": []string{valid1.ID}, "authorizeImageGeneration": false,
		"budget": map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
	})
	if w1.Code != http.StatusOK || len(b1) != 2 {
		t.Fatalf("P1-28 Case 1 failed: code=%d calls=%d", w1.Code, len(b1))
	}
	if shas, _ := extractGeminiInlineDataSHAs(t, b1[0]); len(shas) != 0 {
		t.Fatalf("P1-28 Case 1: Q7-OFF attached %d images to Planning", len(shas))
	}
	if shas, _ := extractGeminiInlineDataSHAs(t, b1[1]); len(shas) != 0 {
		t.Fatalf("P1-28 Case 1: Q7-OFF attached %d images to Implementing", len(shas))
	}

	// Case 2: Non-vision text model + Q7-B ON -> 0 inlineData images + provenance skipReason=text_model_no_vision.
	w2, b2, _ := runReq(map[string]any{
		"prompt": "高端产品展示", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "text-only-model",
		"visionEnabled": false, "disableQualityLoop": true, "enableMultimodalAssets": true,
		"authorizedAssetIds": []string{valid1.ID}, "authorizeImageGeneration": false,
		"budget": map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
	})
	if w2.Code != http.StatusOK || len(b2) != 2 {
		t.Fatalf("P1-28 Case 2 failed: code=%d calls=%d", w2.Code, len(b2))
	}
	if shas, _ := extractGeminiInlineDataSHAs(t, b2[0]); len(shas) != 0 {
		t.Fatalf("P1-28 Case 2: non-vision model received images in Planning")
	}
	if shas, _ := extractGeminiInlineDataSHAs(t, b2[1]); len(shas) != 0 {
		t.Fatalf("P1-28 Case 2: non-vision model received images in Implementing")
	}
	var r2 struct {
		RunReport struct {
			Q7Report *motionagent.Q7MultimodalReport `json:"q7Report"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(w2.Body.Bytes(), &r2)
	sawNoVisionSkip := false
	for _, pv := range r2.RunReport.Q7Report.ProductionAssetEvidence.AttachmentProvenance {
		if pv.AssetID == valid1.ID && !pv.Attached && pv.SkipReason == "text_model_no_vision" {
			sawNoVisionSkip = true
		}
	}
	if !sawNoVisionSkip {
		t.Fatalf("P1-28 Case 2 expected text_model_no_vision provenance, got %+v", r2.RunReport.Q7Report.ProductionAssetEvidence.AttachmentProvenance)
	}

	// Case 3 & 4: Corrupted SHA-256 asset + reference_only asset -> 0 images sent; reference_only has empty semanticRole.
	w34, b34, _ := runReq(map[string]any{
		"prompt": "高端产品展示", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
		"visionEnabled": true, "disableQualityLoop": true, "enableMultimodalAssets": true,
		"authorizedAssetIds": []string{corruptAsset.ID, refOnlyAsset.ID}, "authorizeImageGeneration": false,
		"budget": map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
	})
	if w34.Code != http.StatusOK || len(b34) != 2 {
		t.Fatalf("P1-28 Case 3/4 failed: code=%d", w34.Code)
	}
	if shas, _ := extractGeminiInlineDataSHAs(t, b34[0]); len(shas) != 0 {
		t.Fatalf("P1-28 Case 3/4 attached corrupt or reference_only image to Planning: %v", shas)
	}
	var r34 struct {
		AssetManifest []spec.MotionAssetManifestEntry `json:"assetManifest"`
		RunReport     struct {
			Q7Report *motionagent.Q7MultimodalReport `json:"q7Report"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(w34.Body.Bytes(), &r34)
	for _, m := range r34.AssetManifest {
		if m.AssetID == refOnlyAsset.ID && (m.AuthorizedForProduction || m.SemanticRole != "") {
			t.Fatalf("P1-27/P1-28: reference_only asset must never be authorized or labeled hero_subject: %+v", m)
		}
	}
	var sawCorruptSkip, sawRefOnlySkip bool
	for _, pv := range r34.RunReport.Q7Report.ProductionAssetEvidence.AttachmentProvenance {
		if pv.AssetID == corruptAsset.ID && pv.SkipReason == "sha256_mismatch" {
			sawCorruptSkip = true
		}
		if pv.AssetID == refOnlyAsset.ID && pv.SkipReason == "not_authorized_production_asset" {
			sawRefOnlySkip = true
		}
	}
	if !sawCorruptSkip || !sawRefOnlySkip {
		t.Fatalf("P1-28 Case 3/4 missing skip provenance: %+v", r34.RunReport.Q7Report.ProductionAssetEvidence.AttachmentProvenance)
	}

	// Case 5: Mixed [corrupt, valid1, valid2, valid3] -> exact [sha1, sha2] attached at OrderIndex 1 & 2, valid3 skipped by preview cap.
	w5, b5, _ := runReq(map[string]any{
		"prompt": "高端产品展示", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
		"visionEnabled": true, "disableQualityLoop": true, "enableMultimodalAssets": true,
		"authorizedAssetIds": []string{corruptAsset.ID, valid1.ID, valid2.ID, valid3.ID}, "authorizeImageGeneration": false,
		"budget": map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
	})
	if w5.Code != http.StatusOK || len(b5) != 2 {
		t.Fatalf("P1-28 Case 5 failed: code=%d", w5.Code)
	}
	p5SHAs, p5Text := extractGeminiInlineDataSHAs(t, b5[0])
	if len(p5SHAs) != 2 || p5SHAs[0] != sha1 || p5SHAs[1] != sha2 {
		t.Fatalf("P1-28 Case 5 Planning expected [%s, %s], got %v", sha1, sha2, p5SHAs)
	}
	i5SHAs, i5Text := extractGeminiInlineDataSHAs(t, b5[1])
	if len(i5SHAs) != 2 || i5SHAs[0] != sha1 || i5SHAs[1] != sha2 {
		t.Fatalf("P1-28 Case 5 Implementing expected [%s, %s], got %v", sha1, sha2, i5SHAs)
	}
	// P1-27: Model-readable attachment order map in BOTH Planning & Implementing must reflect filtered/valid attachments ONLY!
	for stageName, stText := range map[string]string{"planning": p5Text, "implementing": i5Text} {
		want1 := fmt.Sprintf("Attachment #1: usageClass=production_asset | assetId=%s | semanticRole=hero_subject", valid1.ID)
		want2 := fmt.Sprintf("Attachment #2: usageClass=production_asset | assetId=%s | semanticRole=hero_subject", valid2.ID)
		if !strings.Contains(stText, want1) || !strings.Contains(stText, want2) {
			t.Fatalf("P1-27 Case 5 %s missing exact filtered attachment map (%q / %q)", stageName, want1, want2)
		}
		if strings.Contains(stText, "Attachment #3:") || strings.Contains(stText, fmt.Sprintf("assetId=%s | semanticRole", corruptAsset.ID)) || strings.Contains(stText, fmt.Sprintf("assetId=%s | semanticRole", valid3.ID)) {
			t.Fatalf("P1-27 Case 5 %s leaked skipped/corrupt asset into model-readable attachment map", stageName)
		}
	}
	var r5 struct {
		RunReport struct {
			Q7Report *motionagent.Q7MultimodalReport `json:"q7Report"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(w5.Body.Bytes(), &r5)
	var sawCapSkip, sawOrder1, sawOrder2 bool
	for _, pv := range r5.RunReport.Q7Report.ProductionAssetEvidence.AttachmentProvenance {
		if pv.AssetID == valid3.ID && pv.SkipReason == "exceeded_max_preview_count" {
			sawCapSkip = true
		}
		if pv.Stage == "planning" && pv.AssetID == valid1.ID && pv.OrderIndex == 1 && pv.Attached {
			sawOrder1 = true
		}
		if pv.Stage == "planning" && pv.AssetID == valid2.ID && pv.OrderIndex == 2 && pv.Attached {
			sawOrder2 = true
		}
	}
	if !sawCapSkip || !sawOrder1 || !sawOrder2 {
		t.Fatalf("P1-28 Case 5 provenance mismatch: %+v", r5.RunReport.Q7Report.ProductionAssetEvidence.AttachmentProvenance)
	}

	// Case 6: Pure-chart task WITH authorizeImageGeneration=true, real mock image provider & maxImageCalls=1 -> MUST actively skip (0 HTTP image calls).
	w6, _, ic6 := runReq(map[string]any{
		"prompt": "年度季度营收增长柱状图复盘，展示 Q1 到 Q4 营收从 80 万增长到 160 万", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageChannelId": prov.Channels[1].ID, "imageModel": "mock-img",
		"visionEnabled": true, "disableQualityLoop": true, "enableMultimodalAssets": true, "authorizeImageGeneration": true,
		"budget": map[string]any{"maxCalls": 3, "maxImageCalls": 1, "disableQualityLoop": true, "disableRetries": true},
	})
	if w6.Code != http.StatusOK {
		t.Fatalf("P1-28 Case 6 failed: code=%d body=%s", w6.Code, w6.Body.String())
	}
	if ic6 != 0 {
		t.Fatalf("P1-28 Case 6: pure-chart task with full image auth still called image endpoint %d time(s)!", ic6)
	}
	var r6 struct {
		RunReport struct {
			Q7Report *motionagent.Q7MultimodalReport `json:"q7Report"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(w6.Body.Bytes(), &r6)
	if r6.RunReport.Q7Report.ProductionAssetEvidence.NativeGenerationNeeded || r6.RunReport.Q7Report.ProductionAssetEvidence.ImageAPICalled {
		t.Fatalf("P1-28 Case 6 expected active skip on pure-chart task, got %+v", r6.RunReport.Q7Report.ProductionAssetEvidence)
	}
}
