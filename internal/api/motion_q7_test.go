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
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/gemini"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/openai"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

func makeValidQ7PNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.NRGBA{R: uint8((x * 4) % 255), G: uint8((y * 4) % 255), B: 180, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestQ7M1M2EndToEndProductionSliceBudgetAndSecurityGuards(t *testing.T) {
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

	imageCalls := 0
	failTextRequests := false
	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/images/generations") {
			imageCalls++
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model":         "mock-img-actual-v1",
				"output_format": "png",
				"usage": map[string]any{
					"input_tokens":  45,
					"output_tokens": 512,
					"total_tokens":  557,
				},
				"data": []map[string]any{{"b64_json": b64PNG}},
			})
			return
		}
		if failTextRequests {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadGateway)
			_, _ = w.Write([]byte(`{"error":{"message":"mock upstream text 502"}}`))
			return
		}

		var req struct {
			ResponseFormat *struct {
				Type string `json:"type"`
			} `json:"response_format"`
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		joined := ""
		for _, m := range req.Messages {
			joined += m.Content + "\n"
		}

		// Standard mode calls Planning (JSON) then Implementing (HTML).
		var content string
		if (req.ResponseFormat != nil && (req.ResponseFormat.Type == "json_object" || req.ResponseFormat.Type == "json_schema")) || strings.Contains(joined, "MotionSpec") && !strings.Contains(joined, "AUTHORIZED PRODUCTION ASSETS") && !strings.Contains(joined, "HTML") {
			content = `{"schemaVersion":"1.0","title":"Q7 Slice","intent":{"type":"showcase","objective":"test"},"canvas":{"width":960,"height":540,"fps":24,"duration":4},"seed":42,"artDirection":{"concept":"clean","palette":["#0f172a","#ffffff"],"typography":"sans","composition":"centered","motionLanguage":"smooth"},"scenes":[{"id":"s01","start":0,"end":4,"purpose":"hero","visual":"hero asset"}]}`
		} else {
			assetID := ""
			assetURL := ""
			objID := "obj-hero-asset-1"
			if idx := strings.Index(joined, `assetId="ast_`); idx >= 0 {
				rest := joined[idx+len(`assetId="`):]
				if end := strings.Index(rest, `"`); end > 0 {
					assetID = rest[:end]
					assetURL = "/api/v1/assets/" + assetID + "/content"
				}
			}
			if idx := strings.Index(joined, `objectId="`); idx >= 0 {
				rest := joined[idx+len(`objectId="`):]
				if end := strings.Index(rest, `"`); end > 0 {
					objID = rest[:end]
				}
			}
			imgTag := ""
			if assetID != "" {
				imgTag = fmt.Sprintf(`<img id="hero-img" data-cv-obj="%s" data-cv-asset-id="%s" src="%s" style="position:absolute;left:120px;top:90px;width:320px;height:180px;" />`, objID, assetID, assetURL)
			}
			content = fmt.Sprintf(`<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;width:100%%;height:100%%;background:#0f172a;overflow:hidden;}</style></head><body><div data-cv-scene="s01">%s<div id="title" style="position:absolute;left:500px;top:160px;color:#fff;font-size:36px;">Q7 Production Slice</div></div><script>const tl=gsap.timeline({paused:true});tl.fromTo('#hero-img',{x:-40,opacity:0.2},{x:80,opacity:1,duration:4});CanvloomMotion.registerTimeline(tl,4);</script></body></html>`, imgTag)
		}

		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"id":    "chatcmpl-q7-test",
			"model": "mock-text-actual",
			"choices": []map[string]any{
				{"delta": map[string]any{"content": content}, "finish_reason": "stop"},
			},
			"usage": map[string]any{"prompt_tokens": 100, "completion_tokens": 200, "total_tokens": 300},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", chunk)
	}))
	defer mockUpstream.Close()

	provSvc := provider.NewService(db, creds)
	prov, err := provSvc.Create(ctx, provider.ProviderInput{
		Name:    "Mock Q7 Provider",
		BaseURL: mockUpstream.URL,
		APIKey:  "mock-secret",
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

	postGenerate := func(payload map[string]any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(payload)
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		routerEng.ServeHTTP(w, req)
		return w
	}

	// 1. Default OFF (Static Compatibility): zero image calls.
	wDef := postGenerate(map[string]any{
		"prompt": "默认关闭", "mode": "fast", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-text", "disableQualityLoop": true,
	})
	if wDef.Code != http.StatusOK || imageCalls != 0 {
		t.Fatalf("default OFF failed: code=%d imageCalls=%d", wDef.Code, imageCalls)
	}

	// 2. P0-03: Fast mode MUST enforce imageCallsCap=0 even with enableMultimodalAssets + authorizeImageGeneration.
	wFast := postGenerate(map[string]any{
		"prompt": "Fast 模式禁止图像调用", "mode": "fast", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-text", "disableQualityLoop": true,
		"enableMultimodalAssets": true, "authorizeImageGeneration": true,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-img",
	})
	if wFast.Code != http.StatusOK || imageCalls != 0 {
		t.Fatalf("P0-03 Fast mode must block image generation: code=%d imageCalls=%d", wFast.Code, imageCalls)
	}

	// 3. P0-03: Standard mode with env/flag enabled BUT authorizeImageGeneration=false MUST block image calls.
	t.Setenv("CANVLOOM_MOTION_ENABLE_MULTIMODAL_ASSETS", "1")
	wNoAuth := postGenerate(map[string]any{
		"prompt": "无费用授权禁止图像调用", "mode": "standard", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-text", "disableQualityLoop": true,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-img",
	})
	if wNoAuth.Code != http.StatusOK || imageCalls != 0 {
		t.Fatalf("P0-03 missing authorizeImageGeneration must block image call: code=%d imageCalls=%d", wNoAuth.Code, imageCalls)
	}
	t.Setenv("CANVLOOM_MOTION_ENABLE_MULTIMODAL_ASSETS", "")

	// 4. P0-03: maxImageCalls=0 MUST block image calls.
	zeroCap := 0
	wZero := postGenerate(map[string]any{
		"prompt": "零图像额度", "mode": "standard", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-text", "disableQualityLoop": true,
		"enableMultimodalAssets": true, "authorizeImageGeneration": true, "maxImageCalls": zeroCap,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-img",
	})
	if wZero.Code != http.StatusOK || imageCalls != 0 {
		t.Fatalf("P0-03 maxImageCalls=0 must block image call: code=%d imageCalls=%d", wZero.Code, imageCalls)
	}

	// 5. P0-03: Global disable env overrides opt-in.
	t.Setenv("CANVLOOM_MOTION_DISABLE_MULTIMODAL_ASSETS", "1")
	wGlobDis := postGenerate(map[string]any{
		"prompt": "全局禁用", "mode": "standard", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-text", "disableQualityLoop": true,
		"enableMultimodalAssets": true, "authorizeImageGeneration": true,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-img",
	})
	if wGlobDis.Code != http.StatusOK || imageCalls != 0 {
		t.Fatalf("P0-03 global disable must block image call: code=%d imageCalls=%d", wGlobDis.Code, imageCalls)
	}
	t.Setenv("CANVLOOM_MOTION_DISABLE_MULTIMODAL_ASSETS", "")

	// 6. Legitimate Standard mode + explicit authorizeImageGeneration=true succeeds with 1 image call.
	wQ7 := postGenerate(map[string]any{
		"prompt": "测试 Q7 生产素材垂直切片", "mode": "standard", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-text", "disableQualityLoop": true,
		"enableMultimodalAssets": true, "authorizeImageGeneration": true,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-img",
	})
	if wQ7.Code != http.StatusOK {
		t.Fatalf("Q7 Standard generate failed (%d): %s", wQ7.Code, wQ7.Body.String())
	}
	if imageCalls != 1 {
		t.Fatalf("expected exactly 1 image call for authorized Standard run, got %d", imageCalls)
	}

	var respQ7 struct {
		RunID              string                           `json:"runId"`
		HTML               string                           `json:"html"`
		AssetManifest      []spec.MotionAssetManifestEntry  `json:"assetManifest"`
		AssetManifestAudit *critic.AssetManifestAuditReport `json:"assetManifestAudit"`
		RunReport          struct {
			TotalCalls int `json:"totalCalls"`
			TextCalls  int `json:"textCalls"`
			ImageCalls int `json:"imageCalls"`
		} `json:"runReport"`
		ImageLedger []map[string]any `json:"imageLedger"`
		Q7Flags     struct {
			ActiveInRun map[string]bool `json:"activeInRun"`
		} `json:"q7Flags"`
	}
	if err := json.Unmarshal(wQ7.Body.Bytes(), &respQ7); err != nil {
		t.Fatalf("unmarshal Q7 response: %v", err)
	}
	// P0-06: Verify unified multimodal budget ledger in RunReport.
	if respQ7.RunReport.ImageCalls != 1 || respQ7.RunReport.TextCalls < 1 || respQ7.RunReport.TotalCalls != respQ7.RunReport.TextCalls+respQ7.RunReport.ImageCalls {
		t.Fatalf("P0-06: expected unified text+image call accounting in RunReport, got %+v", respQ7.RunReport)
	}
	if len(respQ7.ImageLedger) != 1 {
		t.Fatalf("P0-06: expected 1 entry in imageLedger, got %+v", respQ7.ImageLedger)
	}
	if len(respQ7.AssetManifest) != 1 || !respQ7.AssetManifest[0].AuthorizedForProduction {
		t.Fatalf("expected 1 authorized asset in manifest, got: %+v", respQ7.AssetManifest)
	}
	if respQ7.AssetManifestAudit == nil || !respQ7.AssetManifestAudit.Passed || respQ7.AssetManifestAudit.EvidenceStage != "static_bound_pending_runtime" {
		t.Fatalf("expected passed static_bound_pending_runtime audit, got: %+v", respQ7.AssetManifestAudit)
	}

	// P0-06: Hard MaxCostUSD cap with unknown image pricing MUST safely block image generation.
	wCostCap := postGenerate(map[string]any{
		"prompt": "费用硬上限阻断未知图像单价", "mode": "standard", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-text", "disableQualityLoop": true,
		"enableMultimodalAssets": true, "authorizeImageGeneration": true,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-img",
		"budget": map[string]any{"maxCostUsd": 1.0},
	})
	if wCostCap.Code != http.StatusOK || imageCalls != 1 {
		t.Fatalf("P0-06: maxCostUsd with unknown image pricing must block image call: code=%d imageCalls=%d", wCostCap.Code, imageCalls)
	}

	// P0-07: Fault-injection test — force ReassignRefsOwner failure via SQLite BEFORE UPDATE trigger.
	// GenerateMotion MUST fail-closed (HTTP 500, NEVER HTTP 200), preserve imageLedger, clean up provisional refs,
	// and allow the unreferenced asset to be deleted (not permanently locked).
	if _, err := db.ExecContext(ctx, `CREATE TRIGGER test_fail_reassign BEFORE UPDATE ON asset_refs BEGIN SELECT RAISE(ABORT, 'injected_reassign_failure'); END;`); err != nil {
		t.Fatalf("create fault trigger: %v", err)
	}
	wFault := postGenerate(map[string]any{
		"prompt": "P0-07 故障注入测试", "mode": "standard", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-text", "disableQualityLoop": true,
		"enableMultimodalAssets": true, "authorizeImageGeneration": true,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-img",
	})
	_, _ = db.ExecContext(ctx, `DROP TRIGGER IF EXISTS test_fail_reassign;`)
	if wFault.Code != http.StatusInternalServerError {
		t.Fatalf("P0-07: expected HTTP 500 fail-closed when ReassignRefsOwner fails, got %d (%s)", wFault.Code, wFault.Body.String())
	}
	var faultBody struct {
		Status      string           `json:"status"`
		ImageLedger []map[string]any `json:"imageLedger"`
	}
	_ = json.Unmarshal(wFault.Body.Bytes(), &faultBody)
	if faultBody.Status != "failed" || len(faultBody.ImageLedger) != 1 {
		t.Fatalf("P0-07: expected failed status + preserved imageLedger, got %+v", faultBody)
	}
	if faultAssetID, ok := faultBody.ImageLedger[0]["assetId"].(string); ok && faultAssetID != "" {
		wDelFault := httptest.NewRecorder()
		routerEng.ServeHTTP(wDelFault, httptest.NewRequest(http.MethodDelete, "/api/v1/assets/"+faultAssetID, nil))
		if wDelFault.Code != http.StatusNoContent {
			t.Fatalf("P0-07: expected unused failed-run asset %s to be deletable (204), got %d", faultAssetID, wDelFault.Code)
		}
	}

	// P1-09: Legacy asset (missing asset_governance row) vs subject_anchor authorization boundary.
	assetSvc := asset.NewService(db, dataDir+"/assets")
	legacyAsset, err := assetSvc.SaveFromBytes(ctx, pngBytes, "legacy.png", "image/png", "upload")
	if err != nil {
		t.Fatalf("save legacy asset: %v", err)
	}
	_, _ = db.ExecContext(ctx, `DELETE FROM asset_governance WHERE asset_id = ?`, legacyAsset.ID)

	subjectAsset, err := assetSvc.SaveFromBytes(ctx, pngBytes, "subj.png", "image/png", "upload")
	if err != nil {
		t.Fatalf("save subject asset: %v", err)
	}
	_ = assetSvc.SetGovernance(ctx, asset.AssetGovernance{
		AssetID:    subjectAsset.ID,
		OriginKind: asset.OriginSubjectLibrary,
		UsageClass: asset.UsageSubjectAnchor,
		Verified:   true,
	})

	wLegacy := postGenerate(map[string]any{
		"prompt": "P1-09 旧资产兼容与 subject_anchor 隔离", "mode": "fast", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-text", "disableQualityLoop": true,
		"authorizedAssetIds": []string{legacyAsset.ID, subjectAsset.ID},
	})
	if wLegacy.Code != http.StatusOK {
		t.Fatalf("P1-09 legacy+subject generate failed (%d): %s", wLegacy.Code, wLegacy.Body.String())
	}
	var legacyResp struct {
		AssetManifest []spec.MotionAssetManifestEntry `json:"assetManifest"`
	}
	_ = json.Unmarshal(wLegacy.Body.Bytes(), &legacyResp)
	if len(legacyResp.AssetManifest) != 2 || !legacyResp.AssetManifest[0].AuthorizedForProduction || legacyResp.AssetManifest[0].OriginKind != "legacy_unclassified" {
		t.Fatalf("P1-09: expected legacy asset authorized with originKind=legacy_unclassified, got %+v", legacyResp.AssetManifest)
	}
	if legacyResp.AssetManifest[1].AuthorizedForProduction || legacyResp.AssetManifest[1].UsageClass != asset.UsageSubjectAnchor {
		t.Fatalf("P1-09: subject_anchor must NOT be auto-authorized for production, got %+v", legacyResp.AssetManifest[1])
	}

	// P0-06: Image call succeeds, then text generation fails -> MUST return preserved imageLedger,
	// MUST NOT retry image call, and MUST clean up provisional asset ref so asset is deletable.
	prevImageCalls := imageCalls
	failTextRequests = true
	wTextFail := postGenerate(map[string]any{
		"prompt": "P0-06 生图成功后文本失败账本保留测试", "mode": "standard", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-text", "disableQualityLoop": true,
		"enableMultimodalAssets": true, "authorizeImageGeneration": true,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-img",
	})
	failTextRequests = false
	if wTextFail.Code == http.StatusOK {
		t.Fatalf("P0-06: expected non-200 when text generation fails, got 200")
	}
	if imageCalls != prevImageCalls+1 {
		t.Fatalf("P0-06: expected exactly 1 image call without retry, got delta=%d", imageCalls-prevImageCalls)
	}
	var textFailBody struct {
		ImageLedger []map[string]any `json:"imageLedger"`
	}
	_ = json.Unmarshal(wTextFail.Body.Bytes(), &textFailBody)
	if len(textFailBody.ImageLedger) != 1 {
		t.Fatalf("P0-06: expected preserved imageLedger on text failure, got %s", wTextFail.Body.String())
	}
	if failedRunAssetID, ok := textFailBody.ImageLedger[0]["assetId"].(string); ok && failedRunAssetID != "" {
		wDelTextFail := httptest.NewRecorder()
		routerEng.ServeHTTP(wDelTextFail, httptest.NewRequest(http.MethodDelete, "/api/v1/assets/"+failedRunAssetID, nil))
		if wDelTextFail.Code != http.StatusNoContent {
			t.Fatalf("P0-06: expected provisional ref cleaned up on text failure (204), got %d", wDelTextFail.Code)
		}
	}

	// P1-09: Governance DB query/scan failure (non-ErrNotFound) MUST fail-closed (never auto-authorized as production_asset).
	// Insert a corrupt non-integer pixel_count so assets.Get() succeeds (reads has_alpha only) while GetGovernance() returns a DB scan error.
	if _, err := db.ExecContext(ctx, `INSERT OR REPLACE INTO asset_governance (asset_id, origin_kind, usage_class, license, has_alpha, pixel_count, verified, provenance_json, updated_at) VALUES (?, 'user_upload', 'production_asset', '', 0, 'corrupt_int', 1, '{}', '2026-12-18T00:00:00Z')`, legacyAsset.ID); err != nil {
		t.Fatalf("insert corrupt asset_governance row for fault test: %v", err)
	}
	wGovErr := postGenerate(map[string]any{
		"prompt": "P1-09 治理库读取异常 fail-closed 测试", "mode": "fast", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-text", "disableQualityLoop": true,
		"authorizedAssetIds": []string{legacyAsset.ID},
	})
	_, _ = db.ExecContext(ctx, `DELETE FROM asset_governance WHERE asset_id = ?`, legacyAsset.ID)
	if wGovErr.Code != http.StatusOK {
		t.Fatalf("P1-09 governance db error generate failed (%d): %s", wGovErr.Code, wGovErr.Body.String())
	}
	var govErrResp struct {
		AssetManifest []spec.MotionAssetManifestEntry `json:"assetManifest"`
		RunReport     struct {
			Q7Flags struct {
				DegradedReasons []string `json:"degradedReasons"`
			} `json:"q7Flags"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(wGovErr.Body.Bytes(), &govErrResp)
	if len(govErrResp.AssetManifest) != 0 || !strings.Contains(strings.Join(govErrResp.RunReport.Q7Flags.DegradedReasons, ","), "asset governance lookup failed") {
		t.Fatalf("P1-09: governance DB query error MUST fail-closed (excluded from manifest + degradedReason), got manifest=%+v degraded=%+v", govErrResp.AssetManifest, govErrResp.RunReport.Q7Flags.DegradedReasons)
	}

	// P0-05: Verify asset_refs was rebound to finalized runID and DELETE returns 409 Conflict.
	assetID := respQ7.AssetManifest[0].AssetID
	refs, err := assetSvc.ListRefs(ctx, assetID)
	if err != nil || len(refs) != 1 || refs[0].OwnerID != respQ7.RunID {
		t.Fatalf("P0-05: expected asset_refs owner rebound to finalized runID %q, got %+v err=%v", respQ7.RunID, refs, err)
	}
	wDel := httptest.NewRecorder()
	reqDel := httptest.NewRequest(http.MethodDelete, "/api/v1/assets/"+assetID, nil)
	routerEng.ServeHTTP(wDel, reqDel)
	if wDel.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict when deleting pinned asset %s, got %d (%s)", assetID, wDel.Code, wDel.Body.String())
	}

	// 7. SVG active-content isolation header test on GetAssetContent.
	svgAsset, err := assetSvc.SaveFromBytes(ctx, []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`), "evil.svg", "image/svg+xml", "upload")
	if err != nil {
		t.Fatalf("save svg: %v", err)
	}
	wSVG := httptest.NewRecorder()
	reqSVG := httptest.NewRequest(http.MethodGet, "/api/v1/assets/"+svgAsset.ID+"/content", nil)
	routerEng.ServeHTTP(wSVG, reqSVG)
	if wSVG.Code != http.StatusOK || wSVG.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(wSVG.Header().Get("Content-Security-Policy"), "sandbox") || !strings.Contains(wSVG.Header().Get("Content-Disposition"), "attachment") {
		t.Fatalf("SVG isolation headers missing: status=%d headers=%v", wSVG.Code, wSVG.Header())
	}
}

func TestQ7M2AssetManifestAuditStrictChecks(t *testing.T) {
	manifest := []spec.MotionAssetManifestEntry{
		{
			AssetID:                 "ast_prod_ok",
			URL:                     "/api/v1/assets/ast_prod_ok/content",
			UsageClass:              "production_asset",
			AuthorizedForProduction: true,
			ObjectID:                "obj-hero-asset-1",
		},
		{
			AssetID:                 "ast_ref_only",
			URL:                     "/api/v1/assets/ast_ref_only/content",
			UsageClass:              "reference_only",
			AuthorizedForProduction: false,
		},
	}

	// 1. Valid <img> binding with consistent objectId & URL passes.
	okRep := critic.AuditHTMLAssetManifest(`<html><body><img data-cv-obj="obj-hero-asset-1" data-cv-asset-id="ast_prod_ok" src="/api/v1/assets/ast_prod_ok/content" /></body></html>`, manifest)
	if !okRep.Passed || len(okRep.BoundProductionAssetIDs) != 1 || okRep.EvidenceStage != "static_bound_pending_runtime" {
		t.Fatalf("expected valid binding to pass, got %+v", okRep)
	}

	// 2. P1-1: Plain <div> with data-cv-asset-id MUST NOT count as bound image and MUST violate.
	divRep := critic.AuditHTMLAssetManifest(`<html><body><div data-cv-asset-id="ast_prod_ok">fake</div></body></html>`, manifest)
	if divRep.Passed || len(divRep.BoundProductionAssetIDs) != 0 || divRep.Violations[0].Code != "non_image_asset_binding" {
		t.Fatalf("P1-1: expected non_image_asset_binding violation, got %+v", divRep)
	}

	// 3. P1-2: Mismatched data-cv-asset-id vs src MUST fail.
	mismatchRep := critic.AuditHTMLAssetManifest(`<html><body><img data-cv-asset-id="ast_prod_ok" src="/api/v1/assets/ast_ref_only/content" /></body></html>`, manifest)
	if mismatchRep.Passed {
		t.Fatalf("P1-2: expected asset_id_url_mismatch violation, got %+v", mismatchRep)
	}

	// 4. P1-2: Mismatched data-cv-obj MUST fail.
	objMismatchRep := critic.AuditHTMLAssetManifest(`<html><body><img data-cv-obj="wrong-obj" data-cv-asset-id="ast_prod_ok" src="/api/v1/assets/ast_prod_ok/content" /></body></html>`, manifest)
	if objMismatchRep.Passed || objMismatchRep.Violations[0].Code != "object_id_mismatch" {
		t.Fatalf("P1-2: expected object_id_mismatch violation, got %+v", objMismatchRep)
	}

	// 5. CSS url(/api/v1/assets/...) MUST be explicitly rejected.
	cssRep := critic.AuditHTMLAssetManifest(`<html><head><style>.bg{background-image:url('/api/v1/assets/ast_prod_ok/content');}</style></head><body></body></html>`, manifest)
	if cssRep.Passed || cssRep.Violations[0].Code != "unsupported_css_asset_reference" {
		t.Fatalf("expected unsupported_css_asset_reference violation, got %+v", cssRep)
	}

	// 6. reference_only, unauthorized, external URL all blocked.
	for _, tc := range []struct {
		html string
		code string
	}{
		{`<html><body><img data-cv-asset-id="ast_ref_only" src="/api/v1/assets/ast_ref_only/content" /></body></html>`, "reference_only_production_violation"},
		{`<html><body><img src="/api/v1/assets/ast_forged_999/content" /></body></html>`, "unauthorized_asset_reference"},
		{`<html><body><img src="https://evil.example/a.png" /></body></html>`, "external_image_url_forbidden"},
	} {
		rep := critic.AuditHTMLAssetManifest(tc.html, manifest)
		if rep.Passed || len(rep.Violations) == 0 || rep.Violations[0].Code != tc.code {
			t.Fatalf("expected %s for %s, got %+v", tc.code, tc.html, rep)
		}
	}
}

func TestQ7PreGateP008LegacyBudgetEnvAndP110SharedDeadline(t *testing.T) {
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

	pngBytes := makeValidQ7PNG(t, 64, 64)
	b64PNG := base64.StdEncoding.EncodeToString(pngBytes)

	var imageDelay time.Duration
	var textDelay time.Duration
	imageCalls := 0
	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/images/generations") {
			imageCalls++
			if imageDelay > 0 {
				select {
				case <-time.After(imageDelay):
				case <-r.Context().Done():
					return
				}
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model": "mock-img-v1",
				"data":  []map[string]any{{"b64_json": b64PNG}},
			})
			return
		}
		if textDelay > 0 {
			select {
			case <-time.After(textDelay):
			case <-r.Context().Done():
				return
			}
		}
		w.Header().Set("Content-Type", "text/event-stream")
		content := `<!doctype html><html><body><div id="ok">OK</div><script>const tl=gsap.timeline({paused:true});tl.to('#ok',{x:10,duration:3});CanvloomMotion.registerTimeline(tl,3);</script></body></html>`
		chunk, _ := json.Marshal(map[string]any{
			"id":    "chatcmpl-pregate",
			"model": "mock-text-v1",
			"choices": []map[string]any{
				{"delta": map[string]any{"content": content}, "finish_reason": "stop"},
			},
			"usage": map[string]any{"prompt_tokens": 50, "completion_tokens": 80, "total_tokens": 130},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", chunk)
	}))
	defer mockUpstream.Close()

	provSvc := provider.NewService(db, creds)
	prov, err := provSvc.Create(ctx, provider.ProviderInput{
		Name:    "Mock PreGate Provider",
		BaseURL: mockUpstream.URL,
		APIKey:  "mock-key",
		Channels: []provider.ChannelInput{
			{ProtocolType: openai.ProtocolChat, BaseURLMode: "root", TimeoutMs: 10000},
			{ProtocolType: openai.ProtocolImagesGenerate, BaseURLMode: "root", TimeoutMs: 10000},
		},
	})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}

	routerEng := NewRouter(config.Config{DataDir: dataDir, AssetsDir: dataDir + "/assets"}, db, creds, nil)
	postGenerate := func(payload map[string]any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		return w
	}

	// P0-08: CANVLOOM_MOTION_LEGACY_BUDGET=1 MUST activate legacy budget plan via real Motion HTTP API
	// and explicit maxCalls MUST NOT silently authorize image generation.
	t.Setenv("CANVLOOM_MOTION_LEGACY_BUDGET", "1")
	wLegacy := postGenerate(map[string]any{
		"prompt": "P0-08 旧预算环境变量兼容测试", "mode": "standard", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-text-v1", "disableQualityLoop": true,
		"budget": map[string]any{"maxCalls": 10},
	})
	if wLegacy.Code != http.StatusOK {
		t.Fatalf("P0-08 legacy budget request failed (%d): %s", wLegacy.Code, wLegacy.Body.String())
	}
	var legacyResp struct {
		BudgetPlan struct {
			DynamicEnabled bool `json:"dynamicEnabled"`
			ImageCallsCap  int  `json:"imageCallsCap"`
		} `json:"budgetPlan"`
	}
	_ = json.Unmarshal(wLegacy.Body.Bytes(), &legacyResp)
	if legacyResp.BudgetPlan.DynamicEnabled {
		t.Fatalf("P0-08: expected budgetPlan.dynamicEnabled=false (legacy static plan) when CANVLOOM_MOTION_LEGACY_BUDGET=1, got %s", wLegacy.Body.String())
	}
	if legacyResp.BudgetPlan.ImageCallsCap != 0 || imageCalls != 0 {
		t.Fatalf("P0-08: explicit maxCalls must not silently authorize image calls, got cap=%d calls=%d", legacyResp.BudgetPlan.ImageCallsCap, imageCalls)
	}
	t.Setenv("CANVLOOM_MOTION_LEGACY_BUDGET", "")

	// P1-10: Shared absolute job Deadline across image & text stages.
	// MaxWallTimeSeconds=2; image takes 1.2s; text takes 1.5s -> total 2.7s > 2.0s.
	// Text stage MUST inherit the remaining ~0.8s deadline and fail (NOT get a fresh 2.0s!),
	// while preserving the 1 committed imageLedger entry without retrying.
	imageDelay = 1200 * time.Millisecond
	textDelay = 1500 * time.Millisecond
	startAt := time.Now()
	wDeadline := postGenerate(map[string]any{
		"prompt": "P1-10 统一绝对截止时间回归测试", "mode": "standard", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-text-v1", "disableQualityLoop": true,
		"enableMultimodalAssets": true, "authorizeImageGeneration": true,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-img-v1",
		"budget": map[string]any{"maxWallTimeSeconds": 2},
	})
	elapsed := time.Since(startAt)
	if wDeadline.Code == http.StatusOK {
		t.Fatalf("P1-10: expected text stage to fail under shared 2s absolute deadline after 1.2s image stage, but got HTTP 200 in %v", elapsed)
	}
	if elapsed > 2600*time.Millisecond {
		t.Fatalf("P1-10: expected run to terminate near 2s absolute deadline, took %v", elapsed)
	}
	if imageCalls != 1 {
		t.Fatalf("P1-10: expected exactly 1 image call without retry, got %d", imageCalls)
	}
	var dlBody struct {
		ImageLedger []map[string]any `json:"imageLedger"`
	}
	_ = json.Unmarshal(wDeadline.Body.Bytes(), &dlBody)
	if len(dlBody.ImageLedger) != 1 {
		t.Fatalf("P1-10: expected preserved imageLedger on deadline failure, got %s", wDeadline.Body.String())
	}
}

