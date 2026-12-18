package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/motion/spec"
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
