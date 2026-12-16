package api

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func makeTestPNGDataURL(solid bool) string {
	img := image.NewRGBA(image.Rect(0, 0, 160, 90))
	for y := 0; y < 90; y++ {
		for x := 0; x < 160; x++ {
			if solid {
				img.Set(x, y, color.RGBA{245, 245, 245, 255})
			} else if (x/20+y/20)%2 == 0 {
				img.Set(x, y, color.RGBA{24, 42, 52, 255})
			} else {
				img.Set(x, y, color.RGBA{0, 107, 101, 255})
			}
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

func q4DoJSON(t *testing.T, router http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(body)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	return rec
}

func setupQ4MockProvider(t *testing.T, router http.Handler, baseURL string) (string, string) {
	t.Helper()
	rec := q4DoJSON(t, router, http.MethodPost, "/api/v1/providers", map[string]any{
		"name":    "Q4 Mock Provider",
		"baseUrl": baseURL,
		"apiKey":  "sk-q4-mock-key",
		"channels": []map[string]any{{
			"protocolType": "openai.chat",
			"baseUrlMode":  "root",
			"extraConfig":  map[string]any{"allowPrivateNetwork": true},
		}},
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create provider: %d %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		ID       string `json:"id"`
		Channels []struct {
			ID string `json:"id"`
		} `json:"channels"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	return resp.ID, resp.Channels[0].ID
}

func writeSSEText(w http.ResponseWriter, model, text string) {
	w.Header().Set("Content-Type", "text/event-stream")
	chunk, _ := json.Marshal(map[string]any{
		"id":    "chatcmpl-q4",
		"model": model,
		"choices": []map[string]any{{
			"index":         0,
			"delta":         map[string]any{"role": "assistant", "content": text},
			"finish_reason": "stop",
		}},
		"usage": map[string]any{"prompt_tokens": 600, "completion_tokens": 500, "total_tokens": 1100},
	})
	_, _ = w.Write([]byte("data: " + string(chunk) + "\n\ndata: [DONE]\n\n"))
}

const (
	q4TestFusedJSON = `{
		"creativeBrief": {
			"schemaVersion": "1.0",
			"candidateId": "concept-a",
			"objective": "讲清光学镜头与芯片拆解结构",
			"targetAudience": "科技爱好者",
			"coreConcept": "等轴测分层剖面拆解",
			"visualMetaphor": "精密工业制图",
			"subjects": [{"name": "智能镜头模组", "structure": "四层同轴等轴测结构", "keyParts": ["外框","镜组","芯片","电池"], "appearanceAnchor": "暖白背景+深蓝灰机身"}],
			"artDirection": {
				"visualGoal": "克制工业科普制图",
				"palette": [{"role": "background", "hex": "#F4F2EB"}, {"role": "primary", "hex": "#182A34"}, {"role": "accent", "hex": "#006B65"}],
				"typography": {"primaryStyle": "无衬线", "scaleHierarchy": "主标>副标>标注", "contrastRule": ">=4.5:1"},
				"materials": "哑光工程纸与金属描边"
			},
			"composition": {"safeMarginPercent": 7, "focalZone": "画布中偏左", "textAndLabelZones": "右侧3条独立标注轨", "hierarchy": ["主体","标题","标注"]},
			"narrativeArc": {"opening": "机身建立", "development": "分层展开", "climax": "信号路径点亮", "ending": "合拢落版"},
			"cameraAndRhythm": "缓慢推进",
			"keyFramesSpec": [{"sceneId": "s02", "targetTimeSec": 3.5, "purpose": "爆炸主画面", "verifyFocus": "结构与标注无重叠", "priority": 1}],
			"assetPlan": {"items": [{"id": "a1", "name": "等轴测机身SVG", "category": "procedural_supported", "role": "hero_subject", "sceneIds": ["s01","s02"], "necessity": "required", "recommendedEngine": "gsap-svg", "feasibility": "supported", "fallbackStrategy": "SVG"}]},
			"avoid": ["文字重叠", "无关卡片"]
		},
		"spec": {
			"schemaVersion": "1.0",
			"title": "智能硬件分层拆解",
			"intent": {"type": "product-explainer", "objective": "讲清内部光学镜头与芯片架构"},
			"canvas": {"width": 1920, "height": 1080, "fps": 60, "duration": 8},
			"seed": 2026,
			"artDirection": {"concept": "等轴测分层拆解", "palette": ["#F4F2EB", "#182A34", "#006B65"], "typography": "清晰无衬线", "composition": "左主右标", "motionLanguage": "机械错时"},
			"scenes": [
				{"id": "s01", "start": 0, "end": 2, "purpose": "hook", "visual": "机身建立", "engine": "gsap-svg", "primitives": ["maskReveal"]},
				{"id": "s02", "start": 2, "end": 6, "purpose": "breakdown", "visual": "四层等轴测爆炸拆解与右侧标注", "engine": "gsap-svg", "primitives": ["explodeLayers"]},
				{"id": "s03", "start": 6, "end": 8, "purpose": "lockup", "visual": "合拢落版", "engine": "gsap-svg", "primitives": ["cameraPush"]}
			]
		}
	}`

	q4TestStyleframeHTML = `<!doctype html><html><head><meta charset="utf-8"><style>body{margin:0;background:#F4F2EB}</style></head><body><svg viewBox="0 0 960 540"><rect x="120" y="120" width="380" height="280" fill="#182A34"/><text x="580" y="200" fill="#182A34">光学镜组</text></svg></body></html>`

	q4TestSFCritiqueJSON = `{
		"passed": true,
		"summary": "主体结构清晰，左右分区无遮挡。",
		"dimensions": {"subjectAccuracy": 88, "composition": 90, "typography": 86, "colorAndMaterial": 85, "hierarchy": 88, "promptAdherence": 92, "feasibility": 90},
		"defects": [],
		"extractedLayoutNotes": ["主体位于左侧x=120..500", "标注位于右侧x=580独立轨道"]
	}`

	q4TestFinalMotionHTML = `<!doctype html><html><head><meta charset="utf-8"><style>body{margin:0;background:#F4F2EB}</style></head><body><svg viewBox="0 0 1920 1080"><rect id="body" x="240" y="240" width="760" height="560" fill="#182A34"/><text x="1160" y="400" fill="#182A34">光学镜组</text></svg><script>(function(){const DURATION=8;const tl=gsap.timeline({paused:true});tl.to('#body',{y:-30,duration:4},0);window.CanvloomMotion.registerTimeline(tl,DURATION);})();</script></body></html>`

	q4TestFinalCritiqueJSON = `{
		"scoreScale": "0-100",
		"passed": true,
		"summary": "成片与样稿主体及分区高度一致。",
		"dimensions": {"visualBeauty": 86, "creativity": 85, "motion": 86, "visualDetail": 85, "rhythm": 84, "intent": 90, "consistency": 88},
		"defects": [],
		"reviewLimitations": ["static frames only"]
	}`
)

func TestQ4_TwoPhaseDesignStyleframeImplementAndConsistencyFlow(t *testing.T) {
	t.Setenv("CANVLOOM_MOTION_DISABLE_CREATIVE_DESIGN", "")
	t.Setenv("CANVLOOM_MOTION_ENABLE_CREATIVE_DESIGN", "")

	var mu sync.Mutex
	var capturedPayloads []map[string]any
	callIdx := 0

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var payload map[string]any
		_ = json.Unmarshal(raw, &payload)

		mu.Lock()
		capturedPayloads = append(capturedPayloads, payload)
		callIdx++
		idx := callIdx
		mu.Unlock()

		var text string
		switch idx {
		case 1:
			text = q4TestFusedJSON
		case 2:
			text = q4TestStyleframeHTML
		case 3:
			text = q4TestSFCritiqueJSON
		case 4:
			text = q4TestFinalMotionHTML
		default:
			text = q4TestFinalCritiqueJSON
		}
		writeSSEText(w, "gpt-6.2-sol", text)
	}))
	defer upstream.Close()

	router := setupTestRouter(t)
	provID, chanID := setupQ4MockProvider(t, router, upstream.URL)

	// 1. Default opt-in guard: without enableCreativeDesign=true, /runs/design must reject with 409.
	wDisabled := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/design", map[string]any{
		"prompt": "3D 产品爆炸拆解动画，展示光学镜头、核心芯片与电池架构原理",
	})
	if wDisabled.Code != http.StatusConflict {
		t.Fatalf("expected 409 when Q4 flag is disabled, got %d: %s", wDisabled.Code, wDisabled.Body.String())
	}

	// 2. Start Standard High-complexity Q4 Design Run (idempotent).
	designBody := map[string]any{
		"prompt":               "3D 分层爆炸拆解动画，讲清智能硬件内部光学镜头、核心芯片与电池架构原理",
		"mode":                 "standard",
		"aspectRatio":          "16:9",
		"durationSec":          8,
		"language":             "zh",
		"routeMode":            "manual",
		"providerId":           provID,
		"channelId":            chanID,
		"model":                "gpt-6.2-sol",
		"enableCreativeDesign": true,
		"idempotencyKey":       "q4-test-1",
	}
	wDesign := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/design", designBody)
	if wDesign.Code != http.StatusOK {
		t.Fatalf("design run failed (%d): %s", wDesign.Code, wDesign.Body.String())
	}
	var designResp struct {
		RunID                 string `json:"runId"`
		NextAction            string `json:"nextAction"`
		DesignEvidenceAssetID string `json:"designEvidenceAssetId"`
		StyleframePayloads    []struct {
			StyleframeID string `json:"styleframeId"`
			Version      int    `json:"version"`
			HTMLSHA256   string `json:"htmlSha256"`
			HTML         string `json:"html"`
		} `json:"styleframePayloads"`
	}
	_ = json.Unmarshal(wDesign.Body.Bytes(), &designResp)
	if designResp.NextAction != "render_styleframes" || len(designResp.StyleframePayloads) != 1 {
		t.Fatalf("expected 1 pending styleframe for high-complexity standard task, got nextAction=%s count=%d", designResp.NextAction, len(designResp.StyleframePayloads))
	}
	if designResp.DesignEvidenceAssetID == "" {
		t.Fatal("expected designEvidenceAssetId to be persisted in asset.Service")
	}

	// Idempotent replay of /runs/design must NOT trigger extra LLM calls.
	wReplay := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/design", designBody)
	if wReplay.Code != http.StatusOK {
		t.Fatalf("idempotent replay failed: %d", wReplay.Code)
	}
	mu.Lock()
	callsAfterReplay := callIdx
	mu.Unlock()
	if callsAfterReplay != 2 {
		t.Fatalf("expected 2 LLM calls with zero duplicate on replay, got %d", callsAfterReplay)
	}

	// Pre-implementation accept_draft MUST be rejected with 409 Conflict!
	wEarlyAccept := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/"+designResp.RunID+"/finalize", map[string]any{"action": "accept_draft"})
	if wEarlyAccept.Code != http.StatusConflict {
		t.Fatalf("expected 409 when calling accept_draft before implementation, got %d: %s", wEarlyAccept.Code, wEarlyAccept.Body.String())
	}

	// 3. Submit rendered Styleframe PNG (real non-blank image).
	sf := designResp.StyleframePayloads[0]
	richPNG := makeTestPNGDataURL(false)
	wRender := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/"+designResp.RunID+"/styleframes/"+sf.StyleframeID+"/render", map[string]any{
		"version":        sf.Version,
		"htmlSha256":     sf.HTMLSHA256,
		"renderStatus":   "rendered",
		"dataUrl":        richPNG,
		"clientIsBlank":  false,
		"idempotencyKey": "sf-r1",
	})
	if wRender.Code != http.StatusOK {
		t.Fatalf("styleframe render submit failed (%d): %s", wRender.Code, wRender.Body.String())
	}
	var renderResp struct {
		NextAction string `json:"nextAction"`
		Styleframe struct {
			RenderStatus  string `json:"renderStatus"`
			ReviewStatus  string `json:"reviewStatus"`
			AssetID       string `json:"assetId"`
			ImageSHA256   string `json:"imageSha256"`
			CaptureSource string `json:"captureSource"`
		} `json:"styleframe"`
	}
	_ = json.Unmarshal(wRender.Body.Bytes(), &renderResp)
	if renderResp.Styleframe.RenderStatus != "rendered" || renderResp.Styleframe.ReviewStatus != "passed" || renderResp.Styleframe.AssetID == "" {
		t.Fatalf("unexpected styleframe result: %+v", renderResp.Styleframe)
	}
	if renderResp.Styleframe.CaptureSource != "client_isolated_sandbox_evidence" {
		t.Fatalf("expected honest captureSource, got %q", renderResp.Styleframe.CaptureSource)
	}

	// 4. Implement motion HTML -> verify FrozenArtDirection & ACTUAL Styleframe image attached in Implementer HTTP request!
	wImpl := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/"+designResp.RunID+"/implement", map[string]any{
		"idempotencyKey": "impl-1",
	})
	if wImpl.Code != http.StatusOK {
		t.Fatalf("implement failed (%d): %s", wImpl.Code, wImpl.Body.String())
	}
	var implResp struct {
		RevisionID               string `json:"revisionId"`
		HTMLSHA256               string `json:"htmlSha256"`
		StyleframeImagesAttached int    `json:"styleframeImagesAttached"`
		FrozenArtDirection       struct {
			Hash string `json:"hash"`
		} `json:"frozenArtDirection"`
		Spec struct {
			ArtDirectionHash string `json:"artDirectionHash"`
		} `json:"spec"`
	}
	_ = json.Unmarshal(wImpl.Body.Bytes(), &implResp)
	if implResp.StyleframeImagesAttached != 1 {
		t.Fatalf("expected Implementer to attach 1 real Styleframe image for VLM model, got %d", implResp.StyleframeImagesAttached)
	}
	if implResp.FrozenArtDirection.Hash == "" || implResp.Spec.ArtDirectionHash != implResp.FrozenArtDirection.Hash {
		t.Fatalf("FrozenArtDirection hash mismatch between frozen=%q and spec=%q", implResp.FrozenArtDirection.Hash, implResp.Spec.ArtDirectionHash)
	}
	mu.Lock()
	implWireBytes, _ := json.Marshal(capturedPayloads[3])
	mu.Unlock()
	if !strings.Contains(string(implWireBytes), "data:image/png;base64,") {
		t.Fatal("expected Implementer upstream HTTP request to actually include the Styleframe image payload")
	}

	// 5. Critique final motion frames -> verify Styleframe-to-final consistency pairing & Finalize!
	wCrit := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/"+designResp.RunID+"/critique", map[string]any{
		"revisionId":     implResp.RevisionID,
		"htmlSha256":     implResp.HTMLSHA256,
		"idempotencyKey": "crit-0",
		"capture": map[string]any{
			"status": "succeeded",
			"frames": []map[string]any{
				{"index": 1, "timeSec": 0.25, "sceneId": "s01", "event": "opening", "dataUrl": richPNG},
				{"index": 2, "timeSec": 4.0, "sceneId": "s02", "event": "styleframe_anchor", "dataUrl": richPNG},
				{"index": 3, "timeSec": 7.75, "sceneId": "s03", "event": "ending", "dataUrl": richPNG},
			},
		},
	})
	if wCrit.Code != http.StatusOK {
		t.Fatalf("final critique failed (%d): %s", wCrit.Code, wCrit.Body.String())
	}

	wFin := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/"+designResp.RunID+"/finalize", map[string]any{"action": "finalize"})
	if wFin.Code != http.StatusOK {
		t.Fatalf("finalize failed (%d): %s", wFin.Code, wFin.Body.String())
	}
	var finResp struct {
		Status    string `json:"status"`
		RunReport struct {
			TotalCalls        int `json:"totalCalls"`
			ConsistencyReport *struct {
				Status                string `json:"status"`
				ArtDirectionHashMatch bool   `json:"artDirectionHashMatch"`
			} `json:"consistencyReport"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(wFin.Body.Bytes(), &finResp)
	if finResp.RunReport.TotalCalls != 5 {
		t.Fatalf("expected 5 total calls (within Standard MaxCalls=6), got %d", finResp.RunReport.TotalCalls)
	}
	if finResp.RunReport.ConsistencyReport == nil || finResp.RunReport.ConsistencyReport.Status != "evaluated" || !finResp.RunReport.ConsistencyReport.ArtDirectionHashMatch {
		t.Fatalf("expected evaluated consistencyReport with hash match, got %+v", finResp.RunReport.ConsistencyReport)
	}
}

func TestQ4_TextOnlyNoVisionAndBlankServerRejectionAndFastSkip(t *testing.T) {
	t.Setenv("CANVLOOM_MOTION_DISABLE_CREATIVE_DESIGN", "")
	t.Setenv("CANVLOOM_MOTION_ENABLE_CREATIVE_DESIGN", "")

	callIdx := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callIdx++
		switch callIdx {
		case 1:
			writeSSEText(w, "deepseek-chat", q4TestFusedJSON)
		case 2:
			writeSSEText(w, "deepseek-chat", q4TestStyleframeHTML)
		default:
			writeSSEText(w, "deepseek-chat", q4TestFinalMotionHTML)
		}
	}))
	defer upstream.Close()

	router := setupTestRouter(t)
	provID, chanID := setupQ4MockProvider(t, router, upstream.URL)

	// 1. Fast mode skips design with 0 calls.
	wFast := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/design", map[string]any{
		"prompt":               "简单 Logo 扫光片头",
		"mode":                 "fast",
		"routeMode":            "manual",
		"providerId":           provID,
		"channelId":            chanID,
		"model":                "deepseek-chat",
		"enableCreativeDesign": true,
	})
	if wFast.Code != http.StatusOK || callIdx != 0 {
		t.Fatalf("fast mode must succeed with 0 calls, got code=%d calls=%d", wFast.Code, callIdx)
	}

	// 2. Text-only model (visionEnabled=false) -> Styleframe rendered, reviewStatus=not_evaluated_no_vision, Implementer attaches 0 images.
	visFalse := false
	wDesign := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/design", map[string]any{
		"prompt":               "3D 分层爆炸拆解动画，讲清智能硬件内部光学镜头、核心芯片与电池架构原理",
		"mode":                 "standard",
		"routeMode":            "manual",
		"providerId":           provID,
		"channelId":            chanID,
		"model":                "deepseek-chat",
		"visionEnabled":        &visFalse,
		"enableCreativeDesign": true,
	})
	if wDesign.Code != http.StatusOK {
		t.Fatalf("text-only design failed (%d): %s", wDesign.Code, wDesign.Body.String())
	}
	var dResp struct {
		RunID              string `json:"runId"`
		StyleframePayloads []struct {
			StyleframeID string `json:"styleframeId"`
			Version      int    `json:"version"`
			HTMLSHA256   string `json:"htmlSha256"`
		} `json:"styleframePayloads"`
	}
	_ = json.Unmarshal(wDesign.Body.Bytes(), &dResp)
	sf := dResp.StyleframePayloads[0]

	// First test server-side blank detection: solid PNG with clientIsBlank=false MUST be rejected as blank_rejected!
	wBlank := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/"+dResp.RunID+"/styleframes/"+sf.StyleframeID+"/render", map[string]any{
		"version":       sf.Version,
		"htmlSha256":    sf.HTMLSHA256,
		"renderStatus":  "rendered",
		"dataUrl":       makeTestPNGDataURL(true),
		"clientIsBlank": false, // Client falsely claims non-blank!
	})
	if wBlank.Code != http.StatusOK {
		t.Fatalf("blank render submit failed: %d", wBlank.Code)
	}
	var blankResp struct {
		Styleframe struct {
			RenderStatus   string `json:"renderStatus"`
			ServerBlankChk bool   `json:"serverBlankChecked"`
		} `json:"styleframe"`
	}
	_ = json.Unmarshal(wBlank.Body.Bytes(), &blankResp)
	if blankResp.Styleframe.RenderStatus != "blank_rejected" || !blankResp.Styleframe.ServerBlankChk {
		t.Fatalf("expected server-side blank_rejected, got %+v", blankResp.Styleframe)
	}

	// Implement still succeeds cleanly on Brief-only fallback with 0 attached images.
	wImpl := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/"+dResp.RunID+"/implement", map[string]any{})
	if wImpl.Code != http.StatusOK {
		t.Fatalf("text-only implement failed (%d): %s", wImpl.Code, wImpl.Body.String())
	}
	var implResp struct {
		StyleframeImagesAttached int `json:"styleframeImagesAttached"`
		FrozenArtDirection       struct {
			DegradedWithoutVisual bool `json:"degradedWithoutVisual"`
		} `json:"frozenArtDirection"`
	}
	_ = json.Unmarshal(wImpl.Body.Bytes(), &implResp)
	if implResp.StyleframeImagesAttached != 0 || !implResp.FrozenArtDirection.DegradedWithoutVisual {
		t.Fatalf("expected 0 attached images and degradedWithoutVisual=true, got %+v", implResp)
	}
}

func TestQ4_ImmutableStyleframeVersionsFreezeGatesAndLateCallback(t *testing.T) {
	t.Setenv("CANVLOOM_MOTION_DISABLE_CREATIVE_DESIGN", "")
	t.Setenv("CANVLOOM_MOTION_ENABLE_CREATIVE_DESIGN", "")

	var mu sync.Mutex
	callIdx := 0
	blockingCrit := `{
		"passed": false,
		"summary": "存在严重文字重叠。",
		"dimensions": {"subjectAccuracy": 60, "composition": 55, "typography": 40, "colorAndMaterial": 70, "hierarchy": 50, "promptAdherence": 75, "feasibility": 80},
		"defects": [{"id":"d1","category":"vlm_visual_defect","type":"text_overlap","severity":"critical","elementHint":"title","evidence":"title overlaps lens","suggestion":"move title to right track"}],
		"extractedLayoutNotes": []
	}`
	v2HTML := `<!doctype html><html><head><meta charset="utf-8"><style>body{margin:0;background:#F4F2EB}</style></head><body><svg viewBox="0 0 960 540"><rect x="100" y="100" width="360" height="300" fill="#182A34"/><text x="600" y="180" fill="#182A34">光学镜组 V2</text></svg></body></html>`

	explorationJSON := `{
		"candidates": [
			{"candidateId":"concept-a","title":"等轴测剖面拆解","objective":"讲清光学与芯片","visualMetaphor":"精密工程等轴测爆炸视图","differentiator":"单一坐标系分层剖面","subjectDesign":"四层等轴测机身","composition":"左主右标","narrativeArc":{"opening":"立","development":"拆","climax":"亮","ending":"合"},"visualDirection":{"palette":["#F4F2EB","#182A34"],"typography":"无衬线","materials":"哑光"},"motionLanguage":"错时机械展开","requiredEngines":["gsap-svg"],"estimatedTier":"standard","qualityTargets":["零重叠"]},
			{"candidateId":"concept-b","title":"光路剖面透视","objective":"沿入射光追踪信号","visualMetaphor":"光学截面显微镜视角","differentiator":"横向光路追踪","subjectDesign":"剖面镜筒与传感器","composition":"居中横向","narrativeArc":{"opening":"入光","development":"折射","climax":"成像","ending":"定格"},"visualDirection":{"palette":["#F8FAFC","#0F172A"],"typography":"等宽","materials":"玻璃"},"motionLanguage":"连续横向推进","requiredEngines":["gsap-svg"],"estimatedTier":"standard","qualityTargets":["清晰标注"]}
		],
		"recommendedCandidateId": "concept-a",
		"recommendationReason": "空间结构与标注分区最清晰"
	}`

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		callIdx++
		idx := callIdx
		mu.Unlock()
		switch idx {
		case 1:
			writeSSEText(w, "gpt-6.2-sol", explorationJSON)
		case 2:
			writeSSEText(w, "gpt-6.2-sol", q4TestFusedJSON)
		case 3:
			writeSSEText(w, "gpt-6.2-sol", q4TestStyleframeHTML) // sf-01 V1
		case 4:
			writeSSEText(w, "gpt-6.2-sol", blockingCrit) // V1 fails with critical defect
		case 5:
			writeSSEText(w, "gpt-6.2-sol", v2HTML) // V2 generated
		case 6:
			writeSSEText(w, "gpt-6.2-sol", q4TestSFCritiqueJSON) // V2 passes
		default:
			writeSSEText(w, "gpt-6.2-sol", q4TestFinalMotionHTML)
		}
	}))
	defer upstream.Close()

	router := setupTestRouter(t)
	provID, chanID := setupQ4MockProvider(t, router, upstream.URL)

	// Use Pro mode (MaxCalls=9, medium complexity -> 1 styleframe) so budget allows Exploration + Planning + V1 -> V2 revision + Implement + Final Critique.
	wDesign := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/design", map[string]any{
		"prompt":               "科普知识讲解动效动画",
		"mode":                 "pro",
		"routeMode":            "manual",
		"providerId":           provID,
		"channelId":            chanID,
		"model":                "gpt-6.2-sol",
		"enableCreativeDesign": true,
		"budget":               map[string]any{"maxCalls": 9},
	})
	if wDesign.Code != http.StatusOK {
		t.Fatalf("design failed: %d %s", wDesign.Code, wDesign.Body.String())
	}
	var dResp struct {
		RunID              string `json:"runId"`
		StyleframePayloads []struct {
			StyleframeID string `json:"styleframeId"`
			Version      int    `json:"version"`
			HTMLSHA256   string `json:"htmlSha256"`
		} `json:"styleframePayloads"`
	}
	_ = json.Unmarshal(wDesign.Body.Bytes(), &dResp)
	sf1 := dResp.StyleframePayloads[0]

	// 1. Calling /implement while V1 is still pending MUST return 409 Conflict!
	wPremature := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/"+dResp.RunID+"/implement", map[string]any{})
	if wPremature.Code != http.StatusConflict {
		t.Fatalf("expected 409 implementing with pending styleframe, got %d", wPremature.Code)
	}

	// 2. Submit V1 render -> V1 fails critique -> backend creates IMMUTABLE V2 (pending, empty assetId)!
	richPNG := makeTestPNGDataURL(false)
	wR1 := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/"+dResp.RunID+"/styleframes/"+sf1.StyleframeID+"/render", map[string]any{
		"version":        sf1.Version,
		"htmlSha256":     sf1.HTMLSHA256,
		"renderStatus":   "rendered",
		"dataUrl":        richPNG,
		"idempotencyKey": "v1-k1",
	})
	if wR1.Code != http.StatusOK {
		t.Fatalf("v1 render failed: %d %s", wR1.Code, wR1.Body.String())
	}
	var r1Resp struct {
		NeedsRevision bool `json:"needsRevision"`
		Styleframe    struct {
			Version      int    `json:"version"`
			HTMLSHA256   string `json:"htmlSha256"`
			RenderStatus string `json:"renderStatus"`
			AssetID      string `json:"assetId"`
		} `json:"styleframe"`
		AllStyleframes []struct {
			Version      int    `json:"version"`
			AssetID      string `json:"assetId"`
			RenderStatus string `json:"renderStatus"`
			ReviewStatus string `json:"reviewStatus"`
		} `json:"allStyleframes"`
	}
	_ = json.Unmarshal(wR1.Body.Bytes(), &r1Resp)
	if !r1Resp.NeedsRevision || r1Resp.Styleframe.Version != 2 || r1Resp.Styleframe.RenderStatus != "pending" || r1Resp.Styleframe.AssetID != "" {
		t.Fatalf("V2 must be brand-new pending artifact without inheriting V1 asset, got %+v", r1Resp.Styleframe)
	}
	if len(r1Resp.AllStyleframes) != 2 || r1Resp.AllStyleframes[0].Version != 1 || r1Resp.AllStyleframes[0].AssetID == "" {
		t.Fatalf("V1 immutable evidence must be preserved alongside V2, got %+v", r1Resp.AllStyleframes)
	}

	// 3. Re-submitting already-processed V1 with a DIFFERENT idempotencyKey MUST return 409 & 0 new LLM calls!
	mu.Lock()
	callsBeforeDupV1 := callIdx
	mu.Unlock()
	wDupV1 := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/"+dResp.RunID+"/styleframes/"+sf1.StyleframeID+"/render", map[string]any{
		"version":        sf1.Version,
		"htmlSha256":     sf1.HTMLSHA256,
		"renderStatus":   "rendered",
		"dataUrl":        richPNG,
		"idempotencyKey": "v1-brand-new-key",
	})
	if wDupV1.Code != http.StatusConflict {
		t.Fatalf("expected 409 re-submitting processed V1 with new key, got %d", wDupV1.Code)
	}
	mu.Lock()
	if callIdx != callsBeforeDupV1 {
		t.Fatalf("duplicate V1 submission triggered upstream LLM call (%d -> %d)", callsBeforeDupV1, callIdx)
	}
	mu.Unlock()

	// 4. Calling /implement while V2 is still pending MUST return 409 Conflict!
	wPrematureV2 := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/"+dResp.RunID+"/implement", map[string]any{})
	if wPrematureV2.Code != http.StatusConflict {
		t.Fatalf("expected 409 implementing while V2 pending, got %d", wPrematureV2.Code)
	}

	// 5. Submit V2 render -> V2 passes -> Implement succeeds & freezes V2!
	wR2 := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/"+dResp.RunID+"/styleframes/"+sf1.StyleframeID+"/render", map[string]any{
		"version":        2,
		"htmlSha256":     r1Resp.Styleframe.HTMLSHA256,
		"renderStatus":   "rendered",
		"dataUrl":        richPNG,
		"idempotencyKey": "v2-k1",
	})
	if wR2.Code != http.StatusOK {
		t.Fatalf("v2 render failed: %d %s", wR2.Code, wR2.Body.String())
	}
	wImpl := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/"+dResp.RunID+"/implement", map[string]any{})
	if wImpl.Code != http.StatusOK {
		t.Fatalf("implement after V2 passed failed: %d %s", wImpl.Code, wImpl.Body.String())
	}

	// 6. Late styleframe callback AFTER ArtDirection frozen MUST return 409 Conflict!
	wLate := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/"+dResp.RunID+"/styleframes/"+sf1.StyleframeID+"/render", map[string]any{
		"version":        2,
		"htmlSha256":     r1Resp.Styleframe.HTMLSHA256,
		"renderStatus":   "rendered",
		"dataUrl":        richPNG,
		"idempotencyKey": "late-key",
	})
	if wLate.Code != http.StatusConflict {
		t.Fatalf("expected 409 on late styleframe render after freeze, got %d", wLate.Code)
	}
}

