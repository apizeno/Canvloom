package api

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/motion/templates"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
	"github.com/gin-gonic/gin"
)

func makeValidTestPNGBytes(t *testing.T, w, h int, col color.NRGBA) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetNRGBA(x, y, col)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode test png: %v", err)
	}
	return buf.Bytes()
}

func TestT8BProductLaunchProductionLifecycleGovernanceAndPatchUndo(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate sqlite: %v", err)
	}
	dataDir := t.TempDir()
	assetsDir := dataDir + "/assets"
	creds, err := credential.NewStore(db, dataDir, "")
	if err != nil {
		t.Fatalf("cred store: %v", err)
	}
	assetSvc := asset.NewService(db, assetsDir)
	router := NewRouter(config.Config{Env: "test", DataDir: dataDir, AssetsDir: assetsDir}, db, creds, nil)

	// 1. Seed governed production product images + reference_only negative asset
	prod1Bytes := makeValidTestPNGBytes(t, 64, 48, color.NRGBA{R: 217, G: 70, B: 37, A: 255})
	prod1Meta, err := assetSvc.SaveFromReaderWithGovernance(ctx, bytes.NewReader(prod1Bytes), "image", "image/png", "krono.png", &asset.AssetGovernance{
		UsageClass: asset.UsageProductionAsset,
		OriginKind: "user_uploaded",
		License:    "user_private_use",
		Verified:   true,
	})
	if err != nil {
		t.Fatalf("save prod1: %v", err)
	}

	prod2Bytes := makeValidTestPNGBytes(t, 48, 80, color.NRGBA{R: 83, G: 102, B: 92, A: 255})
	prod2Meta, err := assetSvc.SaveFromReaderWithGovernance(ctx, bytes.NewReader(prod2Bytes), "image", "image/png", "vela.png", &asset.AssetGovernance{
		UsageClass: asset.UsageProductionAsset,
		OriginKind: "user_uploaded",
		License:    "user_private_use",
		Verified:   true,
	})
	if err != nil {
		t.Fatalf("save prod2: %v", err)
	}

	refBytes := makeValidTestPNGBytes(t, 32, 32, color.NRGBA{R: 20, G: 21, B: 24, A: 255})
	refMeta, err := assetSvc.SaveFromReaderWithGovernance(ctx, bytes.NewReader(refBytes), "image", "image/png", "ref.png", &asset.AssetGovernance{
		UsageClass: asset.UsageReferenceOnly,
		OriginKind: "reference_styleframe",
		License:    "MIT",
		Verified:   true,
	})
	if err != nil {
		t.Fatalf("save ref: %v", err)
	}

	postJSON := func(path string, payload any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}

	// 2. Security negative cases via /templates/instantiate (strictAssetGovernance=true)
	negatives := []struct {
		name string
		url  string
	}{
		{"reference_only_forbidden", "/api/v1/assets/" + refMeta.ID + "/content"},
		{"inline_base64_forbidden", "data:image/png;base64,iVBORw0KGgo="},
		{"external_url_forbidden", "https://example.com/product.png"},
		{"nonexistent_asset", "/api/v1/assets/ast-does-not-exist/content"},
		{"traversal_path", "/api/v1/assets/../../etc/passwd"},
	}
	for _, tc := range negatives {
		w := postJSON("/api/v1/motion/templates/instantiate", map[string]any{
			"templateId":            templates.TemplateIDProductLaunchShowcase,
			"aspectRatio":           "16:9",
			"strictAssetGovernance": true,
			"textSlots":             map[string]string{"assetMode": "single_image", "productName": "KRONO M1"},
			"assetSlots":            map[string]string{"productImageUrl": tc.url},
		})
		if w.Code != http.StatusUnprocessableEntity && w.Code != http.StatusBadRequest {
			t.Fatalf("negative case %s: expected 400/422 rejection, got %d body=%s", tc.name, w.Code, w.Body.String())
		}
	}

	// 3. Valid production instantiation (Mode B with governed production_asset)
	instW := postJSON("/api/v1/motion/templates/instantiate", map[string]any{
		"templateId":            templates.TemplateIDProductLaunchShowcase,
		"aspectRatio":           "9:16",
		"seed":                  20270801,
		"palette":               "daylight_studio",
		"strictAssetGovernance": true,
		"textSlots": map[string]string{
			"assetMode":      "single_image",
			"productName":    "KRONO M1",
			"launchHeadline": "光学雕塑 · 真实定格",
			"subtitle":       "STUDIO EDITION",
			"ctaText":        "DISCOVER KRONO M1",
		},
		"keywords":   []string{"35mm f/1.4", "钛银饰皮", "随行创作"},
		"assetSlots": map[string]string{"productImageUrl": "/api/v1/assets/" + prod1Meta.ID + "/content"},
	})
	if instW.Code != http.StatusOK {
		t.Fatalf("valid instantiate expected 200, got %d body=%s", instW.Code, instW.Body.String())
	}
	var instResp map[string]any
	if err := json.Unmarshal(instW.Body.Bytes(), &instResp); err != nil {
		t.Fatalf("decode instantiate response: %v", err)
	}
	// T8-A02 truthfulness: initial instantiation MUST NOT claim runtimeVerified=true
	if instResp["runtimeVerified"] != false || instResp["verificationState"] != "pending_runtime_verification" {
		t.Fatalf("T8-A02 violation: expected pending_runtime_verification, got rv=%v state=%v", instResp["runtimeVerified"], instResp["verificationState"])
	}
	runID, _ := instResp["runId"].(string)
	rev0ID, _ := instResp["revisionId"].(string)
	html0Sha, _ := instResp["htmlSha256"].(string)
	spec0Sha, _ := instResp["specSha256"].(string)
	if runID == "" || rev0ID == "" || html0Sha == "" || spec0Sha == "" {
		t.Fatalf("expected non-empty runId/revisionId/htmlSha256/specSha256, got %+v", instResp)
	}

	// 4. Local Patch: replace_text on obj-s01-title (0 LLM calls, triple optimistic lock)
	patchTextW := postJSON("/api/v1/motion/runs/"+runID+"/patch", map[string]any{
		"baseRevisionId": rev0ID,
		"baseHtmlSha256": html0Sha,
		"baseSpecSha256": spec0Sha,
		"ops": []map[string]any{
			{"op": "set_text", "objectId": "obj-s01-title", "text": "KRONO M2"},
		},
	})
	if patchTextW.Code != http.StatusOK {
		t.Fatalf("replace_text patch failed: %d %s", patchTextW.Code, patchTextW.Body.String())
	}
	var patch1Resp map[string]any
	_ = json.Unmarshal(patchTextW.Body.Bytes(), &patch1Resp)
	pickStr := func(m map[string]any, keys ...string) string {
		for _, k := range keys {
			if v, ok := m[k].(string); ok && v != "" {
				return v
			}
		}
		return ""
	}
	rev1ID := pickStr(patch1Resp, "revisionId", "newRevisionId")
	html1Sha := pickStr(patch1Resp, "htmlSha256", "newHtmlSha256")
	spec1Sha := pickStr(patch1Resp, "specSha256", "newSpecSha256")
	if rev1ID == "" || rev1ID == rev0ID {
		t.Fatalf("expected new revisionId after set_text, got resp=%s", patchTextW.Body.String())
	}

	// 5. Local Patch: replace_asset rejects reference_only (422) and accepts governed prod2 (200)
	// Note: rev-001 stays pending_runtime_verification until /patch/verify promotes it, so authoritative base remains rev-000.
	badPatchAssetW := postJSON("/api/v1/motion/runs/"+runID+"/patch", map[string]any{
		"baseRevisionId": rev0ID,
		"baseHtmlSha256": html0Sha,
		"baseSpecSha256": spec0Sha,
		"ops": []map[string]any{
			{"op": "replace_asset", "objectId": "obj-product-hero", "assetId": refMeta.ID},
		},
	})
	if badPatchAssetW.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 rejecting reference_only replace_asset, got %d %s", badPatchAssetW.Code, badPatchAssetW.Body.String())
	}

	goodPatchAssetW := postJSON("/api/v1/motion/runs/"+runID+"/patch", map[string]any{
		"baseRevisionId": rev0ID,
		"baseHtmlSha256": html0Sha,
		"baseSpecSha256": spec0Sha,
		"ops": []map[string]any{
			{"op": "replace_asset", "objectId": "obj-product-hero", "assetId": prod2Meta.ID},
		},
	})
	if goodPatchAssetW.Code != http.StatusOK {
		t.Fatalf("expected 200 on governed replace_asset, got %d %s", goodPatchAssetW.Code, goodPatchAssetW.Body.String())
	}

	// 6. Stale / mismatched revision conflict check (409 Conflict)
	staleW := postJSON("/api/v1/motion/runs/"+runID+"/patch", map[string]any{
		"baseRevisionId": rev1ID,
		"baseHtmlSha256": html1Sha,
		"baseSpecSha256": spec1Sha,
		"ops": []map[string]any{
			{"op": "set_text", "objectId": "obj-s01-title", "text": "STALE"},
		},
	})
	if staleW.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict for unpromoted/stale revisionId, got %d %s", staleW.Code, staleW.Body.String())
	}

	// 7. Stage 5-A1: Required field cannot be cleared to empty (422), locked object rejects set_text (422),
	//    while optional feature slots (obj-s04-feature..obj-s06-feature) can be explicitly cleared (200).
	reqClearW := postJSON("/api/v1/motion/runs/"+runID+"/patch", map[string]any{
		"baseRevisionId": rev0ID,
		"baseHtmlSha256": html0Sha,
		"baseSpecSha256": spec0Sha,
		"ops":            []map[string]any{{"op": "set_text", "objectId": "obj-s01-title", "text": ""}},
	})
	if reqClearW.Code != http.StatusUnprocessableEntity {
		t.Fatalf("Stage 5-A1: expected 422 rejecting empty required obj-s01-title, got %d %s", reqClearW.Code, reqClearW.Body.String())
	}
	lockedTextW := postJSON("/api/v1/motion/runs/"+runID+"/patch", map[string]any{
		"baseRevisionId": rev0ID,
		"baseHtmlSha256": html0Sha,
		"baseSpecSha256": spec0Sha,
		"ops":            []map[string]any{{"op": "set_text", "objectId": "obj-studio-optics", "text": "illegal"}},
	})
	if lockedTextW.Code != http.StatusUnprocessableEntity {
		t.Fatalf("Stage 5-A1: expected 422 rejecting set_text on locked obj-studio-optics, got %d %s", lockedTextW.Code, lockedTextW.Body.String())
	}
	optClearW := postJSON("/api/v1/motion/runs/"+runID+"/patch", map[string]any{
		"baseRevisionId": rev0ID,
		"baseHtmlSha256": html0Sha,
		"baseSpecSha256": spec0Sha,
		"ops": []map[string]any{
			{"op": "set_text", "objectId": "obj-s04-feature", "text": ""},
			{"op": "set_text", "objectId": "obj-s05-feature", "text": ""},
			{"op": "set_text", "objectId": "obj-s06-feature", "text": ""},
		},
	})
	if optClearW.Code != http.StatusOK {
		t.Fatalf("Stage 5-A1: expected 200 clearing optional features, got %d %s", optClearW.Code, optClearW.Body.String())
	}

	// 8. Stage 5-A2: layered_hardware rejects incompatible single-image on BOTH /instantiate and /patch replace_asset
	badLayerInstW := postJSON("/api/v1/motion/templates/instantiate", map[string]any{
		"templateId":            templates.TemplateIDProductLaunchShowcase,
		"aspectRatio":           "16:9",
		"strictAssetGovernance": true,
		"textSlots":             map[string]string{"assetMode": "layered_hardware"},
		"assetSlots":            map[string]string{"productImageUrl": "/api/v1/assets/" + prod1Meta.ID + "/content"},
	})
	if badLayerInstW.Code != http.StatusUnprocessableEntity && badLayerInstW.Code != http.StatusBadRequest {
		t.Fatalf("Stage 5-A2: expected 400/422 rejecting productImageUrl in layered_hardware instantiate, got %d %s", badLayerInstW.Code, badLayerInstW.Body.String())
	}

	layerInstW := postJSON("/api/v1/motion/templates/instantiate", map[string]any{
		"templateId":  templates.TemplateIDProductLaunchShowcase,
		"aspectRatio": "16:9",
		"textSlots":   map[string]string{"assetMode": "layered_hardware"},
	})
	if layerInstW.Code != http.StatusOK {
		t.Fatalf("layered_hardware instantiate failed: %d %s", layerInstW.Code, layerInstW.Body.String())
	}
	var layerResp map[string]any
	_ = json.Unmarshal(layerInstW.Body.Bytes(), &layerResp)
	badLayerPatchW := postJSON("/api/v1/motion/runs/"+layerResp["runId"].(string)+"/patch", map[string]any{
		"baseRevisionId": layerResp["revisionId"].(string),
		"baseHtmlSha256": layerResp["htmlSha256"].(string),
		"baseSpecSha256": layerResp["specSha256"].(string),
		"ops":            []map[string]any{{"op": "replace_asset", "objectId": "obj-product-hero", "assetId": prod1Meta.ID}},
	})
	if badLayerPatchW.Code != http.StatusUnprocessableEntity {
		t.Fatalf("Stage 5-A2: expected 422 rejecting single-image replace_asset in layered_hardware mode, got %d %s", badLayerPatchW.Code, badLayerPatchW.Body.String())
	}
}
