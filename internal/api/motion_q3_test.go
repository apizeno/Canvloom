package api

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

type capturedUpstreamReq struct {
	Model        string
	SystemPrompt string
	UserPrompt   string
}

func setupQ3CapturingEnv(t *testing.T, handler func(callIdx int, req capturedUpstreamReq) mockChatResp) (http.Handler, string, string, *[]capturedUpstreamReq, *sync.Mutex) {
	t.Helper()
	var mu sync.Mutex
	captured := make([]capturedUpstreamReq, 0, 6)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Model    string `json:"model"`
			Messages []struct {
				Role    string `json:"role"`
				Content any    `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		var sys, usr string
		for _, m := range body.Messages {
			text, _ := m.Content.(string)
			if m.Role == "system" {
				sys = text
			} else if m.Role == "user" {
				usr = text
			}
		}
		mu.Lock()
		captured = append(captured, capturedUpstreamReq{Model: body.Model, SystemPrompt: sys, UserPrompt: usr})
		idx := len(captured)
		mu.Unlock()

		resp := handler(idx, capturedUpstreamReq{Model: body.Model, SystemPrompt: sys, UserPrompt: usr})
		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"id":    "chatcmpl-q3",
			"model": body.Model,
			"choices": []map[string]any{
				{
					"index":         0,
					"delta":         map[string]any{"role": "assistant", "content": resp.text},
					"finish_reason": resp.finishReason,
				},
			},
			"usage": map[string]any{
				"prompt_tokens":     resp.promptTok,
				"completion_tokens": resp.compTok,
				"total_tokens":      resp.promptTok + resp.compTok,
			},
		})
		_, _ = w.Write([]byte("data: " + string(chunk) + "\n\ndata: [DONE]\n\n"))
	}))
	t.Cleanup(upstream.Close)

	router := setupTestRouter(t)
	provBody, _ := json.Marshal(map[string]any{
		"name":    "Q3 Capture Provider",
		"baseUrl": upstream.URL,
		"apiKey":  "sk-q3-mock-key",
		"channels": []map[string]any{
			{
				"protocolType": "openai.chat",
				"baseUrlMode":  "root",
				"extraConfig":  map[string]any{"allowPrivateNetwork": true},
			},
		},
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/providers", bytes.NewReader(provBody))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create provider: %d %s", rec.Code, rec.Body.String())
	}
	var provResp struct {
		ID       string `json:"id"`
		Channels []struct {
			ID string `json:"id"`
		} `json:"channels"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &provResp)

	mb, _ := json.Marshal(map[string]any{
		"providerId":      provResp.ID,
		"channelId":       provResp.Channels[0].ID,
		"providerModelId": "gpt-4o",
		"displayName":     "gpt-4o",
		"modality":        "text",
		"enabled":         true,
	})
	mRec := httptest.NewRecorder()
	mReq := httptest.NewRequest(http.MethodPost, "/api/v1/models", bytes.NewReader(mb))
	mReq.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(mRec, mReq)
	if mRec.Code != http.StatusCreated {
		t.Fatalf("register model: %d %s", mRec.Code, mRec.Body.String())
	}
	return router, provResp.ID, provResp.Channels[0].ID, &captured, &mu
}