func TestQ4_ConcurrentCreateIdempotencyCountsExactUpstreamCalls(t *testing.T) {
	t.Setenv("CANVLOOM_MOTION_DISABLE_CREATIVE_DESIGN", "")
	t.Setenv("CANVLOOM_MOTION_ENABLE_CREATIVE_DESIGN", "")

	var mu sync.Mutex
	upstreamCalls := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		upstreamCalls++
		idx := upstreamCalls
		mu.Unlock()
		if idx == 1 {
			writeSSEText(w, "gpt-6.2-sol", q4TestFusedJSON)
		} else {
			writeSSEText(w, "gpt-6.2-sol", q4TestStyleframeHTML)
		}
	}))
	defer upstream.Close()

	router := setupTestRouter(t)
	provID, chanID := setupQ4MockProvider(t, router, upstream.URL)

	reqBody := map[string]any{
		"prompt":               "3D 分层爆炸拆解动画，讲清智能硬件内部光学镜头、核心芯片与电池架构原理",
		"mode":                 "standard",
		"routeMode":            "manual",
		"providerId":           provID,
		"channelId":            chanID,
		"model":                "gpt-6.2-sol",
		"enableCreativeDesign": true,
		"idempotencyKey":       "concurrent-race-key",
	}

	const concurrency = 5
	var wg sync.WaitGroup
	runIDs := make([]string, concurrency)
	codes := make([]int, concurrency)
	wg.Add(concurrency)
	for i := 0; i < concurrency; i++ {
		go func(slot int) {
			defer wg.Done()
			rec := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/design", reqBody)
			codes[slot] = rec.Code
			var resp struct {
				RunID string `json:"runId"`
			}
			_ = json.Unmarshal(rec.Body.Bytes(), &resp)
			runIDs[slot] = resp.RunID
		}(i)
	}
	wg.Wait()

	for i := 0; i < concurrency; i++ {
		if codes[i] != http.StatusOK || runIDs[i] == "" || runIDs[i] != runIDs[0] {
			t.Fatalf("concurrent create mismatch at slot %d: code=%d runId=%q expected=%q", i, codes[i], runIDs[i], runIDs[0])
		}
	}
	mu.Lock()
	actualCalls := upstreamCalls
	mu.Unlock()
	if actualCalls != 2 {
		t.Fatalf("expected exactly 2 upstream LLM calls across %d concurrent identical creates, got %d", concurrency, actualCalls)
	}

	// Same idempotencyKey with DIFFERENT payload MUST return 409 Conflict & 0 new calls!
	conflictBody := map[string]any{
		"prompt":               "完全不同的提示词",
		"mode":                 "standard",
		"routeMode":            "manual",
		"providerId":           provID,
		"channelId":            chanID,
		"model":                "gpt-6.2-sol",
		"enableCreativeDesign": true,
		"idempotencyKey":       "concurrent-race-key",
	}
	wConflict := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/design", conflictBody)
	if wConflict.Code != http.StatusConflict {
		t.Fatalf("expected 409 for same idempotencyKey with different payload, got %d", wConflict.Code)
	}
	mu.Lock()
	if upstreamCalls != 2 {
		t.Fatalf("conflict request must not invoke upstream LLM, got %d calls", upstreamCalls)
	}
	mu.Unlock()
}

