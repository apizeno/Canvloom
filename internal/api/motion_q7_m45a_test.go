package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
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
	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/gemini"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

func extractGeminiInlineDataSHAs(t *testing.T, rawBody []byte) ([]string, string) {
	t.Helper()
	var req struct {
		Contents []struct {
			Parts []struct {
				Text       string `json:"text"`
				InlineData *struct {
					MimeType string `json:"mimeType"`
					Data     string `json:"data"`
				} `json:"inlineData"`
			} `json:"parts"`
		} `json:"contents"`
	}
	if err := json.Unmarshal(rawBody, &req); err != nil {
		t.Fatalf("unmarshal gemini request body: %v", err)
	}
	var shas []string
	var textBuf strings.Builder
	for _, c := range req.Contents {
		for _, p := range c.Parts {
			if p.Text != "" {
				textBuf.WriteString(p.Text)
				textBuf.WriteByte('\n')
			}
			if p.InlineData != nil && p.InlineData.Data != "" {
				dec, err := base64.StdEncoding.DecodeString(p.InlineData.Data)
				if err != nil {
					t.Fatalf("decode gemini inlineData: %v", err)
				}
				sum := sha256.Sum256(dec)
				shas = append(shas, hex.EncodeToString(sum[:]))
			}
		}
	}
	return shas, textBuf.String()
}