func TestQ7M3StyleframeProductionAssetsQuotaAndEvidence(t *testing.T) {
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
	sfSum := sha256.Sum256(pngBytes)
	sfExpectedSHA := hex.EncodeToString(sfSum[:])

	// Distinct PNG bytes for Q7-B production asset in dual-switch & P1-14 verification (different dimensions & pixels).
	prodPngBytes := makeValidQ7PNG(t, 96, 96)
	b64ProdPNG := base64.StdEncoding.EncodeToString(prodPngBytes)

	imageCalls := 0
	failImageAPI := false
	embedRefOnlyInHTML := false
	embedRefOnlyInlineCopy := false
	bindOnlyUserAssetID := ""
	lastStyleframeAssetID := ""
	lastImageReqSize := ""
	chatHTTPImagePartsTotal := 0
	var chatHTTPDecodedImageSHAs []string

	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/images/generations") {
			imageCalls++
			var imgReq struct {
				Prompt string `json:"prompt"`
				Size   string `json:"size"`
			}
			_ = json.NewDecoder(r.Body).Decode(&imgReq)
			lastImageReqSize = imgReq.Size
			if failImageAPI {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":{"message":"mock image provider 500"}}`))
				return
			}
			retB64 := b64PNG
			if !strings.Contains(strings.ToLower(imgReq.Prompt), "styleframe") {
				retB64 = b64ProdPNG
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model":         "mock-img-m3-v1",
				"output_format": "png",
				"usage": map[string]any{
					"input_tokens":  32,
					"output_tokens": 256,
					"total_tokens":  288,
				},
				"data": []map[string]any{{"b64_json": retB64}},
			})
			return
		}

		// Parse raw OpenAI Chat Completions JSON payload to verify REAL multimodal image_url parts + decoded SHA-256!
		var rawReq map[string]any
		_ = json.NewDecoder(r.Body).Decode(&rawReq)
		joined := ""
		imgPartsInThisReq := 0
		if msgs, ok := rawReq["messages"].([]any); ok {
			for _, mAny := range msgs {
				m, _ := mAny.(map[string]any)
				switch content := m["content"].(type) {
				case string:
					joined += content + "\n"
				case []any:
					for _, pAny := range content {
						p, _ := pAny.(map[string]any)
						if p["type"] == "text" {
							if txt, ok := p["text"].(string); ok {
								joined += txt + "\n"
							}
						}
						if p["type"] == "image_url" {
							if iu, ok := p["image_url"].(map[string]any); ok {
								if u, ok := iu["url"].(string); ok && strings.HasPrefix(u, "data:image/png;base64,") {
									imgPartsInThisReq++
									rawB64 := strings.TrimPrefix(u, "data:image/png;base64,")
									if dec, decErr := base64.StdEncoding.DecodeString(rawB64); decErr == nil {
										h := sha256.Sum256(dec)
										chatHTTPDecodedImageSHAs = append(chatHTTPDecodedImageSHAs, hex.EncodeToString(h[:]))
									}
								}
							}
						}
					}
				}
			}
		}

		isPlanning := false
		if rf, ok := rawReq["response_format"].(map[string]any); ok {
			if rf["type"] == "json_object" || rf["type"] == "json_schema" {
				isPlanning = true
			}
		}
		if !isPlanning && strings.Contains(joined, "MotionSpec") && !strings.Contains(joined, "HTML") && !strings.Contains(joined, "NATIVE VISUAL STYLEFRAME") {
			isPlanning = true
		}

		var content string
		if isPlanning {
			content = `{"schemaVersion":"1.0","title":"M3 Showcase","intent":{"type":"showcase","objective":"test"},"canvas":{"width":960,"height":540,"fps":24,"duration":4},"seed":7,"artDirection":{"concept":"studio","palette":["#0b1220","#f8fafc"],"typography":"sans","composition":"centered","motionLanguage":"smooth"},"scenes":[{"id":"s01","start":0,"end":4,"purpose":"hero","visual":"studio showcase"}]}`
		} else {
			chatHTTPImagePartsTotal += imgPartsInThisReq
			assetID := ""
			assetURL := ""
			objID := "obj-hero-asset-1"
			if idx := strings.Index(joined, `assetId="ast_`); idx >= 0 {
				rest := joined[idx+len(`assetId="`):]
				if end := strings.Index(rest, `"`); end > 0 {
					assetID = rest[:end]
					assetURL = "/api/v1/assets/" + assetID + "/content"
				}
			}
			if idx := strings.Index(joined, `objectId="`); idx >= 0 {
				rest := joined[idx+len(`objectId="`):]
				if end := strings.Index(rest, `"`); end > 0 {
					objID = rest[:end]
				}
			}
			imgTag := ""
			if embedRefOnlyInlineCopy {
				imgTag = fmt.Sprintf(`<img id="illegal-inline-sf" src="data:image/png;base64,%s" />`, b64PNG)
			} else if embedRefOnlyInHTML && lastStyleframeAssetID != "" {
				imgTag = fmt.Sprintf(`<img id="illegal-sf" data-cv-asset-id="%s" src="/api/v1/assets/%s/content" />`, lastStyleframeAssetID, lastStyleframeAssetID)
			} else if bindOnlyUserAssetID != "" {
				imgTag = fmt.Sprintf(`<img id="user-only-img" data-cv-obj="obj-user-asset-1" data-cv-asset-id="%s" src="/api/v1/assets/%s/content" style="position:absolute;left:100px;top:80px;width:320px;height:180px;" />`, bindOnlyUserAssetID, bindOnlyUserAssetID)
			} else if assetID != "" {
				imgTag = fmt.Sprintf(`<img id="hero-img" data-cv-obj="%s" data-cv-asset-id="%s" src="%s" style="position:absolute;left:100px;top:80px;width:320px;height:180px;" />`, objID, assetID, assetURL)
			}
			content = fmt.Sprintf(`<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;width:100%%;height:100%%;background:#0b1220;overflow:hidden;}</style></head><body><div data-cv-scene="s01">%s<div id="headline" style="position:absolute;left:460px;top:150px;color:#fff;font-size:32px;">M3 Multimodal</div></div><script>const tl=gsap.timeline({paused:true});tl.to('#headline',{x:24,duration:4});CanvloomMotion.registerTimeline(tl,4);</script></body></html>`, imgTag)
		}

		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"id":    "chatcmpl-m3",
			"model": "mock-vision-text-v1",
			"choices": []map[string]any{
				{"delta": map[string]any{"content": content}, "finish_reason": "stop"},
			},
			"usage": map[string]any{"prompt_tokens": 120, "completion_tokens": 220, "total_tokens": 340},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", chunk)
	}))
	defer mockUpstream.Close()

	provSvc := provider.NewService(db, creds)
	prov, err := provSvc.Create(ctx, provider.ProviderInput{
		Name:    "Mock M3 Provider",
		BaseURL: mockUpstream.URL,
		APIKey:  "mock-key",
		Channels: []provider.ChannelInput{
			{ProtocolType: openai.ProtocolChat, BaseURLMode: "root", TimeoutMs: 10000},
			{ProtocolType: openai.ProtocolImagesGenerate, BaseURLMode: "root", TimeoutMs: 10000},
		},
	})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}

	routerEng := NewRouter(config.Config{DataDir: dataDir, AssetsDir: dataDir + "/assets"}, db, creds, nil)
	postGenerate := func(payload map[string]any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		return w
	}

	// 1. Q7-OFF: zero image calls, zero HTTP image_url parts.
	chatHTTPImagePartsTotal = 0
	wOff := postGenerate(map[string]any{
		"prompt": "高端手表产品发布片头", "mode": "standard", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-vision-text-v1", "visionEnabled": true, "disableQualityLoop": true,
	})
	if wOff.Code != http.StatusOK || imageCalls != 0 || chatHTTPImagePartsTotal != 0 {
		t.Fatalf("M3 Q7-OFF failed: code=%d imageCalls=%d httpImgParts=%d", wOff.Code, imageCalls, chatHTTPImagePartsTotal)
	}

	// 2. Q7-A Native Styleframe ONLY (vision-capable text model):
	// MUST request 1792x1024 for 16:9 (P1-13), generate 1 reference_only image, freeze ArtDirection,
	// attach REAL image_url in HTTP payload whose decoded SHA-256 matches styleframe AssetSHA256 (P1-14),
	// pin ref to finalized runID (DELETE -> 409), and report complete Q7-A evidence chain.
	chatHTTPImagePartsTotal = 0
	chatHTTPDecodedImageSHAs = nil
	lastImageReqSize = ""
	wQ7A := postGenerate(map[string]any{
		"prompt": "高端手表产品发布片头", "mode": "standard", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-vision-text-v1", "visionEnabled": true, "disableQualityLoop": true,
		"enableNativeStyleframe": true, "authorizeImageGeneration": true,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-img-m3-v1",
	})
	if wQ7A.Code != http.StatusOK || imageCalls != 1 {
		t.Fatalf("M3 Q7-A failed: code=%d imageCalls=%d body=%s", wQ7A.Code, imageCalls, wQ7A.Body.String())
	}
	if lastImageReqSize != "1792x1024" {
		t.Fatalf("P1-13: expected 16:9 styleframe request size=1792x1024, got %q", lastImageReqSize)
	}
	if chatHTTPImagePartsTotal < 2 || len(chatHTTPDecodedImageSHAs) < 2 {
		t.Fatalf("M4.5-A / P1-14: expected >=2 decoded HTTP image_url parts (Planning + Implementing) with SHA-256=%s, got parts=%d shas=%v", sfExpectedSHA, chatHTTPImagePartsTotal, chatHTTPDecodedImageSHAs)
	}
	for i, gotSHA := range chatHTTPDecodedImageSHAs {
		if gotSHA != sfExpectedSHA {
			t.Fatalf("M4.5-A / P1-14: decoded HTTP image_url[%d] SHA mismatch: got=%s want=%s", i, gotSHA, sfExpectedSHA)
		}
	}
	var respA struct {
		Q7Flags struct {
			ActiveInRun map[string]bool `json:"activeInRun"`
		} `json:"q7Flags"`
		Q7Report struct {
			QuotaArbitrationPolicy string `json:"quotaArbitrationPolicy"`
			StyleframeEvidence     struct {
				Planned              bool   `json:"planned"`
				ImageAPICalled       bool   `json:"imageApiCalled"`
				ImageGenerated       bool   `json:"imageGenerated"`
				GatePassed           bool   `json:"gatePassed"`
				FrozenInArtDirection bool   `json:"frozenInArtDirection"`
				AttachedToTextModel  bool   `json:"attachedToTextModel"`
				AttachedImageCount   int    `json:"attachedImageCount"`
				AttachedProtocol     string `json:"attachedProtocol"`
				AssetID              string `json:"assetId"`
				UsageClass           string `json:"usageClass"`
				ArtDirectionHash     string `json:"artDirectionHash"`
				HumanQualityImproved string `json:"humanQualityImproved"`
			} `json:"styleframeEvidence"`
		} `json:"q7Report"`
		AssetManifest []spec.MotionAssetManifestEntry `json:"assetManifest"`
	}
	_ = json.Unmarshal(wQ7A.Body.Bytes(), &respA)
	sfEv := respA.Q7Report.StyleframeEvidence
	if !sfEv.Planned || !sfEv.ImageAPICalled || !sfEv.ImageGenerated || !sfEv.GatePassed || !sfEv.FrozenInArtDirection || !sfEv.AttachedToTextModel || sfEv.AttachedImageCount != 1 || sfEv.UsageClass != "reference_only" || sfEv.ArtDirectionHash == "" || sfEv.HumanQualityImproved != "not_evaluated" {
		t.Fatalf("M3 Q7-A evidence chain incomplete: %+v", sfEv)
	}
	if !respA.Q7Flags.ActiveInRun["nativeStyleframe"] || respA.Q7Flags.ActiveInRun["multimodalAssets"] {
		t.Fatalf("M3 Q7-A activeInRun mismatch: %+v", respA.Q7Flags.ActiveInRun)
	}
	if len(respA.AssetManifest) != 1 || respA.AssetManifest[0].AuthorizedForProduction || respA.AssetManifest[0].UsageClass != "reference_only" {
		t.Fatalf("M3 Q7-A styleframe must be reference_only (authorizedForProduction=false), got %+v", respA.AssetManifest)
	}
	lastStyleframeAssetID = sfEv.AssetID
	wDelSF := httptest.NewRecorder()
	routerEng.ServeHTTP(wDelSF, httptest.NewRequest(http.MethodDelete, "/api/v1/assets/"+sfEv.AssetID, nil))
	if wDelSF.Code != http.StatusConflict {
		t.Fatalf("M3 Q7-A: pinned reference_only styleframe must be protected (409), got %d", wDelSF.Code)
	}

	// 3. Non-vision text model (visionEnabled=false) with Q7-A enabled:
	// MUST skip image spend, attach 0 HTTP images, and record honest degradation.
	chatHTTPImagePartsTotal = 0
	wNoVis := postGenerate(map[string]any{
		"prompt": "高端手表产品发布片头", "mode": "standard", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-text-only", "visionEnabled": false, "disableQualityLoop": true,
		"enableNativeStyleframe": true, "authorizeImageGeneration": true,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-img-m3-v1",
	})
	if wNoVis.Code != http.StatusOK || imageCalls != 1 || chatHTTPImagePartsTotal != 0 {
		t.Fatalf("M3 non-vision Q7-A must skip image call & attach 0 images: code=%d imageCalls=%d httpImgParts=%d", wNoVis.Code, imageCalls, chatHTTPImagePartsTotal)
	}

	// 4. Q7-B Procedural-first AssetPlanner: pure bar chart/formula task skips unnecessary image generation.
	wChart := postGenerate(map[string]any{
		"prompt": "绘制一个柱状图展示季度增长公式与数据图表", "mode": "standard", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-vision-text-v1", "visionEnabled": true, "disableQualityLoop": true,
		"enableMultimodalAssets": true, "authorizeImageGeneration": true,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-img-m3-v1",
	})
	if wChart.Code != http.StatusOK || imageCalls != 1 {
		t.Fatalf("M3 Q7-B procedural chart task should skip unnecessary image call: code=%d imageCalls=%d", wChart.Code, imageCalls)
	}

	// 5. Dual-switch Q7-A + Q7-B Quota Competition in Standard mode (ImageCallsCap=1):
	// MUST NOT double-dip! Total image calls increases by ONLY 1 (prioritized for Q7-B production asset).
	chatHTTPImagePartsTotal = 0
	wDualStd := postGenerate(map[string]any{
		"prompt": "高端耳机产品写实发布片头", "mode": "standard", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-vision-text-v1", "visionEnabled": true, "disableQualityLoop": true,
		"enableNativeStyleframe": true, "enableMultimodalAssets": true, "authorizeImageGeneration": true,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-img-m3-v1",
	})
	if wDualStd.Code != http.StatusOK || imageCalls != 2 || chatHTTPImagePartsTotal < 2 {
		t.Fatalf("M3/M4.5-B dual-switch standard (cap=1) must spend exactly 1 image call (production priority) and attach production_asset to Planning+Implementing: code=%d imageCalls=%d httpImgParts=%d", wDualStd.Code, imageCalls, chatHTTPImagePartsTotal)
	}

	// 6. Dual-switch Q7-A + Q7-B in Pro mode (ImageCallsCap=2):
	// Spends 2 shared image calls -> BOTH Q7-A (attached in HTTP payload) AND Q7-B (bound in HTML) succeed!
	chatHTTPImagePartsTotal = 0
	wDualPro := postGenerate(map[string]any{
		"prompt": "高端相机产品写实发布片头", "mode": "pro", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-vision-text-v1", "visionEnabled": true, "disableQualityLoop": true,
		"enableNativeStyleframe": true, "enableMultimodalAssets": true, "authorizeImageGeneration": true,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-img-m3-v1",
	})
	if wDualPro.Code != http.StatusOK || imageCalls != 4 || chatHTTPImagePartsTotal < 2 {
		t.Fatalf("M3 dual-switch pro (cap=2) must run both Q7-A & Q7-B (Planning + Implementing styleframe attached): code=%d imageCalls=%d httpImgParts=%d body=%s", wDualPro.Code, imageCalls, chatHTTPImagePartsTotal, wDualPro.Body.String())
	}
	var respDualPro struct {
		ImageLedger []map[string]any `json:"imageLedger"`
		Q7Report    struct {
			QuotaArbitrationPolicy string `json:"quotaArbitrationPolicy"`
			StyleframeEvidence     struct {
				AttachedToTextModel bool `json:"attachedToTextModel"`
			} `json:"styleframeEvidence"`
			ProductionAssetEvidence struct {
				BoundInHTML          bool   `json:"boundInHtml"`
				PersistedAndPinned   bool   `json:"persistedAndPinned"`
				HumanQualityImproved string `json:"humanQualityImproved"`
			} `json:"productionAssetEvidence"`
		} `json:"q7Report"`
	}
	_ = json.Unmarshal(wDualPro.Body.Bytes(), &respDualPro)
	if len(respDualPro.ImageLedger) != 2 || respDualPro.Q7Report.QuotaArbitrationPolicy != "dual_quota_both_styleframe_and_asset" || !respDualPro.Q7Report.StyleframeEvidence.AttachedToTextModel || !respDualPro.Q7Report.ProductionAssetEvidence.BoundInHTML || respDualPro.Q7Report.ProductionAssetEvidence.HumanQualityImproved != "not_evaluated" {
		t.Fatalf("M3 dual-switch pro evidence mismatch: %+v", respDualPro)
	}

	// 7. reference_only production render interception: if LLM attempts to embed styleframe in <img>, MUST reject HTTP 422.
	embedRefOnlyInHTML = true
	wRefBlock := postGenerate(map[string]any{
		"prompt": "非法嵌入样稿测试", "mode": "fast", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-vision-text-v1", "disableQualityLoop": true,
		"authorizedAssetIds": []string{lastStyleframeAssetID},
	})
	embedRefOnlyInHTML = false
	if wRefBlock.Code == http.StatusOK || !strings.Contains(wRefBlock.Body.String(), "reference_only_production_violation") {
		t.Fatalf("M3: embedding reference_only styleframe in <img> must be rejected with reference_only_production_violation, got %d (%s)", wRefBlock.Code, wRefBlock.Body.String())
	}

	// 8. Image generation API failure gracefully degrades to Static Compatibility text path & records failed ledger without retry.
	prevCalls := imageCalls
	failImageAPI = true
	wImgFail := postGenerate(map[string]any{
		"prompt": "产品写实视觉失败降级测试", "mode": "standard", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-vision-text-v1", "visionEnabled": true, "disableQualityLoop": true,
		"enableNativeStyleframe": true, "authorizeImageGeneration": true,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-img-m3-v1",
	})
	failImageAPI = false
	if wImgFail.Code != http.StatusOK || imageCalls != prevCalls+1 {
		t.Fatalf("M3 image failure must gracefully degrade (200) without retry: code=%d deltaCalls=%d", wImgFail.Code, imageCalls-prevCalls)
	}

	// 9. P1-15 reverse test: pre-existing user asset A IS bound in HTML while newly generated Q7-B asset B is NOT bound.
	// Q7-B productionAssetEvidence.boundInHtml MUST be false, boundUserAssetIds=[A], unusedGeneratedAssetIds=[B].
	assetSvcM3 := asset.NewService(db, dataDir+"/assets")
	userAssetA, err := assetSvcM3.SaveFromBytes(ctx, makeValidQ7PNG(t, 80, 80), "userA.png", "image/png", "upload")
	if err != nil {
		t.Fatalf("save user asset A: %v", err)
	}
	bindOnlyUserAssetID = userAssetA.ID
	wAttrRev := postGenerate(map[string]any{
		"prompt": "高端手机产品发布片头", "mode": "standard", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-vision-text-v1", "visionEnabled": true, "disableQualityLoop": true,
		"enableMultimodalAssets": true, "authorizeImageGeneration": true,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-img-m3-v1",
		"authorizedAssetIds": []string{userAssetA.ID},
	})
	bindOnlyUserAssetID = ""
	if wAttrRev.Code != http.StatusOK {
		t.Fatalf("P1-15 reverse test failed (%d): %s", wAttrRev.Code, wAttrRev.Body.String())
	}
	var attrResp struct {
		Q7Report struct {
			ProductionAssetEvidence struct {
				BoundInHTML             bool     `json:"boundInHtml"`
				BoundUserAssetIDs       []string `json:"boundUserAssetIds"`
				UnusedGeneratedAssetIDs []string `json:"unusedGeneratedAssetIds"`
			} `json:"productionAssetEvidence"`
		} `json:"q7Report"`
	}
	_ = json.Unmarshal(wAttrRev.Body.Bytes(), &attrResp)
	pe := attrResp.Q7Report.ProductionAssetEvidence
	if pe.BoundInHTML || len(pe.BoundUserAssetIDs) != 1 || pe.BoundUserAssetIDs[0] != userAssetA.ID || len(pe.UnusedGeneratedAssetIDs) != 1 {
		t.Fatalf("P1-15: user asset A bound must NOT credit unbound generated asset B: got %+v", pe)
	}

	// 10. P1-16: Direct inline base64 copy of known reference_only styleframe bytes MUST be intercepted by SHA-256.
	embedRefOnlyInlineCopy = true
	wInlineRef := postGenerate(map[string]any{
		"prompt": "非法内联样稿复制测试", "mode": "fast", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-vision-text-v1", "disableQualityLoop": true,
		"authorizedAssetIds": []string{lastStyleframeAssetID},
	})
	embedRefOnlyInlineCopy = false
	if wInlineRef.Code == http.StatusOK || !strings.Contains(wInlineRef.Body.String(), "reference_only_inline_copy_violation") {
		t.Fatalf("P1-16: inline base64 copy of reference_only styleframe must be rejected with reference_only_inline_copy_violation, got %d (%s)", wInlineRef.Code, wInlineRef.Body.String())
	}
}

