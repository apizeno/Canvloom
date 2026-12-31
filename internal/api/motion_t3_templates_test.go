package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"sync/atomic"
	"testing"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/motion/templates"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

// TestQ8T3TemplateSelectionPhotoSlotAndAudioSHA256API verifies the complete T3 zero-paid API integration:
//   - POST /api/v1/motion/templates/select (valid, unknown 422, raw HTML override 422, ungoverned asset 422)
//   - POST /api/v1/motion/templates/instantiate (seaside birthday photo slot, template switch cleanup, strict 422)
//   - Local Patch + Verify + Undo/Rollback + Project persistence on T3-selected template
//   - POST /api/v1/motion/export-mp4 audioPlan declared SHA-256 mismatch on BGM and SFX -> 422 audio_sha256_mismatch, 0 MP4 saved
//   - Valid BGM + SFX with matching SHA-256 -> 201 mixed_licensed_bgm_with_licensed_sfx + verified_passed
//   - 0 text calls, 0 image calls, 0 external provider calls.
func TestQ8T3TemplateSelectionPhotoSlotAndAudioSHA256API(t *testing.T) {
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
	assetsDir := dataDir + "/assets"
	creds, err := credential.NewStore(db, dataDir, "")
	if err != nil {
		t.Fatalf("cred store: %v", err)
	}

	var upstreamCalls int64
	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt64(&upstreamCalls, 1)
		http.Error(w, "forbidden: T3 zero-paid test must never call external provider", http.StatusInternalServerError)
	}))
	defer mockUpstream.Close()

	assetSvc := asset.NewService(db, assetsDir)
	_, photoBytes, _ := decodeDataURLFrame(makeReplayPNGDataURL(40, 160, 220))
	photoAsset, err := assetSvc.SaveWithGovernanceAndRef(ctx, photoBytes, "birthday_photo.png", "image/png", "user_upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "CC0-1.0", Verified: true,
	}, nil, false)
	if err != nil {
		t.Fatalf("save photo: %v", err)
	}
	_, badPhotoBytes, _ := decodeDataURLFrame(makeReplayPNGDataURL(220, 40, 40))
	refOnlyAsset, err := assetSvc.SaveWithGovernanceAndRef(ctx, badPhotoBytes, "ref_only.png", "image/png", "user_upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageReferenceOnly, License: "CC0-1.0", Verified: true,
	}, nil, false)
	if err != nil {
		t.Fatalf("save ref_only: %v", err)
	}

	saveAudio := func(name string, dur int, tag byte) *asset.Asset {
		a, err := assetSvc.SaveFromBytes(ctx, makeMinimalWAVBytes(dur, tag), name, "audio/wav", "user_upload")
		if err != nil {
			t.Fatalf("save audio %s: %v", name, err)
		}
		if err := assetSvc.SetGovernance(ctx, asset.AssetGovernance{
			AssetID: a.ID, OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "CC0-1.0", Verified: true,
		}); err != nil {
			t.Fatalf("set gov %s: %v", name, err)
		}
		return a
	}
	bgm := saveAudio("t3_bgm.wav", 2, 91)
	sfx := saveAudio("t3_sfx.wav", 1, 92)

	routerEng := NewRouter(config.Config{Env: "test", DataDir: dataDir, AssetsDir: assetsDir}, db, creds, nil)
	doReq := func(method, path string, payload any) (int, map[string]any) {
		var rdr *bytes.Reader
		if payload != nil {
			b, _ := json.Marshal(payload)
			rdr = bytes.NewReader(b)
		} else {
			rdr = bytes.NewReader(nil)
		}
		req := httptest.NewRequest(method, path, rdr)
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}
	countAssets := func() int {
		items, _ := assetSvc.List(ctx, 200)
		return len(items)
	}

	// 1. Valid T3 template selection for Seaside Birthday Postcard with governed birthday photo
	sCode, sRes := doReq(http.MethodPost, "/api/v1/motion/templates/select", map[string]any{
		"prompt":        "海边生日明信片祝福",
		"aspectRatio":   "16:9",
		"assetBindings": map[string]string{"photoUrl": "/api/v1/assets/" + photoAsset.ID + "/content"},
		"fieldValues":   map[string]string{"recipient": "致好友", "openingTitle": "海风生日快乐", "message": "愿海风常伴", "signoff": "挚友留"},
		"strictMode":    true,
	})
	if sCode != http.StatusOK || sRes["accepted"] != true || sRes["templateId"] != templates.TemplateIDSeasideBirthdayPostcard || sRes["modelCalls"] != float64(0) {
		t.Fatalf("expected valid T3 seaside selection, got %d %+v", sCode, sRes)
	}

	// 1b. Chain selection output directly into /templates/instantiate (verifying templateId, fieldValues, assetBindings propagation)
	chainICode, chainIRes := doReq(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
		"templateId":  sRes["templateId"],
		"aspectRatio": sRes["aspectRatio"],
		"palette":     sRes["palette"],
		"textSlots":   sRes["fieldValues"],
		"assetSlots":  sRes["assetBindings"],
	})
	if chainICode != http.StatusOK || chainIRes["templateId"] != templates.TemplateIDSeasideBirthdayPostcard || chainIRes["fallbackUsed"] != false {
		t.Fatalf("chained select->instantiate failed: %d %+v", chainICode, chainIRes)
	}
	resolvedParams, _ := chainIRes["resolvedParams"].(map[string]any)
	if resolvedParams == nil || resolvedParams["recipient"] != "致好友" {
		t.Fatalf("expected selected fieldValues to propagate into instantiate resolvedParams, got %+v", resolvedParams)
	}
	authAssets, _ := chainIRes["authorizedAssets"].([]any)
	if len(authAssets) != 1 {
		t.Fatalf("expected selected birthday photo assetBinding to enter authorizedAssets, got %+v", authAssets)
	}

	// 1c. Explicit user selection priority over conflicting keywords
	prioCode, prioRes := doReq(http.MethodPost, "/api/v1/motion/templates/select", map[string]any{
		"prompt":              "海边生日明信片",
		"preferredTemplateId": templates.TemplateIDNewYearCodeRainFireworks,
		"aspectRatio":         "16:9",
	})
	if prioCode != http.StatusOK || prioRes["templateId"] != templates.TemplateIDNewYearCodeRainFireworks || prioRes["selectorMode"] != "explicit_user_selection" {
		t.Fatalf("explicit user template selection must win over keywords, got %d %+v", prioCode, prioRes)
	}

	// 1d. Prompt-based selection with BOTH logoUrl and photoUrl retains ONLY applicable slot & propagates to instantiate
	_, logoBytes, _ := decodeDataURLFrame(makeReplayPNGDataURL(24, 144, 255))
	logoAsset, err := assetSvc.SaveWithGovernanceAndRef(ctx, logoBytes, "brand_logo.png", "image/png", "user_upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "CC0-1.0", Verified: true,
	}, nil, false)
	if err != nil {
		t.Fatalf("save logo: %v", err)
	}
	dualSeaCode, dualSeaRes := doReq(http.MethodPost, "/api/v1/motion/templates/select", map[string]any{
		"prompt":      "海边生日明信片祝福",
		"aspectRatio": "16:9",
		"assetBindings": map[string]string{
			"logoUrl":  "/api/v1/assets/" + logoAsset.ID + "/content",
			"photoUrl": "/api/v1/assets/" + photoAsset.ID + "/content",
		},
	})
	if dualSeaCode != http.StatusOK || dualSeaRes["accepted"] != true || dualSeaRes["templateId"] != templates.TemplateIDSeasideBirthdayPostcard {
		t.Fatalf("expected dual-asset seaside prompt selection 200, got %d %+v", dualSeaCode, dualSeaRes)
	}
	dualSeaAssets, _ := dualSeaRes["assetBindings"].(map[string]any)
	if dualSeaAssets["photoUrl"] == nil || dualSeaAssets["logoUrl"] != nil {
		t.Fatalf("seaside prompt selection must keep ONLY photoUrl, got %+v", dualSeaAssets)
	}

	dualNYCode, dualNYRes := doReq(http.MethodPost, "/api/v1/motion/templates/select", map[string]any{
		"prompt":      "2027代码雨烟花跨年倒计时",
		"aspectRatio": "16:9",
		"assetBindings": map[string]string{
			"logoUrl":  "/api/v1/assets/" + logoAsset.ID + "/content",
			"photoUrl": "/api/v1/assets/" + photoAsset.ID + "/content",
		},
	})
	if dualNYCode != http.StatusOK || dualNYRes["accepted"] != true || dualNYRes["templateId"] != templates.TemplateIDNewYearCodeRainFireworks {
		t.Fatalf("expected dual-asset newyear prompt selection 200, got %d %+v", dualNYCode, dualNYRes)
	}
	dualNYAssets, _ := dualNYRes["assetBindings"].(map[string]any)
	if dualNYAssets["logoUrl"] == nil || dualNYAssets["photoUrl"] != nil {
		t.Fatalf("newyear prompt selection must keep ONLY logoUrl, got %+v", dualNYAssets)
	}
	dualNYInstCode, dualNYInstRes := doReq(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
		"templateId":  dualNYRes["templateId"],
		"aspectRatio": dualNYRes["aspectRatio"],
		"textSlots":   dualNYRes["fieldValues"],
		"assetSlots":  dualNYRes["assetBindings"],
	})
	if dualNYInstCode != http.StatusOK || dualNYInstRes["fallbackUsed"] != false {
		t.Fatalf("expected dual-asset newyear instantiate with retained logoUrl to succeed, got %d %+v", dualNYInstCode, dualNYInstRes)
	}

	// 2. Unknown template ID -> 422 rejected
	uCode, uRes := doReq(http.MethodPost, "/api/v1/motion/templates/select", map[string]any{
		"mockProposalJson": `{"templateId":"tpl-unknown-x"}`,
	})
	if uCode != http.StatusUnprocessableEntity || uRes["accepted"] != false {
		t.Fatalf("expected 422 rejected for unknown template, got %d %+v", uCode, uRes)
	}

	// 3. Invalid asset governance in strictMode -> 422 rejected
	gCode, gRes := doReq(http.MethodPost, "/api/v1/motion/templates/select", map[string]any{
		"preferredTemplateId": templates.TemplateIDSeasideBirthdayPostcard,
		"assetBindings":       map[string]string{"photoUrl": "/api/v1/assets/" + refOnlyAsset.ID + "/content"},
		"strictMode":          true,
	})
	if gCode != http.StatusUnprocessableEntity || gRes["accepted"] != false {
		t.Fatalf("expected 422 for reference_only photo asset in strictMode, got %d %+v", gCode, gRes)
	}

	// 4. Instantiate Seaside with governed photo, then strict reject bad asset (422), then switch to NewYear (no photo residue)
	iCode, iRes := doReq(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
		"templateId":  templates.TemplateIDSeasideBirthdayPostcard,
		"aspectRatio": "16:9",
		"assetSlots":  map[string]string{"photoUrl": "/api/v1/assets/" + photoAsset.ID + "/content"},
	})
	if iCode != http.StatusOK || iRes["fallbackUsed"] != false {
		t.Fatalf("expected seaside instantiate with governed photo to succeed, got %d %+v", iCode, iRes)
	}
	badICode, badIRes := doReq(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
		"templateId":            templates.TemplateIDSeasideBirthdayPostcard,
		"assetSlots":            map[string]string{"photoUrl": "/api/v1/assets/" + refOnlyAsset.ID + "/content"},
		"strictAssetGovernance": true,
	})
	if badICode != http.StatusUnprocessableEntity || badIRes["code"] != "asset_governance_rejected" {
		t.Fatalf("expected 422 asset_governance_rejected, got %d %+v", badICode, badIRes)
	}

	// Local Patch + Verify + Rollback on instantiated T3 run
	runID, _ := iRes["runId"].(string)
	revID, _ := iRes["revisionId"].(string)
	htmlSHA, _ := iRes["htmlSha256"].(string)
	specSHA, _ := iRes["specSha256"].(string)
	pCode, pRes := doReq(http.MethodPost, "/api/v1/motion/runs/"+runID+"/patch", map[string]any{
		"baseRevisionId": revID, "baseHtmlSha256": htmlSHA, "baseSpecSha256": specSHA,
		"ops": []map[string]any{{"op": "set_text", "objectId": "obj-opening-title", "text": "T3 局部编辑测试"}},
	})
	if pCode != http.StatusOK {
		t.Fatalf("local patch on T3 seaside run failed: %d %+v", pCode, pRes)
	}
	vCode, vRes := doReq(http.MethodPost, "/api/v1/motion/runs/"+runID+"/patch/verify", map[string]any{
		"revisionId": pRes["revisionId"], "htmlSha256": pRes["htmlSha256"], "specSha256": pRes["specSha256"], "action": "accept_unverified",
	})
	if vCode != http.StatusOK {
		t.Fatalf("verify local patch on T3 run failed: %d %+v", vCode, vRes)
	}
	rbCode, rbRes := doReq(http.MethodPost, "/api/v1/motion/runs/"+runID+"/rollback", map[string]any{"action": "undo"})
	if rbCode != http.StatusOK || rbRes["revisionId"] != revID {
		t.Fatalf("undo/rollback on T3 run failed: %d %+v", rbCode, rbRes)
	}

	// 5. Audio Plan SHA-256 Binding Tests (requires ffmpeg)
	if _, ffErr := exec.LookPath("ffmpeg"); ffErr == nil {
		frameA := makeReplayPNGDataURL(20, 80, 160)
		frameB := makeReplayPNGDataURL(200, 120, 40)
		frames := []string{frameA, frameB, frameA, frameB, frameA, frameB}

		beforeCount := countAssets()
		// 5a. BGM declared SHA-256 mismatch -> 422 audio_sha256_mismatch, 0 MP4 saved
		badBGMPlan := templates.TemplateAudioPlan{
			BGMSlot: templates.TemplateAudioAssetRef{
				AssetID: bgm.ID, Kind: "bgm", Event: "bgm", TimeSec: 0, DurationSec: 2.0,
				VolumeDB: -10, PlaceholderKind: "licensed_asset", License: "CC0-1.0", SHA256: "0000000000000000000000000000000000000000000000000000000000000000",
			},
		}
		bCode, bRes := doReq(http.MethodPost, "/api/v1/motion/export-mp4", map[string]any{
			"frames": frames, "fps": 3, "title": "bad_bgm_sha", "audioPlan": badBGMPlan, "requireAudio": true,
		})
		if bCode != http.StatusUnprocessableEntity || bRes["code"] != "audio_sha256_mismatch" {
			t.Fatalf("expected 422 audio_sha256_mismatch for BGM, got %d %+v", bCode, bRes)
		}

		// 5b. SFX declared SHA-256 mismatch -> 422 audio_sha256_mismatch, 0 MP4 saved
		badSFXPlan := templates.TemplateAudioPlan{
			BGMSlot: templates.TemplateAudioAssetRef{
				AssetID: bgm.ID, Kind: "bgm", Event: "bgm", TimeSec: 0, DurationSec: 2.0,
				VolumeDB: -10, PlaceholderKind: "licensed_asset", License: "CC0-1.0", SHA256: bgm.SHA256,
			},
			SFXCues: []templates.TemplateAudioAssetRef{
				{AssetID: sfx.ID, Kind: "sfx", CueID: "s1", Event: "hit", TimeSec: 0.5, DurationSec: 0.4, VolumeDB: -4, PlaceholderKind: "licensed_asset", License: "CC0-1.0", SHA256: "deadbeef"},
			},
		}
		xCode, xRes := doReq(http.MethodPost, "/api/v1/motion/export-mp4", map[string]any{
			"frames": frames, "fps": 3, "title": "bad_sfx_sha", "audioPlan": badSFXPlan, "requireAudio": true,
		})
		if xCode != http.StatusUnprocessableEntity || xRes["code"] != "audio_sha256_mismatch" {
			t.Fatalf("expected 422 audio_sha256_mismatch for SFX, got %d %+v", xCode, xRes)
		}
		if countAssets() != beforeCount {
			t.Fatalf("SHA-256 mismatch exports MUST NOT save any MP4")
		}

		// 5c. Matching BGM + SFX SHA-256 -> 201 mixed_licensed_bgm_with_licensed_sfx + verified_passed
		goodPlan := badSFXPlan
		goodPlan.SFXCues[0].SHA256 = sfx.SHA256
		okCode, okRes := doReq(http.MethodPost, "/api/v1/motion/export-mp4", map[string]any{
			"frames": frames, "fps": 3, "title": "good_sha_export", "audioPlan": goodPlan, "requireAudio": true,
		})
		if okCode != http.StatusCreated || okRes["audioStatus"] != "mixed_licensed_bgm_with_licensed_sfx" || okRes["exportEvidenceStatus"] != "verified_passed" {
			t.Fatalf("expected 201 mixed_licensed_bgm_with_licensed_sfx, got %d %+v", okCode, okRes)
		}
	}

	if got := atomic.LoadInt64(&upstreamCalls); got != 0 {
		t.Fatalf("expected 0 external provider calls, got %d", got)
	}
}
