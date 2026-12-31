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
	"strings"
	"sync/atomic"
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
		wantCode := "audio_governance_rejected"
		if bad.ID == tamperedAudio.ID {
			wantCode = "audio_sha256_mismatch"
		}
		if code != http.StatusUnprocessableEntity || res["code"] != wantCode {
			t.Fatalf("expected 422 %s for %s, got %d %+v", wantCode, bad.FileName, code, res)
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

func TestQ8T2SFXResolutionAndFFmpegGraphUnit(t *testing.T) {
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
	assetSvc := asset.NewService(db, assetsDir)
	h := &Handlers{assets: assetSvc}

	var nextTag byte = 30
	saveAudio := func(name, mime string, gov *asset.AssetGovernance, dropGov bool, tamperDisk bool) *asset.Asset {
		t.Helper()
		var payload []byte
		if mime == "image/png" {
			_, pngBytes, _ := decodeDataURLFrame(makeReplayPNGDataURL(nextTag, 80, 120))
			payload = pngBytes
		} else {
			payload = makeMinimalWAVBytes(2, nextTag)
		}
		nextTag++
		a, err := assetSvc.SaveFromBytes(ctx, payload, name, mime, "user_upload")
		if err != nil {
			t.Fatalf("save %s: %v", name, err)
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
			_ = os.WriteFile(p, append(payload, 0xDE, 0xAD), 0o600)
		}
		return a
	}

	okGov := func() *asset.AssetGovernance {
		return &asset.AssetGovernance{OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "CC0-1.0", Verified: true}
	}
	bgm := saveAudio("bgm.wav", "audio/wav", okGov(), false, false)
	sfx1 := saveAudio("sfx1.wav", "audio/wav", okGov(), false, false)
	sfx2 := saveAudio("sfx2.wav", "audio/wav", okGov(), false, false)

	// 1. One real BGM + multiple real SFX at different timeSec -> exact FFmpeg inputs & filters
	realPlan := templates.TemplateAudioPlan{
		BGMSlot: templates.TemplateAudioAssetRef{
			AssetID: bgm.ID, Kind: "bgm", Event: "bgm_bed", TimeSec: 0, DurationSec: 2.0,
			FadeInSec: 0.1, FadeOutSec: 0.2, VolumeDB: -10, PlaceholderKind: "licensed_asset", License: "CC0-1.0", SHA256: bgm.SHA256,
		},
		SFXCues: []templates.TemplateAudioAssetRef{
			{
				AssetID: sfx1.ID, Kind: "sfx", CueID: "cue-1", Event: "spark", TimeSec: 0.4, DurationSec: 0.5,
				FadeInSec: 0.05, FadeOutSec: 0.05, VolumeDB: -4, PlaceholderKind: "licensed_asset", License: "CC0-1.0", SHA256: sfx1.SHA256,
			},
			{
				AssetID: sfx2.ID, Kind: "sfx", CueID: "cue-2", Event: "burst", TimeSec: 1.25, DurationSec: 0.4,
				FadeInSec: 0.02, FadeOutSec: 0.05, VolumeDB: -3, PlaceholderKind: "licensed_asset", License: "CC0-1.0", SHA256: sfx2.SHA256,
			},
		},
	}
	rp, gErr := h.resolveAudioPlanForExport(ctx, realPlan, 2.0, false, true)
	if gErr != nil {
		t.Fatalf("expected real BGM + 2 real SFX to pass, got %+v", gErr)
	}
	if rp.AudioStatus != "mixed_licensed_bgm_with_licensed_sfx" || rp.LicensedBgmCount != 1 || rp.LicensedSfxCount != 2 || rp.SyntheticSfxCount != 0 || len(rp.AudioFixtureTags) != 0 {
		t.Fatalf("unexpected resolved real plan: %+v", rp)
	}
	inArgs, fc := buildAudioPlanFFmpegArgs(rp, 2.0)
	joinedIn := strings.Join(inArgs, " ")
	if strings.Contains(joinedIn, "sine=") {
		t.Fatalf("real licensed plan must NEVER synthesize sine tones: %s", joinedIn)
	}
	if !strings.Contains(fc, "adelay=400|400") || !strings.Contains(fc, "adelay=1250|1250") || !strings.Contains(fc, "afade=t=in") || !strings.Contains(fc, "amix=inputs=3") || !strings.Contains(fc, "alimiter=") {
		t.Fatalf("expected adelay/afade/amix/alimiter in filter_complex, got: %s", fc)
	}

	// 2. All invalid SFX governance cases MUST fail-closed with 422 governance_rejected
	badSFXAssets := []*asset.Asset{
		saveAudio("sfx_nogov.wav", "audio/wav", nil, true, false),
		saveAudio("sfx_unver.wav", "audio/wav", &asset.AssetGovernance{OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "CC0-1.0", Verified: false}, false, false),
		saveAudio("sfx_tamper.wav", "audio/wav", okGov(), false, true),
		saveAudio("sfx_notaudio.png", "image/png", okGov(), false, false),
		saveAudio("sfx_refonly.wav", "audio/wav", &asset.AssetGovernance{OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageReferenceOnly, License: "CC0-1.0", Verified: true}, false, false),
		saveAudio("sfx_anchor.wav", "audio/wav", &asset.AssetGovernance{OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageSubjectAnchor, License: "CC0-1.0", Verified: true}, false, false),
		saveAudio("sfx_fixture.wav", "audio/wav", &asset.AssetGovernance{OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "synthetic_test_fixture", Verified: true}, false, false),
	}
	for _, bad := range badSFXAssets {
		badPlan := realPlan
		badPlan.SFXCues = []templates.TemplateAudioAssetRef{{
			AssetID: bad.ID, Kind: "sfx", CueID: "cue-bad", Event: "bad", TimeSec: 0.5, DurationSec: 0.3,
			VolumeDB: -4, PlaceholderKind: "licensed_asset", License: "CC0-1.0", SHA256: bad.SHA256,
		}}
		_, bErr := h.resolveAudioPlanForExport(ctx, badPlan, 2.0, false, false)
		if bErr == nil || bErr.HTTPStatus != http.StatusUnprocessableEntity || bErr.AudioStatus != "governance_rejected" {
			t.Fatalf("expected 422 governance_rejected for bad SFX %s, got %+v", bad.FileName, bErr)
		}
	}

	// 3. Real BGM + placeholder SFX with allowSyntheticAudioFixture=false:
	//    - requireAudio=true -> 422 audio_missing
	//    - requireAudio=false -> mixed_licensed_audio, skippedSfxCount=1, 0 synthetic SFX, NO sine= in FFmpeg args!
	mixedPlan := realPlan
	mixedPlan.SFXCues = []templates.TemplateAudioAssetRef{{
		AssetID: "sfx-placeholder-1", Kind: "sfx", CueID: "cue-synth", Event: "spark", TimeSec: 0.5, DurationSec: 0.25,
		VolumeDB: -4, PlaceholderKind: "synthetic_test_tone", License: "synthetic_test_fixture_only", SHA256: "placeholder-sha",
	}}
	_, reqErr := h.resolveAudioPlanForExport(ctx, mixedPlan, 2.0, false, true)
	if reqErr == nil || reqErr.HTTPStatus != http.StatusUnprocessableEntity || reqErr.AudioStatus != "audio_missing" {
		t.Fatalf("expected 422 audio_missing when placeholder SFX & requireAudio=true & allowSynthetic=false, got %+v", reqErr)
	}
	degRP, degErr := h.resolveAudioPlanForExport(ctx, mixedPlan, 2.0, false, false)
	if degErr != nil {
		t.Fatalf("expected degraded skip when requireAudio=false, got %+v", degErr)
	}
	if degRP.AudioStatus != "mixed_licensed_audio" || degRP.LicensedBgmCount != 1 || degRP.SyntheticSfxCount != 0 || degRP.SkippedSfxCount != 1 || len(degRP.AudioFixtureTags) != 0 || len(degRP.DegradedReasons) == 0 {
		t.Fatalf("unexpected degraded resolution: %+v", degRP)
	}
	degIn, _ := buildAudioPlanFFmpegArgs(degRP, 2.0)
	if strings.Contains(strings.Join(degIn, " "), "sine=") {
		t.Fatalf("allowSynthetic=false MUST NOT generate implicit sine SFX: %v", degIn)
	}

	// 4. Real BGM + placeholder SFX with allowSyntheticAudioFixture=true -> mixed_licensed_bgm_with_synthetic_sfx + tags!
	mixRP, mixErr := h.resolveAudioPlanForExport(ctx, mixedPlan, 2.0, true, true)
	if mixErr != nil {
		t.Fatalf("expected explicit opt-in mixed plan to pass, got %+v", mixErr)
	}
	if mixRP.AudioStatus != "mixed_licensed_bgm_with_synthetic_sfx" || mixRP.LicensedBgmCount != 1 || mixRP.SyntheticSfxCount != 1 || len(mixRP.AudioFixtureTags) == 0 {
		t.Fatalf("unexpected mixed BGM + synthetic SFX status: %+v", mixRP)
	}
}

func TestQ8T2SFXRealAPIAndFFmpegExport(t *testing.T) {
	if _, ffErr := exec.LookPath("ffmpeg"); ffErr != nil {
		t.Skip("ffmpeg not installed; skipping real SFX FFmpeg API integration test")
	}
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
	saveLicensed := func(name string, dur int, tag byte) *asset.Asset {
		a, err := assetSvc.SaveFromBytes(ctx, makeMinimalWAVBytes(dur, tag), name, "audio/wav", "user_upload")
		if err != nil {
			t.Fatalf("save %s: %v", name, err)
		}
		if err := assetSvc.SetGovernance(ctx, asset.AssetGovernance{
			AssetID: a.ID, OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, License: "CC0-1.0", Verified: true,
		}); err != nil {
			t.Fatalf("set gov %s: %v", name, err)
		}
		return a
	}
	bgm := saveLicensed("real_bgm.wav", 2, 71)
	sfxA := saveLicensed("real_sfx_a.wav", 1, 72)
	sfxB := saveLicensed("real_sfx_b.wav", 1, 73)
	badSFX, _ := assetSvc.SaveFromBytes(ctx, makeMinimalWAVBytes(1, 74), "bad_sfx.wav", "audio/wav", "user_upload")
	_ = assetSvc.SetGovernance(ctx, asset.AssetGovernance{
		AssetID: badSFX.ID, OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageReferenceOnly, License: "CC0-1.0", Verified: true,
	})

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

	frameA := makeReplayPNGDataURL(25, 95, 180)
	frameB := makeReplayPNGDataURL(210, 140, 50)
	frames := []string{frameA, frameB, frameA, frameB, frameA, frameB}

	// 1. Real BGM + 2 Real Governed SFX -> HTTP 201 mixed_licensed_bgm_with_licensed_sfx + verified_passed FFprobe
	realPlan := templates.TemplateAudioPlan{
		BGMSlot: templates.TemplateAudioAssetRef{
			AssetID: bgm.ID, Kind: "bgm", Event: "bgm", TimeSec: 0, DurationSec: 2.0,
			FadeInSec: 0.1, FadeOutSec: 0.1, VolumeDB: -10, PlaceholderKind: "licensed_asset", License: "CC0-1.0", SHA256: bgm.SHA256,
		},
		SFXCues: []templates.TemplateAudioAssetRef{
			{AssetID: sfxA.ID, Kind: "sfx", CueID: "c1", Event: "hit1", TimeSec: 0.3, DurationSec: 0.4, FadeInSec: 0.05, FadeOutSec: 0.05, VolumeDB: -4, PlaceholderKind: "licensed_asset", License: "CC0-1.0", SHA256: sfxA.SHA256},
			{AssetID: sfxB.ID, Kind: "sfx", CueID: "c2", Event: "hit2", TimeSec: 1.1, DurationSec: 0.4, FadeInSec: 0.05, FadeOutSec: 0.05, VolumeDB: -4, PlaceholderKind: "licensed_asset", License: "CC0-1.0", SHA256: sfxB.SHA256},
		},
	}
	code, res := postExport(map[string]any{
		"frames": frames, "fps": 3, "title": "real_bgm_real_sfx", "audioPlan": realPlan, "allowSyntheticAudioFixture": false, "requireAudio": true,
	})
	if code != http.StatusCreated || res["audioStatus"] != "mixed_licensed_bgm_with_licensed_sfx" || res["exportEvidenceStatus"] != "verified_passed" {
		t.Fatalf("expected 201 mixed_licensed_bgm_with_licensed_sfx, got %d %+v", code, res)
	}
	if res["licensedBgmCount"] != float64(1) || res["licensedSfxCount"] != float64(2) || res["syntheticSfxCount"] != float64(0) {
		t.Fatalf("unexpected track counts: %+v", res)
	}
	if tags, _ := res["audioFixtureTags"].([]any); len(tags) != 0 {
		t.Fatalf("real licensed export must not have fixture tags: %+v", tags)
	}
	probe, _ := res["exportProbe"].(map[string]any)
	if probe == nil || probe["hasAudioStream"] != true || probe["audioCodec"] != "aac" || probe["durationConsistentOk"] != true {
		t.Fatalf("expected verified AAC dual-stream ffprobe, got %+v", probe)
	}

	// 2. Governance failure on real SFX -> HTTP 422 before FFmpeg, 0 MP4 saved
	beforeBad := countAssets()
	badPlan := realPlan
	badPlan.SFXCues = []templates.TemplateAudioAssetRef{
		{AssetID: badSFX.ID, Kind: "sfx", CueID: "bad1", Event: "bad", TimeSec: 0.5, DurationSec: 0.3, VolumeDB: -4, PlaceholderKind: "licensed_asset", License: "CC0-1.0", SHA256: badSFX.SHA256},
	}
	bCode, bRes := postExport(map[string]any{"frames": frames, "fps": 3, "title": "bad_sfx_blocked", "audioPlan": badPlan})
	if bCode != http.StatusUnprocessableEntity || bRes["code"] != "audio_governance_rejected" || bRes["audioStatus"] != "governance_rejected" {
		t.Fatalf("expected 422 governance_rejected for bad SFX, got %d %+v", bCode, bRes)
	}
	if countAssets() != beforeBad {
		t.Fatalf("governance failure on SFX must NOT persist MP4")
	}

	// 3. Real BGM + explicit synthetic SFX (allowSyntheticAudioFixture=true) -> mixed_licensed_bgm_with_synthetic_sfx + tags
	mixPlan := realPlan
	mixPlan.SFXCues = []templates.TemplateAudioAssetRef{
		{AssetID: "sfx-synth-1", Kind: "sfx", CueID: "syn1", Event: "burst", TimeSec: 0.6, DurationSec: 0.25, VolumeDB: -4, PlaceholderKind: "synthetic_test_tone", License: "synthetic_test_fixture_only", SHA256: "placeholder"},
	}
	mCode, mRes := postExport(map[string]any{
		"frames": frames, "fps": 3, "title": "real_bgm_synth_sfx", "audioPlan": mixPlan, "allowSyntheticAudioFixture": true, "requireAudio": true,
	})
	if mCode != http.StatusCreated || mRes["audioStatus"] != "mixed_licensed_bgm_with_synthetic_sfx" || mRes["licensedBgmCount"] != float64(1) || mRes["syntheticSfxCount"] != float64(1) {
		t.Fatalf("expected 201 mixed_licensed_bgm_with_synthetic_sfx, got %d %+v", mCode, mRes)
	}
	if tags, _ := mRes["audioFixtureTags"].([]any); len(tags) == 0 {
		t.Fatalf("mixed synthetic SFX must include audioFixtureTags")
	}

	// 4. Real BGM + placeholder SFX with allowSyntheticAudioFixture=false, requireAudio=false -> degraded skip, 0 synthetic SFX
	dCode, dRes := postExport(map[string]any{
		"frames": frames, "fps": 3, "title": "real_bgm_skip_sfx", "audioPlan": mixPlan, "allowSyntheticAudioFixture": false, "requireAudio": false,
	})
	if dCode != http.StatusCreated || dRes["audioStatus"] != "mixed_licensed_audio" || dRes["licensedBgmCount"] != float64(1) || dRes["syntheticSfxCount"] != float64(0) || dRes["skippedSfxCount"] != float64(1) {
		t.Fatalf("expected 201 mixed_licensed_audio with skippedSfxCount=1, got %d %+v", dCode, dRes)
	}

	if got := atomic.LoadInt64(&upstreamCalls); got != 0 {
		t.Fatalf("expected 0 external provider calls, got %d", got)
	}
}
