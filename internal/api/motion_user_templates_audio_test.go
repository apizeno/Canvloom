package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/motion/templates"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

func makeSmallPNGDataURL(t *testing.T, c color.RGBA) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 64, 36))
	for y := 0; y < 36; y++ {
		for x := 0; x < 64; x++ {
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png encode: %v", err)
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func TestUserTemplatesLicensedAudioGovernanceAndFFprobeExport(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not available")
	}
	if _, err := exec.LookPath("ffprobe"); err != nil {
		t.Skip("ffprobe not available")
	}

	ctx := context.Background()
	dataDir := t.TempDir()
	assetsDir := filepath.Join(dataDir, "assets")
	db, err := sqlite.Open(ctx, filepath.Join(dataDir, "test.db"))
	if err != nil {
		t.Fatalf("sqlite open: %v", err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("sqlite migrate: %v", err)
	}

	creds, err := credential.NewStore(db, dataDir, "")
	if err != nil {
		t.Fatalf("cred store: %v", err)
	}
	assetSvc := asset.NewService(db, assetsDir)
	routerEng := NewRouter(config.Config{Env: "test", DataDir: dataDir, AssetsDir: assetsDir}, db, creds, nil)

	postExport := func(body map[string]any) (int, map[string]any) {
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/export-mp4", bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}

	countAssets := func() int {
		var n int
		_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM assets`).Scan(&n)
		return n
	}

	frame := makeSmallPNGDataURL(t, color.RGBA{R: 36, G: 13, B: 45, A: 255})
	frames24 := make([]string, 24)
	for i := range frames24 {
		frames24[i] = frame
	}

	// 1. Verify BOTH user templates' official MIT AudioPlans pass FFmpeg + FFprobe fail-closed export
	//    with audioStatus=mixed_licensed_audio & exportEvidenceStatus=verified_passed
	for _, tplSpec := range []templates.TemplateSpec{
		templates.StarRainNewYearSpec(),
		templates.ChristmasCodeLetterSpec(),
	} {
		frames96 := make([]string, 96)
		for i := range frames96 {
			frames96[i] = frame
		}
		plan := tplSpec.AudioPlan
		plan.BGMSlot.DurationSec = 4.0
		plan.BGMSlot.FadeOutSec = 0.4
		trimmedCues := make([]templates.TemplateAudioAssetRef, 0)
		for _, c := range plan.SFXCues {
			if c.TimeSec+c.DurationSec <= 4.0 {
				trimmedCues = append(trimmedCues, c)
			}
		}
		plan.SFXCues = trimmedCues

		code, res := postExport(map[string]any{
			"title":        tplSpec.TemplateID + "_licensed_test",
			"fps":          24,
			"width":        64,
			"height":       36,
			"frames":       frames96,
			"requireAudio": true,
			"audioPlan":    plan,
		})
		if code != http.StatusCreated {
			t.Fatalf("%s export failed: HTTP %d %+v", tplSpec.TemplateID, code, res)
		}
		if res["audioStatus"] != "mixed_licensed_audio" && res["audioStatus"] != "mixed_licensed_bgm_with_licensed_sfx" {
			t.Fatalf("%s expected licensed audioStatus (mixed_licensed_audio or mixed_licensed_bgm_with_licensed_sfx), got %v", tplSpec.TemplateID, res["audioStatus"])
		}
		if res["exportEvidenceStatus"] != "verified_passed" {
			t.Fatalf("%s expected exportEvidenceStatus=verified_passed, got %v", tplSpec.TemplateID, res["exportEvidenceStatus"])
		}
		if res["syntheticSfxCount"] != float64(0) {
			t.Fatalf("%s expected syntheticSfxCount=0, got %v", tplSpec.TemplateID, res["syntheticSfxCount"])
		}
	}

	// 2. Negative: Tampered SHA-256 on builtin:user_templates WAV MUST fail-closed (HTTP 422, no MP4 saved)
	beforeBad := countAssets()
	badPlan := templates.StarRainNewYearSpec().AudioPlan
	badPlan.BGMSlot.SHA256 = "0000000000000000000000000000000000000000000000000000000000000000"
	badPlan.SFXCues = nil
	code, res := postExport(map[string]any{
		"title":        "tampered_sha_reject",
		"fps":          24,
		"width":        64,
		"height":       36,
		"frames":       frames24,
		"requireAudio": true,
		"audioPlan":    badPlan,
	})
	if code != http.StatusUnprocessableEntity {
		t.Fatalf("expected HTTP 422 for tampered builtin audio SHA-256, got %d %+v", code, res)
	}
	if countAssets() != beforeBad {
		t.Fatalf("failed tampered-SHA export must not save MP4 asset")
	}

	// 3. Negative: SQLite audio asset with license="license_unknown" MUST fail-closed (HTTP 422, no MP4 saved)
	wavBytes, err := os.ReadFile(filepath.Join("..", "..", "frontend", "public", "motion", "audio", "user_templates", "star_rain_newyear", "countdown.wav"))
	if err != nil {
		t.Fatalf("read countdown.wav: %v", err)
	}
	wavSum := sha256.Sum256(wavBytes)
	wavSHA := hex.EncodeToString(wavSum[:])

	unkMeta, err := assetSvc.SaveFromBytes(ctx, wavBytes, "unknown_lic.wav", "audio/wav", "user_upload")
	if err != nil {
		t.Fatalf("save license_unknown audio: %v", err)
	}
	if err := assetSvc.SetGovernance(ctx, asset.AssetGovernance{
		AssetID:    unkMeta.ID,
		UsageClass: asset.UsageProductionAsset,
		OriginKind: asset.OriginUserUpload,
		License:    "license_unknown",
		Verified:   true,
	}); err != nil {
		t.Fatalf("set gov license_unknown: %v", err)
	}
	beforeUnk := countAssets()
	unkCode, unkRes := postExport(map[string]any{
		"title":        "license_unknown_reject",
		"fps":          24,
		"width":        64,
		"height":       36,
		"frames":       frames24,
		"requireAudio": true,
		"audioPlan": map[string]any{
			"bgmSlot": map[string]any{
				"assetId":         unkMeta.ID,
				"kind":            "bgm",
				"event":           "start",
				"timeSec":         0.0,
				"durationSec":     1.0,
				"volumeDb":        -6,
				"placeholderKind": "licensed_asset",
				"license":         "license_unknown",
				"sha256":          wavSHA,
			},
			"sfxCues": []any{},
		},
	})
	if unkCode != http.StatusUnprocessableEntity {
		t.Fatalf("expected HTTP 422 for license_unknown audio asset, got %d %+v", unkCode, unkRes)
	}
	if countAssets() != beforeUnk {
		t.Fatalf("license_unknown rejected export must not save MP4 asset")
	}

	// 4. Positive: SQLite production_asset with verified=true, license=MIT & matching triple SHA-256 PASSES!
	govMeta, err := assetSvc.SaveFromBytes(ctx, wavBytes, "governed_mit.wav", "audio/wav", "user_upload")
	if err != nil {
		t.Fatalf("save governed MIT audio: %v", err)
	}
	if err := assetSvc.SetGovernance(ctx, asset.AssetGovernance{
		AssetID:    govMeta.ID,
		UsageClass: asset.UsageProductionAsset,
		OriginKind: asset.OriginUserUpload,
		License:    "MIT",
		Verified:   true,
	}); err != nil {
		t.Fatalf("set gov MIT: %v", err)
	}
	okCode, okRes := postExport(map[string]any{
		"title":        "governed_sqlite_mit_pass",
		"fps":          24,
		"width":        64,
		"height":       36,
		"frames":       frames24,
		"requireAudio": true,
		"audioPlan": map[string]any{
			"bgmSlot": map[string]any{
				"assetId":         govMeta.ID,
				"kind":            "bgm",
				"event":           "start",
				"timeSec":         0.0,
				"durationSec":     1.0,
				"volumeDb":        -6,
				"placeholderKind": "licensed_asset",
				"license":         "MIT",
				"sha256":          wavSHA,
			},
			"sfxCues": []any{},
		},
	})
	if okCode != http.StatusCreated || okRes["audioStatus"] != "mixed_licensed_audio" || okRes["exportEvidenceStatus"] != "verified_passed" {
		t.Fatalf("expected 201 mixed_licensed_audio + verified_passed for governed SQLite MIT WAV, got %d %+v", okCode, okRes)
	}
}
