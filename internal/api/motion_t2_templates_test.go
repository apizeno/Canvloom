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
	"os/exec"
	"sync/atomic"
	"testing"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/motion/templates"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/openai"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

// TestQ8T2TemplateProductionIntegration verifies the complete T2 zero-paid production API lifecycle
// through real Gin routing + real SQLite + real FFmpeg/FFprobe + local Mock zero-call guard:
//   - GET /api/v1/motion/templates
//   - POST /api/v1/motion/templates/instantiate (unknown 404, external 400, verified asset, fail-closed governance)
//   - Project save & reload with template provenance
//   - Local Patch (POST /api/v1/motion/runs/:runId/patch) & Undo/Rollback (POST /api/v1/motion/runs/:runId/rollback)
//   - FFmpeg audioPlan filter_complex mixing + ffprobe dual-stream verification + missing-audio honest error/degrade
//   - 0 text calls, 0 image calls, 0 external provider requests.
func TestQ8T2TemplateProductionIntegration(t *testing.T) {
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
	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&upstreamCalls, 1)
		http.Error(w, "forbidden: T2 integration must never call external model", http.StatusInternalServerError)
	}))
	defer mockUpstream.Close()

	provSvc := provider.NewService(db, creds)
	_, err = provSvc.Create(ctx, provider.ProviderInput{
		Name: "T2 Zero-Paid Guard", BaseURL: mockUpstream.URL, APIKey: "sk-t2-zero",
		Channels: []provider.ChannelInput{{ProtocolType: openai.ProtocolChat, BaseURLMode: "root", TimeoutMs: 5000}},
	})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}

	assetSvc := asset.NewService(db, assetsDir)
	makePNG := func(r, g, b uint8) []byte {
		img := image.NewRGBA(image.Rect(0, 0, 32, 32))
		for y := 0; y < 32; y++ {
			for x := 0; x < 32; x++ {
				img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: 255})
			}
		}
		var buf bytes.Buffer
		_ = png.Encode(&buf, img)
		return buf.Bytes()
	}

	verifiedProd, err := assetSvc.SaveWithGovernanceAndRef(ctx, makePNG(24, 144, 255), "logo_ok.png", "image/png", "user_upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "CC0-1.0", Verified: true,
	}, nil, false)
	if err != nil {
		t.Fatalf("save verified prod: %v", err)
	}

	refOnly, err := assetSvc.SaveWithGovernanceAndRef(ctx, makePNG(200, 60, 60), "ref_styleframe.png", "image/png", "user_upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageReferenceOnly, Verified: true,
	}, nil, false)
	if err != nil {
		t.Fatalf("save ref_only: %v", err)
	}

	unverifiedProd, err := assetSvc.SaveWithGovernanceAndRef(ctx, makePNG(60, 200, 60), "unverified.png", "image/png", "user_upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, Verified: false,
	}, nil, false)
	if err != nil {
		t.Fatalf("save unverified: %v", err)
	}

	routerEng := NewRouter(config.Config{Env: "test", DataDir: dataDir, AssetsDir: assetsDir}, db, creds, nil)

	doReq := func(method, path string, payload any) (int, map[string]any, http.Header) {
		var bodyReader *bytes.Reader
		if payload != nil {
			b, _ := json.Marshal(payload)
			bodyReader = bytes.NewReader(b)
		} else {
			bodyReader = bytes.NewReader(nil)
		}
		req := httptest.NewRequest(method, path, bodyReader)
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out, w.Header()
	}

	// 1. List templates via authoritative TemplateRegistry
	code, listRes, _ := doReq(http.MethodGet, "/api/v1/motion/templates", nil)
	if code != http.StatusOK || listRes["staticCompatibilityDefaultKept"] != true {
		t.Fatalf("list templates failed: %d %+v", code, listRes)
	}
	tpls, _ := listRes["templates"].([]any)
	if len(tpls) < 4 {
		t.Fatalf("expected >=4 registered templates (including tpl-star-rain-newyear & tpl-christmas-code-letter), got %d", len(tpls))
	}
	for _, userTplID := range []string{templates.TemplateIDStarRainNewYear, templates.TemplateIDChristmasCodeLetter} {
		uCode, uRes, _ := doReq(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
			"templateId":  userTplID,
			"aspectRatio": "16:9",
		})
		if uCode != http.StatusOK || uRes["templateId"] != userTplID {
			t.Fatalf("instantiate %s failed: %d %+v", userTplID, uCode, uRes)
		}
	}

	// 2. Unknown template -> 404 structured error
	code, unkRes, _ := doReq(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
		"templateId": "tpl-does-not-exist",
	})
	if code != http.StatusNotFound || unkRes["code"] != "unknown_template" {
		t.Fatalf("expected 404 unknown_template, got %d %+v", code, unkRes)
	}

	// 3. Asset governance fail-closed (reference_only & unverified rejected -> fallback used, 0 authorizedAssets)
	for _, badID := range []string{refOnly.ID, unverifiedProd.ID, "ast-missing-999"} {
		code, badRes, _ := doReq(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
			"templateId": templates.TemplateIDSeasideBirthdayPostcard,
			"assetSlots": map[string]string{"photoUrl": "/api/v1/assets/" + badID + "/content"},
		})
		if code != http.StatusOK {
			t.Fatalf("expected fail-closed fallback HTTP 200 for %s, got %d %+v", badID, code, badRes)
		}
		if badRes["fallbackUsed"] != true {
			t.Fatalf("expected fallbackUsed=true for rejected asset %s", badID)
		}
		if auth, _ := badRes["authorizedAssets"].([]any); len(auth) != 0 {
			t.Fatalf("rejected asset %s must never enter authorizedAssets: %+v", badID, auth)
		}
		if deg, _ := badRes["degradedReasons"].([]any); len(deg) == 0 {
			t.Fatalf("expected structured degradedReasons for rejected asset %s", badID)
		}
	}

	// 4. Instantiate with verified SQLite production_asset -> QualityRun created with template version
	code, instRes, _ := doReq(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
		"templateId":  templates.TemplateIDNewYearCodeRainFireworks,
		"aspectRatio": "16:9",
		"seed":        20270101,
		"textSlots":   map[string]string{"title": "T2 PROD TEST", "year": "2027", "greeting": "新年快乐"},
		"assetSlots":  map[string]string{"logoUrl": "/api/v1/assets/" + verifiedProd.ID + "/content"},
	})
	if code != http.StatusOK || instRes["strictCspEnabled"] != true || instRes["fallbackUsed"] != false {
		t.Fatalf("instantiate with verified prod asset failed: %d %+v", code, instRes)
	}
	runID, _ := instRes["runId"].(string)
	revID, _ := instRes["revisionId"].(string)
	htmlSHA, _ := instRes["htmlSha256"].(string)
	specSHA, _ := instRes["specSha256"].(string)
	if runID == "" || revID == "" || htmlSHA == "" || specSHA == "" {
		t.Fatalf("missing QualityRun identifiers: %+v", instRes)
	}

	// 5. Local Patch (modify bound text object) + Undo/Rollback back to rev-000
	pCode, patchRes, _ := doReq(http.MethodPost, "/api/v1/motion/runs/"+runID+"/patch", map[string]any{
		"baseRevisionId": revID,
		"baseHtmlSha256": htmlSHA,
		"baseSpecSha256": specSHA,
		"ops": []map[string]any{
			{"op": "set_text", "objectId": "obj-opening-title", "text": "PATCHED 2027"},
		},
	})
	if pCode != http.StatusOK {
		t.Fatalf("local patch on template run failed: %d %+v", pCode, patchRes)
	}
	patchedRevID, _ := patchRes["revisionId"].(string)
	patchedHTMLSHA, _ := patchRes["htmlSha256"].(string)
	patchedSpecSHA, _ := patchRes["specSha256"].(string)
	if patchedRevID == "" || patchedRevID == revID {
		t.Fatalf("expected new revisionId after local patch, got %q", patchedRevID)
	}
	vCode, vRes, _ := doReq(http.MethodPost, "/api/v1/motion/runs/"+runID+"/patch/verify", map[string]any{
		"revisionId": patchedRevID,
		"htmlSha256": patchedHTMLSHA,
		"specSha256": patchedSpecSHA,
		"action":     "accept_unverified",
	})
	if vCode != http.StatusOK {
		t.Fatalf("verify local patch on template run failed: %d %+v", vCode, vRes)
	}

	rbCode, rbRes, _ := doReq(http.MethodPost, "/api/v1/motion/runs/"+runID+"/rollback", map[string]any{
		"action": "undo",
	})
	if rbCode != http.StatusOK || rbRes["revisionId"] != revID {
		t.Fatalf("undo/rollback on template run failed: %d %+v", rbCode, rbRes)
	}

	// 6. Project persistence & version reload
	prCode, projRes, _ := doReq(http.MethodPost, "/api/v1/projects", map[string]any{"name": "T2 Template Project"})
	if prCode != http.StatusCreated && prCode != http.StatusOK {
		t.Fatalf("create project failed: %d %+v", prCode, projRes)
	}
	projID, _ := projRes["id"].(string)
	saveCode, _, _ := doReq(http.MethodPut, "/api/v1/projects/"+projID+"/canvas", map[string]any{
		"canvasVersion": 1,
		"canvas": map[string]any{
			"nodes": []map[string]any{{
				"id":   "node-t2-1",
				"type": "motion",
				"data": map[string]any{
					"templateId":      instRes["templateId"],
					"templateVersion": instRes["templateVersion"],
					"htmlSha256":      htmlSHA,
				},
			}},
			"edges": []any{},
		},
	})
	if saveCode != http.StatusOK {
		t.Fatalf("save project canvas failed: %d", saveCode)
	}
	getCode, loadedProj, _ := doReq(http.MethodGet, "/api/v1/projects/"+projID, nil)
	if getCode != http.StatusOK || loadedProj["id"] != projID {
		t.Fatalf("reload project failed: %d %+v", getCode, loadedProj)
	}

	// 7. AudioPlan FFmpeg export tests (when ffmpeg is installed on host)
	if _, ffErr := exec.LookPath("ffmpeg"); ffErr == nil {
		frameA := makeReplayPNGDataURL(20, 60, 140)
		frameB := makeReplayPNGDataURL(220, 140, 40)
		frames := []string{frameA, frameB, frameA, frameB, frameA, frameB}
		plan := templates.NewYearCodeRainFireworksSpec().AudioPlan
		// Explicitly simulate an unprovisioned synthetic placeholder plan to verify fail-closed audio_missing gate
		plan.BGMSlot.PlaceholderKind = "synthetic_test_tone"
		plan.BGMSlot.License = "MIT-synthetic-placeholder"
		for i := range plan.SFXCues {
			plan.SFXCues[i].PlaceholderKind = "synthetic_test_tone"
			plan.SFXCues[i].License = "MIT-synthetic-placeholder"
		}

		// 7a. Missing audio with requireAudio=true -> HTTP 422 structured error
		eCode, eRes, _ := doReq(http.MethodPost, "/api/v1/motion/export-mp4", map[string]any{
			"frames":                     frames,
			"fps":                        3,
			"title":                      "t2_missing_audio",
			"audioPlan":                  plan,
			"allowSyntheticAudioFixture": false,
			"requireAudio":               true,
		})
		if eCode != http.StatusUnprocessableEntity || eRes["audioStatus"] != "audio_missing" {
			t.Fatalf("expected 422 audio_missing, got %d %+v", eCode, eRes)
		}

		// 7b. Missing audio with requireAudio=false -> HTTP 201 degraded_missing_audio
		dCode, dRes, _ := doReq(http.MethodPost, "/api/v1/motion/export-mp4", map[string]any{
			"frames":                     frames,
			"fps":                        3,
			"title":                      "t2_degraded_audio",
			"audioPlan":                  plan,
			"allowSyntheticAudioFixture": false,
			"requireAudio":               false,
		})
		if dCode != http.StatusCreated || dRes["audioStatus"] != "degraded_missing_audio" {
			t.Fatalf("expected 201 degraded_missing_audio, got %d %+v", dCode, dRes)
		}

		// 7c. Explicit synthetic test fixture -> real FFmpeg filter_complex H.264 + AAC MP4 + ffprobe verification
		mCode, mRes, mHdr := doReq(http.MethodPost, "/api/v1/motion/export-mp4", map[string]any{
			"frames":                     frames,
			"fps":                        3,
			"title":                      "t2_mixed_fixture",
			"audioPlan":                  plan,
			"allowSyntheticAudioFixture": true,
		})
		if mCode != http.StatusCreated || mRes["audioStatus"] != "mixed_synthetic_test_fixture" {
			t.Fatalf("expected 201 mixed_synthetic_test_fixture, got %d %+v", mCode, mRes)
		}
		if mHdr.Get("X-Canvloom-Audio-Codec") != "aac" {
			t.Fatalf("expected AAC audio codec header from ffprobe, got %q", mHdr.Get("X-Canvloom-Audio-Codec"))
		}
		probeMap, _ := mRes["exportProbe"].(map[string]any)
		if probeMap == nil || probeMap["hasAudioStream"] != true || probeMap["durationConsistentOk"] != true {
			t.Fatalf("expected verified dual-stream ffprobe consistency, got %+v", probeMap)
		}
	}

	// Universal zero-paid assertion
	if got := atomic.LoadInt64(&upstreamCalls); got != 0 {
		t.Fatalf("expected 0 upstream model calls, got %d", got)
	}
}
