package api

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"testing"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/motion/templates"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

func makeMinimalWAVBytes(durationSec int, tag byte) []byte {
	sampleRate := 8000
	numSamples := sampleRate * durationSec
	dataSize := numSamples * 2
	var buf bytes.Buffer
	buf.WriteString("RIFF")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(36+dataSize))
	buf.WriteString("WAVEfmt ")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(16))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1)) // PCM
	_ = binary.Write(&buf, binary.LittleEndian, uint16(1)) // mono
	_ = binary.Write(&buf, binary.LittleEndian, uint32(sampleRate))
	_ = binary.Write(&buf, binary.LittleEndian, uint32(sampleRate*2))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(2))
	_ = binary.Write(&buf, binary.LittleEndian, uint16(16))
	buf.WriteString("data")
	_ = binary.Write(&buf, binary.LittleEndian, uint32(dataSize))
	pcm := make([]byte, dataSize)
	pcm[0] = tag
	buf.Write(pcm)
	return buf.Bytes()
}

func TestQ8T2FFprobeFailClosedGateUnit(t *testing.T) {
	// 1. FFprobe missing
	sum, fail := EvaluateExportProbeGate(nil, errors.New("ffprobe_missing: executable not found"), true, "aac")
	if fail == nil || fail.Code != "ffprobe_missing" || sum.ExportEvidenceStatus != "evidence_unavailable" || sum.Verified {
		t.Fatalf("expected ffprobe_missing fail-closed, got sum=%+v fail=%+v", sum, fail)
	}

	// 2. FFprobe non-zero exit
	sum, fail = EvaluateExportProbeGate(nil, errors.New("exit status 1"), true, "aac")
	if fail == nil || fail.Code != "ffprobe_execution_failed" || sum.Verified {
		t.Fatalf("expected ffprobe_execution_failed, got sum=%+v fail=%+v", sum, fail)
	}

	// 3. Malformed JSON
	sum, fail = EvaluateExportProbeGate([]byte("{bad-json"), nil, true, "aac")
	if fail == nil || fail.Code != "ffprobe_invalid_json" || sum.ExportEvidenceStatus != "verified_failed" {
		t.Fatalf("expected ffprobe_invalid_json, got sum=%+v fail=%+v", sum, fail)
	}

	// 4. Missing video stream
	sum, fail = EvaluateExportProbeGate([]byte(`{"streams":[{"codec_type":"audio","codec_name":"aac","duration":"2.0"}]}`), nil, true, "aac")
	if fail == nil || fail.Code != "invalid_video_stream" {
		t.Fatalf("expected invalid_video_stream, got sum=%+v fail=%+v", sum, fail)
	}

	// 5. Missing audio stream when audio expected
	sum, fail = EvaluateExportProbeGate([]byte(`{"streams":[{"codec_type":"video","codec_name":"h264","width":960,"height":540,"duration":"2.0"}]}`), nil, true, "aac")
	if fail == nil || fail.Code != "missing_audio_stream" {
		t.Fatalf("expected missing_audio_stream, got sum=%+v fail=%+v", sum, fail)
	}

	// 6. Unexpected audio codec
	sum, fail = EvaluateExportProbeGate([]byte(`{"streams":[{"codec_type":"video","codec_name":"h264","width":960,"height":540,"duration":"2.0"},{"codec_type":"audio","codec_name":"mp3","duration":"2.0"}]}`), nil, true, "aac")
	if fail == nil || fail.Code != "unexpected_audio_codec" {
		t.Fatalf("expected unexpected_audio_codec, got sum=%+v fail=%+v", sum, fail)
	}

	// 7. Audio/video duration mismatch (DurationConsistentOK=false)
	sum, fail = EvaluateExportProbeGate([]byte(`{"streams":[{"codec_type":"video","codec_name":"h264","width":960,"height":540,"duration":"4.0"},{"codec_type":"audio","codec_name":"aac","duration":"2.5"}]}`), nil, true, "aac")
	if fail == nil || fail.Code != "audio_video_duration_mismatch" || sum.DurationConsistentOK || fail.DurationDeltaSec < 1.0 {
		t.Fatalf("expected audio_video_duration_mismatch, got sum=%+v fail=%+v", sum, fail)
	}

	// 8. Valid dual-stream -> verified_passed
	sum, fail = EvaluateExportProbeGate([]byte(`{"streams":[{"codec_type":"video","codec_name":"h264","width":960,"height":540,"duration":"2.0"},{"codec_type":"audio","codec_name":"aac","duration":"2.02"}]}`), nil, true, "aac")
	if fail != nil || !sum.Verified || sum.ExportEvidenceStatus != "verified_passed" || !sum.DurationConsistentOK {
		t.Fatalf("expected verified_passed, got sum=%+v fail=%+v", sum, fail)
	}
}