// TestQ3_RepairAPI_AblationAndDefectPlaybookInjection drives the real HTTP API
// (Generate -> Critique -> Repair -> Finalize) and asserts actual captured
// upstream ChatRequests match RetrievalTrace across experimental, request-flag
// ablation, and env-var ablation modes.
func TestQ3_RepairAPI_AblationAndDefectPlaybookInjection(t *testing.T) {
	specJSON := `{"schemaVersion":"1.0","title":"Camera Cutaway","intent":{"type":"product-explainer","objective":"Explain optics","audience":"engineers"},"canvas":{"width":1920,"height":1080,"fps":60,"duration":8},"seed":2026,"artDirection":{"concept":"exploded lens","palette":["#0a0a0c","#f5f5f7","#10b981"],"typography":"sans","composition":"split","motionLanguage":"mechanical"},"scenes":[{"id":"s01","start":0,"end":4,"purpose":"hook","visual":"lens","camera":"dolly-in","engine":"gsap-svg","primitives":["explodeLayers"],"transition":"continuous"},{"id":"s02","start":4,"end":8,"purpose":"resolve","visual":"lockup","camera":"pull-back","engine":"gsap-svg","primitives":["drawSvgPath"],"transition":"continuous"}]}`
	validHTML := `<!doctype html><html><body><div id="stage"></div><script src="/motion/gsap.min.js"></script><script src="/motion/canvloom-runtime.js"></script><script src="/motion/canvloom-primitives.js"></script><script>const DURATION=8;const tl=gsap.timeline({paused:true});CanvloomPrimitives.explodeLayers(tl,'.layer',1);window.CanvloomMotion.registerTimeline(tl,DURATION);</script></body></html>`
	critiqueFailJSON := `{"protocolVersion":"2.1","scoreScale":"0-100","passed":false,"dimensions":{"visualAesthetics":62,"creativeDistinctiveness":68,"motionExpression":65,"visualDetail":64,"rhythmContinuity":70,"intentAlignment":75,"technicalExecution":80},"defects":[{"id":"d-overlap","sceneId":"s01","timeRange":[1.0,2.5],"severity":"critical","category":"objective_visual","type":"text_overlap","evidence":"headline collides with callout","suggestion":"increase vertical gap","repairScope":"scene","evidenceFrames":[0]}],"summary":"text overlap in s01"}`

	runFlow := func(enableParam, disableParam bool, setDisableEnv bool) ([]capturedUpstreamReq, map[string]any) {
		if setDisableEnv {
			t.Setenv("CANVLOOM_MOTION_DISABLE_TASK_ROUTING", "1")
		}
		router, provID, chID, captured, mu := setupQ3CapturingEnv(t, func(callIdx int, _ capturedUpstreamReq) mockChatResp {
			switch callIdx {
			case 1: // Planning
				return mockChatResp{text: specJSON, finishReason: "stop", promptTok: 500, compTok: 200}
			case 2: // Implementing
				return mockChatResp{text: validHTML, finishReason: "stop", promptTok: 600, compTok: 400}
			case 3: // Visual Critique
				return mockChatResp{text: critiqueFailJSON, finishReason: "stop", promptTok: 800, compTok: 150}
			default: // Targeted Repair
				return mockChatResp{text: validHTML, finishReason: "stop", promptTok: 700, compTok: 420}
			}
		})

		// 1. POST /api/v1/motion/generate
		genPayload, _ := json.Marshal(map[string]any{
			"prompt":             "用3D分层爆炸动画讲清智能相机光学镜头与芯片架构原理",
			"stylePreset":        "3d-product-explainer",
			"aspectRatio":        "16:9",
			"durationSec":        8,
			"language":           "zh",
			"mode":               "standard",
			"routeMode":          "manual",
			"providerId":         provID,
			"channelId":          chID,
			"model":              "gpt-4o",
			"enableTaskRouting":  enableParam,
			"disableTaskRouting": disableParam,
		})
		genRec := httptest.NewRecorder()
		genReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genPayload))
		genReq.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(genRec, genReq)
		if genRec.Code != http.StatusOK {
			t.Fatalf("generate failed: %d %s", genRec.Code, genRec.Body.String())
		}
		var genBody struct {
			RunID      string `json:"runId"`
			RevisionID string `json:"revisionId"`
			HTMLSHA256 string `json:"htmlSha256"`
		}
		_ = json.Unmarshal(genRec.Body.Bytes(), &genBody)

		// 2. POST /api/v1/motion/runs/:runId/critique (with real valid JPEG frame)
		imgB64 := makeQ3TestJPEGDataURL(t, 320, 180)
		critPayload, _ := json.Marshal(map[string]any{
			"revisionId": genBody.RevisionID,
			"htmlSha256": genBody.HTMLSHA256,
			"capture": map[string]any{
				"status":       "succeeded",
				"renderStatus": "succeeded",
				"frames": []map[string]any{
					{"index": 0, "timeSec": 1.5, "width": 320, "height": 180, "dataUrl": imgB64, "sceneId": "s01"},
				},
			},
		})
		critRec := httptest.NewRecorder()
		critReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+genBody.RunID+"/critique", bytes.NewReader(critPayload))
		critReq.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(critRec, critReq)
		if critRec.Code != http.StatusOK {
			t.Fatalf("critique failed: %d %s", critRec.Code, critRec.Body.String())
		}

		// 3. POST /api/v1/motion/runs/:runId/repair
		repPayload, _ := json.Marshal(map[string]any{
			"parentRevisionId": genBody.RevisionID,
			"idempotencyKey":   "q3-rep-1",
		})
		repRec := httptest.NewRecorder()
		repReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+genBody.RunID+"/repair", bytes.NewReader(repPayload))
		repReq.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(repRec, repReq)
		if repRec.Code != http.StatusOK {
			t.Fatalf("repair failed: %d %s", repRec.Code, repRec.Body.String())
		}
		var repBody map[string]any
		_ = json.Unmarshal(repRec.Body.Bytes(), &repBody)

		mu.Lock()
		reqs := append([]capturedUpstreamReq(nil), (*captured)...)
		mu.Unlock()
		return reqs, repBody
	}

	// Case 0: Default (unspecified) -> Static Compatibility mode across Generate AND Repair
	defReqs, defRep := runFlow(false, false, false)
	if strings.Contains(defReqs[0].SystemPrompt, "industrial-breakdown") || strings.Contains(defReqs[3].SystemPrompt, "kb-defect-repair-layout") {
		t.Fatalf("default unspecified request must use Static Compatibility mode across Generate and Repair")
	}
	defTrace := defRep["runReport"].(map[string]any)["retrievalTrace"].(map[string]any)
	if defTrace["taskRoutingEnabled"] != false {
		t.Fatalf("expected default taskRoutingEnabled=false")
	}

	// Case A: Explicit Experimental Opt-In (enableTaskRouting=true)
	expReqs, expRep := runFlow(true, false, false)
	if len(expReqs) != 4 {
		t.Fatalf("expected 4 upstream calls (plan, impl, critique, repair), got %d", len(expReqs))
	}
	if !strings.Contains(expReqs[0].SystemPrompt, "industrial-breakdown") || !strings.Contains(expReqs[0].SystemPrompt, "recipe-3d-product-explainer") {
		t.Fatalf("experimental Planning ChatRequest missing Q3 domain skill / recipe")
	}
	if !strings.Contains(expReqs[3].SystemPrompt, "kb-defect-repair-layout") {
		t.Fatalf("experimental Repair ChatRequest missing defect-matched kb-defect-repair-layout")
	}
	expTrace := expRep["runReport"].(map[string]any)["retrievalTrace"].(map[string]any)
	if expTrace["taskRoutingEnabled"] != true {
		t.Fatalf("expected taskRoutingEnabled=true in experimental RetrievalTrace")
	}
	stages := expTrace["stages"].([]any)
	if len(stages) != 3 {
		t.Fatalf("expected 3 trace stages (planning, implementing, repair), got %d", len(stages))
	}
	repairStage := stages[2].(map[string]any)
	if repairStage["stage"] != "repair" || repairStage["llmInvoked"] != true {
		t.Fatalf("unexpected repair stage trace: %+v", repairStage)
	}
	injKB := toStringSlice(repairStage["injectedKnowledge"])
	if !slices.Contains(injKB, "kb-defect-repair-layout") {
		t.Fatalf("repair RetrievalTrace injectedKnowledge %v did not match ChatRequest", injKB)
	}

	// Case B: Explicit Disable overrides Enable (enable=true, disable=true -> Static Compatibility)
	ctrlReqs, ctrlRep := runFlow(true, true, false)
	if len(ctrlReqs) != 4 {
		t.Fatalf("expected 4 upstream calls in control group, got %d", len(ctrlReqs))
	}
	if strings.Contains(ctrlReqs[0].SystemPrompt, "industrial-breakdown") || strings.Contains(ctrlReqs[0].SystemPrompt, "recipe-3d-product-explainer") {
		t.Fatalf("control Planning ChatRequest leaked Q3 skill/recipe")
	}
	if strings.Contains(ctrlReqs[3].SystemPrompt, "kb-defect-repair-layout") || strings.Contains(ctrlReqs[3].SystemPrompt, "kb-defect-repair-motion") {
		t.Fatalf("control Repair ChatRequest leaked Q3 repair playbook")
	}
	ctrlTrace := ctrlRep["runReport"].(map[string]any)["retrievalTrace"].(map[string]any)
	if ctrlTrace["taskRoutingEnabled"] != false {
		t.Fatalf("expected taskRoutingEnabled=false in control RetrievalTrace")
	}
	ctrlRepairStage := ctrlTrace["stages"].([]any)[2].(map[string]any)
	if len(toStringSlice(ctrlRepairStage["injectedKnowledge"])) != 0 {
		t.Fatalf("control repair stage must have zero injected Q3 knowledge, got %v", ctrlRepairStage["injectedKnowledge"])
	}

	// Case C: Global CANVLOOM_MOTION_DISABLE_TASK_ROUTING=1 overrides request enableTaskRouting=true
	envReqs, envRep := runFlow(true, false, true)
	if strings.Contains(envReqs[0].SystemPrompt, "industrial-breakdown") || strings.Contains(envReqs[3].SystemPrompt, "kb-defect-repair-layout") {
		t.Fatalf("global disable env var failed to override request enableTaskRouting=true")
	}
	envTrace := envRep["runReport"].(map[string]any)["retrievalTrace"].(map[string]any)
	if envTrace["taskRoutingEnabled"] != false {
		t.Fatalf("env-var force-disable should report taskRoutingEnabled=false")
	}
}

