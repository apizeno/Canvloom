package critic

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/jpeg"
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/motion/spec"
)

func makeRealJPEGDataURL(t *testing.T, w, h int) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{R: 20, G: 120, B: 220, A: 255})
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 80}); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func TestQ2_BuildSamplingPlanRespectsModeCapsAndSceneEvents(t *testing.T) {
	sp := &spec.MotionSpec{
		Scenes: []spec.Scene{
			{ID: "s01", Start: 0, End: 2.5, Visual: "Opening hero establish"},
			{ID: "s02", Start: 2.5, End: 5.5, Visual: "3D explode layers camera zoom", Primitives: []string{"explodeLayers"}},
			{ID: "s03", Start: 5.5, End: 8.0, Visual: "Final brand lockup"},
		},
	}

	stdPlan := BuildSamplingPlan(8, sp, "standard")
	if len(stdPlan.PlannedFrames) == 0 || len(stdPlan.PlannedFrames) > MaxFramesStandard {
		t.Fatalf("standard plan exceeded cap: got %d frames (max %d)", len(stdPlan.PlannedFrames), MaxFramesStandard)
	}
	if stdPlan.PlannedFrames[0].Event != "opening" || stdPlan.PlannedFrames[len(stdPlan.PlannedFrames)-1].Event != "ending" {
		t.Fatalf("expected opening and ending anchors, got first=%q last=%q",
			stdPlan.PlannedFrames[0].Event, stdPlan.PlannedFrames[len(stdPlan.PlannedFrames)-1].Event)
	}
	if len(stdPlan.SampledScenes) != 3 {
		t.Fatalf("expected all 3 scenes sampled, got %v (uncovered=%v)", stdPlan.SampledScenes, stdPlan.UncoveredScenes)
	}

	proPlan := BuildSamplingPlan(8, sp, "pro")
	if len(proPlan.PlannedFrames) > MaxFramesPro {
		t.Fatalf("pro plan exceeded cap: got %d frames (max %d)", len(proPlan.PlannedFrames), MaxFramesPro)
	}

	// Fallback without MotionSpec uses uniform coverage + opening/ending.
	fallback := BuildSamplingPlan(8, nil, "standard")
	if len(fallback.PlannedFrames) < 4 {
		t.Fatalf("expected >=4 frames in fallback plan, got %d", len(fallback.PlannedFrames))
	}
}

