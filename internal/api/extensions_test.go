package api

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	motionblender "github.com/apizeno/Canvloom/internal/motion/blender"
	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

func buildTestGLBForAPI(t *testing.T, gltfObj map[string]any, bin []byte) []byte {
	t.Helper()
	jsonRaw, err := json.Marshal(gltfObj)
	if err != nil {
		t.Fatalf("marshal gltf: %v", err)
	}
	for len(jsonRaw)%4 != 0 {
		jsonRaw = append(jsonRaw, 0x20)
	}
	binPad := append([]byte(nil), bin...)
	for len(binPad)%4 != 0 {
		binPad = append(binPad, 0x00)
	}
	totalLen := 12 + 8 + len(jsonRaw)
	if len(binPad) > 0 {
		totalLen += 8 + len(binPad)
	}
	out := make([]byte, totalLen)
	binary.LittleEndian.PutUint32(out[0:4], 0x46546C67)
	binary.LittleEndian.PutUint32(out[4:8], 2)
	binary.LittleEndian.PutUint32(out[8:12], uint32(totalLen))
	binary.LittleEndian.PutUint32(out[12:16], uint32(len(jsonRaw)))
	binary.LittleEndian.PutUint32(out[16:20], 0x4E4F534A)
	copy(out[20:20+len(jsonRaw)], jsonRaw)
	if len(binPad) > 0 {
		off := 20 + len(jsonRaw)
		binary.LittleEndian.PutUint32(out[off:off+4], uint32(len(binPad)))
		binary.LittleEndian.PutUint32(out[off+4:off+8], 0x004E4942)
		copy(out[off+8:], binPad)
	}
	return out
}