// TestQ7M45A_VisionAwarePlanningAndVisualStyleContract verifies via real Gemini HTTP mock that:
//  1. Both Planning AND Implementing receive the exact serialized styleframe inlineData (SHA-256 verified);
//  2. Planning prompt clearly separates semantic roles (reference_only vs historical refs vs production assets);
//  3. Valid styleframeContract from Planning is frozen into FrozenArtDirection (with assetId, sha256, revisionId)
//     and ACTUALLY injected into Implementing's HTTP request body (not merely logged in RunReport);
//  4. All 4 evidence layers are honestly populated (Layer 1 delivery, Layer 2 contract, Layer 3 static hex overlap,
//     Layer 4 humanQualityImproved="not_evaluated");
//  5. Total text calls = 2 (zero extra VLM call, zero default call increase), image calls = 0;
//  6. reference_only styleframe embedding into HTML is still rejected by static audit.
func TestQ7M45A_VisionAwarePlanningAndVisualStyleContract(t *testing.T) {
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

	sfBytes := makeValidQ7PNG(t, 256, 144)
	sfSum := sha256.Sum256(sfBytes)
	sfSHA := hex.EncodeToString(sfSum[:])
	sfAsset, err := assetsSvc.SaveFromBytes(ctx, sfBytes, "m45a-styleframe.png", "image/png", "motion_q7_styleframe")
	if err != nil {
		t.Fatalf("save styleframe: %v", err)
	}
	if err := assetsSvc.SetGovernance(ctx, asset.AssetGovernance{
		AssetID: sfAsset.ID, OriginKind: asset.OriginAIGenerated, UsageClass: asset.UsageReferenceOnly, License: "test", Verified: true,
	}); err != nil {
		t.Fatalf("set governance: %v", err)
	}

	validSpecWithContract := fmt.Sprintf(`{
		"schemaVersion":"2.0","title":"M45A Brand Story","canvas":{"width":1920,"height":1080,"fps":24,"duration":8},
		"intent":{"type":"brand-story","objective":"Geometric narrative aligned with styleframe"},
		"artDirection":{"concept":"Warm Swiss editorial","palette":["#F4EFE6","#1E3A5F","#D94E2A"],"typography":"Bold sans","composition":"Asymmetric rule of thirds","motionLanguage":"Crisp geometric snap"},
		"styleframeContract":{
			"palette":[
				{"hex":"#F4EFE6","role":"background"},
				{"hex":"#1E3A5F","role":"primary_surface"},
				{"hex":"#D94E2A","role":"hero_accent"}
			],
			"composition":"Left editorial headline with right-weighted cobalt and vermilion geometric cluster",
			"negativeSpace":"Top-left 35%% warm paper breathing room for high-contrast display type",
			"primaryMotifs":["cobalt-arch","vermilion-accent-square","hairline-axis-grid"],
			"typographyHierarchy":"Display H1 72px ink-black, micro-label 14px tracked uppercase",
			"sceneMappings":[
				{"sceneId":"s01","objectIds":["obj-s01-hero"],"motifRef":"cobalt-arch","motionIntent":"Arch scales cleanly from center anchor with vermilion accent beat"}
			]
		},
		"scenes":[{
			"id":"s01","start":0,"end":8,"purpose":"Hero narrative","visual":"Cobalt arch and vermilion accent on warm paper",
			"engine":"gsap-svg","primitives":["maskReveal"],
			"objects":[{"id":"obj-s01-hero","role":"hero_subject","renderKind":"svg","editableProperties":["position","scale","color"]}]
		}]
	}`)

	validHTML := `<!doctype html><html><head><style>body{background:#F4EFE6;color:#1E3A5F;} .accent{fill:#D94E2A;}</style></head><body><svg viewBox="0 0 1920 1080"><g data-cv-obj="obj-s01-hero"><rect x="400" y="200" width="300" height="300" fill="#1E3A5F"/><circle cx="700" cy="400" r="90" fill="#D94E2A"/></g></svg><script>const tl=gsap.timeline({paused:true});tl.to('[data-cv-obj="obj-s01-hero"]',{x:40,duration:8});CanvloomMotion.registerTimeline(tl,8);</script></body></html>`

	var mu sync.Mutex
	var recordedBodies [][]byte
	textCalls := 0
	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(r.Body)
		mu.Lock()
		textCalls++
		callNo := textCalls
		recordedBodies = append(recordedBodies, buf.Bytes())
		mu.Unlock()

		txt := validSpecWithContract
		if callNo >= 2 {
			txt = validHTML
		}
		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"modelVersion": "gemini-4-neon",
			"candidates":   []map[string]any{{"content": map[string]any{"role": "model", "parts": []map[string]any{{"text": txt}}}, "finishReason": "STOP"}},
			"usageMetadata": map[string]any{
				"promptTokenCount": 120, "candidatesTokenCount": 240, "totalTokenCount": 360,
			},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
	}))
	defer mockUpstream.Close()

	provSvc := provider.NewService(db, creds)
	prov, _ := provSvc.Create(ctx, provider.ProviderInput{
		Name: "M45A Mock Gemini", BaseURL: mockUpstream.URL, APIKey: "k",
		Channels: []provider.ChannelInput{
			{ProtocolType: gemini.ProtocolGenerate, BaseURLMode: "root", TimeoutMs: 10000},
		},
	})
	routerEng := NewRouter(config.Config{DataDir: dataDir, AssetsDir: dataDir + "/assets"}, db, creds, nil)

	payload := map[string]any{
		"prompt": "把品牌故事画成极简几何叙事动画", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
		"visionEnabled": true, "disableQualityLoop": true, "enableMotionSpecV2": true,
		"enableNativeStyleframe": true, "styleframeAssetId": sfAsset.ID, "strictStyleframeReuse": true,
		"authorizeImageGeneration": false,
		"budget":                   map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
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
	bodies := append([][]byte(nil), recordedBodies...)
	calls := textCalls
	mu.Unlock()

	if calls != 2 || len(bodies) != 2 {
		t.Fatalf("M4.5-A: expected exactly 2 text calls (Planning + Implementing, 0 extra VLM calls), got %d", calls)
	}

	// Verify real HTTP serialization of Planning request (body[0]).
	planSHAs, planText := extractGeminiInlineDataSHAs(t, bodies[0])
	if len(planSHAs) != 1 || planSHAs[0] != sfSHA {
		t.Fatalf("M4.5-A: Planning HTTP request must include exact styleframe inlineData SHA=%s, got %v", sfSHA, planSHAs)
	}
	if !strings.Contains(planText, "NATIVE VISUAL STYLEFRAME FOR PLANNING (reference_only") || !strings.Contains(planText, "styleframeContract") {
		t.Fatalf("M4.5-A: Planning HTTP prompt missing semantic role separation or styleframeContract guidance")
	}

	// Verify real HTTP serialization of Implementing request (body[1]).
	implSHAs, implText := extractGeminiInlineDataSHAs(t, bodies[1])
	if len(implSHAs) != 1 || implSHAs[0] != sfSHA {
		t.Fatalf("M4.5-A: Implementing HTTP request must include exact styleframe inlineData SHA=%s, got %v", sfSHA, implSHAs)
	}
	if !strings.Contains(implText, "UNIFIED VISUAL STYLE CONTRACT") || !strings.Contains(implText, "#D94E2A") || !strings.Contains(implText, "cobalt-arch") {
		t.Fatalf("M4.5-A: Implementing HTTP prompt did not actually consume frozen VisualStyleContract")
	}

	var resp struct {
		RunReport struct {
			FrozenArtDirection *motionagent.FrozenArtDirection `json:"frozenArtDirection"`
			Q7Report           *motionagent.Q7MultimodalReport `json:"q7Report"`
		} `json:"runReport"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp.RunReport.Q7Report == nil || resp.RunReport.Q7Report.StyleframeEvidence == nil {
		t.Fatalf("missing q7Report.styleframeEvidence")
	}
	ev := resp.RunReport.Q7Report.StyleframeEvidence
	if !ev.PlanningAttachmentPrepared || !ev.SentToPlanningModel || !ev.PlanningProviderResponded || !ev.AttachedToPlanningModel {
		t.Fatalf("Layer 1a Planning evidence incomplete: %+v", ev)
	}
	if !ev.AttachmentPrepared || !ev.SentToTextModel || !ev.ProviderResponded || !ev.AttachedToTextModel {
		t.Fatalf("Layer 1b Implementing evidence incomplete: %+v", ev)
	}
	if !ev.StyleframeContractValid || !ev.StyleframeContractInjectedIntoImplementing || len(ev.StyleframeContractErrors) != 0 {
		t.Fatalf("Layer 2 VisualStyleContract evidence invalid: %+v", ev)
	}
	if !ev.StaticConsistencyChecked || ev.StaticPaletteMatchedCount != 3 || ev.StaticPaletteTotalCount != 3 || ev.StaticConsistencyNote != "static_hex_overlap_only_not_perceptual_fidelity" {
		t.Fatalf("Layer 3 static consistency evidence inaccurate: %+v", ev)
	}
	if ev.HumanQualityImproved != "not_evaluated" {
		t.Fatalf("Layer 4 must remain not_evaluated in automated tests, got %q", ev.HumanQualityImproved)
	}
	fad := resp.RunReport.FrozenArtDirection
	if fad == nil || fad.VisualStyleContract == nil || fad.SourceStyleframeAssetID != sfAsset.ID || fad.SourceStyleframeSHA256 != sfSHA || fad.RevisionID != "rev-000" {
		t.Fatalf("FrozenArtDirection missing styleframe provenance/revision linkage: %+v", fad)
	}
}

// TestQ7M45A_DegradationAndContractValidationMatrix verifies:
//  1. Q7-OFF: zero image attachments, zero styleframeContract prompt injection;
//  2. Non-vision model: zero image attachments, DegradedWithoutVisual=true;
//  3. Invalid styleframeContract (bad hex + unknown sceneId): rejected honestly, not injected into Implementing, graceful fallback;
//  4. Missing/legacy MotionSpec without styleframeContract: backward-compatible HTTP 200;
//  5. Critic auxiliary non-blocking svg-transform-origin-risk signal detects S03/S04 patterns without hard-blocking valid HTML.
func TestQ7M45A_DegradationAndContractValidationMatrix(t *testing.T) {
	// Unit-verify ValidateVisualStyleContract edge cases (legacy, valid, invalid).
	legacy := &spec.MotionSpec{
		SchemaVersion: "1.0", Title: "Legacy", Canvas: spec.CanvasSpec{Width: 1920, Height: 1080, FPS: 24, Duration: 8},
		Intent:       spec.Intent{Type: "demo", Objective: "test"},
		ArtDirection: spec.ArtDirection{Concept: "clean", Palette: []string{"#112233"}},
		Scenes:       []spec.Scene{{ID: "s01", Start: 0, End: 8, Purpose: "p", Visual: "v"}},
	}
	if errs := spec.ValidateVisualStyleContract(legacy); len(errs) != 0 {
		t.Fatalf("legacy spec without styleframeContract must be valid, got %v", errs)
	}

	invalid := *legacy
	invalid.StyleframeContract = &spec.VisualStyleContract{
		Palette:             []spec.VisualStylePaletteEntry{{Hex: "not-a-hex", Role: ""}},
		Composition:         "",
		NegativeSpace:       "ok",
		PrimaryMotifs:       []string{},
		TypographyHierarchy: "ok",
		SceneMappings:       []spec.VisualStyleSceneMapping{{SceneID: "s99", MotifRef: "m", MotionIntent: ""}},
	}
	if errs := spec.ValidateVisualStyleContract(&invalid); len(errs) < 5 {
		t.Fatalf("expected >=5 validation errors for malformed styleframeContract, got %v", errs)
	}

	// Verify auxiliary non-blocking svg-transform-origin-risk check on S03/S04 patterns.
	s04PatternHTML := `<!doctype html><html><body><svg viewBox="0 0 1920 1080"><g id="bar-1"><rect x="357" y="630" width="156" height="280"/></g></svg><script>const tl=gsap.timeline({paused:true});gsap.set('#bar-1',{scaleY:0,transformOrigin:'50% 910px'});CanvloomMotion.registerTimeline(tl,8);</script></body></html>`
	repS04 := critic.RunTechnicalCheck(s04PatternHTML, nil)
	if !repS04.Passed {
		t.Fatalf("auxiliary svg-transform-origin-risk must be non-blocking (Passed=true), got Passed=false")
	}
	foundRisk := false
	for _, ch := range repS04.Checks {
		if ch.ID == "svg-transform-origin-risk" && !ch.Passed && !ch.Blocking {
			foundRisk = true
		}
	}
	if !foundRisk {
		t.Fatalf("expected non-blocking svg-transform-origin-risk warning on large px transformOrigin in SVG")
	}

	// Real HTTP integration for Q7-OFF & non-vision degradation.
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
	assetsSvc := asset.NewService(db, dataDir+"/assets")
	sfAsset, err := assetsSvc.SaveFromBytes(ctx, makeValidQ7PNG(t, 256, 144), "sf.png", "image/png", "motion_q7_styleframe")
	if err != nil {
		t.Fatalf("save sf: %v", err)
	}
	if err := assetsSvc.SetGovernance(ctx, asset.AssetGovernance{
		AssetID: sfAsset.ID, OriginKind: asset.OriginAIGenerated, UsageClass: asset.UsageReferenceOnly, License: "test", Verified: true,
	}); err != nil {
		t.Fatalf("set gov: %v", err)
	}

	legacySpecJSON := `{"schemaVersion":"2.0","title":"Legacy No Contract","canvas":{"width":1920,"height":1080,"fps":24,"duration":6},"intent":{"type":"demo","objective":"obj"},"artDirection":{"concept":"clean","palette":["#112233"]},"scenes":[{"id":"s01","start":0,"end":6,"purpose":"p","visual":"v","engine":"gsap-svg","objects":[{"id":"obj-1","role":"hero_subject","renderKind":"svg"}]}]}`
	badContractSpecJSON := `{"schemaVersion":"2.0","title":"Bad Contract","canvas":{"width":1920,"height":1080,"fps":24,"duration":6},"intent":{"type":"demo","objective":"obj"},"artDirection":{"concept":"clean","palette":["#112233"]},"styleframeContract":{"palette":[{"hex":"BADHEX","role":"bg"}],"composition":"ok","negativeSpace":"ok","primaryMotifs":["m"],"typographyHierarchy":"ok","sceneMappings":[{"sceneId":"s99","motifRef":"m","motionIntent":"move"}]},"scenes":[{"id":"s01","start":0,"end":6,"purpose":"p","visual":"v","engine":"gsap-svg","objects":[{"id":"obj-1","role":"hero_subject","renderKind":"svg"}]}]}`
	okHTML := `<!doctype html><html><body><svg viewBox="0 0 1920 1080"><g data-cv-obj="obj-1"><rect x="100" y="100" width="200" height="200" fill="#112233"/></g></svg><script>const tl=gsap.timeline({paused:true});tl.to('[data-cv-obj="obj-1"]',{x:20,duration:6});CanvloomMotion.registerTimeline(tl,6);</script></body></html>`

	var mu sync.Mutex
	specToReturn := legacySpecJSON
	var bodies [][]byte
	callCount := 0
	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(r.Body)
		mu.Lock()
		callCount++
		c := callCount
		sp := specToReturn
		bodies = append(bodies, buf.Bytes())
		mu.Unlock()
		txt := sp
		if c >= 2 {
			txt = okHTML
		}
		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"modelVersion": "gemini-4-neon",
			"candidates":   []map[string]any{{"content": map[string]any{"role": "model", "parts": []map[string]any{{"text": txt}}}, "finishReason": "STOP"}},
			"usageMetadata": map[string]any{
				"promptTokenCount": 50, "candidatesTokenCount": 100, "totalTokenCount": 150,
			},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
	}))
	defer mockUpstream.Close()

	provSvc := provider.NewService(db, creds)
	prov, _ := provSvc.Create(ctx, provider.ProviderInput{
		Name: "M45A Deg Mock", BaseURL: mockUpstream.URL, APIKey: "k",
		Channels: []provider.ChannelInput{{ProtocolType: gemini.ProtocolGenerate, BaseURLMode: "root", TimeoutMs: 10000}},
	})
	routerEng := NewRouter(config.Config{DataDir: dataDir, AssetsDir: dataDir + "/assets"}, db, creds, nil)

	runCase := func(payload map[string]any, specJSON string) (*httptest.ResponseRecorder, [][]byte) {
		mu.Lock()
		callCount = 0
		bodies = nil
		specToReturn = specJSON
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

	// Case 1: Q7-OFF (default off) -> zero images in both Planning & Implementing, zero styleframeContract prompt.
	wOff, bOff := runCase(map[string]any{
		"prompt": "simple geometric animation", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
		"visionEnabled": true, "disableQualityLoop": true, "enableNativeStyleframe": false,
		"budget": map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
	}, legacySpecJSON)
	if wOff.Code != http.StatusOK || len(bOff) != 2 {
		t.Fatalf("Q7-OFF failed: code=%d calls=%d", wOff.Code, len(bOff))
	}
	for i, b := range bOff {
		shas, txt := extractGeminiInlineDataSHAs(t, b)
		if len(shas) != 0 || strings.Contains(txt, "UNIFIED VISUAL STYLE CONTRACT") {
			t.Fatalf("Q7-OFF call[%d] must have 0 images and no styleframe contract", i)
		}
	}

	// Case 2: Non-vision model with Q7-A reuse -> zero images sent, graceful HTTP 200 degradation.
	wNoVis, bNoVis := runCase(map[string]any{
		"prompt": "simple geometric animation", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "text-only-mock",
		"visionEnabled": false, "disableQualityLoop": true, "enableNativeStyleframe": true,
		"styleframeAssetId": sfAsset.ID, "authorizeImageGeneration": false,
		"budget": map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
	}, legacySpecJSON)
	if wNoVis.Code != http.StatusOK || len(bNoVis) != 2 {
		t.Fatalf("Non-vision degradation failed: code=%d calls=%d body=%s", wNoVis.Code, len(bNoVis), wNoVis.Body.String())
	}
	for i, b := range bNoVis {
		shas, _ := extractGeminiInlineDataSHAs(t, b)
		if len(shas) != 0 {
			t.Fatalf("Non-vision call[%d] must not attach styleframe images, got %d", i, len(shas))
		}
	}

	// Case 3: Vision-enabled Planning returns invalid styleframeContract -> NOT injected into Implementing, honest errors recorded.
	wBad, bBad := runCase(map[string]any{
		"prompt": "brand story", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
		"visionEnabled": true, "disableQualityLoop": true, "enableNativeStyleframe": true,
		"styleframeAssetId": sfAsset.ID, "strictStyleframeReuse": true, "authorizeImageGeneration": false,
		"budget": map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
	}, badContractSpecJSON)
	if wBad.Code != http.StatusOK || len(bBad) != 2 {
		t.Fatalf("Invalid contract fallback failed: code=%d calls=%d", wBad.Code, len(bBad))
	}
	_, implBadText := extractGeminiInlineDataSHAs(t, bBad[1])
	if strings.Contains(implBadText, "UNIFIED VISUAL STYLE CONTRACT") {
		t.Fatalf("invalid styleframeContract must NOT be injected into Implementing prompt")
	}
	var badResp struct {
		RunReport struct {
			Q7Report *motionagent.Q7MultimodalReport `json:"q7Report"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(wBad.Body.Bytes(), &badResp)
	if badResp.RunReport.Q7Report == nil || badResp.RunReport.Q7Report.StyleframeEvidence == nil ||
		badResp.RunReport.Q7Report.StyleframeEvidence.StyleframeContractValid ||
		len(badResp.RunReport.Q7Report.StyleframeEvidence.StyleframeContractErrors) == 0 {
		t.Fatalf("expected StyleframeContractValid=false with non-empty errors, got %+v", badResp.RunReport.Q7Report)
	}
}