func TestQ8T2RealAudioGovernanceAndFailClosedExportAPI(t *testing.T) {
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
	assetSvc := asset.NewService(db, assetsDir)
	var nextTag byte = 1
	saveAudio := func(name string, gov *asset.AssetGovernance, dropGov bool, tamperDisk bool) *asset.Asset {
		t.Helper()
		wav := makeMinimalWAVBytes(2, nextTag)
		nextTag++
		a, err := assetSvc.SaveFromBytes(ctx, wav, name, "audio/wav", "user_upload")
		if err != nil {
			t.Fatalf("save audio %s: %v", name, err)
		}
		if gov != nil {
			gov.AssetID = a.ID
			if err := assetSvc.SetGovernance(ctx, *gov); err != nil {
				t.Fatalf("set gov %s: %v", name, err)
			}
		}
		if dropGov {
			_, _ = db.ExecContext(ctx, `DELETE FROM asset_governance WHERE asset_id = ?`, a.ID)
		}
		if tamperDisk {
			p, _ := assetSvc.FilePath(a)
			_ = os.WriteFile(p, append(wav, 0xFF, 0xAA), 0o600)
		}
		return a
	}

	validAudio := saveAudio("licensed_ok.wav", &asset.AssetGovernance{OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "CC0-1.0", Verified: true}, false, false)
	missingGovAudio := saveAudio("no_gov.wav", nil, true, false)
	unverifiedAudio := saveAudio("unverified.wav", &asset.AssetGovernance{OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "CC0-1.0", Verified: false}, false, false)
	emptyLicAudio := saveAudio("empty_lic.wav", &asset.AssetGovernance{OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "", Verified: true}, false, false)
	tamperedAudio := saveAudio("tampered.wav", &asset.AssetGovernance{OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "CC0-1.0", Verified: true}, false, true)
	refOnlyAudio := saveAudio("ref_only.wav", &asset.AssetGovernance{OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageReferenceOnly, License: "CC0-1.0", Verified: true}, false, false)
	anchorAudio := saveAudio("anchor.wav", &asset.AssetGovernance{OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageSubjectAnchor, License: "CC0-1.0", Verified: true}, false, false)
	fixtureTaggedAudio := saveAudio("fixture_tagged.wav", &asset.AssetGovernance{OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "synthetic_test_fixture", Verified: true}, false, false)

	routerEng := NewRouter(config.Config{Env: "test", DataDir: dataDir, AssetsDir: assetsDir}, db, creds, nil)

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

	frameA := makeReplayPNGDataURL(20, 80, 160)
	frameB := makeReplayPNGDataURL(200, 120, 40)
	frames := []string{frameA, frameB, frameA, frameB, frameA, frameB}

	if _, ffErr := exec.LookPath("ffmpeg"); ffErr != nil {
		t.Skip("ffmpeg not installed; skipping API export execution checks")
	}

	// 1. All 7 invalid real audio assets MUST be rejected with HTTP 422 BEFORE FFmpeg runs, saving 0 MP4s!
	beforeCount := countAssets()
	for _, bad := range []*asset.Asset{missingGovAudio, unverifiedAudio, emptyLicAudio, tamperedAudio, refOnlyAudio, anchorAudio, fixtureTaggedAudio} {
		code, res := postExport(map[string]any{
			"frames":       frames,
			"fps":          3,
			"audioAssetId": bad.ID,
			"title":        "bad_audio_check",
		})
		if code != http.StatusUnprocessableEntity || res["code"] != "audio_governance_rejected" {
			t.Fatalf("expected 422 audio_governance_rejected for %s, got %d %+v", bad.FileName, code, res)
		}
	}
	if after := countAssets(); after != beforeCount {
		t.Fatalf("rejected audio exports must NOT save any MP4 asset (before=%d after=%d)", beforeCount, after)
	}

	// 2. Valid governed audio asset passes governance & FFprobe gate -> HTTP 201 and saves MP4!
	code, okRes := postExport(map[string]any{
		"frames":       frames,
		"fps":          3,
		"audioAssetId": validAudio.ID,
		"requireAudio": true,
		"title":        "valid_audio_export",
	})
	if code != http.StatusCreated || okRes["exportEvidenceStatus"] != "verified_passed" {
		t.Fatalf("expected 201 verified_passed for valid audio asset, got %d %+v", code, okRes)
	}

	// 3. FFprobe fail-closed: simulated duration mismatch MUST return 422 and NOT save any MP4!
	origRunner := ffprobeRunnerFn
	defer func() { ffprobeRunnerFn = origRunner }()

	ffprobeRunnerFn = func(_ context.Context, _ string) ([]byte, error) {
		return []byte(`{"streams":[{"codec_type":"video","codec_name":"h264","width":960,"height":540,"duration":"2.0"},{"codec_type":"audio","codec_name":"aac","duration":"0.4"}]}`), nil
	}
	beforeFail := countAssets()
	plan := templates.NewYearCodeRainFireworksSpec().AudioPlan
	fCode, fRes := postExport(map[string]any{
		"frames":                     frames,
		"fps":                        3,
		"audioPlan":                  plan,
		"allowSyntheticAudioFixture": true,
		"title":                      "ffprobe_mismatch_blocked",
	})
	if fCode != http.StatusUnprocessableEntity || fRes["code"] != "audio_video_duration_mismatch" || fRes["exportEvidenceStatus"] != "verified_failed" {
		t.Fatalf("expected 422 audio_video_duration_mismatch, got %d %+v", fCode, fRes)
	}
	if afterFail := countAssets(); afterFail != beforeFail {
		t.Fatalf("ffprobe failure MUST NOT save MP4 asset (before=%d after=%d)", beforeFail, afterFail)
	}

	// 4. FFprobe missing binary on audioPlan -> 422 evidence_unavailable and NOT save MP4!
	ffprobeRunnerFn = func(_ context.Context, _ string) ([]byte, error) {
		return nil, errors.New("ffprobe_missing: binary not found")
	}
	mCode, mRes := postExport(map[string]any{
		"frames":                     frames,
		"fps":                        3,
		"audioPlan":                  plan,
		"allowSyntheticAudioFixture": true,
		"title":                      "ffprobe_missing_blocked",
	})
	if mCode != http.StatusUnprocessableEntity || mRes["code"] != "ffprobe_missing" || mRes["exportEvidenceStatus"] != "evidence_unavailable" {
		t.Fatalf("expected 422 ffprobe_missing, got %d %+v", mCode, mRes)
	}
	if afterMissing := countAssets(); afterMissing != beforeFail {
		t.Fatalf("missing ffprobe MUST NOT save MP4 asset (before=%d after=%d)", beforeFail, afterMissing)
	}
}