func TestQ7M45C2_P026_P027_P028_BlenderSecurityAndGLBProductionChain(t *testing.T) {
	t.Setenv("CANVLOOM_MOTION_Q6_ENABLED", "true")
	t.Setenv(motionblender.EnvEnableBlenderExtension, "")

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
	routerEng := NewRouter(config.Config{Env: "test", DataDir: dataDir, AssetsDir: dataDir + "/assets"}, db, creds, nil)

	// 1. P0-26: Default OFF — GET reports hostAdminAuthorized=false; PUT/POST custom detect/export MUST fail closed with 403!
	wGet := httptest.NewRecorder()
	routerEng.ServeHTTP(wGet, httptest.NewRequest(http.MethodGet, "/api/v1/extensions/blender", nil))
	if wGet.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/extensions/blender failed: %d", wGet.Code)
	}
	var extResp motionblender.ExtensionStatus
	_ = json.Unmarshal(wGet.Body.Bytes(), &extResp)
	if extResp.Enabled || extResp.HostAdminAuthorized || extResp.OfficialInstallSpec.AutoDownloadAllowed {
		t.Fatalf("P0-26 expected default-disabled Blender extension, got %+v", extResp)
	}
	wDet := httptest.NewRecorder()
	detReq := httptest.NewRequest(http.MethodPost, "/api/v1/extensions/blender/detect", strings.NewReader(`{"executablePath":"C:\\Windows\\System32\\cmd.exe"}`))
	detReq.RemoteAddr = "127.0.0.1:54321"
	routerEng.ServeHTTP(wDet, detReq)
	if wDet.Code != http.StatusForbidden {
		t.Fatalf("P0-26 expected 403 rejecting custom executablePath when disabled, got %d %s", wDet.Code, wDet.Body.String())
	}

	// 2. P0-28: External GLB upload defaults to license="user_unverified", rejects external URI, and enforces 409 active-ref delete protection!
	badGLB := buildTestGLBForAPI(t, map[string]any{
		"asset":   map[string]any{"version": "2.0"},
		"buffers": []map[string]any{{"uri": "http://169.254.169.254/latest/meta-data", "byteLength": 8}},
	}, nil)
	wBad := httptest.NewRecorder()
	routerEng.ServeHTTP(wBad, httptest.NewRequest(http.MethodPost, "/api/v1/assets/glb?fileName=evil.glb", bytes.NewReader(badGLB)))
	if wBad.Code != http.StatusUnprocessableEntity {
		t.Fatalf("P0-28 expected 422 for GLB with external URI, got %d", wBad.Code)
	}

	goodGLB := buildTestGLBForAPI(t, map[string]any{
		"asset": map[string]any{"version": "2.0", "generator": "Canvloom-B01-Test"},
		"nodes": []map[string]any{
			{"name": "part-housing-shell", "mesh": 0},
			{"name": "part-optical-lens"},
			{"name": "part-main-soc"},
			{"name": "part-battery-pack"},
		},
		"meshes":      []map[string]any{{"name": "m0", "primitives": []map[string]any{{"attributes": map[string]any{"POSITION": 0}, "material": 0}}}},
		"accessors":   []map[string]any{{"bufferView": 0, "componentType": 5126, "count": 3, "type": "VEC3"}},
		"bufferViews": []map[string]any{{"buffer": 0, "byteOffset": 0, "byteLength": 36}},
		"materials":   []map[string]any{{"name": "pbr"}},
		"buffers":     []map[string]any{{"byteLength": 36}},
	}, make([]byte, 36))
	wGood := httptest.NewRecorder()
	routerEng.ServeHTTP(wGood, httptest.NewRequest(http.MethodPost, "/api/v1/assets/glb?fileName=b01.glb", bytes.NewReader(goodGLB)))
	if wGood.Code != http.StatusCreated {
		t.Fatalf("expected 201 for valid GLB, got %d %s", wGood.Code, wGood.Body.String())
	}
	var upResp struct {
		Asset      asset.Asset         `json:"asset"`
		Inspection asset.GLBInspection `json:"inspection"`
		License    string              `json:"license"`
	}
	_ = json.Unmarshal(wGood.Body.Bytes(), &upResp)
	if upResp.License != "user_unverified" {
		t.Fatalf("P0-28 external GLB upload must default to license=user_unverified, got %q", upResp.License)
	}

	// 3. P0-27: Official /api/v1/motion/generate with enableThreeHybrid=true + authorizedAssetIds=[glbId]
	//    MUST produce real server AssetManifest (authorizedForProduction=true, partNodeNames=4),
	//    inject GLB contract into Planning & Implementing prompts (0 vision images!),
	//    bind transactional AssetRef (so DELETE returns 409!), and pass AssetManifestAudit!
	specJSON := `{"schemaVersion":"2.0","title":"B01 GLB","canvas":{"width":960,"height":540,"fps":24,"duration":6},"intent":{"type":"product-show","objective":"B01 GLB"},"artDirection":{"concept":"Dark studio 3D","palette":["#070B14","#38BDF8"]},"scenes":[{"id":"s01","start":0,"end":6,"purpose":"teardown","visual":"GLB 3D","engine":"three-hybrid","objects":[{"id":"part-housing-shell","label":"Housing","role":"diagram_part","renderKind":"three_object","lifecycle":[0,6],"editableProps":["set_three_part"]}]}]}`
	htmlUsingGLB := `<!doctype html><html><head><meta charset="utf-8"><script src="/motion/vendor/three/three.min.js"></script><script src="/motion/vendor/three/gltf-loader.min.js"></script><script src="/motion/canvloom-three-bridge.js"></script></head><body><div id="stage" data-cv-scene="s01"><div id="three-mount"></div><span data-cv-obj="part-housing-shell"></span></div><script>const stage=window.CanvloomThree.createStage('#three-mount',{width:960,height:540});stage.loadGLBFromDataUrl("/api/v1/assets/` + upResp.Asset.ID + `/content",{'part-housing-shell':{explodeOffset:[0,0,-1],lifecycle:[0,6]}});const tl=gsap.timeline({paused:true});window.CanvloomMotion.registerTimeline(tl,6);</script></body></html>`

	var mu sync.Mutex
	var calls int
	var capturedBodies [][]byte
	mockLLM := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		_, _ = buf.ReadFrom(r.Body)
		mu.Lock()
		calls++
		c := calls
		capturedBodies = append(capturedBodies, buf.Bytes())
		mu.Unlock()
		txt := specJSON
		if c >= 2 {
			txt = htmlUsingGLB
		}
		evt := map[string]any{"candidates": []any{map[string]any{"content": map[string]any{"parts": []any{map[string]any{"text": txt}}}, "finishReason": "STOP"}}, "usageMetadata": map[string]any{"promptTokenCount": 40, "candidatesTokenCount": 80, "totalTokenCount": 120}}
		b, _ := json.Marshal(evt)
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: " + string(b) + "\n\n"))
	}))
	defer mockLLM.Close()

	provSvc := provider.NewService(db, creds)
	prov, err := provSvc.Create(ctx, provider.ProviderInput{
		Name: "P027 Mock", BaseURL: mockLLM.URL, APIKey: "offline-key",
		Channels: []provider.ChannelInput{{ProtocolType: "gemini.generate", BaseURLMode: "root", TimeoutMs: 10000}},
	})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}

	genBody, _ := json.Marshal(map[string]any{
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
		"prompt": "B01 智能硬件 GLB 爆炸拆解", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"visionEnabled": true, "disableQualityLoop": true, "enableMotionSpecV2": true, "enableLocalPatchEdit": true,
		"enableThreeHybrid":  true,
		"authorizedAssetIds": []string{upResp.Asset.ID},
		"budget":             map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
	})
	wGen := httptest.NewRecorder()
	routerEng.ServeHTTP(wGen, httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genBody)))
	if wGen.Code != http.StatusOK {
		t.Fatalf("P0-27 generate with authorized GLB failed: %d %s", wGen.Code, wGen.Body.String())
	}
	var genResp struct {
		RunID         string                          `json:"runId"`
		AssetManifest []spec.MotionAssetManifestEntry `json:"assetManifest"`
		RunReport     struct {
			AssetManifestAudit *struct {
				Passed                  bool     `json:"passed"`
				BoundProductionAssetIDs []string `json:"boundProductionAssetIds"`
			} `json:"assetManifestAudit"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(wGen.Body.Bytes(), &genResp)
	if len(genResp.AssetManifest) != 1 || genResp.AssetManifest[0].AssetID != upResp.Asset.ID || !genResp.AssetManifest[0].AuthorizedForProduction || len(genResp.AssetManifest[0].PartNodeNames) != 4 {
		t.Fatalf("P0-27 expected real server GLB AssetManifest with 4 PartNodeNames, got %+v", genResp.AssetManifest)
	}
	if genResp.RunReport.AssetManifestAudit == nil || !genResp.RunReport.AssetManifestAudit.Passed || len(genResp.RunReport.AssetManifestAudit.BoundProductionAssetIDs) != 1 {
		t.Fatalf("P0-27 expected GLB AssetManifestAudit PASS, got %+v", genResp.RunReport.AssetManifestAudit)
	}
	// Verify Planning & Implementing received GLB contract and ZERO inlineData (GLB never sent as vision image!).
	for i, b := range capturedBodies {
		s := string(b)
		if !strings.Contains(s, "AUTHORIZED 3D GLB ASSEMBLY ASSETS") || !strings.Contains(s, upResp.Asset.ID) {
			t.Fatalf("P0-27 stage %d prompt missing GLB contract", i)
		}
		if strings.Contains(s, "inlineData") {
			t.Fatalf("P0-27 CRITICAL: GLB binary was mistakenly attached as vision inlineData at stage %d!", i)
		}
	}
	// Verify transactional AssetRef was bound to the official Motion Run -> DELETE MUST return 409 Conflict!
	wDel := httptest.NewRecorder()
	routerEng.ServeHTTP(wDel, httptest.NewRequest(http.MethodDelete, "/api/v1/assets/"+upResp.Asset.ID, nil))
	if wDel.Code != http.StatusConflict {
		t.Fatalf("P0-27 expected 409 active-ref protection after Motion Run bound GLB, got %d", wDel.Code)
	}

	// 4. M5 Extension Install/Uninstall Permission & Confirmation Guards:
	//    (a) Without host-admin gate -> POST /install & DELETE /install MUST return 403!
	wInstOff := httptest.NewRecorder()
	reqInstOff := httptest.NewRequest(http.MethodPost, "/api/v1/extensions/blender/install", strings.NewReader(`{"confirmed":true}`))
	reqInstOff.RemoteAddr = "127.0.0.1:54321"
	routerEng.ServeHTTP(wInstOff, reqInstOff)
	if wInstOff.Code != http.StatusForbidden {
		t.Fatalf("M5 expected 403 for install when host-admin gate disabled, got %d", wInstOff.Code)
	}
	//    (b) With host-admin gate enabled -> confirmed=false MUST return 400!
	t.Setenv(motionblender.EnvEnableBlenderExtension, "true")
	wNoConf := httptest.NewRecorder()
	reqNoConf := httptest.NewRequest(http.MethodPost, "/api/v1/extensions/blender/install", strings.NewReader(`{"confirmed":false}`))
	reqNoConf.RemoteAddr = "127.0.0.1:54321"
	routerEng.ServeHTTP(wNoConf, reqNoConf)
	if wNoConf.Code != http.StatusBadRequest {
		t.Fatalf("M5 expected 400 when confirmed=false, got %d %s", wNoConf.Code, wNoConf.Body.String())
	}
	//    (c) Remote non-loopback caller without admin token MUST return 403!
	wRem := httptest.NewRecorder()
	reqRem := httptest.NewRequest(http.MethodPost, "/api/v1/extensions/blender/install", strings.NewReader(`{"confirmed":true}`))
	reqRem.RemoteAddr = "203.0.113.10:54321"
	routerEng.ServeHTTP(wRem, reqRem)
	if wRem.Code != http.StatusForbidden {
		t.Fatalf("M5 expected 403 for remote non-loopback install attempt, got %d", wRem.Code)
	}
}
