package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/gemini"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

// TestQ7M45C1_ThreeHybridGeneratePatchAndUndo verifies P0-23 & P0-24 end-to-end via real HTTP Mock:
//  1. Default OFF (Static Compatibility): does NOT inject 3D contract into Planning/Implementing
//     and STRIPS unauthorized local Three.js script tags so models cannot bypass the 3D gate;
//  2. Opt-in enableThreeHybrid=true: injects real Three.js contract into BOTH Planning & Implementing
//     HTTP request bodies (0 extra LLM calls);
//  3. P0-24 static guard: hidden <span> placeholder WITHOUT CanvloomThree.registerPart is REJECTED;
//  4. P0-24 runtime guard: VerifyMotionPatchRun action="verify" REJECTS & auto-rolls back when
//     threeStatus is missing/unavailable or lacks the patched partId in registered Object3D partIds,
//     and PROMOTES only when real registered partIds confirm the 3D object;
//  5. Zero-call set_three_part + Rollback/Undo restores original HTML & MotionSpec identically.
func TestQ7M45C1_ThreeHybridGeneratePatchAndUndo(t *testing.T) {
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
	creds, _ := credential.NewStore(db, dataDir, "")

	specJSON := `{
		"schemaVersion":"2.0","title":"B01 Optical Hardware 3D Explode",
		"canvas":{"width":960,"height":540,"fps":24,"duration":6},
		"intent":{"type":"product-show","objective":"B01 optical lens, SoC chip and battery 3D exploded view"},
		"artDirection":{"concept":"Dark studio precision 3D","palette":["#070B14","#38BDF8","#F59E0B"]},
		"scenes":[{
			"id":"s01","start":0,"end":6,"purpose":"Exploded hardware teardown","visual":"True Three.js 3D hardware assembly",
			"engine":"three-hybrid","primitives":["cameraPush"],
			"objects":[
				{"id":"part-housing-shell","label":"CNC Housing","role":"diagram_part","renderKind":"three_object","lifecycle":[0,6],"editableProps":["set_three_part","visibility"]},
				{"id":"part-optical-lens","label":"Optical Lens Stack","role":"hero_subject","renderKind":"three_object","lifecycle":[0,6],"editableProps":["set_three_part","visibility"]},
				{"id":"part-main-soc","label":"Main SoC Chip","role":"diagram_part","renderKind":"three_object","lifecycle":[0,6],"editableProps":["set_three_part","visibility"]},
				{"id":"part-battery-pack","label":"Battery Pack","role":"diagram_part","renderKind":"three_object","lifecycle":[0,6],"editableProps":["set_three_part","visibility"]},
				{"id":"obj-hud-title","label":"HUD Title","role":"headline","renderKind":"html","lifecycle":[0,6],"copyText":"OPTICAL CORE X1","editableProps":["text","position"]}
			]
		}]
	}`

	// Real 3D HTML with CanvloomThree.registerPart calls matching all 4 parts
	htmlWithThreeReg := `<!doctype html><html><head><meta charset="utf-8"><script src="/motion/vendor/three/three.min.js"></script><script src="/motion/canvloom-three-bridge.js"></script></head><body><div data-cv-scene="s01"><div id="three-stage"></div><div id="cv-three-registry" hidden><span data-cv-obj="part-housing-shell" data-cv-three-part="true"></span><span data-cv-obj="part-optical-lens" data-cv-three-part="true"></span><span data-cv-obj="part-main-soc" data-cv-three-part="true"></span><span data-cv-obj="part-battery-pack" data-cv-three-part="true"></span></div><div data-cv-obj="obj-hud-title" data-cv-text="obj-hud-title">OPTICAL CORE X1</div></div><script>const s=window.CanvloomThree.createStage('#three-stage');s.registerPart('part-housing-shell',{});s.registerPart('part-optical-lens',{});s.registerPart('part-main-soc',{});s.registerPart('part-battery-pack',{});const tl=gsap.timeline({paused:true});tl.to('[data-cv-obj="obj-hud-title"]',{opacity:1,duration:6});CanvloomMotion.registerTimeline(tl,6);</script></body></html>`

	// Fake HTML with ONLY hidden <span> placeholders and ZERO CanvloomThree.registerPart calls (P0-24 negative)
	htmlFakeSpanOnly := `<!doctype html><html><head><meta charset="utf-8"><script src="/motion/vendor/three/three.min.js"></script><script src="/motion/canvloom-three-bridge.js"></script></head><body><div data-cv-scene="s01"><div id="cv-three-registry" hidden><span data-cv-obj="part-housing-shell"></span><span data-cv-obj="part-optical-lens"></span><span data-cv-obj="part-main-soc"></span><span data-cv-obj="part-battery-pack"></span></div><div data-cv-obj="obj-hud-title" data-cv-text="obj-hud-title">OPTICAL CORE X1</div></div><script>const tl=gsap.timeline({paused:true});tl.to('[data-cv-obj="obj-hud-title"]',{opacity:1,duration:6});CanvloomMotion.registerTimeline(tl,6);</script></body></html>`

	var mu sync.Mutex
	calls := 0
	var capturedBodies [][]byte
	htmlToServe := htmlWithThreeReg
	mockSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(r.Body)
		mu.Lock()
		calls++
		c := calls
		capturedBodies = append(capturedBodies, buf.Bytes())
		h := htmlToServe
		mu.Unlock()
		txt := specJSON
		if c >= 2 {
			txt = h
		}
		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"modelVersion":  "gemini-4-neon",
			"candidates":    []map[string]any{{"content": map[string]any{"role": "model", "parts": []map[string]any{{"text": txt}}}, "finishReason": "STOP"}},
			"usageMetadata": map[string]any{"promptTokenCount": 60, "candidatesTokenCount": 120, "totalTokenCount": 180},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
	}))
	defer mockSrv.Close()

	provSvc := provider.NewService(db, creds)
	prov, _ := provSvc.Create(ctx, provider.ProviderInput{
		Name: "M45C1 Mock", BaseURL: mockSrv.URL, APIKey: "k",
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

	// 1. P0-23 Default OFF (Static Compatibility): no 3D contract in prompts, unauthorized Three.js scripts stripped!
	wOff := postJSON("/api/v1/motion/generate", map[string]any{
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
		"prompt": "B01 智能硬件光学镜头、芯片和电池结构爆炸拆解", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"visionEnabled": true, "disableQualityLoop": true, "enableMotionSpecV2": true, "enableLocalPatchEdit": true,
		"budget": map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
	})
	if wOff.Code != http.StatusBadGateway {
		t.Fatalf("P0-23/P1-31 default-off with unauthorized unrenderable Three.js must fail technical hard-gate (502), got: %d %s", wOff.Code, wOff.Body.String())
	}
	mu.Lock()
	offBodies := append([][]byte(nil), capturedBodies...)
	calls = 0
	capturedBodies = nil
	mu.Unlock()
	if len(offBodies) != 2 || strings.Contains(string(offBodies[0]), "THREE.JS HYBRID 3D PLANNING CONTRACT") || strings.Contains(string(offBodies[1]), "THREE.JS HYBRID 3D IMPLEMENTING CONTRACT") {
		t.Fatalf("P0-23 default-off must NOT inject 3D contract into Planning/Implementing prompts")
	}
	var offResp struct {
		Status    string `json:"status"`
		HTML      string `json:"html"`
		RunReport *struct {
			Status          string `json:"status"`
			TechnicalPassed bool   `json:"technicalPassed"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(wOff.Body.Bytes(), &offResp)
	if offResp.Status != "failed" || offResp.RunReport == nil || offResp.RunReport.TechnicalPassed {
		t.Fatalf("P1-31 default-off stripped unrenderable Three.js piece MUST fail technical gate, got status=%q report=%+v", offResp.Status, offResp.RunReport)
	}
	if strings.Contains(offResp.HTML, "/motion/vendor/three/three.min.js") || strings.Contains(offResp.HTML, "/motion/canvloom-three-bridge.js") {
		t.Fatalf("P0-23 default-off must never return unauthorized Three.js script tags")
	}

	// 2. P0-24 Static Guard: fake hidden <span> ONLY without CanvloomThree.registerPart MUST NOT allow set_three_part!
	mu.Lock()
	htmlToServe = htmlFakeSpanOnly
	mu.Unlock()
	wFake := postJSON("/api/v1/motion/generate", map[string]any{
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
		"prompt": "B01 智能硬件光学镜头、芯片和电池结构爆炸拆解", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"visionEnabled": true, "disableQualityLoop": true, "enableMotionSpecV2": true, "enableLocalPatchEdit": true,
		"enableThreeHybrid": true,
		"budget":            map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
	})
	if wFake.Code != http.StatusOK {
		t.Fatalf("P0-24 fake-span generate failed: %d", wFake.Code)
	}
	var fakeResp struct {
		RunID      string `json:"runId"`
		RevisionID string `json:"revisionId"`
		HTMLSHA256 string `json:"htmlSha256"`
		SpecSHA256 string `json:"specSha256"`
	}
	_ = json.Unmarshal(wFake.Body.Bytes(), &fakeResp)
	wFakePatch := postJSON("/api/v1/motion/runs/"+fakeResp.RunID+"/patch", map[string]any{
		"baseRevisionId": fakeResp.RevisionID, "baseHtmlSha256": fakeResp.HTMLSHA256, "baseSpecSha256": fakeResp.SpecSHA256,
		"ops": []map[string]any{{"op": "set_three_part", "objectId": "part-main-soc", "color": "#FF6B35"}},
	})
	if wFakePatch.Code != http.StatusUnprocessableEntity {
		t.Fatalf("P0-24 expected 422 rejecting set_three_part on hidden-span-only object without CanvloomThree.registerPart, got %d body=%s", wFakePatch.Code, wFakePatch.Body.String())
	}

	// 3. P0-23 Opt-in enableThreeHybrid=true with real CanvloomThree.registerPart -> Planning & Implementing bodies receive 3D contract!
	mu.Lock()
	calls = 0
	capturedBodies = nil
	htmlToServe = htmlWithThreeReg
	mu.Unlock()
	wGen := postJSON("/api/v1/motion/generate", map[string]any{
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
		"prompt": "B01 智能硬件光学镜头、芯片和电池结构爆炸拆解", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"visionEnabled": true, "disableQualityLoop": true, "enableMotionSpecV2": true, "enableLocalPatchEdit": true,
		"enableThreeHybrid": true,
		"budget":            map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
	})
	if wGen.Code != http.StatusOK {
		t.Fatalf("M4.5-C1 generate failed: %d %s", wGen.Code, wGen.Body.String())
	}
	mu.Lock()
	onBodies := append([][]byte(nil), capturedBodies...)
	mu.Unlock()
	if len(onBodies) != 2 {
		t.Fatalf("expected 2 LLM calls (0 extra), got %d", len(onBodies))
	}
	if !strings.Contains(string(onBodies[0]), "THREE.JS HYBRID 3D PLANNING CONTRACT") || !strings.Contains(string(onBodies[0]), "three_object") {
		t.Fatalf("P0-23 Planning HTTP body missing 3D contract")
	}
	if !strings.Contains(string(onBodies[1]), "THREE.JS HYBRID 3D IMPLEMENTING CONTRACT") || !strings.Contains(string(onBodies[1]), "/motion/vendor/three/three.min.js") || !strings.Contains(string(onBodies[1]), "CanvloomThree.createStage") {
		t.Fatalf("P0-23 Implementing HTTP body missing 3D contract")
	}

	var genResp struct {
		RunID      string           `json:"runId"`
		RevisionID string           `json:"revisionId"`
		HTMLSHA256 string           `json:"htmlSha256"`
		SpecSHA256 string           `json:"specSha256"`
		HTML       string           `json:"html"`
		Spec       *spec.MotionSpec `json:"spec"`
		RunReport  struct {
			ObjectBindingReport *critic.ObjectBindingReport `json:"objectBindingReport"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(wGen.Body.Bytes(), &genResp)
	if !strings.Contains(genResp.HTML, "default-src 'none'") || !strings.Contains(genResp.HTML, "/motion/vendor/three/three.min.js") {
		t.Fatalf("M4.5-C1 HTML missing StrictCSP or on-demand three script")
	}
	if genResp.RunReport.ObjectBindingReport == nil || genResp.RunReport.ObjectBindingReport.EditableObjectCount < 5 {
		t.Fatalf("M4.5-C1 expected >=5 editable objects, got %+v", genResp.RunReport.ObjectBindingReport)
	}

	// 4. P0-24 Runtime Verify Failure -> auto-rollback when threeStatus is missing or lacks patched partId!
	wPatch := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/patch", map[string]any{
		"baseRevisionId": genResp.RevisionID, "baseHtmlSha256": genResp.HTMLSHA256, "baseSpecSha256": genResp.SpecSHA256,
		"ops": []map[string]any{
			{"op": "set_three_part", "objectId": "part-main-soc", "color": "#FF6B35", "explodeScale": 1.45, "rotationYDeg": 35},
		},
	})
	if wPatch.Code != http.StatusOK {
		t.Fatalf("set_three_part failed: %d %s", wPatch.Code, wPatch.Body.String())
	}
	var patchResp struct {
		RevisionID string           `json:"revisionId"`
		HTMLSHA256 string           `json:"htmlSha256"`
		SpecSHA256 string           `json:"specSha256"`
		HTML       string           `json:"html"`
		Spec       *spec.MotionSpec `json:"spec"`
	}
	_ = json.Unmarshal(wPatch.Body.Bytes(), &patchResp)

	// Missing part-main-soc in threeStatus.partIds -> MUST fail runtime verification & auto-rollback!
	wVerifyFail := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/patch/verify", map[string]any{
		"revisionId": patchResp.RevisionID, "htmlSha256": patchResp.HTMLSHA256, "specSha256": patchResp.SpecSHA256,
		"action": "verify",
		"afterProbe": map[string]any{
			"timeSec": 2.0, "viewportWidth": 960, "viewportHeight": 540,
			"objects": []map[string]any{{"objectId": "obj-hud-title", "existsAtRuntime": true, "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.2, "height": 0.1}}},
		},
		"threeStatus": map[string]any{
			"isThreePiece": true, "available": true,
			"partIds": []string{"part-housing-shell", "part-optical-lens"}, // missing part-main-soc!
		},
	})
	var verFailResp struct {
		Verified   bool `json:"verified"`
		RolledBack bool `json:"rolledBack"`
	}
	_ = json.Unmarshal(wVerifyFail.Body.Bytes(), &verFailResp)
	if verFailResp.Verified || !verFailResp.RolledBack {
		t.Fatalf("P0-24 expected verify failure + auto-rollback when patched three_object not in runtime partIds, got code=%d body=%s", wVerifyFail.Code, wVerifyFail.Body.String())
	}

	// 5. Re-apply set_three_part and pass REAL runtime threeStatus -> MUST verify & promote, then Rollback restores rev-000!
	wPatch2 := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/patch", map[string]any{
		"baseRevisionId": genResp.RevisionID, "baseHtmlSha256": genResp.HTMLSHA256, "baseSpecSha256": genResp.SpecSHA256,
		"ops": []map[string]any{
			{"op": "set_three_part", "objectId": "part-main-soc", "color": "#FF6B35", "explodeScale": 1.45, "rotationYDeg": 35},
		},
	})
	if wPatch2.Code != http.StatusOK {
		t.Fatalf("second set_three_part failed: %d %s", wPatch2.Code, wPatch2.Body.String())
	}
	var patchResp2 struct {
		RevisionID string `json:"revisionId"`
		HTMLSHA256 string `json:"htmlSha256"`
		SpecSHA256 string `json:"specSha256"`
	}
	_ = json.Unmarshal(wPatch2.Body.Bytes(), &patchResp2)

	wVerifyOK := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/patch/verify", map[string]any{
		"revisionId": patchResp2.RevisionID, "htmlSha256": patchResp2.HTMLSHA256, "specSha256": patchResp2.SpecSHA256,
		"action": "verify",
		"afterProbe": map[string]any{
			"timeSec": 2.0, "viewportWidth": 960, "viewportHeight": 540,
			"objects": []map[string]any{
				{"objectId": "obj-hud-title", "existsAtRuntime": true, "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.2, "height": 0.1}},
				{"objectId": "part-main-soc", "existsAtRuntime": true, "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.3, "y": 0.3, "width": 0.2, "height": 0.2}},
			},
		},
		"threeStatus": map[string]any{
			"isThreePiece": true, "available": true,
			"partIds": []string{"part-housing-shell", "part-optical-lens", "part-main-soc", "part-battery-pack"},
		},
	})
	var verOKResp struct {
		Verified   bool `json:"verified"`
		RolledBack bool `json:"rolledBack"`
	}
	_ = json.Unmarshal(wVerifyOK.Body.Bytes(), &verOKResp)
	if wVerifyOK.Code != http.StatusOK || !verOKResp.Verified || verOKResp.RolledBack {
		t.Fatalf("P0-24 expected verify PASS with real registered partIds, got code=%d body=%s", wVerifyOK.Code, wVerifyOK.Body.String())
	}

	// Rollback explicitly to rev-000 -> must remove #cv-three-overrides and restore Spec identically.
	wUndo := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/rollback", map[string]any{
		"action": "select_revision", "targetRevisionId": genResp.RevisionID,
	})
	if wUndo.Code != http.StatusOK {
		t.Fatalf("M4.5-C1 rollback failed: %d %s", wUndo.Code, wUndo.Body.String())
	}
	var undoResp struct {
		HTML string           `json:"html"`
		Spec *spec.MotionSpec `json:"spec"`
	}
	_ = json.Unmarshal(wUndo.Body.Bytes(), &undoResp)
	if strings.Contains(undoResp.HTML, "cv-three-overrides") || undoResp.Spec.Scenes[0].Objects[2].ThreeProps != nil {
		t.Fatalf("M4.5-C1 rollback did not cleanly restore original HTML/Spec")
	}

	// 6. P0-25 & P1-31 Negative & Unified Probe Regressions:
	runNegativeVerify := func(label string, payloadExtra map[string]any) {
		t.Helper()
		wp := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/patch", map[string]any{
			"baseRevisionId": genResp.RevisionID, "baseHtmlSha256": genResp.HTMLSHA256, "baseSpecSha256": genResp.SpecSHA256,
			"ops": []map[string]any{{"op": "set_three_part", "objectId": "part-main-soc", "color": "#22D3EE"}},
		})
		if wp.Code != http.StatusOK {
			t.Fatalf("%s: patch failed: %d %s", label, wp.Code, wp.Body.String())
		}
		var pr struct {
			RevisionID string `json:"revisionId"`
			HTMLSHA256 string `json:"htmlSha256"`
			SpecSHA256 string `json:"specSha256"`
		}
		_ = json.Unmarshal(wp.Body.Bytes(), &pr)
		req := map[string]any{
			"revisionId": pr.RevisionID, "htmlSha256": pr.HTMLSHA256, "specSha256": pr.SpecSHA256,
			"action": "verify",
		}
		for k, v := range payloadExtra {
			req[k] = v
		}
		wv := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/patch/verify", req)
		var vr struct {
			Verified   bool `json:"verified"`
			RolledBack bool `json:"rolledBack"`
		}
		_ = json.Unmarshal(wv.Body.Bytes(), &vr)
		if vr.Verified || !vr.RolledBack {
			t.Fatalf("P1-31 %s: expected verify failure + auto-rollback, got code=%d body=%s", label, wv.Code, wv.Body.String())
		}
	}

	baseProbeObj := []map[string]any{
		{"objectId": "obj-hud-title", "existsAtRuntime": true, "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.2, "height": 0.1}},
		{"objectId": "part-main-soc", "existsAtRuntime": true, "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.3, "y": 0.3, "width": 0.2, "height": 0.2}},
	}
	runNegativeVerify("detached_object3d_in_afterProbes", map[string]any{
		"afterProbes": []map[string]any{{
			"timeSec": 2.0, "viewportWidth": 960, "viewportHeight": 540, "objects": baseProbeObj,
			"threeStatus": map[string]any{
				"isThreePiece": true, "available": false, "reason": "detached_three_part",
				"partIds":         []string{"part-housing-shell", "part-optical-lens", "part-main-soc"},
				"detachedPartIds": []string{"part-battery-pack"},
			},
		}},
	})
	runNegativeVerify("aliased_object3d", map[string]any{
		"afterProbes": []map[string]any{{
			"timeSec": 2.0, "viewportWidth": 960, "viewportHeight": 540, "objects": baseProbeObj,
			"threeStatus": map[string]any{
				"isThreePiece": true, "available": false, "reason": "aliased_three_object",
				"partIds":      []string{"part-housing-shell", "part-optical-lens", "part-main-soc", "part-battery-pack"},
				"aliasPartIds": []string{"part-battery-pack"},
			},
		}},
	})
	runNegativeVerify("missing_required_declared_three_object", map[string]any{
		"afterProbes": []map[string]any{{
			"timeSec": 2.0, "viewportWidth": 960, "viewportHeight": 540, "objects": baseProbeObj,
			"threeStatus": map[string]any{
				"isThreePiece": true, "available": true,
				"partIds": []string{"part-housing-shell", "part-optical-lens", "part-main-soc"},
			},
		}},
	})
}