func makeValidQ7JPEG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: 210, G: uint8((x * 3) % 255), B: 90, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
	return buf.Bytes()
}

func TestQ7M4ReplaceAssetAndSetImageFrameZeroLLM(t *testing.T) {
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

	pngA := makeValidQ7PNG(t, 128, 72)
	b64A := base64.StdEncoding.EncodeToString(pngA)
	jpegB := makeValidQ7JPEG(t, 160, 90)
	pngC := makeValidQ7PNG(t, 100, 100)

	textCalls := 0
	imageCalls := 0
	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/images/generations") {
			imageCalls++
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model": "mock-img-m4",
				"data":  []map[string]any{{"b64_json": b64A}},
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
		isPlanning := textCalls == 1
		if rf, ok := rawReq["response_format"].(map[string]any); ok && (rf["type"] == "json_object" || rf["type"] == "json_schema") {
			isPlanning = true
		}
		var content string
		if isPlanning {
			content = `{"schemaVersion":"2.0","title":"M4 Image Layer","intent":{"type":"showcase","objective":"test"},"narrative":{"contentCategory":"product_showcase","narrativeMode":"progressive_explanation","coreThesis":"Watch launch showcase","viewerTakeaway":"Clean design","externalFactChecked":false},"canvas":{"width":960,"height":540,"fps":24,"duration":4},"seed":11,"artDirection":{"concept":"studio","palette":["#0f172a","#ffffff"],"typography":"sans","composition":"split","motionLanguage":"smooth"},"scenes":[{"id":"s01","start":0,"end":4,"purpose":"hero","visual":"product hero","objects":[{"id":"obj-hero-asset-1","label":"Hero Product","role":"hero_subject","renderKind":"image_layer","lifecycle":[0,4],"editableProps":["position","scale","visibility","zIndex","replace_asset","set_image_frame"]},{"id":"obj-headline","label":"Headline","role":"headline","renderKind":"html","lifecycle":[0,4],"copyText":"Original Headline","editableProps":["text","position","color"]}]}]}`
		} else {
			assetID := ""
			if idx := strings.Index(joined, `assetId="ast_`); idx >= 0 {
				rest := joined[idx+len(`assetId="`):]
				if end := strings.Index(rest, `"`); end > 0 {
					assetID = rest[:end]
				}
			}
			content = fmt.Sprintf(`<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;width:100%%;height:100%%;background:#0f172a;overflow:hidden;}</style></head><body><div data-cv-scene="s01"><img id="hero-img" data-cv-obj="obj-hero-asset-1" data-cv-asset-id="%s" src="/api/v1/assets/%s/content" style="position:absolute;left:80px;top:90px;width:360px;height:240px;" /><div id="headline" data-cv-obj="obj-headline" style="position:absolute;left:500px;top:160px;color:#fff;font-size:32px;">Original Headline</div></div><script>const tl=gsap.timeline({paused:true});tl.fromTo('#hero-img',{x:-30},{x:30,duration:4});CanvloomMotion.registerTimeline(tl,4);</script></body></html>`, assetID, assetID)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"id":    "chatcmpl-m4",
			"model": "mock-text-m4",
			"choices": []map[string]any{
				{"delta": map[string]any{"content": content}, "finish_reason": "stop"},
			},
			"usage": map[string]any{"prompt_tokens": 100, "completion_tokens": 200, "total_tokens": 300},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", chunk)
	}))
	defer mockUpstream.Close()

	provSvc := provider.NewService(db, creds)
	prov, err := provSvc.Create(ctx, provider.ProviderInput{
		Name:    "Mock M4 Provider",
		BaseURL: mockUpstream.URL,
		APIKey:  "mock-key",
		Channels: []provider.ChannelInput{
			{ProtocolType: openai.ProtocolChat, BaseURLMode: "root", TimeoutMs: 10000},
			{ProtocolType: openai.ProtocolImagesGenerate, BaseURLMode: "root", TimeoutMs: 10000},
		},
	})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}

	routerEng := NewRouter(config.Config{DataDir: dataDir, AssetsDir: dataDir + "/assets"}, db, creds, nil)
	postJSON := func(path string, payload map[string]any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		return w
	}

	// Generate base Q6+Q7 run (rev-000) with image_layer obj-hero-asset-1 bound to generated asset A.
	wGen := postJSON("/api/v1/motion/generate", map[string]any{
		"prompt": "高端手表产品发布片头", "mode": "standard", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-text-m4", "disableQualityLoop": true,
		"enableMotionSpecV2": true, "enableLocalPatchEdit": true,
		"enableMultimodalAssets": true, "authorizeImageGeneration": true,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-img-m4",
	})
	if wGen.Code != http.StatusOK {
		t.Fatalf("M4 base generate failed (%d): %s", wGen.Code, wGen.Body.String())
	}
	var genResp struct {
		RunID               string                          `json:"runId"`
		RevisionID          string                          `json:"revisionId"`
		HTMLSHA256          string                          `json:"htmlSha256"`
		SpecSHA256          string                          `json:"specSha256"`
		AssetManifest       []spec.MotionAssetManifestEntry `json:"assetManifest"`
		ObjectBindingReport *critic.ObjectBindingReport     `json:"objectBindingReport"`
	}
	_ = json.Unmarshal(wGen.Body.Bytes(), &genResp)
	if genResp.RunID == "" || len(genResp.AssetManifest) != 1 || genResp.ObjectBindingReport == nil || genResp.ObjectBindingReport.EditableObjectCount < 2 {
		t.Fatalf("M4 expected runId + 1 manifest + >=2 editable bindings, got bindings=%+v body=%s", genResp.ObjectBindingReport, wGen.Body.String())
	}
	assetAID := genResp.AssetManifest[0].AssetID

	// Prepare local assets: valid JPEG B, valid PNG C, and forbidden reference_only asset RefOnly.
	assetSvc := asset.NewService(db, dataDir+"/assets")
	assetB, err := assetSvc.SaveFromBytes(ctx, jpegB, "replacement-b.jpg", "image/jpeg", "upload")
	if err != nil {
		t.Fatalf("save asset B: %v", err)
	}
	assetC, err := assetSvc.SaveFromBytes(ctx, pngC, "replacement-c.png", "image/png", "upload")
	if err != nil {
		t.Fatalf("save asset C: %v", err)
	}
	refOnlyAsset, err := assetSvc.SaveFromBytes(ctx, makeValidQ7PNG(t, 64, 64), "ref-only.png", "image/png", "upload")
	if err != nil {
		t.Fatalf("save refOnly: %v", err)
	}
	_ = assetSvc.SetGovernance(ctx, asset.AssetGovernance{
		AssetID: refOnlyAsset.ID, OriginKind: asset.OriginAIGenerated, UsageClass: asset.UsageReferenceOnly, Verified: true,
	})

	// Record model call counts BEFORE all M4 edits — MUST remain strictly ZERO extra calls!
	textCallsBeforeM4 := textCalls
	imageCallsBeforeM4 := imageCalls

	// 1. Forbidden reference_only replace_asset -> HTTP 403, zero mutation.
	wRefRej := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/patch", map[string]any{
		"baseRevisionId": genResp.RevisionID, "baseHtmlSha256": genResp.HTMLSHA256, "baseSpecSha256": genResp.SpecSHA256,
		"ops": []map[string]any{{"op": "replace_asset", "objectId": "obj-hero-asset-1", "assetId": refOnlyAsset.ID}},
	})
	if wRefRej.Code != http.StatusForbidden || !strings.Contains(wRefRej.Body.String(), "asset_not_authorized_for_production") {
		t.Fatalf("M4: reference_only replace_asset must return 403 asset_not_authorized_for_production, got %d (%s)", wRefRej.Code, wRefRej.Body.String())
	}

	// 2. Non-existent Asset ID -> HTTP 404.
	wMissing := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/patch", map[string]any{
		"baseRevisionId": genResp.RevisionID, "baseHtmlSha256": genResp.HTMLSHA256, "baseSpecSha256": genResp.SpecSHA256,
		"ops": []map[string]any{{"op": "replace_asset", "objectId": "obj-hero-asset-1", "assetId": "ast_does_not_exist"}},
	})
	if wMissing.Code != http.StatusNotFound {
		t.Fatalf("M4: missing assetId must return 404, got %d", wMissing.Code)
	}

	// 3. Transactional asset_refs commit failure -> HTTP 500 fail-closed, preserves rev-000!
	if _, err := db.ExecContext(ctx, `CREATE TRIGGER test_m4_fail_ref_insert BEFORE INSERT ON asset_refs BEGIN SELECT RAISE(ABORT, 'injected_ref_insert_fail'); END;`); err != nil {
		t.Fatalf("create trigger: %v", err)
	}
	wRefFail := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/patch", map[string]any{
		"baseRevisionId": genResp.RevisionID, "baseHtmlSha256": genResp.HTMLSHA256, "baseSpecSha256": genResp.SpecSHA256,
		"ops": []map[string]any{{"op": "replace_asset", "objectId": "obj-hero-asset-1", "assetId": assetC.ID}},
	})
	_, _ = db.ExecContext(ctx, `DROP TRIGGER IF EXISTS test_m4_fail_ref_insert;`)
	if wRefFail.Code != http.StatusInternalServerError {
		t.Fatalf("M4: asset_refs commit failure must return 500 fail-closed, got %d (%s)", wRefFail.Code, wRefFail.Body.String())
	}

	// 4. Valid JPEG replace_asset (different aspect ratio, fit=cover) -> HTTP 200, rev-001, non-target headline preserved!
	wRep := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/patch", map[string]any{
		"baseRevisionId": genResp.RevisionID, "baseHtmlSha256": genResp.HTMLSHA256, "baseSpecSha256": genResp.SpecSHA256,
		"ops": []map[string]any{{"op": "replace_asset", "objectId": "obj-hero-asset-1", "assetId": assetB.ID, "fit": "cover"}},
	})
	if wRep.Code != http.StatusOK {
		t.Fatalf("M4 valid replace_asset failed (%d): %s", wRep.Code, wRep.Body.String())
	}
	var repResp struct {
		RevisionID           string                          `json:"revisionId"`
		HTML                 string                          `json:"html"`
		HTMLSHA256           string                          `json:"htmlSha256"`
		SpecSHA256           string                          `json:"specSha256"`
		NonTargetCheckPassed bool                            `json:"nonTargetCheckPassed"`
		LLMCallsUsed         int                             `json:"llmCallsUsed"`
		ImageCallsUsed       int                             `json:"imageCallsUsed"`
		AssetManifest        []spec.MotionAssetManifestEntry `json:"assetManifest"`
	}
	_ = json.Unmarshal(wRep.Body.Bytes(), &repResp)
	if repResp.RevisionID != "rev-001" || !repResp.NonTargetCheckPassed || repResp.LLMCallsUsed != 0 || repResp.ImageCallsUsed != 0 {
		t.Fatalf("M4 replace_asset response mismatch: %+v", repResp)
	}
	if !strings.Contains(repResp.HTML, assetB.ID) || !strings.Contains(repResp.HTML, "Original Headline") {
		t.Fatalf("M4 replace_asset must bind assetB and preserve unrelated headline")
	}
	if len(repResp.AssetManifest) != 1 || repResp.AssetManifest[0].AssetID != assetB.ID {
		t.Fatalf("M4 rev-001 AssetManifest must point to assetB, got %+v", repResp.AssetManifest)
	}

	// Promote rev-001 via accept_unverified so subsequent patch & undo operate on rev-001.
	wVer := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/patch/verify", map[string]any{
		"revisionId": repResp.RevisionID, "htmlSha256": repResp.HTMLSHA256, "specSha256": repResp.SpecSHA256,
		"action": "accept_unverified",
	})
	if wVer.Code != http.StatusOK {
		t.Fatalf("M4 verify accept_unverified failed (%d): %s", wVer.Code, wVer.Body.String())
	}

	// 5. Stale revision conflict (using rev-000 after rev-001 is selected) -> HTTP 409 Conflict.
	wStale := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/patch", map[string]any{
		"baseRevisionId": genResp.RevisionID, "baseHtmlSha256": genResp.HTMLSHA256, "baseSpecSha256": genResp.SpecSHA256,
		"ops": []map[string]any{{"op": "set_image_frame", "objectId": "obj-hero-asset-1", "fit": "contain"}},
	})
	if wStale.Code != http.StatusConflict {
		t.Fatalf("M4: stale revision must return 409 Conflict, got %d", wStale.Code)
	}

	// 6. set_image_frame declarative framing & crop on rev-001 -> HTTP 200, rev-002!
	wFrame := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/patch", map[string]any{
		"baseRevisionId": repResp.RevisionID, "baseHtmlSha256": repResp.HTMLSHA256, "baseSpecSha256": repResp.SpecSHA256,
		"ops": []map[string]any{{
			"op": "set_image_frame", "objectId": "obj-hero-asset-1",
			"fit": "cover", "zoom": 1.25, "posX": 30, "posY": 65, "cropInset": []float64{5, 10, 5, 10},
		}},
	})
	if wFrame.Code != http.StatusOK {
		t.Fatalf("M4 set_image_frame failed (%d): %s", wFrame.Code, wFrame.Body.String())
	}
	var frameResp struct {
		RevisionID string `json:"revisionId"`
		HTML       string `json:"html"`
	}
	_ = json.Unmarshal(wFrame.Body.Bytes(), &frameResp)
	if frameResp.RevisionID != "rev-002" || !strings.Contains(frameResp.HTML, "object-position: 30.0% 65.0%") || !strings.Contains(frameResp.HTML, "clip-path: inset(5.0% 10.0% 5.0% 10.0%)") {
		t.Fatalf("M4 set_image_frame CSS overrides missing: rev=%s", frameResp.RevisionID)
	}

	// Reject set_image_frame on non-image object (obj-headline) -> HTTP 422.
	wBadTarget := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/patch", map[string]any{
		"baseRevisionId": repResp.RevisionID, "baseHtmlSha256": repResp.HTMLSHA256, "baseSpecSha256": repResp.SpecSHA256,
		"ops": []map[string]any{{"op": "set_image_frame", "objectId": "obj-headline", "fit": "cover"}},
	})
	if wBadTarget.Code != http.StatusUnprocessableEntity {
		t.Fatalf("M4: set_image_frame on non-image object must return 422, got %d", wBadTarget.Code)
	}

	// 7. BOTH old asset A and new asset B MUST be delete-protected (409 Conflict) while run history references them!
	for _, aid := range []string{assetAID, assetB.ID} {
		wDel := httptest.NewRecorder()
		routerEng.ServeHTTP(wDel, httptest.NewRequest(http.MethodDelete, "/api/v1/assets/"+aid, nil))
		if wDel.Code != http.StatusConflict {
			t.Fatalf("M4: asset %s referenced by run history must return 409 Conflict on DELETE, got %d", aid, wDel.Code)
		}
	}

	// 8. Rollback (Undo) from rev-001 -> MUST restore rev-000 HTML, Spec, AND rev-000 AssetManifest (asset A)!
	wUndo := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/rollback", map[string]any{"action": "undo"})
	if wUndo.Code != http.StatusOK {
		t.Fatalf("M4 rollback undo failed (%d): %s", wUndo.Code, wUndo.Body.String())
	}
	var undoResp struct {
		RevisionID    string                          `json:"revisionId"`
		HTML          string                          `json:"html"`
		AssetManifest []spec.MotionAssetManifestEntry `json:"assetManifest"`
	}
	_ = json.Unmarshal(wUndo.Body.Bytes(), &undoResp)
	if undoResp.RevisionID != "rev-000" || len(undoResp.AssetManifest) != 1 || undoResp.AssetManifest[0].AssetID != assetAID || !strings.Contains(undoResp.HTML, assetAID) {
		t.Fatalf("M4 rollback undo must restore rev-000 with assetA manifest, got %+v", undoResp)
	}

	// 9. Strict zero-LLM & zero-image-call assertion across ALL M4 operations!
	if textCalls != textCallsBeforeM4 || imageCalls != imageCallsBeforeM4 {
		t.Fatalf("M4 edit operations MUST invoke 0 LLM calls and 0 image calls: textDelta=%d imageDelta=%d",
			textCalls-textCallsBeforeM4, imageCalls-imageCallsBeforeM4)
	}
}

