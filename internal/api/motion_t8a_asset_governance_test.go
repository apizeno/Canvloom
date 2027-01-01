package api

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/motion/templates"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

const t8aInlinePNGDataURL = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="
const t8aInlineSVGDataURL = "data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHdpZHRoPSIxMCIgaGVpZ2h0PSIxMCI+PC9zdmc+"

func makeT8ATestPNG(r, g, b uint8) []byte {
	img := image.NewRGBA(image.Rect(0, 0, 24, 24))
	for y := 0; y < 24; y++ {
		for x := 0; x < 24; x++ {
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

func makeT8ATestJPEG(r, g, b uint8) []byte {
	img := image.NewRGBA(image.Rect(0, 0, 24, 24))
	for y := 0; y < 24; y++ {
		for x := 0; x < 24; x++ {
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
		}
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85})
	return buf.Bytes()
}

// TestT8A01TemplateProductionAssetGovernanceMatrix exercises real Gin API + SQLite + local asset service
// across both /api/v1/motion/templates/select and /api/v1/motion/templates/instantiate (including direct
// instantiate calls bypassing /select) for all T8-A01 positive and negative governance cases.
func TestT8A01TemplateProductionAssetGovernanceMatrix(t *testing.T) {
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
	routerEng := NewRouter(config.Config{Env: "test", DataDir: dataDir, AssetsDir: assetsDir}, db, creds, nil)

	doJSON := func(method, path string, payload any) (int, map[string]any) {
		var body *bytes.Reader
		if payload != nil {
			b, _ := json.Marshal(payload)
			body = bytes.NewReader(b)
		} else {
			body = bytes.NewReader(nil)
		}
		req := httptest.NewRequest(method, path, body)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}

	// 1. Valid licensed production image (CC0-1.0)
	validLicensed, err := assetSvc.SaveWithGovernanceAndRef(ctx, makeT8ATestPNG(30, 144, 255), "valid_cc0.png", "image/png", "user_upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "CC0-1.0", Verified: true,
	}, nil, false)
	if err != nil {
		t.Fatalf("save valid licensed png: %v", err)
	}

	// 1b. Valid user private upload via real POST /api/v1/assets/upload endpoint (normal creation must keep working)
	var uploadBuf bytes.Buffer
	mw := multipart.NewWriter(&uploadBuf)
	fw, err := mw.CreateFormFile("file", "my_brand_logo.png")
	if err != nil {
		t.Fatalf("create multipart: %v", err)
	}
	_, _ = fw.Write(makeT8ATestPNG(90, 200, 120))
	_ = mw.Close()
	upReq := httptest.NewRequest(http.MethodPost, "/api/v1/assets", &uploadBuf)
	upReq.Header.Set("Content-Type", mw.FormDataContentType())
	upW := httptest.NewRecorder()
	routerEng.ServeHTTP(upW, upReq)
	if upW.Code != http.StatusCreated {
		t.Fatalf("POST /api/v1/assets failed: %d %s", upW.Code, upW.Body.String())
	}
	var uploadedUserAsset struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	if err := json.Unmarshal(upW.Body.Bytes(), &uploadedUserAsset); err != nil || uploadedUserAsset.ID == "" {
		t.Fatalf("parse uploaded user asset: %v body=%s", err, upW.Body.String())
	}

	// 2. Unknown, restricted, non-commercial, and unrecognized license assets
	makeWithLicense := func(r, g, b uint8, name, lic string) *asset.Asset {
		t.Helper()
		a, err := assetSvc.SaveWithGovernanceAndRef(ctx, makeT8ATestPNG(r, g, b), name, "image/png", "user_upload", &asset.AssetGovernance{
			OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: lic, Verified: true,
		}, nil, false)
		if err != nil {
			t.Fatalf("save %s: %v", name, err)
		}
		return a
	}
	unknownLic := makeWithLicense(10, 20, 30, "unknown_lic.png", "unknown")
	licenseUnknown := makeWithLicense(11, 21, 31, "lic_unknown.png", "license_unknown")
	emptyLic := makeWithLicense(12, 22, 32, "empty_lic.png", "")
	if _, err := db.ExecContext(ctx, `UPDATE asset_governance SET license = '' WHERE asset_id = ?`, emptyLic.ID); err != nil {
		t.Fatalf("force empty license: %v", err)
	}
	allRightsReserved := makeWithLicense(13, 23, 33, "arr.png", "all_rights_reserved")
	licensePending := makeWithLicense(14, 24, 34, "pending.png", "license_pending")
	unrecognizedLic := makeWithLicense(15, 25, 35, "weird.png", "custom_proprietary_xyz_99")
	nonCommercialLic := makeWithLicense(16, 26, 36, "cc_nc.png", "CC-BY-NC-4.0")

	// 2b. P1-02 Anti-laundering dedup test: re-uploading exact same bytes of an existing unknown-license asset
	// via POST /api/v1/assets MUST NOT launder it into user_private_use!
	restrictedRawBytes := makeT8ATestPNG(199, 17, 88)
	_, err = assetSvc.SaveWithGovernanceAndRef(ctx, restrictedRawBytes, "historical_unknown.png", "image/png", "import", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "unknown", Verified: true,
	}, nil, false)
	if err != nil {
		t.Fatalf("save historical unknown: %v", err)
	}
	var dedupBuf bytes.Buffer
	dedupMW := multipart.NewWriter(&dedupBuf)
	dedupFW, _ := dedupMW.CreateFormFile("file", "reupload_launder_attempt.png")
	_, _ = dedupFW.Write(restrictedRawBytes)
	_ = dedupMW.Close()
	dedupReq := httptest.NewRequest(http.MethodPost, "/api/v1/assets", &dedupBuf)
	dedupReq.Header.Set("Content-Type", dedupMW.FormDataContentType())
	dedupW := httptest.NewRecorder()
	routerEng.ServeHTTP(dedupW, dedupReq)
	if dedupW.Code != http.StatusCreated {
		t.Fatalf("dedup upload failed unexpectedly: %d %s", dedupW.Code, dedupW.Body.String())
	}
	var dedupUploaded struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	_ = json.Unmarshal(dedupW.Body.Bytes(), &dedupUploaded)

	// 3. Non-image MIME (text/plain with verified=1 forced in DB) and MIME content mismatch (DB claims image/png, bytes are JPEG)
	nonImageAsset, err := assetSvc.SaveWithGovernanceAndRef(ctx, []byte("not an image payload"), "readme.txt", "text/plain", "user_upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "MIT", Verified: true,
	}, nil, false)
	if err != nil {
		t.Fatalf("save non-image: %v", err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE asset_governance SET verified = 1 WHERE asset_id = ?`, nonImageAsset.ID); err != nil {
		t.Fatalf("force verified=1 for non-image negative test: %v", err)
	}
	mimeMismatchAsset, err := assetSvc.SaveWithGovernanceAndRef(ctx, makeT8ATestJPEG(200, 100, 50), "claimed_png.jpg", "image/jpeg", "user_upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "MIT", Verified: true,
	}, nil, false)
	if err != nil {
		t.Fatalf("save jpeg for mismatch: %v", err)
	}
	// Mutate DB mime_type to image/png while disk bytes remain image/jpeg
	if _, err := db.ExecContext(ctx, `UPDATE assets SET mime_type = 'image/png' WHERE id = ?`, mimeMismatchAsset.ID); err != nil {
		t.Fatalf("mutate mime_type: %v", err)
	}

	// 4. Empty SHA-256 in DB
	emptySHAAsset, err := assetSvc.SaveWithGovernanceAndRef(ctx, makeT8ATestPNG(44, 55, 66), "empty_sha.png", "image/png", "user_upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "CC0-1.0", Verified: true,
	}, nil, false)
	if err != nil {
		t.Fatalf("save empty_sha: %v", err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE assets SET sha256 = '' WHERE id = ?`, emptySHAAsset.ID); err != nil {
		t.Fatalf("clear sha256: %v", err)
	}

	// 5. Disk content tampered (SHA-256 mismatch)
	tamperedAsset, err := assetSvc.SaveWithGovernanceAndRef(ctx, makeT8ATestPNG(77, 88, 99), "tampered.png", "image/png", "user_upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "CC0-1.0", Verified: true,
	}, nil, false)
	if err != nil {
		t.Fatalf("save tampered: %v", err)
	}
	tamperedPath, err := assetSvc.FilePath(tamperedAsset)
	if err != nil {
		t.Fatalf("tampered filepath: %v", err)
	}
	if err := os.WriteFile(tamperedPath, makeT8ATestPNG(1, 2, 3), 0o600); err != nil {
		t.Fatalf("overwrite tampered file: %v", err)
	}

	// 6. reference_only, subject_anchor, verified=false
	refOnlyAsset, err := assetSvc.SaveWithGovernanceAndRef(ctx, makeT8ATestPNG(120, 40, 40), "ref_only.png", "image/png", "user_upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageReferenceOnly, License: "CC0-1.0", Verified: true,
	}, nil, false)
	if err != nil {
		t.Fatalf("save ref_only: %v", err)
	}
	subjectAnchorAsset, err := assetSvc.SaveWithGovernanceAndRef(ctx, makeT8ATestPNG(120, 120, 40), "anchor.png", "image/png", "user_upload", &asset.AssetGovernance{
		OriginKind: asset.OriginSubjectLibrary, UsageClass: asset.UsageSubjectAnchor, License: "CC0-1.0", Verified: true,
	}, nil, false)
	if err != nil {
		t.Fatalf("save subject_anchor: %v", err)
	}
	unverifiedAsset, err := assetSvc.SaveWithGovernanceAndRef(ctx, makeT8ATestPNG(40, 120, 40), "unverified.png", "image/png", "user_upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "CC0-1.0", Verified: false,
	}, nil, false)
	if err != nil {
		t.Fatalf("save unverified: %v", err)
	}

	// --- POSITIVE CASES + AUTHORIZATION BOUNDARY VERIFICATION ---
	t.Run("positive_valid_licensed_and_user_uploaded_assets", func(t *testing.T) {
		for _, tc := range []struct {
			name             string
			url              string
			wantScope        string
			wantPublicRedist bool
		}{
			{"cc0_licensed", "/api/v1/assets/" + validLicensed.ID + "/content", "public_redistribution", true},
			{"user_private_upload", uploadedUserAsset.URL, "local_private_use", false},
		} {
			sCode, sRes := doJSON(http.MethodPost, "/api/v1/motion/templates/select", map[string]any{
				"preferredTemplateId": templates.TemplateIDNewYearCodeRainFireworks,
				"aspectRatio":         "16:9",
				"assetBindings":       map[string]string{"logoUrl": tc.url},
				"strictMode":          true,
			})
			if sCode != http.StatusOK || sRes["accepted"] != true {
				t.Fatalf("%s: /select expected 200 accepted, got %d %+v", tc.name, sCode, sRes)
			}
			iCode, iRes := doJSON(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
				"templateId":            templates.TemplateIDNewYearCodeRainFireworks,
				"aspectRatio":           "16:9",
				"assetSlots":            map[string]string{"logoUrl": tc.url},
				"strictAssetGovernance": true,
			})
			if iCode != http.StatusOK || iRes["fallbackUsed"] != false {
				t.Fatalf("%s: /instantiate expected 200 fallbackUsed=false, got %d %+v", tc.name, iCode, iRes)
			}
			authAssets, _ := iRes["authorizedAssets"].([]any)
			if len(authAssets) != 1 {
				t.Fatalf("%s: expected 1 authorizedAsset in manifest, got %+v", tc.name, authAssets)
			}
			entry, _ := authAssets[0].(map[string]any)
			if entry["authorizationScope"] != tc.wantScope {
				t.Fatalf("%s: expected authorizationScope=%q, got %+v", tc.name, tc.wantScope, entry)
			}
			pubRedist, _ := entry["publicRedistributionAllowed"].(bool)
			if pubRedist != tc.wantPublicRedist {
				t.Fatalf("%s: expected publicRedistributionAllowed=%t (never conflate private use with public redistribution), got %+v", tc.name, tc.wantPublicRedist, entry)
			}
		}
	})

	t.Run("positive_omitted_optional_asset_uses_audited_builtin_fallback", func(t *testing.T) {
		iCode, iRes := doJSON(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
			"templateId":            templates.TemplateIDNewYearCodeRainFireworks,
			"aspectRatio":           "16:9",
			"strictAssetGovernance": true,
		})
		if iCode != http.StatusOK || iRes["fallbackUsed"] != true {
			t.Fatalf("omitted optional logoUrl must succeed with builtin fallback, got %d %+v", iCode, iRes)
		}
		authAssets, _ := iRes["authorizedAssets"].([]any)
		if len(authAssets) != 0 {
			t.Fatalf("omitted optional logoUrl must not inject ungoverned assets, got %+v", authAssets)
		}
	})

	// --- NEGATIVE CASES: BOTH /select AND DIRECT /instantiate (bypassing /select) ---
	negCases := []struct {
		name string
		url  string
	}{
		{"unknown_license", "/api/v1/assets/" + unknownLic.ID + "/content"},
		{"license_unknown", "/api/v1/assets/" + licenseUnknown.ID + "/content"},
		{"empty_license", "/api/v1/assets/" + emptyLic.ID + "/content"},
		{"all_rights_reserved", "/api/v1/assets/" + allRightsReserved.ID + "/content"},
		{"license_pending", "/api/v1/assets/" + licensePending.ID + "/content"},
		{"unrecognized_license_string", "/api/v1/assets/" + unrecognizedLic.ID + "/content"},
		{"non_commercial_cc_by_nc", "/api/v1/assets/" + nonCommercialLic.ID + "/content"},
		{"dedup_upload_does_not_launder_unknown_license", dedupUploaded.URL},
		{"non_image_mime", "/api/v1/assets/" + nonImageAsset.ID + "/content"},
		{"mime_content_mismatch", "/api/v1/assets/" + mimeMismatchAsset.ID + "/content"},
		{"empty_sha256", "/api/v1/assets/" + emptySHAAsset.ID + "/content"},
		{"disk_sha256_mismatch", "/api/v1/assets/" + tamperedAsset.ID + "/content"},
		{"reference_only", "/api/v1/assets/" + refOnlyAsset.ID + "/content"},
		{"subject_anchor", "/api/v1/assets/" + subjectAnchorAsset.ID + "/content"},
		{"verified_false", "/api/v1/assets/" + unverifiedAsset.ID + "/content"},
		{"inline_base64_png", t8aInlinePNGDataURL},
		{"inline_base64_svg", t8aInlineSVGDataURL},
		{"external_https_url", "https://evil.example/logo.png"},
		{"malformed_traversal_path", "/api/v1/assets/../etc/passwd"},
		{"malformed_nested_path", "/api/v1/assets/foo/bar/content"},
		{"malformed_scheme", "javascript:alert(1)"},
		{"nonexistent_asset", "/api/v1/assets/nonexistent-id/content"},
	}

	for _, nc := range negCases {
		t.Run("negative_"+nc.name, func(t *testing.T) {
			// A. /templates/select strictMode=true MUST reject (422) and drop binding
			sStrictCode, sStrictRes := doJSON(http.MethodPost, "/api/v1/motion/templates/select", map[string]any{
				"preferredTemplateId": templates.TemplateIDNewYearCodeRainFireworks,
				"aspectRatio":         "16:9",
				"assetBindings":       map[string]string{"logoUrl": nc.url},
				"strictMode":          true,
			})
			if sStrictCode != http.StatusUnprocessableEntity || sStrictRes["accepted"] != false {
				t.Fatalf("[%s] /select strictMode=true must return 422 accepted=false, got %d %+v", nc.name, sStrictCode, sStrictRes)
			}
			if bindings, _ := sStrictRes["assetBindings"].(map[string]any); len(bindings) != 0 {
				t.Fatalf("[%s] /select strictMode=true must strip rejected binding, got %+v", nc.name, bindings)
			}

			// B. Direct /templates/instantiate strictAssetGovernance=true (bypassing /select) MUST reject (422 or 400 for external)
			iStrictCode, iStrictRes := doJSON(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
				"templateId":            templates.TemplateIDNewYearCodeRainFireworks,
				"aspectRatio":           "16:9",
				"assetSlots":            map[string]string{"logoUrl": nc.url},
				"strictAssetGovernance": true,
			})
			if iStrictCode != http.StatusUnprocessableEntity && iStrictCode != http.StatusBadRequest {
				t.Fatalf("[%s] direct /instantiate strict=true must reject with 422/400, got %d %+v", nc.name, iStrictCode, iStrictRes)
			}

			// C. Direct /templates/instantiate fallback mode (strictAssetGovernance=false):
			// external URLs are always rejected; other ungoverned/inline/malformed bindings must be stripped,
			// must NOT enter authorizedAssets or rendered HTML, and must record structured degradedReasons.
			if strings.HasPrefix(nc.url, "http") {
				return
			}
			iFbCode, iFbRes := doJSON(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
				"templateId":            templates.TemplateIDNewYearCodeRainFireworks,
				"aspectRatio":           "16:9",
				"assetSlots":            map[string]string{"logoUrl": nc.url},
				"strictAssetGovernance": false,
			})
			if iFbCode != http.StatusOK {
				t.Fatalf("[%s] direct /instantiate fallback mode expected 200 with stripped binding, got %d %+v", nc.name, iFbCode, iFbRes)
			}
			if iFbRes["fallbackUsed"] != true {
				t.Fatalf("[%s] direct /instantiate fallback mode must set fallbackUsed=true, got %+v", nc.name, iFbRes["fallbackUsed"])
			}
			if authAssets, _ := iFbRes["authorizedAssets"].([]any); len(authAssets) != 0 {
				t.Fatalf("[%s] ungoverned asset leaked into authorizedAssets: %+v", nc.name, authAssets)
			}
			if htmlDoc, _ := iFbRes["html"].(string); strings.Contains(htmlDoc, nc.url) {
				t.Fatalf("[%s] ungoverned asset URL leaked into rendered HTML", nc.name)
			}
			if degraded, _ := iFbRes["degradedReasons"].([]any); len(degraded) == 0 {
				t.Fatalf("[%s] fallback mode must record structured degradedReasons", nc.name)
			}
		})
	}

	// --- P1-01A: UNIFIED ALLOWLIST ANTI-LAUNDERING ON RE-UPLOAD (DEDUP) ---
	t.Run("p1_01a_reupload_anti_laundering_matrix", func(t *testing.T) {
		uploadRaw := func(name string, raw []byte) (string, string) {
			t.Helper()
			var buf bytes.Buffer
			mw := multipart.NewWriter(&buf)
			fw, _ := mw.CreateFormFile("file", name)
			_, _ = fw.Write(raw)
			_ = mw.Close()
			req := httptest.NewRequest(http.MethodPost, "/api/v1/assets", &buf)
			req.Header.Set("Content-Type", mw.FormDataContentType())
			w := httptest.NewRecorder()
			routerEng.ServeHTTP(w, req)
			if w.Code != http.StatusCreated {
				t.Fatalf("upload %s failed: %d %s", name, w.Code, w.Body.String())
			}
			var out struct {
				ID  string `json:"id"`
				URL string `json:"url"`
			}
			_ = json.Unmarshal(w.Body.Bytes(), &out)
			return out.ID, out.URL
		}

		// 1. Historical arbitrary unrecognized license (custom_proprietary_xyz_99)
		unrecBytes := makeT8ATestPNG(201, 22, 91)
		_, _ = assetSvc.SaveWithGovernanceAndRef(ctx, unrecBytes, "hist_unrec.png", "image/png", "import", &asset.AssetGovernance{
			OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "custom_proprietary_xyz_99", Verified: true,
		}, nil, false)
		reUnrecID, reUnrecURL := uploadRaw("reupload_unrec.png", unrecBytes)
		govUnrec, _ := assetSvc.GetGovernance(ctx, reUnrecID)
		if govUnrec == nil || govUnrec.License != "custom_proprietary_xyz_99" {
			t.Fatalf("re-upload laundered unrecognized license: got %+v", govUnrec)
		}
		if sc, _ := doJSON(http.MethodPost, "/api/v1/motion/templates/select", map[string]any{
			"preferredTemplateId": templates.TemplateIDNewYearCodeRainFireworks, "assetBindings": map[string]string{"logoUrl": reUnrecURL}, "strictMode": true,
		}); sc != http.StatusUnprocessableEntity {
			t.Fatalf("re-uploaded unrecognized license must be rejected 422 in /select, got %d", sc)
		}
		if ic, _ := doJSON(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
			"templateId": templates.TemplateIDNewYearCodeRainFireworks, "assetSlots": map[string]string{"logoUrl": reUnrecURL}, "strictAssetGovernance": true,
		}); ic != http.StatusUnprocessableEntity {
			t.Fatalf("re-uploaded unrecognized license must be rejected 422 in /instantiate, got %d", ic)
		}

		// 2. Historical restricted license (all_rights_reserved)
		arrBytes := makeT8ATestPNG(202, 23, 92)
		_, _ = assetSvc.SaveWithGovernanceAndRef(ctx, arrBytes, "hist_arr.png", "image/png", "import", &asset.AssetGovernance{
			OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "all_rights_reserved", Verified: true,
		}, nil, false)
		reArrID, reArrURL := uploadRaw("reupload_arr.png", arrBytes)
		govArr, _ := assetSvc.GetGovernance(ctx, reArrID)
		if govArr == nil || govArr.License != "all_rights_reserved" {
			t.Fatalf("re-upload laundered all_rights_reserved: got %+v", govArr)
		}
		if ic, _ := doJSON(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
			"templateId": templates.TemplateIDNewYearCodeRainFireworks, "assetSlots": map[string]string{"logoUrl": reArrURL}, "strictAssetGovernance": true,
		}); ic != http.StatusUnprocessableEntity {
			t.Fatalf("re-uploaded all_rights_reserved must be rejected 422, got %d", ic)
		}

		// 3. Historical verified=false asset
		unverBytes := makeT8ATestPNG(203, 24, 93)
		_, _ = assetSvc.SaveWithGovernanceAndRef(ctx, unverBytes, "hist_unver.png", "image/png", "import", &asset.AssetGovernance{
			OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "MIT", Verified: false,
		}, nil, false)
		reUnverID, reUnverURL := uploadRaw("reupload_unver.png", unverBytes)
		govUnver, _ := assetSvc.GetGovernance(ctx, reUnverID)
		if govUnver == nil || govUnver.Verified {
			t.Fatalf("re-upload laundered verified=false: got %+v", govUnver)
		}
		if ic, _ := doJSON(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
			"templateId": templates.TemplateIDNewYearCodeRainFireworks, "assetSlots": map[string]string{"logoUrl": reUnverURL}, "strictAssetGovernance": true,
		}); ic != http.StatusUnprocessableEntity {
			t.Fatalf("re-uploaded verified=false must be rejected 422, got %d", ic)
		}

		// 4. Historical missing governance row (LEFT JOIN fail-closed)
		missingGovBytes := makeT8ATestPNG(204, 25, 94)
		histNoGov, _ := assetSvc.SaveFromBytes(ctx, missingGovBytes, "hist_no_gov.png", "image/png", "import")
		_, _ = db.ExecContext(ctx, `DELETE FROM asset_governance WHERE asset_id = ?`, histNoGov.ID)
		reNoGovID, reNoGovURL := uploadRaw("reupload_no_gov.png", missingGovBytes)
		govNoGov, _ := assetSvc.GetGovernance(ctx, reNoGovID)
		if govNoGov == nil || govNoGov.Verified || govNoGov.License != "unknown" {
			t.Fatalf("re-upload of asset missing historical governance must fail-closed to unknown/unverified, got %+v", govNoGov)
		}
		if ic, _ := doJSON(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
			"templateId": templates.TemplateIDNewYearCodeRainFireworks, "assetSlots": map[string]string{"logoUrl": reNoGovURL}, "strictAssetGovernance": true,
		}); ic != http.StatusUnprocessableEntity {
			t.Fatalf("re-uploaded missing-governance asset must be rejected 422, got %d", ic)
		}

		// 5. Business channel usageClass isolation preserved (Q8-M2): same authorized user_uploaded image
		// previously uploaded as reference_only still gets production_asset on normal upload channel
		chanBytes := makeT8ATestPNG(205, 26, 95)
		_, _ = assetSvc.SaveWithGovernanceAndRef(ctx, chanBytes, "styleframe_ref.png", "image/png", "motion_styleframe", &asset.AssetGovernance{
			OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageReferenceOnly, License: "user_uploaded", Verified: true,
		}, nil, false)
		reChanID, _ := uploadRaw("normal_prod_upload.png", chanBytes)
		govChan, _ := assetSvc.GetGovernance(ctx, reChanID)
		if govChan == nil || govChan.UsageClass != asset.UsageProductionAsset || govChan.License != "user_private_use" {
			t.Fatalf("per-channel usageClass isolation broken: got %+v", govChan)
		}
	})

	// --- P1-01B: TEMPLATE LOCAL PATCH replace_asset GOVERNANCE GATE ---
	t.Run("p1_01b_template_local_patch_replace_asset_governance", func(t *testing.T) {
		// Instantiate seaside birthday postcard with a valid governed photo bound to obj-photo-slot
		iCode, iRes := doJSON(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
			"templateId":            templates.TemplateIDSeasideBirthdayPostcard,
			"aspectRatio":           "16:9",
			"assetSlots":            map[string]string{"photoUrl": "/api/v1/assets/" + validLicensed.ID + "/content"},
			"strictAssetGovernance": true,
		})
		if iCode != http.StatusOK {
			t.Fatalf("instantiate seaside failed: %d %+v", iCode, iRes)
		}
		runID := iRes["runId"].(string)
		rev0 := iRes["revisionId"].(string)
		htmlSHA0 := iRes["htmlSha256"].(string)
		specSHA0 := iRes["specSha256"].(string)

		// Negative replace_asset attempts MUST ALL be rejected (HTTP 422, applied=false, no new revision)
		for _, bad := range []struct {
			name string
			id   string
		}{
			{"unknown_license", unknownLic.ID},
			{"unrecognized_license", unrecognizedLic.ID},
			{"verified_false", unverifiedAsset.ID},
			{"disk_sha256_mismatch", tamperedAsset.ID},
			{"reference_only", refOnlyAsset.ID},
		} {
			pCode, pRes := doJSON(http.MethodPost, "/api/v1/motion/runs/"+runID+"/patch", map[string]any{
				"baseRevisionId": rev0,
				"baseHtmlSha256": htmlSHA0,
				"baseSpecSha256": specSHA0,
				"source":         "user_edit",
				"ops": []map[string]any{
					{"op": "replace_asset", "objectId": "obj-photo-slot-img", "assetId": bad.id},
				},
			})
			if pCode != http.StatusUnprocessableEntity || pRes["applied"] != false || pRes["fallbackReason"] != "asset_governance_rejected" {
				t.Fatalf("replace_asset [%s] MUST return 422 asset_governance_rejected, got %d %+v", bad.name, pCode, pRes)
			}
		}

		// Positive replace_asset with valid user_private_use uploaded asset MUST succeed and preserve authorizationScope/publicRedistributionAllowed=false
		okCode, okRes := doJSON(http.MethodPost, "/api/v1/motion/runs/"+runID+"/patch", map[string]any{
			"baseRevisionId": rev0,
			"baseHtmlSha256": htmlSHA0,
			"baseSpecSha256": specSHA0,
			"source":         "user_edit",
			"ops": []map[string]any{
				{"op": "replace_asset", "objectId": "obj-photo-slot-img", "assetId": uploadedUserAsset.ID},
			},
		})
		if okCode != http.StatusOK || okRes["applied"] != true {
			t.Fatalf("replace_asset with valid user_private_use asset failed: %d %+v", okCode, okRes)
		}
		manifest, _ := okRes["assetManifest"].([]any)
		foundUpdated := false
		for _, item := range manifest {
			m, _ := item.(map[string]any)
			if m["assetId"] == uploadedUserAsset.ID {
				foundUpdated = true
				if m["license"] != "user_private_use" || m["authorizationScope"] != "local_private_use" {
					t.Fatalf("replace_asset manifest lost license/authorizationScope: %+v", m)
				}
				if pub, _ := m["publicRedistributionAllowed"].(bool); pub {
					t.Fatalf("user_private_use asset must NEVER have publicRedistributionAllowed=true: %+v", m)
				}
			}
		}
		if !foundUpdated {
			t.Fatalf("expected updated asset %s in new authoritative assetManifest: %+v", uploadedUserAsset.ID, manifest)
		}

		// Undo after accept_unverified restores rev-000 cleanly
		_, _ = doJSON(http.MethodPost, "/api/v1/motion/runs/"+runID+"/patch/verify", map[string]any{
			"revisionId": okRes["revisionId"],
			"htmlSha256": okRes["htmlSha256"],
			"specSha256": okRes["specSha256"],
			"action":     "accept_unverified",
		})
		rbCode, rbRes := doJSON(http.MethodPost, "/api/v1/motion/runs/"+runID+"/rollback", map[string]any{"action": "undo"})
		if rbCode != http.StatusOK || rbRes["revisionId"] != rev0 {
			t.Fatalf("undo after replace_asset failed: %d %+v", rbCode, rbRes)
		}
	})
}
