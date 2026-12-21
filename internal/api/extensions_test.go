package api

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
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

func TestQ7M45C2_BlenderExtensionAndGLBGovernanceAPI(t *testing.T) {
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

	// 1. GET /api/v1/extensions/blender -> returns official install spec with autoDownloadAllowed=false
	req := httptest.NewRequest(http.MethodGet, "/api/v1/extensions/blender", nil)
	w := httptest.NewRecorder()
	routerEng.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/extensions/blender failed: %d %s", w.Code, w.Body.String())
	}
	var extResp struct {
		ID                  string `json:"id"`
		OfficialInstallSpec struct {
			RecommendedVersion         string `json:"recommendedVersion"`
			AutoDownloadAllowed        bool   `json:"autoDownloadAllowed"`
			SHA256VerificationRequired bool   `json:"sha256VerificationRequired"`
		} `json:"officialInstallSpec"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &extResp)
	if extResp.ID != "blender" || extResp.OfficialInstallSpec.AutoDownloadAllowed || !extResp.OfficialInstallSpec.SHA256VerificationRequired {
		t.Fatalf("unexpected blender extension response: %+v", extResp)
	}

	// 2. Disable Blender -> export-assembly returns 403 extension_disabled
	cfgBody, _ := json.Marshal(map[string]any{"enabled": false})
	wCfg := httptest.NewRecorder()
	routerEng.ServeHTTP(wCfg, httptest.NewRequest(http.MethodPut, "/api/v1/extensions/blender/config", bytes.NewReader(cfgBody)))
	if wCfg.Code != http.StatusOK {
		t.Fatalf("PUT blender config failed: %d %s", wCfg.Code, wCfg.Body.String())
	}
	expBody, _ := json.Marshal(map[string]any{
		"spec": map[string]any{
			"templateId": "b01_smart_hardware_assembly",
			"parts": []map[string]any{
				{"id": "part-housing-shell", "name": "Housing", "role": "diagram_part", "shape": "rounded_box", "dimensions": []float64{2, 1, 1}, "basePosition": []float64{0, 0, 0}, "colorHex": "#334155", "metallic": 0.7, "roughness": 0.3},
			},
		},
	})
	wExp := httptest.NewRecorder()
	routerEng.ServeHTTP(wExp, httptest.NewRequest(http.MethodPost, "/api/v1/extensions/blender/export-assembly", bytes.NewReader(expBody)))
	if wExp.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when blender extension disabled, got %d %s", wExp.Code, wExp.Body.String())
	}

	// 3. Invalid GLB upload (external URI) -> MUST fail closed with 422
	badGLB := buildTestGLBForAPI(t, map[string]any{
		"asset":   map[string]any{"version": "2.0"},
		"buffers": []map[string]any{{"uri": "http://169.254.169.254/latest/meta-data", "byteLength": 8}},
	}, nil)
	wBad := httptest.NewRecorder()
	routerEng.ServeHTTP(wBad, httptest.NewRequest(http.MethodPost, "/api/v1/assets/glb?fileName=evil.glb", bytes.NewReader(badGLB)))
	if wBad.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for GLB with external URI, got %d %s", wBad.Code, wBad.Body.String())
	}

	// 4. Valid self-contained GLB upload with ownerId -> 201 Created, content served, and 409 active-ref delete protection!
	goodGLB := buildTestGLBForAPI(t, map[string]any{
		"asset": map[string]any{"version": "2.0", "generator": "Canvloom-B01-Test"},
		"nodes": []map[string]any{
			{"name": "part-housing-shell"},
			{"name": "part-optical-lens"},
			{"name": "part-main-soc"},
			{"name": "part-battery-pack"},
		},
		"meshes":    []map[string]any{{"name": "m0", "primitives": []map[string]any{{"attributes": map[string]any{"POSITION": 0}}}}},
		"accessors": []map[string]any{{"count": 12}},
		"materials": []map[string]any{{"name": "pbr"}},
		"buffers":   []map[string]any{{"byteLength": 16}},
	}, make([]byte, 16))
	wGood := httptest.NewRecorder()
	routerEng.ServeHTTP(wGood, httptest.NewRequest(http.MethodPost, "/api/v1/assets/glb?fileName=b01.glb&ownerId=run-c2-test", bytes.NewReader(goodGLB)))
	if wGood.Code != http.StatusCreated {
		t.Fatalf("expected 201 for valid GLB, got %d %s", wGood.Code, wGood.Body.String())
	}
	var upResp struct {
		Asset      asset.Asset         `json:"asset"`
		Inspection asset.GLBInspection `json:"inspection"`
	}
	_ = json.Unmarshal(wGood.Body.Bytes(), &upResp)
	if upResp.Asset.ID == "" || upResp.Asset.MimeType != asset.GLBMimeType || len(upResp.Inspection.NodeNames) != 4 {
		t.Fatalf("unexpected GLB upload response: %+v", upResp)
	}

	// Active reference deletion MUST be rejected with 409 Conflict!
	wDel := httptest.NewRecorder()
	routerEng.ServeHTTP(wDel, httptest.NewRequest(http.MethodDelete, "/api/v1/assets/"+upResp.Asset.ID, nil))
	if wDel.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict when deleting actively referenced GLB asset, got %d %s", wDel.Code, wDel.Body.String())
	}
}