func TestQ4_StandardBudgetProtectsFinalCritiqueAndExcludesBlockingStyleframe(t *testing.T) {
	t.Setenv("CANVLOOM_MOTION_DISABLE_CREATIVE_DESIGN", "")
	t.Setenv("CANVLOOM_MOTION_ENABLE_CREATIVE_DESIGN", "")

	callIdx := 0
	var implementHadImage bool
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bodyBytes, _ := io.ReadAll(r.Body)
		callIdx++
		switch callIdx {
		case 1:
			writeSSEText(w, "gpt-6.2-sol", q4TestFusedJSON)
		case 2:
			writeSSEText(w, "gpt-6.2-sol", q4TestStyleframeHTML)
		case 3:
			// VLM returns blocking defect on Standard (MaxCalls=6, remaining=3 < 2+2=4) -> MUST NOT trigger V2!
			writeSSEText(w, "gpt-6.2-sol", `{"passed":false,"hasBlockingDefects":true,"defects":[{"type":"overlap","severity":"blocking","evidence":"header overlaps lens","suggestion":"move title up"}],"summary":"blocking overlap"}`)
		case 4:
			implementHadImage = strings.Contains(string(bodyBytes), `"image_url"`)
			writeSSEText(w, "gpt-6.2-sol", q4TestFinalMotionHTML)
		default:
			t.Errorf("unexpected extra upstream call %d (Standard budget should have skipped V2)", callIdx)
			writeSSEText(w, "gpt-6.2-sol", q4TestFinalMotionHTML)
		}
	}))
	defer upstream.Close()

	router := setupTestRouter(t)
	provID, chanID := setupQ4MockProvider(t, router, upstream.URL)

	wDesign := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/design", map[string]any{
		"prompt":               "3D 分层爆炸拆解动画，讲清智能硬件内部光学镜头、核心芯片与电池架构原理",
		"mode":                 "standard",
		"qualityLoop":          true,
		"routeMode":            "manual",
		"providerId":           provID,
		"channelId":            chanID,
		"model":                "gpt-6.2-sol",
		"enableCreativeDesign": true,
	})
	if wDesign.Code != http.StatusOK {
		t.Fatalf("standard design failed: %d %s", wDesign.Code, wDesign.Body.String())
	}
	var dResp struct {
		RunID       string `json:"runId"`
		Styleframes []struct {
			StyleframeID string `json:"styleframeId"`
			Version      int    `json:"version"`
			HTMLSHA256   string `json:"htmlSha256"`
		} `json:"styleframePayloads"`
	}
	_ = json.Unmarshal(wDesign.Body.Bytes(), &dResp)
	if len(dResp.Styleframes) != 1 {
		t.Fatalf("expected 1 styleframe, got %d", len(dResp.Styleframes))
	}
	sf := dResp.Styleframes[0]

	wR1 := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/"+dResp.RunID+"/styleframes/"+sf.StyleframeID+"/render", map[string]any{
		"version":      1,
		"htmlSha256":   sf.HTMLSHA256,
		"renderStatus": "rendered",
		"dataUrl":      makeTestPNGDataURL(false),
	})
	if wR1.Code != http.StatusOK {
		t.Fatalf("v1 render failed: %d %s", wR1.Code, wR1.Body.String())
	}
	var r1Resp struct {
		NeedsRevision bool `json:"needsRevision"`
		Styleframe    struct {
			ReviewStatus string `json:"reviewStatus"`
		} `json:"styleframe"`
	}
	_ = json.Unmarshal(wR1.Body.Bytes(), &r1Resp)
	if r1Resp.NeedsRevision {
		t.Fatalf("expected V2 revision to be skipped on Standard MaxCalls=6 to protect Implementing + Final Critique")
	}
	if r1Resp.Styleframe.ReviewStatus != "failed" {
		t.Fatalf("expected failed reviewStatus on blocking defect, got %q", r1Resp.Styleframe.ReviewStatus)
	}

	// Implement MUST succeed via explicit DegradedWithoutVisual, EXCLUDING the failed blocking-defect Styleframe!
	wImpl := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/"+dResp.RunID+"/implement", map[string]any{})
	if wImpl.Code != http.StatusOK {
		t.Fatalf("implement after budget-pruned blocking styleframe failed: %d %s", wImpl.Code, wImpl.Body.String())
	}
	var implResp struct {
		FrozenArtDirection struct {
			DegradedWithoutVisual bool  `json:"degradedWithoutVisual"`
			StyleframeEvidence    []any `json:"styleframeEvidence"`
		} `json:"frozenArtDirection"`
		RunReport struct {
			BudgetPlan struct {
				MaxCalls int `json:"maxCalls"`
			} `json:"budgetPlan"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(wImpl.Body.Bytes(), &implResp)
	if !implResp.FrozenArtDirection.DegradedWithoutVisual {
		t.Fatalf("expected DegradedWithoutVisual=true when only styleframe had blocking defect")
	}
	if len(implResp.FrozenArtDirection.StyleframeEvidence) != 0 {
		t.Fatalf("blocking-defect styleframe MUST be excluded from FrozenArtDirection.StyleframeEvidence, got %d", len(implResp.FrozenArtDirection.StyleframeEvidence))
	}
	if implementHadImage {
		t.Fatalf("blocking-defect styleframe image MUST NOT be attached to Implementer")
	}
	if implResp.RunReport.BudgetPlan.MaxCalls != 6 || callIdx != 4 {
		t.Fatalf("expected Standard MaxCalls=6, upstreamCalls=4 (leaving 2 for final critique), got max=%d used=%d", implResp.RunReport.BudgetPlan.MaxCalls, callIdx)
	}
}

func TestQ4_CorruptedStyleframeAssetHashRejectedOnImplement(t *testing.T) {
	t.Setenv("CANVLOOM_MOTION_DISABLE_CREATIVE_DESIGN", "")
	t.Setenv("CANVLOOM_MOTION_ENABLE_CREATIVE_DESIGN", "")

	callIdx := 0
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callIdx++
		switch callIdx {
		case 1:
			writeSSEText(w, "gpt-6.2-sol", q4TestFusedJSON)
		case 2:
			writeSSEText(w, "gpt-6.2-sol", q4TestStyleframeHTML)
		case 3:
			writeSSEText(w, "gpt-6.2-sol", q4TestSFCritiqueJSON)
		default:
			t.Errorf("implementer must not be invoked when styleframe asset hash is corrupted (call %d)", callIdx)
			writeSSEText(w, "gpt-6.2-sol", q4TestFinalMotionHTML)
		}
	}))
	defer upstream.Close()

	dataDir := t.TempDir()
	t.Setenv("CANVLOOM_DATA_DIR", dataDir)
	router := setupTestRouter(t)
	provID, chanID := setupQ4MockProvider(t, router, upstream.URL)

	wDesign := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/design", map[string]any{
		"prompt":               "3D 分层爆炸拆解动画，讲清智能硬件内部光学镜头、核心芯片与电池架构原理",
		"mode":                 "standard",
		"routeMode":            "manual",
		"providerId":           provID,
		"channelId":            chanID,
		"model":                "gpt-6.2-sol",
		"enableCreativeDesign": true,
	})
	var dResp struct {
		RunID       string `json:"runId"`
		Styleframes []struct {
			StyleframeID string `json:"styleframeId"`
			HTMLSHA256   string `json:"htmlSha256"`
		} `json:"styleframePayloads"`
	}
	_ = json.Unmarshal(wDesign.Body.Bytes(), &dResp)
	sf := dResp.Styleframes[0]

	wR1 := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/"+dResp.RunID+"/styleframes/"+sf.StyleframeID+"/render", map[string]any{
		"version":      1,
		"htmlSha256":   sf.HTMLSHA256,
		"renderStatus": "rendered",
		"dataUrl":      makeTestPNGDataURL(false),
	})
	if wR1.Code != http.StatusOK {
		t.Fatalf("v1 render failed: %d %s", wR1.Code, wR1.Body.String())
	}

	// Tamper with the persisted PNG asset on disk to simulate corruption/mismatch
	assetsDir := filepath.Join(os.Getenv("CANVLOOM_DATA_DIR"), "assets")
	tampered := 0
	_ = filepath.Walk(assetsDir, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() && strings.HasSuffix(strings.ToLower(info.Name()), ".png") {
			if wErr := os.WriteFile(path, []byte("corrupted-png-bytes"), 0o644); wErr == nil {
				tampered++
			}
		}
		return nil
	})
	if tampered == 0 {
		t.Fatalf("expected at least 1 saved .png asset under %s to tamper", assetsDir)
	}

	wImpl := q4DoJSON(t, router, http.MethodPost, "/api/v1/motion/runs/"+dResp.RunID+"/implement", map[string]any{})
	if wImpl.Code != http.StatusConflict || !strings.Contains(wImpl.Body.String(), "hash mismatch") {
		t.Fatalf("expected 409 hash mismatch on corrupted styleframe asset, got %d %s", wImpl.Code, wImpl.Body.String())
	}
}
