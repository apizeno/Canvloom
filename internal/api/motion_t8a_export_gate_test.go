package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"testing"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/motion/templates"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

// TestT8A03ExportToleranceBoundaryContract verifies the 0.15s template duration delta gate,
// the explicit 0.35s legacy single-audio compatibility contract, and silent video compatibility.
func TestT8A03ExportToleranceBoundaryContract(t *testing.T) {
	// 1. Template strict 0.15s boundary (P2-01 raw unrounded comparison):
	//    0.1500s PASS; 0.1504s FAIL (would have passed if rounded to 0.150s first!); 0.151s FAIL; 0.250s FAIL.
	pass150, fail150 := EvaluateExportProbeGate(
		[]byte(`{"streams":[{"codec_type":"video","codec_name":"h264","width":960,"height":540,"duration":"10.000"},{"codec_type":"audio","codec_name":"aac","duration":"10.150"}]}`),
		nil, true, "aac",
	)
	if fail150 != nil || !pass150.Verified || !pass150.DurationConsistentOK || pass150.ExportToleranceMode != "template_strict_0.15s" {
		t.Fatalf("expected 0.1500s delta PASS under template_strict_0.15s, got sum=%+v fail=%+v", pass150, fail150)
	}

	failSum1504, fail1504 := EvaluateExportProbeGate(
		[]byte(`{"streams":[{"codec_type":"video","codec_name":"h264","width":960,"height":540,"duration":"10.0000"},{"codec_type":"audio","codec_name":"aac","duration":"10.1504"}]}`),
		nil, true, "aac",
	)
	if fail1504 == nil || fail1504.Code != "audio_video_duration_mismatch" || failSum1504.Verified || failSum1504.DurationConsistentOK {
		t.Fatalf("P2-01: raw delta 0.1504s MUST FAIL 0.15s gate (must NOT pass via rounding to 0.150s), got sum=%+v fail=%+v", failSum1504, fail1504)
	}

	failSum151, fail151 := EvaluateExportProbeGate(
		[]byte(`{"streams":[{"codec_type":"video","codec_name":"h264","width":960,"height":540,"duration":"10.000"},{"codec_type":"audio","codec_name":"aac","duration":"10.151"}]}`),
		nil, true, "aac",
	)
	if fail151 == nil || fail151.Code != "audio_video_duration_mismatch" || failSum151.Verified || failSum151.DurationConsistentOK {
		t.Fatalf("expected 0.151s delta FAIL under template_strict_0.15s, got sum=%+v fail=%+v", failSum151, fail151)
	}

	failSum250, fail250 := EvaluateExportProbeGate(
		[]byte(`{"streams":[{"codec_type":"video","codec_name":"h264","width":960,"height":540,"duration":"10.000"},{"codec_type":"audio","codec_name":"aac","duration":"9.750"}]}`),
		nil, true, "aac",
	)
	if fail250 == nil || fail250.Code != "audio_video_duration_mismatch" || failSum250.Verified {
		t.Fatalf("expected 0.250s delta FAIL under template_strict_0.15s, got sum=%+v fail=%+v", failSum250, fail250)
	}

	// 2. Explicit legacy single-audio compatibility mode (0.35s): 0.250s PASS, 0.360s FAIL
	legPass, legFail := EvaluateExportProbeGateWithTolerance(
		[]byte(`{"streams":[{"codec_type":"video","codec_name":"h264","width":960,"height":540,"duration":"10.000"},{"codec_type":"audio","codec_name":"aac","duration":"9.750"}]}`),
		nil, true, "aac", LegacySingleAudioDurationToleranceSec, "legacy_single_audio_0.35s",
	)
	if legFail != nil || !legPass.Verified || legPass.ExportToleranceMode != "legacy_single_audio_0.35s" {
		t.Fatalf("expected 0.250s PASS under legacy_single_audio_0.35s, got sum=%+v fail=%+v", legPass, legFail)
	}

	legFailSum, legFail360 := EvaluateExportProbeGateWithTolerance(
		[]byte(`{"streams":[{"codec_type":"video","codec_name":"h264","width":960,"height":540,"duration":"10.000"},{"codec_type":"audio","codec_name":"aac","duration":"9.640"}]}`),
		nil, true, "aac", LegacySingleAudioDurationToleranceSec, "legacy_single_audio_0.35s",
	)
	if legFail360 == nil || legFail360.Code != "audio_video_duration_mismatch" || legFailSum.Verified {
		t.Fatalf("expected 0.360s FAIL even under legacy_single_audio_0.35s, got sum=%+v fail=%+v", legFailSum, legFail360)
	}

	// 3. Silent video compatibility
	silSum, silFail := EvaluateExportProbeGate(
		[]byte(`{"streams":[{"codec_type":"video","codec_name":"h264","width":960,"height":540,"duration":"4.000"}]}`),
		nil, false, "",
	)
	if silFail != nil || !silSum.Verified || silSum.ExportToleranceMode != "silent_video" || silSum.HasAudioStream {
		t.Fatalf("expected silent_video PASS, got sum=%+v fail=%+v", silSum, silFail)
	}
}

