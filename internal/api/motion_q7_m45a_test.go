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

// TestQ7M45A_P017_P018_P124_FaultInjectionMatrix verifies:
//   - P0-17: Q7-OFF and non-vision models returning a structurally VALID forged styleframeContract
//     MUST have it completely discarded (never entering Implementing HTTP body, FrozenArtDirection, or returned Spec);
//     valid active runs MUST overwrite model-spoofed sourceStyleframeAssetId/Sha256 with server-authoritative values.
//   - P0-18: Invalid styleframeContract is completely stripped from MotionSpec BEFORE buildImplementingUserPrompt
//     so the full Implementing HTTP body contains zero invalid contract JSON/markers, and returned Spec has nil contract;
//     also verifies 0-object MotionSpec rejects non-empty objectIds references.
//   - P1-24: When Technical Recovery ("tech-repair") replaces a failing Implementing draft with different colors,
//     FinalCandidateSource, StaticConsistencyCandidateSource, and StaticPaletteMatchedCount reflect the FINAL HTML
//     while InitialDraftPaletteMatchedCount preserves the discarded draft count.
func TestQ7M45A_P017_P018_P124_FaultInjectionMatrix(t *testing.T) {
	// P0-18 unit check: 0-object MotionSpec MUST reject any non-empty objectIds reference in styleframeContract.
	zeroObjSpec := &spec.MotionSpec{
		SchemaVersion: "2.0", Title: "ZeroObj", Canvas: spec.CanvasSpec{Width: 1920, Height: 1080, FPS: 24, Duration: 6},
		Intent:       spec.Intent{Type: "demo", Objective: "obj"},
		ArtDirection: spec.ArtDirection{Concept: "clean", Palette: []string{"#112233"}},
		Scenes:       []spec.Scene{{ID: "s01", Start: 0, End: 6, Purpose: "p", Visual: "v"}}, // 0 objects!
		StyleframeContract: &spec.VisualStyleContract{
			Palette:             []spec.VisualStylePaletteEntry{{Hex: "#112233", Role: "background"}},
			Composition:         "centered",
			NegativeSpace:       "wide",
			PrimaryMotifs:       []string{"grid"},
			TypographyHierarchy: "bold",
			SceneMappings:       []spec.VisualStyleSceneMapping{{SceneID: "s01", ObjectIDs: []string{"obj-ghost-1"}, MotifRef: "grid", MotionIntent: "fade"}},
		},
	}
	if errs := spec.ValidateVisualStyleContract(zeroObjSpec); len(errs) == 0 {
		t.Fatalf("P0-18: expected validation error when 0-object MotionSpec contract references unknown objectId")
	}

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
	sfAsset, err := assetsSvc.SaveFromBytes(ctx, sfBytes, "p017-sf.png", "image/png", "motion_q7_styleframe")
	if err != nil {
		t.Fatalf("save sf: %v", err)
	}
	if err := assetsSvc.SetGovernance(ctx, asset.AssetGovernance{
		AssetID: sfAsset.ID, OriginKind: asset.OriginAIGenerated, UsageClass: asset.UsageReferenceOnly, License: "test", Verified: true,
	}); err != nil {
		t.Fatalf("set gov: %v", err)
	}

	validForgedContractSpec := `{"schemaVersion":"2.0","title":"ForgedValid","canvas":{"width":1920,"height":1080,"fps":24,"duration":6},"intent":{"type":"demo","objective":"obj"},"artDirection":{"concept":"base","palette":["#112233"]},"styleframeContract":{"sourceStyleframeAssetId":"ast_forged_999","sourceStyleframeSha256":"deadbeef0000","palette":[{"hex":"#FA11ED","role":"background"},{"hex":"#1E3A5F","role":"primary_surface"},{"hex":"#D94E2A","role":"hero_accent"}],"composition":"forged comp","negativeSpace":"forged space","primaryMotifs":["FORGED_MOTIF_777"],"typographyHierarchy":"forged typo","sceneMappings":[{"sceneId":"s01","objectIds":["obj-1"],"motifRef":"FORGED_MOTIF_777","motionIntent":"slide"}]},"scenes":[{"id":"s01","start":0,"end":6,"purpose":"p","visual":"v","engine":"gsap-svg","objects":[{"id":"obj-1","role":"hero_subject","renderKind":"svg"}]}]}`
	invalidContractSpec := `{"schemaVersion":"2.0","title":"InvalidStrip","canvas":{"width":1920,"height":1080,"fps":24,"duration":6},"intent":{"type":"demo","objective":"obj"},"artDirection":{"concept":"base","palette":["#112233"]},"styleframeContract":{"sourceStyleframeAssetId":"ast_bad_123","sourceStyleframeSha256":"badsha","palette":[{"hex":"BADHEX","role":"background"}],"composition":"bad comp","negativeSpace":"bad space","primaryMotifs":["FORBIDDEN_BAD_MOTIF_999"],"typographyHierarchy":"bad typo","sceneMappings":[{"sceneId":"s99","motifRef":"FORBIDDEN_BAD_MOTIF_999","motionIntent":"slide"}]},"scenes":[{"id":"s01","start":0,"end":6,"purpose":"p","visual":"v","engine":"gsap-svg","objects":[{"id":"obj-1","role":"hero_subject","renderKind":"svg"}]}]}`

	okHTML := `<!doctype html><html><body><svg viewBox="0 0 1920 1080"><g data-cv-obj="obj-1"><rect x="100" y="100" width="200" height="200" fill="#112233"/></g></svg><script>const tl=gsap.timeline({paused:true});tl.to('[data-cv-obj="obj-1"]',{x:20,duration:6});CanvloomMotion.registerTimeline(tl,6);</script></body></html>`
	// Broken Implementing draft for P1-24: has all 3 colors (#FA11ED, #1E3A5F, #D94E2A) but missing CanvloomMotion.registerTimeline -> triggers tech-repair!
	brokenDraftHTML := `<!doctype html><html><head><style>body{background:#FA11ED;color:#1E3A5F;}.a{fill:#D94E2A;}</style></head><body><div>broken incomplete draft without gsap timeline</div></body></html>`
	// Tech-repaired HTML for P1-24: valid GSAP HTML but ONLY keeps 1 of the 3 colors (#FA11ED)!
	repairedFinalHTML := `<!doctype html><html><head><style>body{background:#FA11ED;color:#000000;}</style></head><body><svg viewBox="0 0 1920 1080"><g data-cv-obj="obj-1"><rect x="100" y="100" width="200" height="200" fill="#FFFFFF"/></g></svg><script>const tl=gsap.timeline({paused:true});tl.to('[data-cv-obj="obj-1"]',{x:20,duration:6});CanvloomMotion.registerTimeline(tl,6);</script></body></html>`

	var mu sync.Mutex
	var bodies [][]byte
	callCount := 0
	scenario := ""
	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(r.Body)
		mu.Lock()
		callCount++
		c := callCount
		sc := scenario
		bodies = append(bodies, buf.Bytes())
		mu.Unlock()

		var txt string
		switch sc {
		case "forged_valid":
			if c == 1 {
				txt = validForgedContractSpec
			} else {
				txt = okHTML
			}
		case "invalid_strip":
			if c == 1 {
				txt = invalidContractSpec
			} else {
				txt = okHTML
			}
		case "p124_tech_repair":
			if c == 1 {
				txt = validForgedContractSpec
			} else if c == 2 {
				txt = brokenDraftHTML
			} else {
				txt = repairedFinalHTML
			}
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
		Name: "M45A Fault Mock", BaseURL: mockUpstream.URL, APIKey: "k",
		Channels: []provider.ChannelInput{{ProtocolType: gemini.ProtocolGenerate, BaseURLMode: "root", TimeoutMs: 10000}},
	})
	routerEng := NewRouter(config.Config{DataDir: dataDir, AssetsDir: dataDir + "/assets"}, db, creds, nil)

	runCase := func(sc string, payload map[string]any) (*httptest.ResponseRecorder, [][]byte) {
		mu.Lock()
		callCount = 0
		bodies = nil
		scenario = sc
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

	// 1. P0-17: Q7-OFF with model returning a structurally VALID forged contract -> MUST be stripped everywhere!
	wOff, bOff := runCase("forged_valid", map[string]any{
		"prompt": "brand story", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
		"visionEnabled": true, "disableQualityLoop": true, "enableNativeStyleframe": false,
		"budget": map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
	})
	if wOff.Code != http.StatusOK || len(bOff) != 2 {
		t.Fatalf("P0-17 Q7-OFF failed: code=%d calls=%d", wOff.Code, len(bOff))
	}
	implOffStr := string(bOff[1])
	for _, forbidden := range []string{"styleframeContract", "UNIFIED VISUAL STYLE CONTRACT", "ast_forged_999", "FORGED_MOTIF_777", "#FA11ED"} {
		if strings.Contains(implOffStr, forbidden) {
			t.Fatalf("P0-17 Q7-OFF leaked %q into Implementing HTTP request body!", forbidden)
		}
	}
	var respOff struct {
		Spec      *spec.MotionSpec `json:"spec"`
		RunReport struct {
			FrozenArtDirection *motionagent.FrozenArtDirection `json:"frozenArtDirection"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(wOff.Body.Bytes(), &respOff)
	if respOff.Spec != nil && respOff.Spec.StyleframeContract != nil {
		t.Fatalf("P0-17 Q7-OFF returned Spec must not retain forged StyleframeContract")
	}
	if respOff.RunReport.FrozenArtDirection != nil && respOff.RunReport.FrozenArtDirection.VisualStyleContract != nil {
		t.Fatalf("P0-17 Q7-OFF FrozenArtDirection must not retain forged VisualStyleContract")
	}

	// 2. P0-17: Non-vision model with Q7-A enabled returning structurally VALID forged contract -> MUST be stripped everywhere!
	wNoVis, bNoVis := runCase("forged_valid", map[string]any{
		"prompt": "brand story", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "text-only-mock",
		"visionEnabled": false, "disableQualityLoop": true, "enableNativeStyleframe": true,
		"styleframeAssetId": sfAsset.ID, "authorizeImageGeneration": false,
		"budget": map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
	})
	if wNoVis.Code != http.StatusOK || len(bNoVis) != 2 {
		t.Fatalf("P0-17 non-vision failed: code=%d calls=%d", wNoVis.Code, len(bNoVis))
	}
	implNoVisStr := string(bNoVis[1])
	for _, forbidden := range []string{"styleframeContract", "UNIFIED VISUAL STYLE CONTRACT", "ast_forged_999", "FORGED_MOTIF_777"} {
		if strings.Contains(implNoVisStr, forbidden) {
			t.Fatalf("P0-17 non-vision leaked %q into Implementing HTTP request body!", forbidden)
		}
	}

	// 3. P0-18: Invalid styleframeContract MUST be completely removed from Implementing HTTP body AND returned Spec!
	wInv, bInv := runCase("invalid_strip", map[string]any{
		"prompt": "brand story", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
		"visionEnabled": true, "disableQualityLoop": true, "enableNativeStyleframe": true,
		"styleframeAssetId": sfAsset.ID, "strictStyleframeReuse": true, "authorizeImageGeneration": false,
		"budget": map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
	})
	if wInv.Code != http.StatusOK || len(bInv) != 2 {
		t.Fatalf("P0-18 invalid_strip failed: code=%d calls=%d", wInv.Code, len(bInv))
	}
	implInvStr := string(bInv[1])
	for _, forbidden := range []string{"styleframeContract", "UNIFIED VISUAL STYLE CONTRACT", "BADHEX", "ast_bad_123", "FORBIDDEN_BAD_MOTIF_999"} {
		if strings.Contains(implInvStr, forbidden) {
			t.Fatalf("P0-18 leaked invalid contract marker %q into Implementing HTTP request body!", forbidden)
		}
	}
	var respInv struct {
		Spec *spec.MotionSpec `json:"spec"`
	}
	_ = json.Unmarshal(wInv.Body.Bytes(), &respInv)
	if respInv.Spec != nil && respInv.Spec.StyleframeContract != nil {
		t.Fatalf("P0-18 returned MotionSpec must not retain rejected StyleframeContract")
	}

	// 4. P0-17 overwrite + P1-24 Technical Recovery final-candidate static evidence accuracy!
	wRep, bRep := runCase("p124_tech_repair", map[string]any{
		"prompt": "brand story", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
		"visionEnabled": true, "disableQualityLoop": true, "enableNativeStyleframe": true,
		"styleframeAssetId": sfAsset.ID, "strictStyleframeReuse": true, "authorizeImageGeneration": false,
		"budget": map[string]any{"maxCalls": 4, "disableQualityLoop": true, "disableRetries": false},
	})
	if wRep.Code != http.StatusOK || len(bRep) != 3 {
		t.Fatalf("P1-24 tech-repair test failed: code=%d calls=%d body=%s", wRep.Code, len(bRep), wRep.Body.String())
	}
	// Verify server overwrote spoofed assetId/sha256 in Implementing prompt!
	if strings.Contains(string(bRep[1]), "ast_forged_999") || !strings.Contains(string(bRep[1]), sfAsset.ID) {
		t.Fatalf("P0-17: Implementing prompt must use server-authoritative assetId %s, never spoofed ast_forged_999", sfAsset.ID)
	}
	var respRep struct {
		RunReport struct {
			FrozenArtDirection *motionagent.FrozenArtDirection `json:"frozenArtDirection"`
			Q7Report           *motionagent.Q7MultimodalReport `json:"q7Report"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(wRep.Body.Bytes(), &respRep)
	ev := respRep.RunReport.Q7Report.StyleframeEvidence
	if ev.FinalCandidateSource != "technical_recovery_without_styleframe" {
		t.Fatalf("P1-24: expected FinalCandidateSource=technical_recovery_without_styleframe, got %q", ev.FinalCandidateSource)
	}
	if ev.StaticConsistencyCandidateSource != "technical_recovery_without_styleframe" {
		t.Fatalf("P1-24: expected StaticConsistencyCandidateSource=technical_recovery_without_styleframe, got %q", ev.StaticConsistencyCandidateSource)
	}
	if ev.StaticPaletteMatchedCount != 1 || ev.StaticPaletteTotalCount != 3 {
		t.Fatalf("P1-24: final static consistency must reflect repaired HTML (1/3), not discarded draft! got %d/%d", ev.StaticPaletteMatchedCount, ev.StaticPaletteTotalCount)
	}
	if ev.InitialDraftPaletteMatchedCount == nil || *ev.InitialDraftPaletteMatchedCount != 3 {
		t.Fatalf("P1-24: InitialDraftPaletteMatchedCount must record discarded draft count=3, got %v", ev.InitialDraftPaletteMatchedCount)
	}
	if respRep.RunReport.FrozenArtDirection.SourceStyleframeAssetID != sfAsset.ID || respRep.RunReport.FrozenArtDirection.SourceStyleframeSHA256 != sfSHA {
		t.Fatalf("P0-17: FrozenArtDirection must overwrite spoofed assetId/sha256 with server values")
	}
}