// TestQ3_M8APILifecycle_ApproveRecallRollback verifies full M8 HTTP lifecycle:
// create -> approve -> recalled in real GenerateMotion ChatRequest -> rollback -> immediately absent.
func TestQ3_M8APILifecycle_ApproveRecallRollback(t *testing.T) {
	specJSON := `{"schemaVersion":"1.0","title":"Silk Road","intent":{"type":"data-story","objective":"Explain map","audience":"learners"},"canvas":{"width":1920,"height":1080,"fps":60,"duration":8},"seed":2026,"artDirection":{"concept":"map","palette":["#f5f0e6","#1c1917","#b91c1c"],"typography":"serif","composition":"split","motionLanguage":"editorial"},"scenes":[{"id":"s01","start":0,"end":4,"purpose":"hook","visual":"map","camera":"pan-left","engine":"gsap-svg","primitives":["drawSvgPath"],"transition":"continuous"},{"id":"s02","start":4,"end":8,"purpose":"resolve","visual":"end","camera":"pull-back","engine":"gsap-svg","primitives":["maskReveal"],"transition":"continuous"}]}`
	validHTML := `<!doctype html><html><body><div id="stage"></div><script src="/motion/gsap.min.js"></script><script src="/motion/canvloom-runtime.js"></script><script src="/motion/canvloom-primitives.js"></script><script>const DURATION=8;const tl=gsap.timeline({paused:true});window.CanvloomMotion.registerTimeline(tl,DURATION);</script></body></html>`

	router, provID, chID, captured, mu := setupQ3CapturingEnv(t, func(callIdx int, _ capturedUpstreamReq) mockChatResp {
		if callIdx%2 == 1 {
			return mockChatResp{text: specJSON, finishReason: "stop", promptTok: 400, compTok: 150}
		}
		return mockChatResp{text: validHTML, finishReason: "stop", promptTok: 500, compTok: 300}
	})

	// 1. Create M8 candidate with kind="skill" and an embedded script tag (must be sanitized & non-executable)
	candPayload, _ := json.Marshal(map[string]any{
		"kind":            "skill",
		"title":           "丝绸之路地图航线标注技巧",
		"summary":         "历史地图航线与城邦标注避免重叠",
		"content":         "在古代地图航线科普中，使用虚线渐进绘制主航线并错开城邦标注。\n<script>alert(1)</script>",
		"tags":            []string{"history", "map", "knowledge"},
		"language":        "zh",
		"topic":           "external-knowledge",
		"applicableTasks": []string{"knowledge-explainer"},
		"sourceUrl":       "https://example.org/map-guide",
		"sourceLicense":   "MIT",
	})
	cRec := httptest.NewRecorder()
	cReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/knowledge/candidates", bytes.NewReader(candPayload))
	cReq.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(cRec, cReq)
	if cRec.Code != http.StatusCreated {
		t.Fatalf("create candidate: %d %s", cRec.Code, cRec.Body.String())
	}
	var cand struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(cRec.Body.Bytes(), &cand)

	// 2. Approve candidate
	aRec := httptest.NewRecorder()
	aReq := httptest.NewRequest(http.MethodPut, "/api/v1/motion/knowledge/candidates/"+cand.ID+"/status", strings.NewReader(`{"status":"approved"}`))
	aReq.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(aRec, aReq)
	if aRec.Code != http.StatusOK {
		t.Fatalf("approve candidate: %d %s", aRec.Code, aRec.Body.String())
	}

	// 3. GenerateMotion (explicit opt-in to Q3 retrieval) -> must recall sanitized candidate & record ExternalKnowledgeVersions
	genPayload, _ := json.Marshal(map[string]any{
		"prompt":            "制作一段古代丝绸之路历史地图航线演变科普动画",
		"aspectRatio":       "16:9",
		"durationSec":       8,
		"language":          "zh",
		"mode":              "standard",
		"routeMode":         "manual",
		"providerId":        provID,
		"channelId":         chID,
		"model":             "gpt-4o",
		"enableTaskRouting": true,
	})
	g1 := httptest.NewRecorder()
	g1Req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genPayload))
	g1Req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(g1, g1Req)
	if g1.Code != http.StatusOK {
		t.Fatalf("generate #1: %d %s", g1.Code, g1.Body.String())
	}
	mu.Lock()
	plan1 := (*captured)[0].SystemPrompt
	mu.Unlock()
	if !strings.Contains(plan1, cand.ID) || !strings.Contains(plan1, "Never Execute Scripts") || strings.Contains(plan1, "<script>") {
		t.Fatalf("approved M8 candidate not properly recalled/sanitized in GenerateMotion #1")
	}

	// 4. Rollback candidate -> must immediately vanish from GenerateMotion #2
	rRec := httptest.NewRecorder()
	rReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/knowledge/candidates/"+cand.ID+"/rollback", nil)
	router.ServeHTTP(rRec, rReq)
	if rRec.Code != http.StatusOK {
		t.Fatalf("rollback candidate: %d %s", rRec.Code, rRec.Body.String())
	}

	g2 := httptest.NewRecorder()
	g2Req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genPayload))
	g2Req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(g2, g2Req)
	if g2.Code != http.StatusOK {
		t.Fatalf("generate #2: %d %s", g2.Code, g2.Body.String())
	}
	mu.Lock()
	plan2 := (*captured)[2].SystemPrompt
	mu.Unlock()
	if strings.Contains(plan2, cand.ID) {
		t.Fatalf("rolled-back M8 candidate %s still appeared in GenerateMotion #2", cand.ID)
	}
}

func toStringSlice(v any) []string {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, x := range arr {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func makeQ3TestJPEGDataURL(t *testing.T, w, h int) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: uint8((x * 3) % 255), G: uint8((y * 5) % 255), B: 96, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 75}); err != nil {
		t.Fatalf("encode jpeg: %v", err)
	}
	return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}