func TestQ7M4P117MultiAssetBatchRefAtomicRollbackAndP009RestoredManifest(t *testing.T) {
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

	assetSvc := asset.NewService(db, dataDir+"/assets")
	assetA1, err := assetSvc.SaveFromBytes(ctx, makeValidQ7PNG(t, 120, 80), "orig-a1.png", "image/png", "upload")
	if err != nil {
		t.Fatalf("save A1: %v", err)
	}
	assetA2, err := assetSvc.SaveFromBytes(ctx, makeValidQ7PNG(t, 120, 80), "orig-a2.png", "image/png", "upload")
	if err != nil {
		t.Fatalf("save A2: %v", err)
	}
	assetB, err := assetSvc.SaveFromBytes(ctx, makeValidQ7JPEG(t, 160, 90), "new-b.jpg", "image/jpeg", "upload")
	if err != nil {
		t.Fatalf("save B: %v", err)
	}
	assetC, err := assetSvc.SaveFromBytes(ctx, makeValidQ7PNG(t, 100, 100), "new-c.png", "image/png", "upload")
	if err != nil {
		t.Fatalf("save C: %v", err)
	}

	textCalls := 0
	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		textCalls++
		var content string
		if textCalls == 1 {
			content = `{"schemaVersion":"2.0","title":"Dual Image Batch","intent":{"type":"showcase","objective":"test"},"narrative":{"contentCategory":"product_showcase","narrativeMode":"progressive_explanation","coreThesis":"Dual","viewerTakeaway":"Dual","externalFactChecked":false},"canvas":{"width":960,"height":540,"fps":24,"duration":4},"seed":5,"artDirection":{"concept":"studio","palette":["#0f172a","#ffffff"],"typography":"sans","composition":"split","motionLanguage":"smooth"},"scenes":[{"id":"s01","start":0,"end":4,"purpose":"hero","visual":"dual","objects":[{"id":"obj-user-asset-1","label":"Img 1","role":"hero_subject","renderKind":"image_layer","lifecycle":[0,4],"editableProps":["replace_asset","set_image_frame"]},{"id":"obj-user-asset-2","label":"Img 2","role":"decoration","renderKind":"image_layer","lifecycle":[0,4],"editableProps":["replace_asset","set_image_frame"]}]}]}`
		} else {
			content = fmt.Sprintf(`<!doctype html><html><head><meta charset="utf-8"></head><body><div data-cv-scene="s01"><img id="img1" data-cv-obj="obj-user-asset-1" data-cv-asset-id="%s" src="/api/v1/assets/%s/content" style="width:200px;height:120px;" /><img id="img2" data-cv-obj="obj-user-asset-2" data-cv-asset-id="%s" src="/api/v1/assets/%s/content" style="width:200px;height:120px;" /></div><script>const tl=gsap.timeline({paused:true});tl.to('#img1',{x:20,duration:4});CanvloomMotion.registerTimeline(tl,4);</script></body></html>`, assetA1.ID, assetA1.ID, assetA2.ID, assetA2.ID)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"id":    "chatcmpl-p117",
			"model": "mock-text-p117",
			"choices": []map[string]any{
				{"delta": map[string]any{"content": content}, "finish_reason": "stop"},
			},
			"usage": map[string]any{"prompt_tokens": 80, "completion_tokens": 120, "total_tokens": 200},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", chunk)
	}))
	defer mockUpstream.Close()

	provSvc := provider.NewService(db, creds)
	prov, err := provSvc.Create(ctx, provider.ProviderInput{
		Name: "Mock P117", BaseURL: mockUpstream.URL, APIKey: "mock-key",
		Channels: []provider.ChannelInput{{ProtocolType: openai.ProtocolChat, BaseURLMode: "root", TimeoutMs: 10000}},
	})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}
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
		"prompt": "双图批次替换测试", "mode": "standard", "durationSec": 4, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "mock-text-p117", "disableQualityLoop": true,
		"enableMotionSpecV2": true, "enableLocalPatchEdit": true,
		"authorizedAssetIds": []string{assetA1.ID, assetA2.ID},
	})
	if wGen.Code != http.StatusOK {
		t.Fatalf("P1-17 base generate failed (%d): %s", wGen.Code, wGen.Body.String())
	}
	var genResp struct {
		RunID      string `json:"runId"`
		RevisionID string `json:"revisionId"`
		HTMLSHA256 string `json:"htmlSha256"`
		SpecSHA256 string `json:"specSha256"`
	}
	_ = json.Unmarshal(wGen.Body.Bytes(), &genResp)

	// P1-17 Fault Injection: fail ONLY on the 2nd asset_refs insert (assetC) inside the batch!
	trigSQL := fmt.Sprintf(`CREATE TRIGGER test_p117_fail_second BEFORE INSERT ON asset_refs WHEN NEW.asset_id = '%s' BEGIN SELECT RAISE(ABORT, 'fail_second_batch_ref'); END;`, assetC.ID)
	if _, err := db.ExecContext(ctx, trigSQL); err != nil {
		t.Fatalf("create trigger: %v", err)
	}
	wBatchFail := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/patch", map[string]any{
		"baseRevisionId": genResp.RevisionID, "baseHtmlSha256": genResp.HTMLSHA256, "baseSpecSha256": genResp.SpecSHA256,
		"ops": []map[string]any{
			{"op": "replace_asset", "objectId": "obj-user-asset-1", "assetId": assetB.ID},
			{"op": "replace_asset", "objectId": "obj-user-asset-2", "assetId": assetC.ID},
		},
	})
	_, _ = db.ExecContext(ctx, `DROP TRIGGER IF EXISTS test_p117_fail_second;`)
	if wBatchFail.Code != http.StatusInternalServerError {
		t.Fatalf("P1-17: expected 500 on 2nd ref failure in batch, got %d (%s)", wBatchFail.Code, wBatchFail.Body.String())
	}

	// Assert ZERO residual asset_refs for BOTH assetB (1st in failed batch!) and assetC (2nd)!
	for _, aid := range []string{assetB.ID, assetC.ID} {
		refs, err := assetSvc.ListRefs(ctx, aid)
		if err != nil || len(refs) != 0 {
			t.Fatalf("P1-17: failed batch MUST leave 0 residual refs for %s, got %+v err=%v", aid, refs, err)
		}
	}
	// Assert historical assets A1 & A2 remain 409-protected!
	for _, aid := range []string{assetA1.ID, assetA2.ID} {
		wDel := httptest.NewRecorder()
		routerEng.ServeHTTP(wDel, httptest.NewRequest(http.MethodDelete, "/api/v1/assets/"+aid, nil))
		if wDel.Code != http.StatusConflict {
			t.Fatalf("P1-17: historical asset %s must remain 409 protected, got %d", aid, wDel.Code)
		}
	}

	// Now apply valid replace_asset (assetB), then test P0-09 Reject returns authoritative restored assetManifest (A1 & A2)!
	wPatchOK := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/patch", map[string]any{
		"baseRevisionId": genResp.RevisionID, "baseHtmlSha256": genResp.HTMLSHA256, "baseSpecSha256": genResp.SpecSHA256,
		"ops": []map[string]any{{"op": "replace_asset", "objectId": "obj-user-asset-1", "assetId": assetB.ID}},
	})
	if wPatchOK.Code != http.StatusOK {
		t.Fatalf("P0-09 patch failed (%d): %s", wPatchOK.Code, wPatchOK.Body.String())
	}
	var pOK struct {
		RevisionID string `json:"revisionId"`
		HTMLSHA256 string `json:"htmlSha256"`
		SpecSHA256 string `json:"specSha256"`
	}
	_ = json.Unmarshal(wPatchOK.Body.Bytes(), &pOK)

	wReject := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/patch/verify", map[string]any{
		"revisionId": pOK.RevisionID, "htmlSha256": pOK.HTMLSHA256, "specSha256": pOK.SpecSHA256,
		"action": "reject",
	})
	if wReject.Code != http.StatusOK {
		t.Fatalf("P0-09 reject failed (%d): %s", wReject.Code, wReject.Body.String())
	}
	var rejResp struct {
		RevisionID    string                          `json:"revisionId"`
		RolledBack    bool                            `json:"rolledBack"`
		AssetManifest []spec.MotionAssetManifestEntry `json:"assetManifest"`
	}
	_ = json.Unmarshal(wReject.Body.Bytes(), &rejResp)
	if !rejResp.RolledBack || rejResp.RevisionID != "rev-000" || len(rejResp.AssetManifest) != 2 || rejResp.AssetManifest[0].AssetID != assetA1.ID {
		t.Fatalf("P0-09: reject response must include authoritative restored assetManifest for rev-000, got %+v", rejResp)
	}
}

