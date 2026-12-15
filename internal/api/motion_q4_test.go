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