// TestT8A03RealFFmpegExportGateAndZeroArtifactOnFailure verifies real H.264/AAC MP4 export,
// silent export compatibility, and zero persisted assets on 0.15s violation / missing FFprobe /
// missing audio stream / invalid audio asset.
func TestT8A03RealFFmpegExportGateAndZeroArtifactOnFailure(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed in test environment")
	}
	if _, err := exec.LookPath("ffprobe"); err != nil {
		t.Skip("ffprobe not installed in test environment")
	}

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

	validAudio, err := assetSvc.SaveFromBytes(ctx, makeMinimalWAVBytes(2, 7), "valid_t8a03.wav", "audio/wav", "user_upload")
	if err != nil {
		t.Fatalf("save valid audio: %v", err)
	}
	if err := assetSvc.SetGovernance(ctx, asset.AssetGovernance{
		AssetID: validAudio.ID, OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "CC0-1.0", Verified: true,
	}); err != nil {
		t.Fatalf("set valid audio gov: %v", err)
	}

	invalidLicAudio, err := assetSvc.SaveFromBytes(ctx, makeMinimalWAVBytes(2, 8), "bad_lic.wav", "audio/wav", "user_upload")
	if err != nil {
		t.Fatalf("save bad_lic audio: %v", err)
	}
	if err := assetSvc.SetGovernance(ctx, asset.AssetGovernance{
		AssetID: invalidLicAudio.ID, OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "license_unknown", Verified: true,
	}); err != nil {
		t.Fatalf("set bad_lic gov: %v", err)
	}

	frames := make([]string, 24)
	for i := range frames {
		frames[i] = makeReplayPNGDataURL(uint8(20+i*5), 80, 180)
	}

	postExport := func(payload map[string]any) (int, map[string]any) {
		b, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/export-mp4", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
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

	// 1. Real H.264/AAC template export with independent real FFprobe -> 201, delta <= 0.15s, template_strict_0.15s
	codeOK, resOK := postExport(map[string]any{
		"title":        "t8a03_real_template_export",
		"fps":          24,
		"frames":       frames,
		"requireAudio": true,
		"audioPlan": templates.TemplateAudioPlan{
			BGMSlot: templates.TemplateAudioAssetRef{
				AssetID: validAudio.ID, Kind: "bgm", Event: "bgm", TimeSec: 0, DurationSec: 1.0,
				FadeInSec: 0.05, FadeOutSec: 0.1, VolumeDB: -10, PlaceholderKind: "licensed_asset",
				License: "CC0-1.0", SHA256: validAudio.SHA256,
			},
		},
	})
	if codeOK != http.StatusCreated || resOK["exportEvidenceStatus"] != "verified_passed" {
		t.Fatalf("real template H.264/AAC export failed: %d %+v", codeOK, resOK)
	}
	probeMap, _ := resOK["exportProbe"].(map[string]any)
	if probeMap["exportToleranceMode"] != "template_strict_0.15s" || probeMap["durationConsistentOk"] != true {
		t.Fatalf("expected template_strict_0.15s verified probe, got %+v", probeMap)
	}
	if delta, _ := probeMap["durationDeltaSec"].(float64); delta > 0.15 {
		t.Fatalf("real export audio/video delta %.3fs exceeded 0.15s", delta)
	}

	// 2. Existing silent work export compatibility -> 201
	silCode, silRes := postExport(map[string]any{
		"title":  "t8a03_silent_compat",
		"fps":    24,
		"frames": frames,
	})
	if silCode != http.StatusCreated || silRes["id"] == "" {
		t.Fatalf("silent video export compatibility broken: %d %+v", silCode, silRes)
	}

	// 3. Invalid audio asset (license_unknown) -> 422, ZERO persisted assets
	beforeFail := countAssets()
	badCode, _ := postExport(map[string]any{
		"title":        "t8a03_bad_audio",
		"fps":          24,
		"frames":       frames,
		"requireAudio": true,
		"audioPlan": templates.TemplateAudioPlan{
			BGMSlot: templates.TemplateAudioAssetRef{
				AssetID: invalidLicAudio.ID, Kind: "bgm", Event: "bgm", TimeSec: 0, DurationSec: 1.0,
				VolumeDB: -10, PlaceholderKind: "licensed_asset", License: "license_unknown", SHA256: invalidLicAudio.SHA256,
			},
		},
	})
	if badCode != http.StatusUnprocessableEntity || countAssets() != beforeFail {
		t.Fatalf("invalid audio must return 422 with 0 persisted assets, got %d count=%d/%d", badCode, countAssets(), beforeFail)
	}

	// 4. Simulated FFprobe failures (0.20s mismatch, missing audio stream, ffprobe missing) -> 422, ZERO persisted assets
	origRunner := ffprobeRunnerFn
	defer func() { ffprobeRunnerFn = origRunner }()

	for _, tc := range []struct {
		name     string
		out      []byte
		err      error
		wantCode string
		useTplID bool
	}{
		{
			name:     "raw_delta_0.1504s_rejected_under_0.15s_gate",
			out:      []byte(`{"streams":[{"codec_type":"video","codec_name":"h264","width":960,"height":540,"duration":"1.0000"},{"codec_type":"audio","codec_name":"aac","duration":"1.1504"}]}`),
			wantCode: "audio_video_duration_mismatch",
		},
		{
			name:     "template_id_without_audioPlan_still_enforces_0.15s",
			out:      []byte(`{"streams":[{"codec_type":"video","codec_name":"h264","width":960,"height":540,"duration":"1.0000"},{"codec_type":"audio","codec_name":"aac","duration":"1.2000"}]}`),
			wantCode: "audio_video_duration_mismatch",
			useTplID: true,
		},
		{
			name:     "delta_0.20s_rejected_under_0.15s_gate",
			out:      []byte(`{"streams":[{"codec_type":"video","codec_name":"h264","width":960,"height":540,"duration":"1.000"},{"codec_type":"audio","codec_name":"aac","duration":"1.200"}]}`),
			wantCode: "audio_video_duration_mismatch",
		},
		{
			name:     "missing_audio_stream",
			out:      []byte(`{"streams":[{"codec_type":"video","codec_name":"h264","width":960,"height":540,"duration":"1.000"}]}`),
			wantCode: "missing_audio_stream",
		},
		{
			name:     "ffprobe_missing",
			err:      errors.New("ffprobe_missing: not found"),
			wantCode: "ffprobe_missing",
		},
	} {
		ffprobeRunnerFn = func(_ context.Context, _ string) ([]byte, error) {
			return tc.out, tc.err
		}
		before := countAssets()
		payload := map[string]any{
			"title":  "t8a03_" + tc.name,
			"fps":    24,
			"frames": frames,
		}
		if tc.useTplID {
			payload["templateId"] = templates.TemplateIDNewYearCodeRainFireworks
			payload["audioAssetId"] = validAudio.ID
		} else {
			payload["requireAudio"] = true
			payload["audioPlan"] = templates.TemplateAudioPlan{
				BGMSlot: templates.TemplateAudioAssetRef{
					AssetID: validAudio.ID, Kind: "bgm", Event: "bgm", TimeSec: 0, DurationSec: 1.0,
					VolumeDB: -10, PlaceholderKind: "licensed_asset", License: "CC0-1.0", SHA256: validAudio.SHA256,
				},
			}
		}
		c, r := postExport(payload)
		if c != http.StatusUnprocessableEntity || r["code"] != tc.wantCode {
			t.Fatalf("[%s] expected 422 %s, got %d %+v", tc.name, tc.wantCode, c, r)
		}
		if countAssets() != before {
			t.Fatalf("[%s] failed gate must persist 0 MP4 assets (before=%d after=%d)", tc.name, before, countAssets())
		}
	}
}
