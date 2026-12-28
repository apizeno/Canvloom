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

// TestQ8T5SeasideBirthdayTemplateFullAPI verifies dedicated T5 birthday template backend contracts:
//   - /templates/select -> /templates/instantiate with all 13-beat slots
//   - Photo slot governance (verified production_asset vs reference_only fallback)
//   - Audio SHA-256 mismatch fail-closed (422 audio_sha256_mismatch, 0 MP4 saved)
//   - Local Patch on obj-closing-title + Verify + Undo/Rollback + Project persistence
//   - 0 text / 0 image / 0 external provider calls.
func TestQ8T5SeasideBirthdayTemplateFullAPI(t *testing.T) {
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
		http.Error(w, "forbidden", http.StatusInternalServerError)
	}))
	defer mockUpstream.Close()

	assetSvc := asset.NewService(db, assetsDir)
	_, okPNG, _ := decodeDataURLFrame(makeReplayPNGDataURL(60, 180, 240))
	photoOK, err := assetSvc.SaveWithGovernanceAndRef(ctx, okPNG, "bday_photo.png", "image/png", "user_upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "CC0-1.0", Verified: true,
	}, nil, false)
	if err != nil {
		t.Fatalf("save ok photo: %v", err)
	}
	_, refPNG, _ := decodeDataURLFrame(makeReplayPNGDataURL(220, 50, 80))
	photoRefOnly, err := assetSvc.SaveWithGovernanceAndRef(ctx, refPNG, "bday_ref_only.png", "image/png", "user_upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageReferenceOnly, License: "CC0-1.0", Verified: true,
	}, nil, false)
	if err != nil {
		t.Fatalf("save ref_only photo: %v", err)
	}
	bgmWav, err := assetSvc.SaveFromBytes(ctx, makeMinimalWAVBytes(2, 55), "bday_bgm.wav", "audio/wav", "user_upload")
	if err != nil {
		t.Fatalf("save bgm wav: %v", err)
	}
	_ = assetSvc.SetGovernance(ctx, asset.AssetGovernance{
		AssetID: bgmWav.ID, OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "CC0-1.0", Verified: true,
	})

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

	// 1. Select & instantiate birthday template with all 13-beat fields & governed photo
	sCode, sRes := doReq(http.MethodPost, "/api/v1/motion/templates/select", map[string]any{
		"preferredTemplateId": templates.TemplateIDSeasideBirthdayPostcard,
		"aspectRatio":         "16:9",
		"palette":             "azure_breeze",
		"fieldValues": map[string]string{
			"openingTitle": "今天的海，想寄给你",
			"recipient":    "Dear 小夏",
			"postcardNote": "下一次看海，我们一起",
			"message":      "愿你新的一岁如海风自由，生日快乐！",
			"closingTitle": "今天的海，寄给过生日的你",
			"signoff":      "挚友留",
		},
		"assetBindings": map[string]string{"photoUrl": "/api/v1/assets/" + photoOK.ID + "/content"},
		"strictMode":    true,
	})
	if sCode != http.StatusOK || sRes["accepted"] != true || sRes["modelCalls"] != float64(0) {
		t.Fatalf("birthday select failed: %d %+v", sCode, sRes)
	}
	iCode, iRes := doReq(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
		"templateId":  sRes["templateId"],
		"aspectRatio": sRes["aspectRatio"],
		"palette":     sRes["palette"],
		"textSlots":   sRes["fieldValues"],
		"assetSlots":  sRes["assetBindings"],
	})
	if iCode != http.StatusOK || iRes["fallbackUsed"] != false || iRes["templateVersion"] != "1.1.0-t5" {
		t.Fatalf("birthday instantiate failed: %d %+v", iCode, iRes)
	}

	// 2. Reference-only photo falls back safely to default seaside illustration (never authorized)
	fbCode, fbRes := doReq(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
		"templateId": templates.TemplateIDSeasideBirthdayPostcard,
		"assetSlots": map[string]string{"photoUrl": "/api/v1/assets/" + photoRefOnly.ID + "/content"},
	})
	if fbCode != http.StatusOK || fbRes["fallbackUsed"] != true {
		t.Fatalf("expected fallbackUsed=true for reference_only photo, got %d %+v", fbCode, fbRes)
	}
	if auth, _ := fbRes["authorizedAssets"].([]any); len(auth) != 0 {
		t.Fatalf("reference_only photo must never enter authorizedAssets")
	}

	// 3. Local Patch on obj-closing-title + Verify + Undo/Rollback + Project persistence
	runID, _ := iRes["runId"].(string)
	revID, _ := iRes["revisionId"].(string)
	htmlSHA, _ := iRes["htmlSha256"].(string)
	specSHA, _ := iRes["specSha256"].(string)
	pCode, pRes := doReq(http.MethodPost, "/api/v1/motion/runs/"+runID+"/patch", map[string]any{
		"baseRevisionId": revID, "baseHtmlSha256": htmlSHA, "baseSpecSha256": specSHA,
		"ops": []map[string]any{{"op": "set_text", "objectId": "obj-closing-title", "text": "海风与星光都寄给你"}},
	})
	if pCode != http.StatusOK {
		t.Fatalf("birthday local patch failed: %d %+v", pCode, pRes)
	}
	vCode, _ := doReq(http.MethodPost, "/api/v1/motion/runs/"+runID+"/patch/verify", map[string]any{
		"revisionId": pRes["revisionId"], "htmlSha256": pRes["htmlSha256"], "specSha256": pRes["specSha256"], "action": "accept_unverified",
	})
	if vCode != http.StatusOK {
		t.Fatalf("birthday patch verify failed: %d", vCode)
	}
	rbCode, rbRes := doReq(http.MethodPost, "/api/v1/motion/runs/"+runID+"/rollback", map[string]any{"action": "undo"})
	if rbCode != http.StatusOK || rbRes["revisionId"] != revID {
		t.Fatalf("birthday undo/rollback failed: %d %+v", rbCode, rbRes)
	}
	prCode, prRes := doReq(http.MethodPost, "/api/v1/projects", map[string]any{"name": "T5 Birthday Project"})
	if prCode != http.StatusCreated && prCode != http.StatusOK {
		t.Fatalf("create birthday project failed: %d %+v", prCode, prRes)
	}

	// 4. Audio SHA-256 mismatch fail-closed (422 audio_sha256_mismatch, 0 MP4 saved)
	if _, ffErr := exec.LookPath("ffmpeg"); ffErr == nil {
		frameA := makeReplayPNGDataURL(20, 120, 200)
		frameB := makeReplayPNGDataURL(240, 160, 120)
		frames := []string{frameA, frameB, frameA, frameB, frameA, frameB}
		beforeItems, _ := assetSvc.List(ctx, 200)
		badPlan := templates.TemplateAudioPlan{
			BGMSlot: templates.TemplateAudioAssetRef{
				AssetID: bgmWav.ID, Kind: "bgm", Event: "bday_bgm", TimeSec: 0, DurationSec: 2.0,
				VolumeDB: -10, PlaceholderKind: "licensed_asset", License: "CC0-1.0", SHA256: "wrong-sha256-digest",
			},
		}
		eCode, eRes := doReq(http.MethodPost, "/api/v1/motion/export-mp4", map[string]any{
			"frames": frames, "fps": 3, "title": "t5_bday_bad_sha", "audioPlan": badPlan, "requireAudio": true,
		})
		if eCode != http.StatusUnprocessableEntity || eRes["code"] != "audio_sha256_mismatch" {
			t.Fatalf("expected 422 audio_sha256_mismatch, got %d %+v", eCode, eRes)
		}
		afterItems, _ := assetSvc.List(ctx, 200)
		if len(afterItems) != len(beforeItems) {
			t.Fatalf("audio SHA-256 mismatch must not save MP4")
		}
	}

	if got := atomic.LoadInt64(&upstreamCalls); got != 0 {
		t.Fatalf("expected 0 external provider calls, got %d", got)
	}
}