func TestQ2_ValidateAndDecodeCaptureEnforcesLimitsAndStripsDataURL(t *testing.T) {
	smallJPEG := makeRealJPEGDataURL(t, 320, 180)
	// Client claims fake 768x432 -> backend must overwrite with actual decoded 320x180!
	capRes := &RenderCaptureResult{
		Status: "succeeded",
		Frames: []FrameSample{
			{Index: 1, TimeSec: 0.25, SceneID: "s01", Event: "opening", DataURL: smallJPEG, Width: 768, Height: 432},
		},
	}
	imgs, err := ValidateAndDecodeCapture(capRes, "standard", 8)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(imgs) != 1 || capRes.Frames[0].DataURL != "" || capRes.Frames[0].Width != 320 || capRes.Frames[0].Height != 180 {
		t.Fatalf("expected actual decoded 320x180 and stripped DataURL, got imgs=%d frame=%+v", len(imgs), capRes.Frames[0])
	}

	// Garbage non-image bytes claiming to be JPEG must fail real header inspection.
	garbage := &RenderCaptureResult{
		Status: "succeeded",
		Frames: []FrameSample{{Index: 1, TimeSec: 0.5, DataURL: "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString([]byte("not-a-real-jpeg"))}},
	}
	if _, err := ValidateAndDecodeCapture(garbage, "standard", 8); err == nil {
		t.Fatalf("expected error on non-image bytes claiming image/jpeg")
	}

	// Duplicate frame indices must fail.
	dupIdx := &RenderCaptureResult{
		Status: "succeeded",
		Frames: []FrameSample{
			{Index: 1, TimeSec: 0.5, DataURL: smallJPEG},
			{Index: 1, TimeSec: 1.5, DataURL: smallJPEG},
		},
	}
	if _, err := ValidateAndDecodeCapture(dupIdx, "standard", 8); err == nil {
		t.Fatalf("expected error on duplicate frame index")
	}

	// Out-of-range timestamp (> durationSec+0.5) must fail.
	badTs := &RenderCaptureResult{
		Status: "succeeded",
		Frames: []FrameSample{{Index: 1, TimeSec: 12.0, DataURL: smallJPEG}},
	}
	if _, err := ValidateAndDecodeCapture(badTs, "standard", 8); err == nil {
		t.Fatalf("expected error on out-of-range timestamp")
	}

	// Exceeding standard frame cap (9 > 8) must fail.
	tooMany := &RenderCaptureResult{Status: "succeeded", Frames: make([]FrameSample, MaxFramesStandard+1)}
	for i := range tooMany.Frames {
		tooMany.Frames[i] = FrameSample{Index: i + 1, TimeSec: float64(i) * 0.5, DataURL: smallJPEG}
	}
	if _, err := ValidateAndDecodeCapture(tooMany, "standard", 8); err == nil {
		t.Fatalf("expected error when frame count exceeds standard max %d", MaxFramesStandard)
	}

	// Actual oversized decoded image (>1920px) must fail even if client declares small Width/Height!
	oversizedJPEG := makeRealJPEGDataURL(t, MaxFramePixelDimension+2, 64)
	tooWide := &RenderCaptureResult{
		Status: "succeeded",
		Frames: []FrameSample{{Index: 1, TimeSec: 0.5, DataURL: oversizedJPEG, Width: 320, Height: 180}},
	}
	if _, err := ValidateAndDecodeCapture(tooWide, "pro", 8); err == nil {
		t.Fatalf("expected error when actual decoded image width exceeds %d", MaxFramePixelDimension)
	}
}

func TestQ2_ParseVisualCritiqueNeverForgesMissingScoresAndEnforcesAuthoritativePass(t *testing.T) {
	techPass := TechnicalReport{Passed: true, Score: 100}
	techFail := TechnicalReport{Passed: false, Score: 40}
	ts := []float64{0.25, 2.0, 5.0, 7.75}

	// 1. Partial dimensions (rhythm & motion null) -> ArtisticScore MUST stay nil, status=partial, Passed=false even if model claims passed=true.
	partialRaw := `{"passed":true,"summary":"Looks nice","dimensions":{"visualBeauty":88,"creativity":85,"motion":null,"visualDetail":84,"rhythm":null,"intent":90,"consistency":86},"defects":[]}`
	repPartial, err := ParseVisualCritique(partialRaw, techPass, "en", DefaultVisualPassThreshold, false, ts)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if repPartial.EvaluationStatus != "partial" || repPartial.ArtisticScore != nil || repPartial.Passed {
		t.Fatalf("expected partial with nil ArtisticScore and Passed=false, got status=%q score=%v passed=%v",
			repPartial.EvaluationStatus, repPartial.ArtisticScore, repPartial.Passed)
	}
	if len(repPartial.MissingDimensions) != 2 {
		t.Fatalf("expected 2 missing dimensions (motion, rhythm), got %v", repPartial.MissingDimensions)
	}

	// 2. Model lies passed=true while a critical defect exists -> backend MUST force Passed=false.
	lyingRaw := `{"passed":true,"summary":"Great","dimensions":{"visualBeauty":92,"creativity":90,"motion":90,"visualDetail":90,"rhythm":90,"intent":92,"consistency":90},"defects":[{"id":"d1","category":"vlm_visual_defect","type":"text_overlap","severity":"critical","sceneId":"s02","timeRange":[2,4],"evidenceFrames":[2],"confidence":"high","evidence":"Title overlaps <script>alert(1)</script> at https://private.host/x with sk-secret123456","suggestion":"Shift title up","repairScope":"scene"}]}`
	repLying, err := ParseVisualCritique(lyingRaw, techPass, "en", DefaultVisualPassThreshold, false, ts)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if repLying.Passed {
		t.Fatalf("backend must override passed=true when a critical defect exists")
	}
	ev := repLying.Defects[0].Evidence
	if strings.Contains(ev, "<script>") || strings.Contains(ev, "private.host") || strings.Contains(ev, "sk-secret123456") {
		t.Fatalf("expected sanitized evidence, got %q", ev)
	}

	// 3. Technical hard-gate failure overrides high artistic score.
	cleanRaw := `{"passed":true,"summary":"Clean","dimensions":{"visualBeauty":90,"creativity":90,"motion":90,"visualDetail":90,"rhythm":90,"intent":90,"consistency":90},"defects":[]}`
	repTechFail, err := ParseVisualCritique(cleanRaw, techFail, "zh", DefaultVisualPassThreshold, false, ts)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if repTechFail.Passed {
		t.Fatalf("expected Passed=false when Layer 1 technical hard-gate failed")
	}

	// 4. Clean pass when all 7 dimensions >= threshold, tech passed, 0 critical defects.
	repClean, err := ParseVisualCritique(cleanRaw, techPass, "zh", DefaultVisualPassThreshold, false, ts)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if !repClean.Passed || repClean.EvaluationStatus != "evaluated" || repClean.ArtisticScore == nil || *repClean.ArtisticScore != 90.0 {
		t.Fatalf("expected clean evaluated pass with score 90.0, got %+v", repClean)
	}

	// 5. Major objective visual defect (text_overlap) MUST block Passed even when score=90!
	majorOverlapRaw := `{"passed":true,"summary":"Mostly great","dimensions":{"visualBeauty":90,"creativity":90,"motion":90,"visualDetail":90,"rhythm":90,"intent":90,"consistency":90},"defects":[{"id":"d-maj","category":"vlm_visual_defect","type":"text_overlap","severity":"major","sceneId":"s01","timeRange":[1.0,2.5],"evidenceFrames":[2,99],"confidence":"high","evidence":"Subtitle collides with icon","suggestion":"Shift subtitle down","repairScope":"scene"}]}`
	repMaj, err := ParseVisualCritique(majorOverlapRaw, techPass, "en", DefaultVisualPassThreshold, false, ts, ParseVisualCritiqueContext{
		CaptureStatus: "succeeded",
		ValidFrameIDs: map[int]bool{1: true, 2: true, 3: true, 4: true},
		DurationSec:   8,
	})
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if repMaj.Passed {
		t.Fatalf("expected major text_overlap defect to block Passed even with artistic score 90")
	}
	if len(repMaj.Defects[0].EvidenceFrames) != 1 || repMaj.Defects[0].EvidenceFrames[0] != 2 {
		t.Fatalf("expected invalid frame index 99 to be filtered out, got %v", repMaj.Defects[0].EvidenceFrames)
	}

	// 6. Partial capture status MUST force EvaluationStatus=partial and Passed=false!
	repPartialCap, err := ParseVisualCritique(cleanRaw, techPass, "en", DefaultVisualPassThreshold, false, ts, ParseVisualCritiqueContext{
		CaptureStatus:   "partial",
		UncoveredScenes: []string{"s03"},
		DurationSec:     8,
	})
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if repPartialCap.EvaluationStatus != "partial" || repPartialCap.Passed {
		t.Fatalf("expected partial capture to force EvaluationStatus=partial & Passed=false, got status=%q passed=%v",
			repPartialCap.EvaluationStatus, repPartialCap.Passed)
	}

	// 7. Truncated output must return error and evaluationStatus=failed.
	repTrunc, err := ParseVisualCritique(`{"passed":true`, techPass, "en", DefaultVisualPassThreshold, true, ts)
	if err == nil || repTrunc == nil || repTrunc.EvaluationStatus != "failed" || repTrunc.Passed || !repTrunc.Truncated {
		t.Fatalf("expected failed truncated critique, got rep=%+v err=%v", repTrunc, err)
	}

	// 8. Markdown-fenced valid JSON still parses cleanly.
	fenced := "```json\n" + cleanRaw + "\n```"
	repFenced, err := ParseVisualCritique(fenced, techPass, "en", DefaultVisualPassThreshold, false, ts)
	if err != nil || !repFenced.Passed || repFenced.ArtisticScore == nil || *repFenced.ArtisticScore != 90.0 {
		t.Fatalf("expected markdown-fenced valid JSON to parse cleanly, got rep=%+v err=%v", repFenced, err)
	}

	// 9. Image-blind valid JSON MUST be rejected (cannot turn inability to view images into valid score/zero defects).
	blindJSON := `{"passed":true,"summary":"抱歉，我无法查看图片，只能根据代码猜测没有问题","dimensions":{"visualBeauty":90,"creativity":90,"motion":90,"visualDetail":90,"rhythm":90,"intent":90,"consistency":90},"defects":[],"reviewLimitations":[]}`
	if _, err := ParseVisualCritique(blindJSON, techPass, "zh", DefaultVisualPassThreshold, false, ts); err == nil || !strings.Contains(err.Error(), "cannot_access_images") {
		t.Fatalf("expected image-blind valid JSON to be rejected with cannot_access_images, got err=%v", err)
	}

	// 10. Schema mismatch (missing dimensions object) must fail.
	if _, err := ParseVisualCritique(`{"passed":true,"summary":"ok","defects":[]}`, techPass, "en", DefaultVisualPassThreshold, false, ts); err == nil || !strings.Contains(err.Error(), "schema mismatch") {
		t.Fatalf("expected schema mismatch error when dimensions object is omitted, got err=%v", err)
	}

	// 11. Prompt example must be valid JSON (no "true or false" syntax) and strict schema must be well-formed.
	sysPrompt, _ := BuildVisualCritiquePrompts("zh", "test", "16:9", 8, nil, techPass, nil, nil)
	if strings.Contains(sysPrompt, "true or false") {
		t.Fatalf("BuildVisualCritiquePrompts must not contain invalid JSON 'true or false'")
	}
	schema := VisualCritiqueJSONSchema()
	if schema["additionalProperties"] != false {
		t.Fatalf("expected strict JSON schema with additionalProperties=false, got %#v", schema)
	}
}

func TestParseVisualCritique_ScoreScaleDriftNeverAutoMultiplies(t *testing.T) {
	techPass := TechnicalReport{Passed: true, Score: 100}

	// Real-world drift case: model outputs 0-10 scores (e.g. 6,7,6,4,6,6,7) despite 0-100 prompt.
	lowScaleRaw := `{
		"scoreScale": "0-100",
		"passed": false,
		"summary": "Text overlaps in multiple scenes",
		"dimensions": {"visualBeauty":6,"creativity":7,"motion":6,"visualDetail":4,"rhythm":6,"intent":6,"consistency":7},
		"defects": [{"id":"d1","category":"vlm_visual_defect","type":"text_overlap","severity":"critical","sceneId":"s04","timeRange":[6.9,7.75],"evidenceFrames":[7,8],"confidence":"high","evidence":"Overlap","suggestion":"Fix","repairScope":"scene"}],
		"reviewLimitations": []
	}`
	rep, err := ParseVisualCritique(lowScaleRaw, techPass, "zh", DefaultVisualPassThreshold, false, []float64{6.9, 7.75})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rep.ProtocolVersion != VisualCritiqueProtocolVersion {
		t.Fatalf("expected protocolVersion=%q, got %q", VisualCritiqueProtocolVersion, rep.ProtocolVersion)
	}
	if rep.ScoreScale != ScoreScaleAmbiguousLow {
		t.Fatalf("expected ScoreScale=%q for <=10 scores, got %q", ScoreScaleAmbiguousLow, rep.ScoreScale)
	}
	if rep.ArtisticScore == nil || *rep.ArtisticScore > 10.0 {
		t.Fatalf("MUST NOT auto-multiply <=10 scores by 10; expected raw score <=10, got %v", rep.ArtisticScore)
	}
	if rep.Passed {
		t.Fatalf("ambiguous_low_scale report must never pass")
	}
	if len(rep.Defects) != 1 || rep.Defects[0].Severity != "critical" {
		t.Fatalf("expected structured defects preserved intact, got %+v", rep.Defects)
	}

	// Valid 0-100 report with nullable motion/rhythm keeps nullable dimensions and verified 0-100 scale.
	validPartial := `{
		"scoreScale": "0-100",
		"passed": false,
		"summary": "Partial coverage",
		"dimensions": {"visualBeauty":61,"creativity":65,"motion":null,"visualDetail":46,"rhythm":null,"intent":71,"consistency":78},
		"defects": [],
		"reviewLimitations": []
	}`
	rep2, err := ParseVisualCritique(validPartial, techPass, "zh", DefaultVisualPassThreshold, false, []float64{1.0, 2.0})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rep2.ScoreScale != ScoreScale0To100 {
		t.Fatalf("expected verified 0-100 scale, got %q", rep2.ScoreScale)
	}
	if rep2.Dimensions.Motion != nil || rep2.Dimensions.Rhythm != nil || rep2.ArtisticScore != nil {
		t.Fatalf("expected nullable dimensions and nil ArtisticScore preserved, got %+v", rep2.Dimensions)
	}
}