func TestQ7ImageSizeOverrideAndGeminiInlineDataAttachment(t *testing.T) {
	t.Setenv("CANVLOOM_MOTION_Q7_NATIVE_STYLEFRAME", "true")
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

	sfPNG := makeValidQ7PNG(t, 192, 128)
	sfB64 := base64.StdEncoding.EncodeToString(sfPNG)
	sfSum := sha256.Sum256(sfPNG)
	sfSHA := hex.EncodeToString(sfSum[:])

	var observedImgSize string
	var observedInlineSHA string
	var observedInlineMime string
	geminiCalls := 0
	imageCalls := 0

	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/images/generations") {
			imageCalls++
			var reqBody map[string]any
			_ = json.NewDecoder(r.Body).Decode(&reqBody)
			if s, ok := reqBody["size"].(string); ok {
				observedImgSize = s
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model": "mock-gpt-image-2",
				"data":  []map[string]any{{"b64_json": sfB64}},
				"usage": map[string]any{"input_tokens": 42, "output_tokens": 100, "total_tokens": 142},
			})
			return
		}
		// Gemini generateContent / streamGenerateContent mock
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
								if rawBytes, decErr := base64.StdEncoding.DecodeString(d); decErr == nil {
									sum := sha256.Sum256(rawBytes)
									observedInlineSHA = hex.EncodeToString(sum[:])
								}
							}
							if m, ok := inline["mimeType"].(string); ok {
								observedInlineMime = m
							}
						}
					}
				}
			}
		}
		var textOut string
		if geminiCalls == 1 {
			textOut = `{"schemaVersion":"2.0","title":"Brand Story","intent":{"type":"brand","objective":"story"},"canvas":{"width":960,"height":540,"fps":24,"duration":8},"seed":7,"artDirection":{"concept":"minimal","palette":["#0f172a","#38bdf8"],"typography":"sans","composition":"geometric","motionLanguage":"crisp"},"scenes":[{"id":"s01","start":0,"end":8,"purpose":"brand","visual":"geometric morph","objects":[{"id":"obj-title","label":"Title","role":"headline","renderKind":"html","lifecycle":[0,8],"copyText":"Brand Story"}]}]}`
		} else {
			textOut = `<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;width:100%;height:100%;background:#0f172a;overflow:hidden;}</style></head><body><div data-cv-scene="s01"><div id="title" data-cv-obj="obj-title" style="position:absolute;left:120px;top:200px;color:#38bdf8;font-size:42px;">Brand Story</div></div><script>const tl=gsap.timeline({paused:true});tl.fromTo('#title',{opacity:0,y:20},{opacity:1,y:0,duration:8});CanvloomMotion.registerTimeline(tl,8);</script></body></html>`
		}
		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"modelVersion": "gemini-4-neon-mock",
			"candidates": []map[string]any{
				{
					"content":      map[string]any{"role": "model", "parts": []map[string]any{{"text": textOut}}},
					"finishReason": "STOP",
				},
			},
			"usageMetadata": map[string]any{
				"promptTokenCount":     120,
				"candidatesTokenCount": 210,
				"totalTokenCount":      330,
			},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
	}))
	defer mockUpstream.Close()

	provSvc := provider.NewService(db, creds)
	prov, err := provSvc.Create(ctx, provider.ProviderInput{
		Name:    "Mock Gemini + Image Provider",
		BaseURL: mockUpstream.URL,
		APIKey:  "mock-key",
		Channels: []provider.ChannelInput{
			{ProtocolType: gemini.ProtocolGenerate, BaseURLMode: "root", TimeoutMs: 10000},
			{ProtocolType: openai.ProtocolImagesGenerate, BaseURLMode: "root", TimeoutMs: 10000},
		},
	})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}

	routerEng := NewRouter(config.Config{DataDir: dataDir, AssetsDir: dataDir + "/assets"}, db, creds, nil)
	postJSON := func(payload map[string]any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		return w
	}

	// 1. Invalid imageSize must return 400 before any upstream call.
	wBad := postJSON(map[string]any{
		"prompt": "把品牌故事画成极简几何叙事动画", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "gemini-4-neon",
		"enableNativeStyleframe": true, "authorizeImageGeneration": true,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-gpt-image-2",
		"imageSize": "invalid-size",
	})
	if wBad.Code != http.StatusBadRequest || imageCalls != 0 || geminiCalls != 0 {
		t.Fatalf("expected 400 with 0 upstream calls on invalid imageSize, got code=%d imgCalls=%d geminiCalls=%d", wBad.Code, imageCalls, geminiCalls)
	}

	// 2. Valid imageSize=1536x1024 must reach /images/generations and attach exact SHA-256 via Gemini inlineData.
	wOK := postJSON(map[string]any{
		"prompt": "把品牌故事画成极简几何叙事动画", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9",
		"routeMode": "manual", "providerId": prov.ID, "model": "gemini-4-neon", "disableQualityLoop": true,
		"enableMotionSpecV2": true, "enableLocalPatchEdit": true,
		"enableNativeStyleframe": true, "authorizeImageGeneration": true, "maxImageCalls": 1,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "mock-gpt-image-2",
		"imageSize": "1536x1024",
	})
	if wOK.Code != http.StatusOK {
		t.Fatalf("Q7-A Gemini inlineData generate failed (%d): %s", wOK.Code, wOK.Body.String())
	}
	if observedImgSize != "1536x1024" {
		t.Fatalf("expected /images/generations size=1536x1024, got %q", observedImgSize)
	}
	if observedInlineSHA != sfSHA || observedInlineMime != "image/png" {
		t.Fatalf("expected Gemini inlineData SHA=%s mime=image/png, got sha=%s mime=%s", sfSHA, observedInlineSHA, observedInlineMime)
	}
	var resp struct {
		Q7Report struct {
			StyleframeEvidence struct {
				RequestedSize        string `json:"requestedSize"`
				AttachmentPrepared   bool   `json:"attachmentPrepared"`
				SentToTextModel      bool   `json:"sentToTextModel"`
				ProviderResponded    bool   `json:"providerResponded"`
				AttachedToTextModel  bool   `json:"attachedToTextModel"`
				AttachedProtocol     string `json:"attachedProtocol"`
				FinalCandidateSource string `json:"finalCandidateSource"`
			} `json:"styleframeEvidence"`
		} `json:"q7Report"`
	}
	_ = json.Unmarshal(wOK.Body.Bytes(), &resp)
	sf := resp.Q7Report.StyleframeEvidence
	if sf.RequestedSize != "1536x1024" || !sf.AttachmentPrepared || !sf.SentToTextModel || !sf.ProviderResponded || !sf.AttachedToTextModel || sf.AttachedProtocol != gemini.ProtocolGenerate || sf.FinalCandidateSource != "implementing" {
		t.Fatalf("unexpected Q7-A Gemini styleframe evidence: %+v", sf)
	}
}
