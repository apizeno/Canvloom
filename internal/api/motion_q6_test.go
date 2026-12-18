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
	"sync/atomic"
	"testing"
)

func makeSolidTestPNG(r, g, b uint8) string {
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	c := color.RGBA{R: r, G: g, B: b, A: 255}
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

func TestQ6GenerateMotionAndDesignRunMockHTTP(t *testing.T) {
	v2SpecJSON := `{"schemaVersion":"2.0","title":"信号滤波","intent":{"type":"knowledge-explainer","objective":"解释滤波与放大"},"narrative":{"contentCategory":"explainer_science","narrativeMode":"progressive_explanation","audience":"大众","audienceKnowledgeLevel":"general","coreThesis":"先滤波去噪再放大","viewerTakeaway":"理解先去噪原因","externalFactChecked":false},"semanticBindings":[{"concept":"滤波","visualEntityId":"obj-filter","visualForm":"双层栅格","motionBehavior":"杂波被拦截"}],"canvas":{"width":1920,"height":1080,"fps":60,"duration":8},"seed":2026,"artDirection":{"concept":"纸墨图解","palette":["#F4F2EB","#182A34"],"typography":"无衬线","composition":"居中","motionLanguage":"清晰"},"scenes":[{"id":"s01","start":0,"end":8,"purpose":"mechanism","visual":"滤波演示","engine":"gsap-svg","objects":[{"id":"obj-title","label":"标题","role":"headline","renderKind":"html","lifecycle":[0.1,7.8],"copyText":"先滤波再放大","editableProps":["text","position"]},{"id":"obj-filter","label":"滤波器","role":"hero_subject","renderKind":"svg","lifecycle":[0.2,7.8],"editableProps":["position","scale"]}]}]}`

	fusedJSON := `{"creativeBrief":{"schemaVersion":"1.0","candidateId":"concept-a","objective":"解释滤波","targetAudience":"大众","coreConcept":"纸墨信号滤波","visualMetaphor":"筛网滤噪","subjects":[{"name":"滤波器","structure":"双栅格","appearanceAnchor":"深青描边"}],"artDirection":{"visualGoal":"清晰","palette":[{"role":"background","hex":"#F4F2EB"}],"typography":{"primaryStyle":"无衬线","scaleHierarchy":"主次分明","contrastRule":">=4.5:1"},"materials":"纸感"},"composition":{"safeMarginPercent":6,"focalZone":"中","textAndLabelZones":"上","hierarchy":["1.主体"]},"narrativeArc":{"opening":"杂波","development":"滤波","climax":"放大","ending":"总结"},"cameraAndRhythm":"平稳","keyFramesSpec":[],"assetPlan":{"items":[]},"avoid":["文字重叠"]},"spec":` + v2SpecJSON + `}`

	boundHTML := `<!doctype html><html><head><meta charset="utf-8"></head><body><div data-cv-scene="s01"><h1 data-cv-obj="obj-title" data-cv-text="obj-title">先滤波再放大</h1><svg><g data-cv-obj="obj-filter"><rect width="120" height="80"/></g></svg></div><script>const tl=gsap.timeline({paused:true});window.CanvloomMotion.registerTimeline(tl,8);</script></body></html>`

	routerEngine, provID, _, capturedReqs, mu := setupQ3CapturingEnv(t, func(callIdx int, req capturedUpstreamReq) mockChatResp {
		switch {
		case strings.Contains(req.SystemPrompt, "Q4 Fused Planning"):
			return mockChatResp{text: fusedJSON, finishReason: "stop"}
		case strings.Contains(req.SystemPrompt, "Stage 1: Planning"):
			return mockChatResp{text: v2SpecJSON, finishReason: "stop"}
		default:
			return mockChatResp{text: boundHTML, finishReason: "stop"}
		}
	})

	// 1. Standard GenerateMotion with Q6 NarrativeDirector + MotionSpecV2 + LocalPatchEdit requested.
	bodyBytes, _ := json.Marshal(map[string]any{
		"prompt":                  "制作8秒科普动画解释芯片滤波和信号放大原理",
		"mode":                    "standard",
		"durationSec":             8,
		"aspectRatio":             "16:9",
		"language":                "zh",
		"routeMode":               "manual",
		"providerId":              provID,
		"model":                   "gpt-4o",
		"disableQualityLoop":      true,
		"enableNarrativeDirector": true,
		"enableMotionSpecV2":      true,
		"enableLocalPatchEdit":    true,
		"narrativeOverride": map[string]any{
			"audience":   "高中生",
			"coreThesis": "先筛除杂波，再放大有效信号。",
		},
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	routerEngine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GenerateMotion Q6 status=%d body=%s", rec.Code, rec.Body.String())
	}

	var genResp struct {
		SpecSHA256 string `json:"specSha256"`
		Q6Flags    struct {
			NarrativeDirector         bool     `json:"narrativeDirector"`
			MotionSpecV2              bool     `json:"motionSpecV2"`
			LocalPatchEdit            bool     `json:"localPatchEdit"`
			ObjectLevelCheckAvailable bool     `json:"objectLevelCheckAvailable"`
			DegradedReasons           []string `json:"degradedReasons"`
		} `json:"q6Flags"`
		ObjectBindingReport struct {
			StaticOnly           bool `json:"staticOnly"`
			DeclaredObjects      int  `json:"declaredObjects"`
			UniqueMatchedObjects int  `json:"uniqueMatchedObjects"`
			EditableObjectCount  int  `json:"editableObjectCount"`
		} `json:"objectBindingReport"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &genResp); err != nil {
		t.Fatalf("decode generate response: %v", err)
	}
	if genResp.SpecSHA256 == "" {
		t.Fatalf("expected non-empty specSha256 in GenerateMotion response")
	}
	if !genResp.Q6Flags.NarrativeDirector || !genResp.Q6Flags.MotionSpecV2 || !genResp.Q6Flags.LocalPatchEdit {
		t.Fatalf("unexpected Q6Flags: %+v", genResp.Q6Flags)
	}
	if !genResp.Q6Flags.ObjectLevelCheckAvailable || genResp.ObjectBindingReport.EditableObjectCount != 2 || !genResp.ObjectBindingReport.StaticOnly {
		t.Fatalf("unexpected ObjectBindingReport: %+v", genResp.ObjectBindingReport)
	}

	// 2. Q4 Design API path ALSO honors NarrativeDirector & MotionSpecV2.
	mu.Lock()
	*capturedReqs = nil
	mu.Unlock()

	designBody, _ := json.Marshal(map[string]any{
		"prompt":                  "制作8秒科普动画解释芯片滤波和信号放大原理",
		"mode":                    "standard",
		"durationSec":             8,
		"aspectRatio":             "16:9",
		"language":                "zh",
		"routeMode":               "manual",
		"providerId":              provID,
		"model":                   "gpt-4o",
		"disableQualityLoop":      true,
		"enableCreativeDesign":    true,
		"enableNarrativeDirector": true,
		"enableMotionSpecV2":      true,
	})
	dReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/design", bytes.NewReader(designBody))
	dReq.Header.Set("Content-Type", "application/json")
	dRec := httptest.NewRecorder()
	routerEngine.ServeHTTP(dRec, dReq)
	if dRec.Code != http.StatusOK {
		t.Fatalf("CreateMotionDesignRun Q6 status=%d body=%s", dRec.Code, dRec.Body.String())
	}

	mu.Lock()
	defer mu.Unlock()
	if len(*capturedReqs) == 0 || !strings.Contains((*capturedReqs)[0].SystemPrompt, "Narrative Director Contract (Q6-A)") {
		t.Fatalf("expected Q4 Design API planning request to include Narrative Director Contract (Q6-A)")
	}
}

func TestQ6PatchSwitchBypassTripleLockAndVerifyLoop(t *testing.T) {
	v2SpecJSON := `{"schemaVersion":"2.0","title":"信号滤波","intent":{"type":"knowledge-explainer","objective":"解释滤波与放大"},"canvas":{"width":1920,"height":1080,"fps":60,"duration":8},"seed":2026,"artDirection":{"concept":"纸墨图解","palette":["#F4F2EB","#182A34"],"typography":"无衬线","composition":"居中","motionLanguage":"清晰"},"scenes":[{"id":"s01","start":0,"end":8,"purpose":"mechanism","visual":"滤波演示","engine":"gsap-svg","objects":[{"id":"obj-title","label":"标题","role":"headline","renderKind":"html","lifecycle":[0.1,7.8],"copyText":"先滤波再放大","editableProps":["text","position","color","visibility"]},{"id":"obj-filter","label":"滤波器","role":"hero_subject","renderKind":"svg","lifecycle":[0.2,7.8],"editableProps":["position","scale"]}]}]}`
	boundHTML := `<!doctype html><html><head><meta charset="utf-8"></head><body><div data-cv-scene="s01"><h1 data-cv-obj="obj-title" data-cv-text="obj-title">先滤波再放大</h1><svg><g data-cv-obj="obj-filter"><rect width="120" height="80"/></g></svg></div><script>const tl=gsap.timeline({paused:true});window.CanvloomMotion.registerTimeline(tl,8);</script></body></html>`

	routerEngine, provID, _, _, _ := setupQ3CapturingEnv(t, func(callIdx int, req capturedUpstreamReq) mockChatResp {
		if strings.Contains(req.SystemPrompt, "Stage 1: Planning") {
			return mockChatResp{text: v2SpecJSON, finishReason: "stop"}
		}
		return mockChatResp{text: boundHTML, finishReason: "stop"}
	})

	// P0: Run with LocalPatch default OFF -> direct /patch call MUST return 403 (even with source=user_direct).
	genOffBody, _ := json.Marshal(map[string]any{
		"prompt":             "科普滤波",
		"mode":               "standard",
		"durationSec":        8,
		"aspectRatio":        "16:9",
		"language":           "zh",
		"routeMode":          "manual",
		"providerId":         provID,
		"model":              "gpt-4o",
		"disableQualityLoop": true,
		"enableMotionSpecV2": true,
	})
	offRec := httptest.NewRecorder()
	offReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genOffBody))
	offReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(offRec, offReq)
	if offRec.Code != http.StatusOK {
		t.Fatalf("generate default-off failed: %d", offRec.Code)
	}
	var offRes struct {
		RunID      string `json:"runId"`
		RevisionID string `json:"revisionId"`
		HTMLSHA256 string `json:"htmlSha256"`
		SpecSHA256 string `json:"specSha256"`
	}
	_ = json.Unmarshal(offRec.Body.Bytes(), &offRes)

	bypassBytes, _ := json.Marshal(map[string]any{
		"baseRevisionId": offRes.RevisionID,
		"baseHtmlSha256": offRes.HTMLSHA256,
		"baseSpecSha256": offRes.SpecSHA256,
		"source":         "user_direct",
		"ops":            []map[string]any{{"op": "set_text", "objectId": "obj-title", "text": "Bypass"}},
	})
	bypassRec := httptest.NewRecorder()
	bypassReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+offRes.RunID+"/patch", bytes.NewReader(bypassBytes))
	bypassReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(bypassRec, bypassReq)
	if bypassRec.Code != http.StatusForbidden {
		t.Fatalf("P0 switch bypass: expected 403 on default-off run, got %d: %s", bypassRec.Code, bypassRec.Body.String())
	}

	// Now generate a run with LocalPatch explicitly ENABLED.
	genOnBody, _ := json.Marshal(map[string]any{
		"prompt":               "科普滤波",
		"mode":                 "standard",
		"durationSec":          8,
		"aspectRatio":          "16:9",
		"language":             "zh",
		"routeMode":            "manual",
		"providerId":           provID,
		"model":                "gpt-4o",
		"disableQualityLoop":   true,
		"enableMotionSpecV2":   true,
		"enableLocalPatchEdit": true,
	})
	genRec := httptest.NewRecorder()
	genReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genOnBody))
	genReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(genRec, genReq)
	if genRec.Code != http.StatusOK {
		t.Fatalf("generate failed: %d %s", genRec.Code, genRec.Body.String())
	}
	var genRes struct {
		RunID      string `json:"runId"`
		RevisionID string `json:"revisionId"`
		HTMLSHA256 string `json:"htmlSha256"`
		SpecSHA256 string `json:"specSha256"`
	}
	_ = json.Unmarshal(genRec.Body.Bytes(), &genRes)

	// P1: Missing baseSpecSha256 MUST return 400 (never auto-pass).
	missingSpecBytes, _ := json.Marshal(map[string]any{
		"baseRevisionId": genRes.RevisionID,
		"baseHtmlSha256": genRes.HTMLSHA256,
		"ops":            []map[string]any{{"op": "set_text", "objectId": "obj-title", "text": "NoSpecHash"}},
	})
	msRec := httptest.NewRecorder()
	msReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+genRes.RunID+"/patch", bytes.NewReader(missingSpecBytes))
	msReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(msRec, msReq)
	if msRec.Code != http.StatusBadRequest {
		t.Fatalf("P1 triple lock: expected 400 when baseSpecSha256 missing, got %d: %s", msRec.Code, msRec.Body.String())
	}

	// P1: Mismatched baseSpecSha256 MUST return 409 with authoritative activeSpecSha256.
	badSpecBytes, _ := json.Marshal(map[string]any{
		"baseRevisionId": genRes.RevisionID,
		"baseHtmlSha256": genRes.HTMLSHA256,
		"baseSpecSha256": "deadbeefspec",
		"ops":            []map[string]any{{"op": "set_text", "objectId": "obj-title", "text": "BadSpecHash"}},
	})
	bsRec := httptest.NewRecorder()
	bsReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+genRes.RunID+"/patch", bytes.NewReader(badSpecBytes))
	bsReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(bsRec, bsReq)
	if bsRec.Code != http.StatusConflict || !strings.Contains(bsRec.Body.String(), genRes.SpecSHA256) {
		t.Fatalf("P1 triple lock: expected 409 with authoritative spec hash, got %d: %s", bsRec.Code, bsRec.Body.String())
	}

	// P0 + P1: Valid triple-locked patch creates pending_runtime_verification candidate;
	// SelectedRevisionID remains rev-000 until verified!
	patchPayload := map[string]any{
		"baseRevisionId":  genRes.RevisionID,
		"baseHtmlSha256":  genRes.HTMLSHA256,
		"baseSpecSha256":  genRes.SpecSHA256,
		"source":          "user_direct",
		"targetObjectIds": []string{"obj-title"},
		"idempotencyKey":  "idem-patch-1",
		"ops": []map[string]any{
			{"op": "set_text", "objectId": "obj-title", "text": "先去噪，后放大"},
			{"op": "set_style", "objectId": "obj-title", "color": "#0F766E"},
		},
	}
	pBytes, _ := json.Marshal(patchPayload)
	pRec := httptest.NewRecorder()
	pReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+genRes.RunID+"/patch", bytes.NewReader(pBytes))
	pReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(pRec, pReq)
	if pRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on valid patch, got %d: %s", pRec.Code, pRec.Body.String())
	}
	var pRes struct {
		Applied              bool   `json:"applied"`
		RevisionID           string `json:"revisionId"`
		SelectedRevisionID   string `json:"selectedRevisionId"`
		ActiveRevisionID     string `json:"activeRevisionId"`
		HTML                 string `json:"html"`
		HTMLSHA256           string `json:"htmlSha256"`
		SpecSHA256           string `json:"specSha256"`
		RuntimeVerified      bool   `json:"runtimeVerified"`
		VerificationState    string `json:"verificationState"`
		NonTargetCheckPassed bool   `json:"nonTargetCheckPassed"`
		LLMCallsUsed         int    `json:"llmCallsUsed"`
	}
	_ = json.Unmarshal(pRec.Body.Bytes(), &pRes)
	if !pRes.Applied || !pRes.NonTargetCheckPassed || pRes.LLMCallsUsed != 0 || !strings.Contains(pRes.HTML, "先去噪，后放大") {
		t.Fatalf("unexpected patch result: %+v", pRes)
	}
	if pRes.RuntimeVerified || pRes.VerificationState != "pending_runtime_verification" || pRes.SelectedRevisionID != "rev-000" || pRes.ActiveRevisionID != "rev-001" {
		t.Fatalf("P0 verification loop violation: %+v", pRes)
	}

	// Idempotent replay -> identical 200 response.
	pRec2 := httptest.NewRecorder()
	pReq2 := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+genRes.RunID+"/patch", bytes.NewReader(pBytes))
	pReq2.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(pRec2, pReq2)
	if pRec2.Code != http.StatusOK || pRec2.Body.String() != pRec.Body.String() {
		t.Fatalf("expected idempotent replay match, got %d", pRec2.Code)
	}

	// P0: Verify via POST /patch/verify with hash-bound before/after runtime probes -> promotes rev-001!
	verifyBytes, _ := json.Marshal(map[string]any{
		"revisionId": pRes.RevisionID,
		"htmlSha256": pRes.HTMLSHA256,
		"specSha256": pRes.SpecSHA256,
		"action":     "verify",
		"beforeProbe": map[string]any{
			"timeSec": 1.0,
			"objects": []map[string]any{
				{"objectId": "obj-title", "present": true, "visible": true, "text": "先滤波再放大", "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.4, "height": 0.1}},
				{"objectId": "obj-filter", "present": true, "visible": true, "bbox": map[string]any{"x": 0.3, "y": 0.4, "width": 0.3, "height": 0.2}},
			},
		},
		"afterProbe": map[string]any{
			"timeSec": 1.0,
			"objects": []map[string]any{
				{"objectId": "obj-title", "present": true, "visible": true, "text": "先去噪，后放大", "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.4, "height": 0.1}},
				{"objectId": "obj-filter", "present": true, "visible": true, "bbox": map[string]any{"x": 0.3, "y": 0.4, "width": 0.3, "height": 0.2}},
			},
		},
	})
	vRec := httptest.NewRecorder()
	vReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+genRes.RunID+"/patch/verify", bytes.NewReader(verifyBytes))
	vReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(vRec, vReq)
	if vRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on patch verify, got %d: %s", vRec.Code, vRec.Body.String())
	}
	var vRes struct {
		Verified           bool   `json:"verified"`
		RuntimeVerified    bool   `json:"runtimeVerified"`
		VerificationState  string `json:"verificationState"`
		SelectedRevisionID string `json:"selectedRevisionId"`
	}
	_ = json.Unmarshal(vRec.Body.Bytes(), &vRes)
	if !vRes.Verified || !vRes.RuntimeVerified || vRes.VerificationState != "runtime_verified" || vRes.SelectedRevisionID != "rev-001" {
		t.Fatalf("unexpected verify response: %+v", vRes)
	}

	// P0: Global kill-switch CANVLOOM_MOTION_DISABLE_LOCAL_PATCH=1 blocks further /patch (403)
	// while STILL allowing safe /rollback recovery (200)!
	t.Setenv("CANVLOOM_MOTION_DISABLE_LOCAL_PATCH", "1")
	p2Bytes, _ := json.Marshal(map[string]any{
		"baseRevisionId": pRes.RevisionID,
		"baseHtmlSha256": pRes.HTMLSHA256,
		"baseSpecSha256": pRes.SpecSHA256,
		"source":         "user_direct",
		"ops":            []map[string]any{{"op": "set_text", "objectId": "obj-title", "text": "BlockedByEnv"}},
	})
	p2Rec := httptest.NewRecorder()
	p2Req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+genRes.RunID+"/patch", bytes.NewReader(p2Bytes))
	p2Req.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(p2Rec, p2Req)
	if p2Rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when CANVLOOM_MOTION_DISABLE_LOCAL_PATCH=1, got %d", p2Rec.Code)
	}

	rbBytes, _ := json.Marshal(map[string]any{"action": "undo"})
	rbRec := httptest.NewRecorder()
	rbReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+genRes.RunID+"/rollback", bytes.NewReader(rbBytes))
	rbReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(rbRec, rbReq)
	if rbRec.Code != http.StatusOK || !strings.Contains(rbRec.Body.String(), "先滤波再放大") {
		t.Fatalf("expected rollback to succeed even under global patch disable, got %d: %s", rbRec.Code, rbRec.Body.String())
	}
}

func TestQ6QualityLoopV2ProductionScenariosAG(t *testing.T) {
	v2SpecJSON := `{"schemaVersion":"2.0","title":"信号滤波","intent":{"type":"knowledge-explainer","objective":"解释滤波与放大"},"canvas":{"width":1920,"height":1080,"fps":60,"duration":8},"seed":2026,"artDirection":{"concept":"纸墨图解","palette":["#F4F2EB","#182A34"],"typography":"无衬线","composition":"居中","motionLanguage":"清晰"},"scenes":[{"id":"s01","start":0,"end":8,"purpose":"mechanism","visual":"滤波演示","engine":"gsap-svg","objects":[{"id":"obj-title","label":"标题","role":"headline","renderKind":"html","lifecycle":[0.1,7.8],"copyText":"先滤波再放大","editableProps":["text","position","color","visibility"]},{"id":"obj-filter","label":"滤波器","role":"hero_subject","renderKind":"svg","lifecycle":[0.2,7.8],"editableProps":["position","scale"]}]}]}`
	boundHTML := `<!doctype html><html><head><meta charset="utf-8"></head><body><div data-cv-scene="s01"><h1 data-cv-obj="obj-title" data-cv-text="obj-title">先滤波再放大</h1><svg><g data-cv-obj="obj-filter"><rect width="120" height="80"/></g></svg></div><script>const tl=gsap.timeline({paused:true});window.CanvloomMotion.registerTimeline(tl,8);</script></body></html>`

	pngA := makeSolidTestPNG(20, 30, 40)
	pngB := makeSolidTestPNG(220, 210, 200)

	makeCapture := func() map[string]any {
		return map[string]any{
			"status": "succeeded",
			"frames": []map[string]any{
				{"index": 1, "timeSec": 0.5, "event": "opening", "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + pngA},
				{"index": 2, "timeSec": 2.0, "event": "mid", "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + pngA},
				{"index": 3, "timeSec": 4.0, "event": "mid", "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + pngA},
				{"index": 4, "timeSec": 7.5, "event": "ending", "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + pngB},
			},
		}
	}

	// --- Scenario A: High-quality draft (subjective-only defect, 0 blocking) -> stop_accept, 0 repair calls ---
	t.Run("ScenarioA_HighQualityDraftStopsRepair", func(t *testing.T) {
		highQualityCritique := `{"scoreScale":"0-100","passed":false,"summary":"Strong draft with minor subjective pacing note","dimensions":{"visualBeauty":88,"creativity":85,"motion":86,"visualDetail":84,"rhythm":85,"intent":88,"consistency":86},"defects":[{"severity":"major","category":"subjective_aesthetic","type":"pacing","description":"Could feel slightly snappier","frameIds":[2]}],"reviewLimitations":[]}`
		routerEngine, provID, _, captured, mu := setupQ3CapturingEnv(t, func(callIdx int, req capturedUpstreamReq) mockChatResp {
			switch {
			case strings.Contains(req.SystemPrompt, "Stage 1: Planning"):
				return mockChatResp{text: v2SpecJSON, finishReason: "stop"}
			case strings.Contains(req.SystemPrompt, "Visual Critic") || strings.Contains(req.UserPrompt, "Evaluate") || len(req.UserPrompt) > 0 && strings.Contains(req.SystemPrompt, "scoreScale"):
				return mockChatResp{text: highQualityCritique, finishReason: "stop"}
			default:
				return mockChatResp{text: boundHTML, finishReason: "stop"}
			}
		})
		genBody, _ := json.Marshal(map[string]any{
			"prompt": "科普滤波", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9", "language": "zh",
			"routeMode": "manual", "providerId": provID, "model": "gpt-4o",
			"enableMotionSpecV2": true, "enableLocalPatchEdit": true, "enableQualityLoopV2": true,
		})
		gRec := httptest.NewRecorder()
		gReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genBody))
		gReq.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(gRec, gReq)
		var gRes struct {
			RunID      string `json:"runId"`
			RevisionID string `json:"revisionId"`
			HTMLSHA256 string `json:"htmlSha256"`
		}
		_ = json.Unmarshal(gRec.Body.Bytes(), &gRes)

		cBody, _ := json.Marshal(map[string]any{
			"revisionId": gRes.RevisionID, "htmlSha256": gRes.HTMLSHA256, "capture": makeCapture(),
		})
		cRec := httptest.NewRecorder()
		cReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/critique", bytes.NewReader(cBody))
		cReq.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(cRec, cReq)
		if cRec.Code != http.StatusOK {
			t.Fatalf("Scenario A critique failed: %d %s", cRec.Code, cRec.Body.String())
		}
		var cRes struct {
			ShouldRepair      bool `json:"shouldRepair"`
			FramesBeforeDedup int  `json:"framesBeforeDedup"`
			FramesAfterDedup  int  `json:"framesAfterDedup"`
			QL2Decision       struct {
				Action string `json:"action"`
			} `json:"ql2Decision"`
		}
		_ = json.Unmarshal(cRec.Body.Bytes(), &cRes)
		if cRes.ShouldRepair || cRes.QL2Decision.Action != "stop_accept" {
			t.Fatalf("Scenario A expected stop_accept & shouldRepair=false, got %+v", cRes)
		}
		if cRes.FramesBeforeDedup != 4 || cRes.FramesAfterDedup != 2 {
			t.Fatalf("Scenario A expected dedup 4->2 frames, got %d->%d", cRes.FramesBeforeDedup, cRes.FramesAfterDedup)
		}
		mu.Lock()
		callCount := len(*captured)
		mu.Unlock()
		if callCount != 3 { // 1 plan + 1 impl + 1 critique (0 repair!)
			t.Fatalf("Scenario A expected 3 total upstream calls, got %d", callCount)
		}
	})

	// --- Scenario B: Localized defect + Layer 1.5 probe protects timestamp -> Patch Engine (0 LLM repair calls) -> verify ---
	t.Run("ScenarioB_LocalizedDefectPatchedAndVerified", func(t *testing.T) {
		overlapCritique := `{"scoreScale":"0-100","passed":false,"summary":"Title overlaps filter","dimensions":{"visualBeauty":72,"creativity":80,"motion":80,"visualDetail":75,"rhythm":80,"intent":82,"consistency":80},"defects":[{"severity":"major","category":"vlm_visual_defect","type":"text_overlap","description":"Title overlaps filter","elementHint":"obj-title","frameIds":[2]}],"reviewLimitations":[]}`
		routerEngine, provID, _, captured, mu := setupQ3CapturingEnv(t, func(callIdx int, req capturedUpstreamReq) mockChatResp {
			switch {
			case strings.Contains(req.SystemPrompt, "Stage 1: Planning"):
				return mockChatResp{text: v2SpecJSON, finishReason: "stop"}
			case strings.Contains(req.SystemPrompt, "scoreScale"):
				return mockChatResp{text: overlapCritique, finishReason: "stop"}
			default:
				return mockChatResp{text: boundHTML, finishReason: "stop"}
			}
		})
		genBody, _ := json.Marshal(map[string]any{
			"prompt": "科普滤波", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9", "language": "zh",
			"routeMode": "manual", "providerId": provID, "model": "gpt-4o",
			"enableMotionSpecV2": true, "enableLocalPatchEdit": true, "enableQualityLoopV2": true,
		})
		gRec := httptest.NewRecorder()
		gReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genBody))
		gReq.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(gRec, gReq)
		var gRes struct {
			RunID      string `json:"runId"`
			RevisionID string `json:"revisionId"`
			HTMLSHA256 string `json:"htmlSha256"`
		}
		_ = json.Unmarshal(gRec.Body.Bytes(), &gRes)

		// Include Layer 1.5 probe snapshot flagging suspected_layout_issue at t=2.0s so dedup protects t=2.0s!
		cBody, _ := json.Marshal(map[string]any{
			"revisionId": gRes.RevisionID, "htmlSha256": gRes.HTMLSHA256,
			"capture": makeCapture(),
			"probeSnapshots": []map[string]any{
				{
					"timeSec": 2.0,
					"objects": []map[string]any{
						{"objectId": "obj-title", "role": "headline", "existsAtRuntime": true, "visible": true, "effectiveOpacity": 1.0, "text": "先滤波再放大", "bbox": map[string]any{"x": 0.2, "y": 0.2, "width": 0.4, "height": 0.2}},
						{"objectId": "obj-filter", "role": "headline", "existsAtRuntime": true, "visible": true, "effectiveOpacity": 1.0, "text": "滤波器说明", "bbox": map[string]any{"x": 0.25, "y": 0.22, "width": 0.4, "height": 0.2}},
					},
				},
			},
		})
		cRec := httptest.NewRecorder()
		cReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/critique", bytes.NewReader(cBody))
		cReq.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(cRec, cReq)
		var cRes struct {
			ShouldRepair     bool `json:"shouldRepair"`
			FramesAfterDedup int  `json:"framesAfterDedup"`
			QL2Decision      struct {
				Action string `json:"action"`
			} `json:"ql2Decision"`
		}
		_ = json.Unmarshal(cRec.Body.Bytes(), &cRes)
		if !cRes.ShouldRepair || cRes.QL2Decision.Action != "local_patch_first" {
			t.Fatalf("Scenario B expected local_patch_first, got %+v", cRes)
		}
		if cRes.FramesAfterDedup != 3 { // t=2.0s protected by Layer 1.5 probe!
			t.Fatalf("Scenario B expected Layer 1.5 to protect t=2.0s (3 frames kept), got %d", cRes.FramesAfterDedup)
		}

		// Execute /repair -> MUST use deterministic local_patch with 0 extra LLM calls!
		mu.Lock()
		callsBeforeRepair := len(*captured)
		mu.Unlock()
		rBody, _ := json.Marshal(map[string]any{"parentRevisionId": gRes.RevisionID})
		rRec := httptest.NewRecorder()
		rReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/repair", bytes.NewReader(rBody))
		rReq.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(rRec, rReq)
		if rRec.Code != http.StatusOK {
			t.Fatalf("Scenario B repair failed: %d %s", rRec.Code, rRec.Body.String())
		}
		mu.Lock()
		callsAfterRepair := len(*captured)
		mu.Unlock()
		if callsAfterRepair != callsBeforeRepair {
			t.Fatalf("Scenario B expected 0 LLM calls during local_patch repair, got +%d", callsAfterRepair-callsBeforeRepair)
		}
		var rRes struct {
			RepairMode         string `json:"repairMode"`
			RevisionID         string `json:"revisionId"`
			SelectedRevisionID string `json:"selectedRevisionId"`
			HTMLSHA256         string `json:"htmlSha256"`
			SpecSHA256         string `json:"specSha256"`
			RuntimeVerified    bool   `json:"runtimeVerified"`
			VerificationState  string `json:"verificationState"`
		}
		_ = json.Unmarshal(rRec.Body.Bytes(), &rRes)
		if rRes.RepairMode != "local_patch" || rRes.RuntimeVerified || rRes.SelectedRevisionID != "rev-000" {
			t.Fatalf("Scenario B unexpected repair result: %+v", rRes)
		}

		// QualityLoop auto-repair MUST NOT be allowed accept_unverified (403)!
		accBytes, _ := json.Marshal(map[string]any{
			"revisionId": rRes.RevisionID, "htmlSha256": rRes.HTMLSHA256, "specSha256": rRes.SpecSHA256, "action": "accept_unverified",
		})
		accRec := httptest.NewRecorder()
		accReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/patch/verify", bytes.NewReader(accBytes))
		accReq.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(accRec, accReq)
		if accRec.Code != http.StatusForbidden {
			t.Fatalf("Scenario B expected 403 for accept_unverified on quality_loop_local, got %d", accRec.Code)
		}
	})

	// --- Scenario C: Local patch fails -> preserves original rev-000 ---
	t.Run("ScenarioC_LocalPatchFailurePreservesOriginal", func(t *testing.T) {
		unmappableDefect := `{"scoreScale":"0-100","passed":false,"summary":"Intent mismatch","dimensions":{"visualBeauty":65,"creativity":65,"motion":70,"visualDetail":70,"rhythm":70,"intent":55,"consistency":70},"defects":[{"severity":"major","category":"vlm_visual_defect","type":"intent_mismatch","description":"Wrong concept","elementHint":"obj-title","frameIds":[1]}],"reviewLimitations":[]}`
		routerEngine, provID, _, _, _ := setupQ3CapturingEnv(t, func(callIdx int, req capturedUpstreamReq) mockChatResp {
			switch {
			case strings.Contains(req.SystemPrompt, "Stage 1: Planning"):
				return mockChatResp{text: v2SpecJSON, finishReason: "stop"}
			case strings.Contains(req.SystemPrompt, "scoreScale"):
				return mockChatResp{text: unmappableDefect, finishReason: "stop"}
			default:
				return mockChatResp{text: boundHTML, finishReason: "stop"}
			}
		})
		genBody, _ := json.Marshal(map[string]any{
			"prompt": "科普滤波", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9", "language": "zh",
			"routeMode": "manual", "providerId": provID, "model": "gpt-4o",
			"enableMotionSpecV2": true, "enableLocalPatchEdit": true, "enableQualityLoopV2": true,
		})
		gRec := httptest.NewRecorder()
		gReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genBody))
		gReq.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(gRec, gReq)
		var gRes struct {
			RunID      string `json:"runId"`
			RevisionID string `json:"revisionId"`
			HTMLSHA256 string `json:"htmlSha256"`
		}
		_ = json.Unmarshal(gRec.Body.Bytes(), &gRes)

		cBody, _ := json.Marshal(map[string]any{"revisionId": gRes.RevisionID, "htmlSha256": gRes.HTMLSHA256, "capture": makeCapture()})
		cRec := httptest.NewRecorder()
		cReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/critique", bytes.NewReader(cBody))
		cReq.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(cRec, cReq)

		rBody, _ := json.Marshal(map[string]any{"parentRevisionId": gRes.RevisionID, "fallbackToFullRepair": false})
		rRec := httptest.NewRecorder()
		rReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/repair", bytes.NewReader(rBody))
		rReq.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(rRec, rReq)
		var rRes struct {
			RepairMode         string `json:"repairMode"`
			RolledBack         bool   `json:"rolledBack"`
			SelectedRevisionID string `json:"selectedRevisionId"`
		}
		_ = json.Unmarshal(rRec.Body.Bytes(), &rRes)
		if rRes.RepairMode != "local_patch_failed" || !rRes.RolledBack || rRes.SelectedRevisionID != "rev-000" {
			t.Fatalf("Scenario C expected local_patch_failed + rolledBack + rev-000, got %+v", rRes)
		}
	})

	// --- Scenario D: No object binding -> degrades cleanly to full_repair_fallback ---
	t.Run("ScenarioD_NoObjectBindingDegradesCleanly", func(t *testing.T) {
		critique := `{"scoreScale":"0-100","passed":false,"summary":"Clipping","dimensions":{"visualBeauty":68,"creativity":75,"motion":75,"visualDetail":72,"rhythm":75,"intent":78,"consistency":75},"defects":[{"severity":"major","category":"vlm_visual_defect","type":"text_clipping","description":"Clipped","frameIds":[1]}],"reviewLimitations":[]}`
		routerEngine, provID, _, _, _ := setupQ3CapturingEnv(t, func(callIdx int, req capturedUpstreamReq) mockChatResp {
			switch {
			case strings.Contains(req.SystemPrompt, "Stage 1: Planning"):
				return mockChatResp{text: `{"schemaVersion":"1.0","title":"滤波","canvas":{"width":1920,"height":1080,"fps":60,"duration":8},"scenes":[{"id":"s01","start":0,"end":8,"visual":"滤波","engine":"gsap-svg"}]}`, finishReason: "stop"}
			case strings.Contains(req.SystemPrompt, "scoreScale"):
				return mockChatResp{text: critique, finishReason: "stop"}
			default:
				return mockChatResp{text: boundHTML, finishReason: "stop"}
			}
		})
		genBody, _ := json.Marshal(map[string]any{
			"prompt": "科普滤波", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9", "language": "zh",
			"routeMode": "manual", "providerId": provID, "model": "gpt-4o",
			"enableQualityLoopV2": true,
		})
		gRec := httptest.NewRecorder()
		gReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genBody))
		gReq.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(gRec, gReq)
		var gRes struct {
			RunID      string `json:"runId"`
			RevisionID string `json:"revisionId"`
			HTMLSHA256 string `json:"htmlSha256"`
		}
		_ = json.Unmarshal(gRec.Body.Bytes(), &gRes)

		cBody, _ := json.Marshal(map[string]any{"revisionId": gRes.RevisionID, "htmlSha256": gRes.HTMLSHA256, "capture": makeCapture()})
		cRec := httptest.NewRecorder()
		cReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/critique", bytes.NewReader(cBody))
		cReq.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(cRec, cReq)
		var cRes struct {
			QL2Decision struct {
				Action string `json:"action"`
			} `json:"ql2Decision"`
		}
		_ = json.Unmarshal(cRec.Body.Bytes(), &cRes)
		if cRes.QL2Decision.Action != "full_repair_fallback" {
			t.Fatalf("Scenario D expected full_repair_fallback without bindings, got %+v", cRes)
		}
	})

	// --- Scenarios E, F, G: Real Gemini Mock HTTP (structured output fallback retry counted in budget, budget exhaustion = 0 calls, MAX_TOKENS rejected) ---
	t.Run("ScenariosEFG_GeminiStructuredFallbackBudgetAndMaxTokens", func(t *testing.T) {
		var geminiCalls int32
		var mode atomic.Value
		mode.Store("scenario_e")

		geminiMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := atomic.AddInt32(&geminiCalls, 1)
			rawBody, _ := io.ReadAll(r.Body)
			bodyStr := string(rawBody)
			writeSSE := func(resp map[string]any) {
				b, _ := json.Marshal(resp)
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = w.Write([]byte("data: " + string(b) + "\n\n"))
			}

			curMode := mode.Load().(string)
			// Planning & Implementing calls
			if strings.Contains(bodyStr, "Stage 1: Planning") {
				writeSSE(map[string]any{
					"candidates":    []map[string]any{{"content": map[string]any{"parts": []map[string]any{{"text": v2SpecJSON}}}, "finishReason": "STOP"}},
					"usageMetadata": map[string]any{"promptTokenCount": 120, "candidatesTokenCount": 80, "totalTokenCount": 200},
				})
				return
			}
			if !strings.Contains(bodyStr, "scoreScale") {
				writeSSE(map[string]any{
					"candidates":    []map[string]any{{"content": map[string]any{"parts": []map[string]any{{"text": boundHTML}}}, "finishReason": "STOP"}},
					"usageMetadata": map[string]any{"promptTokenCount": 200, "candidatesTokenCount": 150, "totalTokenCount": 350},
				})
				return
			}

			// Visual critique calls
			if curMode == "scenario_e" && strings.Contains(bodyStr, "responseMimeType") {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":{"code":400,"message":"unsupported responseMimeType parameter"}}`))
				return
			}
			if curMode == "scenario_g" {
				writeSSE(map[string]any{
					"candidates":    []map[string]any{{"content": map[string]any{"parts": []map[string]any{{"text": `{"scoreScale":"0-100","passed":true,"summary":"Truncated`}}}, "finishReason": "MAX_TOKENS"}},
					"usageMetadata": map[string]any{"promptTokenCount": 300, "candidatesTokenCount": 64, "totalTokenCount": 364},
				})
				return
			}
			_ = n
			okCrit := `{"scoreScale":"0-100","passed":true,"summary":"Clean pass after fallback","dimensions":{"visualBeauty":88,"creativity":86,"motion":85,"visualDetail":84,"rhythm":85,"intent":88,"consistency":87},"defects":[],"reviewLimitations":[]}`
			writeSSE(map[string]any{
				"candidates":    []map[string]any{{"content": map[string]any{"parts": []map[string]any{{"text": okCrit}}}, "finishReason": "STOP"}},
				"usageMetadata": map[string]any{"promptTokenCount": 300, "candidatesTokenCount": 110, "totalTokenCount": 410},
			})
		}))
		defer geminiMock.Close()

		routerEngine := setupTestRouter(t)
		// Register Gemini provider + model
		provBytes, _ := json.Marshal(map[string]any{
			"name":    "MockGemini",
			"baseUrl": geminiMock.URL,
			"apiKey":  "test-gemini-key",
			"channels": []map[string]any{
				{
					"name":                "Gemini Primary",
					"modality":            "text",
					"protocolType":        "gemini.generate",
					"baseUrl":             geminiMock.URL,
					"defaultModel":        "gemini-4-neon",
					"allowPrivateNetwork": true,
					"extraConfig":         map[string]any{"allowPrivateNetwork": true},
				},
			},
			"extraConfig": map[string]any{"allowPrivateNetwork": true},
		})
		pRec := httptest.NewRecorder()
		pReq := httptest.NewRequest(http.MethodPost, "/api/v1/providers", bytes.NewReader(provBytes))
		pReq.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(pRec, pReq)
		if pRec.Code != http.StatusCreated {
			t.Fatalf("create gemini provider failed: %d %s", pRec.Code, pRec.Body.String())
		}
		var provOut struct {
			ID       string `json:"id"`
			Channels []struct {
				ID string `json:"id"`
			} `json:"channels"`
		}
		_ = json.Unmarshal(pRec.Body.Bytes(), &provOut)

		modBytes, _ := json.Marshal(map[string]any{
			"providerId":      provOut.ID,
			"channelId":       provOut.Channels[0].ID,
			"providerModelId": "gemini-4-neon",
			"displayName":     "Gemini 4 Neon",
			"modality":        "text",
			"enabled":         true,
		})
		mRec := httptest.NewRecorder()
		mReq := httptest.NewRequest(http.MethodPost, "/api/v1/models", bytes.NewReader(modBytes))
		mReq.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(mRec, mReq)
		if mRec.Code != http.StatusCreated {
			t.Fatalf("create gemini model failed: %d %s", mRec.Code, mRec.Body.String())
		}

		// Generate with QL2 ON -> verifies Gemini adaptive sampling (512px)
		genBody, _ := json.Marshal(map[string]any{
			"prompt": "科普滤波", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9", "language": "zh",
			"routeMode": "manual", "providerId": provOut.ID, "model": "gemini-4-neon",
			"enableMotionSpecV2": true, "enableQualityLoopV2": true,
		})
		gRec := httptest.NewRecorder()
		gReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genBody))
		gReq.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(gRec, gReq)
		if gRec.Code != http.StatusOK {
			t.Fatalf("Gemini generate failed: %d %s", gRec.Code, gRec.Body.String())
		}
		var gRes struct {
			RunID        string `json:"runId"`
			RevisionID   string `json:"revisionId"`
			HTMLSHA256   string `json:"htmlSha256"`
			SamplingPlan struct {
				MaxLongEdgePx int `json:"maxLongEdgePx"`
			} `json:"samplingPlan"`
		}
		_ = json.Unmarshal(gRec.Body.Bytes(), &gRes)
		if gRes.SamplingPlan.MaxLongEdgePx != 512 {
			t.Fatalf("expected Gemini QL2 adaptive sampling 512px, got %d", gRes.SamplingPlan.MaxLongEdgePx)
		}

		// Scenario E: Critique hits unsupported responseMimeType -> executes 1 budget-counted prompt_only retry!
		callsBeforeE := atomic.LoadInt32(&geminiCalls)
		cBody, _ := json.Marshal(map[string]any{"revisionId": gRes.RevisionID, "htmlSha256": gRes.HTMLSHA256, "capture": makeCapture()})
		cRec := httptest.NewRecorder()
		cReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/critique", bytes.NewReader(cBody))
		cReq.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(cRec, cReq)
		callsAfterE := atomic.LoadInt32(&geminiCalls)
		if callsAfterE-callsBeforeE != 2 {
			t.Fatalf("Scenario E expected 2 upstream HTTP calls (1 failed json_object + 1 prompt_only retry), got %d", callsAfterE-callsBeforeE)
		}
		var eRes struct {
			Critique struct {
				Passed      bool `json:"passed"`
				Diagnostics struct {
					StructuredOutputMode string `json:"structuredOutputMode"`
				} `json:"diagnostics"`
			} `json:"critique"`
			RunReport struct {
				TotalCalls int `json:"totalCalls"`
			} `json:"runReport"`
		}
		_ = json.Unmarshal(cRec.Body.Bytes(), &eRes)
		if !eRes.Critique.Passed || eRes.Critique.Diagnostics.StructuredOutputMode != "prompt_only" || eRes.RunReport.TotalCalls != 4 {
			t.Fatalf("Scenario E expected passed via prompt_only with 4 total budget calls (2 gen + 2 critique), got %+v", eRes)
		}

		// Scenario G: MAX_TOKENS truncation MUST NOT be treated as valid critique!
		mode.Store("scenario_g")
		gRec2 := httptest.NewRecorder()
		gReq2 := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genBody))
		gReq2.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(gRec2, gReq2)
		var gRes2 struct {
			RunID      string `json:"runId"`
			RevisionID string `json:"revisionId"`
			HTMLSHA256 string `json:"htmlSha256"`
		}
		_ = json.Unmarshal(gRec2.Body.Bytes(), &gRes2)

		cBodyG, _ := json.Marshal(map[string]any{"revisionId": gRes2.RevisionID, "htmlSha256": gRes2.HTMLSHA256, "capture": makeCapture()})
		cRecG := httptest.NewRecorder()
		cReqG := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes2.RunID+"/critique", bytes.NewReader(cBodyG))
		cReqG.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(cRecG, cReqG)
		var resG struct {
			Critique struct {
				EvaluationStatus string `json:"evaluationStatus"`
				Passed           bool   `json:"passed"`
				Truncated        bool   `json:"truncated"`
				Diagnostics      struct {
					FailureCategory string `json:"failureCategory"`
				} `json:"diagnostics"`
			} `json:"critique"`
		}
		_ = json.Unmarshal(cRecG.Body.Bytes(), &resG)
		if resG.Critique.Passed || resG.Critique.EvaluationStatus != "failed" || !resG.Critique.Truncated || resG.Critique.Diagnostics.FailureCategory != "truncated" {
			t.Fatalf("Scenario G expected MAX_TOKENS to fail as truncated, got %+v", resG)
		}

		// Scenario F: Budget exhausted (maxTotalCalls=2 consumed by Plan+Impl) -> 0 extra upstream HTTP calls!
		genTightBody, _ := json.Marshal(map[string]any{
			"prompt": "科普滤波", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9", "language": "zh",
			"routeMode": "manual", "providerId": provOut.ID, "model": "gemini-4-neon",
			"enableMotionSpecV2": true, "enableQualityLoopV2": true,
			"budget": map[string]any{"maxCalls": 2},
		})
		gRecF := httptest.NewRecorder()
		gReqF := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genTightBody))
		gReqF.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(gRecF, gReqF)
		var gResF struct {
			RunID      string `json:"runId"`
			RevisionID string `json:"revisionId"`
			HTMLSHA256 string `json:"htmlSha256"`
		}
		_ = json.Unmarshal(gRecF.Body.Bytes(), &gResF)

		callsBeforeF := atomic.LoadInt32(&geminiCalls)
		cBodyF, _ := json.Marshal(map[string]any{"revisionId": gResF.RevisionID, "htmlSha256": gResF.HTMLSHA256, "capture": makeCapture()})
		cRecF := httptest.NewRecorder()
		cReqF := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gResF.RunID+"/critique", bytes.NewReader(cBodyF))
		cReqF.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(cRecF, cReqF)
		callsAfterF := atomic.LoadInt32(&geminiCalls)
		if callsAfterF != callsBeforeF {
			t.Fatalf("Scenario F expected 0 upstream HTTP calls when budget exhausted, got +%d", callsAfterF-callsBeforeF)
		}
	})
}

func TestQ6StateMachineBypassAndQL2VerifyRecritiqueLifecycle(t *testing.T) {
	v2SpecJSON := `{"schemaVersion":"2.0","title":"信号滤波","intent":{"type":"knowledge-explainer","objective":"解释滤波与放大"},"canvas":{"width":1920,"height":1080,"fps":60,"duration":8},"seed":2026,"artDirection":{"concept":"纸墨图解","palette":["#F4F2EB","#182A34"],"typography":"无衬线","composition":"居中","motionLanguage":"清晰"},"scenes":[{"id":"s01","start":0,"end":8,"purpose":"mechanism","visual":"滤波演示","engine":"gsap-svg","objects":[{"id":"obj-title","label":"标题","role":"headline","renderKind":"html","lifecycle":[0.1,7.8],"copyText":"先滤波再放大","editableProps":["text","position","color","visibility"]},{"id":"obj-filter","label":"滤波器","role":"hero_subject","renderKind":"svg","lifecycle":[0.2,7.8],"editableProps":["position","scale"]}]}]}`
	boundHTML := `<!doctype html><html><head><meta charset="utf-8"></head><body><div data-cv-scene="s01"><h1 data-cv-obj="obj-title" data-cv-text="obj-title">先滤波再放大</h1><svg><g data-cv-obj="obj-filter"><rect width="120" height="80"/></g></svg></div><script>const tl=gsap.timeline({paused:true});window.CanvloomMotion.registerTimeline(tl,8);</script></body></html>`

	critiqueRound := 0
	routerEngine, provID, _, _, _ := setupQ3CapturingEnv(t, func(callIdx int, req capturedUpstreamReq) mockChatResp {
		switch {
		case strings.Contains(req.SystemPrompt, "Stage 1: Planning"):
			return mockChatResp{text: v2SpecJSON, finishReason: "stop"}
		case strings.Contains(req.SystemPrompt, "scoreScale"):
			critiqueRound++
			if critiqueRound == 1 {
				return mockChatResp{text: `{"scoreScale":"0-100","passed":false,"summary":"Overlap","dimensions":{"visualBeauty":72,"creativity":80,"motion":80,"visualDetail":75,"rhythm":80,"intent":82,"consistency":80},"defects":[{"severity":"major","category":"vlm_visual_defect","type":"text_overlap","description":"Title overlaps filter","elementHint":"obj-title","frameIds":[1]}],"reviewLimitations":[]}`, finishReason: "stop"}
			}
			return mockChatResp{text: `{"scoreScale":"0-100","passed":true,"summary":"Overlap resolved cleanly","dimensions":{"visualBeauty":88,"creativity":84,"motion":85,"visualDetail":84,"rhythm":84,"intent":88,"consistency":86},"defects":[],"reviewLimitations":[]}`, finishReason: "stop"}
		default:
			return mockChatResp{text: boundHTML, finishReason: "stop"}
		}
	})

	// 1. Generate v2 work with LocalPatch + QL2 enabled
	genBody, _ := json.Marshal(map[string]any{
		"prompt": "科普滤波", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9", "language": "zh",
		"routeMode": "manual", "providerId": provID, "model": "gpt-4o",
		"enableMotionSpecV2": true, "enableLocalPatchEdit": true, "enableQualityLoopV2": true,
	})
	gRec := httptest.NewRecorder()
	gReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genBody))
	gReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(gRec, gReq)
	var gRes struct {
		RunID      string `json:"runId"`
		RevisionID string `json:"revisionId"`
		HTMLSHA256 string `json:"htmlSha256"`
		SpecSHA256 string `json:"specSha256"`
	}
	_ = json.Unmarshal(gRec.Body.Bytes(), &gRes)

	// 2. Patch rev-000 -> rev-001 (pending_runtime_verification)
	pBody, _ := json.Marshal(map[string]any{
		"baseRevisionId": gRes.RevisionID, "baseHtmlSha256": gRes.HTMLSHA256, "baseSpecSha256": gRes.SpecSHA256,
		"source": "user_direct", "targetObjectIds": []string{"obj-title"},
		"ops": []map[string]any{{"op": "set_text", "objectId": "obj-title", "text": "待验证文案"}},
	})
	pRec := httptest.NewRecorder()
	pReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/patch", bytes.NewReader(pBody))
	pReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(pRec, pReq)
	var pRes struct {
		RevisionID string `json:"revisionId"`
		HTMLSHA256 string `json:"htmlSha256"`
		SpecSHA256 string `json:"specSha256"`
	}
	_ = json.Unmarshal(pRec.Body.Bytes(), &pRes)

	// P0 Bypass Check #1: select_revision MUST reject pending_runtime_verification (409)!
	selPendingBody, _ := json.Marshal(map[string]any{"action": "select_revision", "targetRevisionId": pRes.RevisionID})
	selPendingRec := httptest.NewRecorder()
	selPendingReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/rollback", bytes.NewReader(selPendingBody))
	selPendingReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(selPendingRec, selPendingReq)
	if selPendingRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 when selecting pending_runtime_verification via select_revision, got %d: %s", selPendingRec.Code, selPendingRec.Body.String())
	}

	// P0 Bypass Check #2: verify with MISSING afterProbe MUST fail & roll back to rev-000, returning parent HTML/Spec!
	emptyVerifyBody, _ := json.Marshal(map[string]any{
		"revisionId": pRes.RevisionID, "htmlSha256": pRes.HTMLSHA256, "specSha256": pRes.SpecSHA256, "action": "verify",
	})
	evRec := httptest.NewRecorder()
	evReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/patch/verify", bytes.NewReader(emptyVerifyBody))
	evReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(evRec, evReq)
	var evRes struct {
		Verified           bool   `json:"verified"`
		RolledBack         bool   `json:"rolledBack"`
		VerificationState  string `json:"verificationState"`
		SelectedRevisionID string `json:"selectedRevisionId"`
		HTMLSHA256         string `json:"htmlSha256"`
		SpecSHA256         string `json:"specSha256"`
	}
	_ = json.Unmarshal(evRec.Body.Bytes(), &evRes)
	if evRes.Verified || !evRes.RolledBack || evRes.VerificationState != "verification_failed_rolled_back" || evRes.SelectedRevisionID != "rev-000" || evRes.HTMLSHA256 != gRes.HTMLSHA256 || evRes.SpecSHA256 != gRes.SpecSHA256 {
		t.Fatalf("expected missing afterProbe to fail and restore rev-000 hashes, got %+v", evRes)
	}

	// P0 Bypass Check #3: Duplicate/stale verify on already-failed rev-001 MUST return 409!
	dupVerifyBody, _ := json.Marshal(map[string]any{
		"revisionId": pRes.RevisionID, "htmlSha256": pRes.HTMLSHA256, "specSha256": pRes.SpecSHA256, "action": "verify",
		"afterProbe": map[string]any{"timeSec": 1.0, "objects": []map[string]any{{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.3, "height": 0.1}}}},
	})
	dvRec := httptest.NewRecorder()
	dvReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/patch/verify", bytes.NewReader(dupVerifyBody))
	dvReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(dvRec, dvReq)
	if dvRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 on stale/duplicate verify of failed rev-001, got %d: %s", dvRec.Code, dvRec.Body.String())
	}

	// P0 Bypass Check #4: select_revision on verification_failed_rolled_back rev-001 MUST return 409!
	selFailedRec := httptest.NewRecorder()
	selFailedReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/rollback", bytes.NewReader(selPendingBody))
	selFailedReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(selFailedRec, selFailedReq)
	if selFailedRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 when selecting failed rev-001 via select_revision, got %d", selFailedRec.Code)
	}

	// P0 #3: Full QL2 local patch -> technical runtime verify (NOT visually promoted yet!) -> visual re-critique -> promoted_auto_repair!
	pngA := makeSolidTestPNG(30, 40, 50)
	pngB := makeSolidTestPNG(210, 210, 200)
	capPayload := map[string]any{
		"status": "succeeded",
		"frames": []map[string]any{
			{"index": 1, "timeSec": 0.5, "event": "opening", "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + pngA},
			{"index": 2, "timeSec": 7.5, "event": "ending", "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + pngB},
		},
	}
	c1Body, _ := json.Marshal(map[string]any{"revisionId": "rev-000", "htmlSha256": gRes.HTMLSHA256, "capture": capPayload})
	c1Rec := httptest.NewRecorder()
	c1Req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/critique", bytes.NewReader(c1Body))
	c1Req.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(c1Rec, c1Req)

	rBody, _ := json.Marshal(map[string]any{"parentRevisionId": "rev-000"})
	rRec := httptest.NewRecorder()
	rReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/repair", bytes.NewReader(rBody))
	rReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(rRec, rReq)
	var rRes struct {
		RevisionID string `json:"revisionId"`
		RepairMode string `json:"repairMode"`
		HTMLSHA256 string `json:"htmlSha256"`
		SpecSHA256 string `json:"specSha256"`
	}
	_ = json.Unmarshal(rRec.Body.Bytes(), &rRes)
	if rRes.RepairMode != "local_patch" {
		t.Fatalf("expected QL2 local_patch repair, got %+v", rRes)
	}

	// Technical runtime verify of QL2 local patch requires >= 3 distinct valid timestamps across lifecycle
	// AND observable target modification -> technicalRuntimeVerified=true, visualQualityVerified=false,
	// SelectedRevisionID MUST STILL BE rev-000!
	ql2VerifyBody, _ := json.Marshal(map[string]any{
		"revisionId": rRes.RevisionID, "htmlSha256": rRes.HTMLSHA256, "specSha256": rRes.SpecSHA256, "action": "verify",
		"beforeProbes": []map[string]any{
			{"timeSec": 0.5, "objects": []map[string]any{
				{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.3, "height": 0.1}},
				{"objectId": "obj-filter", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.4, "y": 0.4, "width": 0.3, "height": 0.2}},
			}},
			{"timeSec": 4.0, "objects": []map[string]any{
				{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.3, "height": 0.1}},
				{"objectId": "obj-filter", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.4, "y": 0.4, "width": 0.3, "height": 0.2}},
			}},
			{"timeSec": 7.5, "objects": []map[string]any{
				{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.3, "height": 0.1}},
				{"objectId": "obj-filter", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.4, "y": 0.4, "width": 0.3, "height": 0.2}},
			}},
		},
		"afterProbes": []map[string]any{
			{"timeSec": 0.5, "objects": []map[string]any{
				{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.15, "width": 0.3, "height": 0.1}},
				{"objectId": "obj-filter", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.4, "y": 0.4, "width": 0.3, "height": 0.2}},
			}},
			{"timeSec": 4.0, "objects": []map[string]any{
				{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.15, "width": 0.3, "height": 0.1}},
				{"objectId": "obj-filter", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.4, "y": 0.4, "width": 0.3, "height": 0.2}},
			}},
			{"timeSec": 7.5, "objects": []map[string]any{
				{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.15, "width": 0.3, "height": 0.1}},
				{"objectId": "obj-filter", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.4, "y": 0.4, "width": 0.3, "height": 0.2}},
			}},
		},
	})
	qvRec := httptest.NewRecorder()
	qvReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/patch/verify", bytes.NewReader(ql2VerifyBody))
	qvReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(qvRec, qvReq)
	var qvRes struct {
		TechnicalRuntimeVerified bool   `json:"technicalRuntimeVerified"`
		VisualQualityVerified    bool   `json:"visualQualityVerified"`
		VerificationState        string `json:"verificationState"`
		SelectedRevisionID       string `json:"selectedRevisionId"`
	}
	_ = json.Unmarshal(qvRec.Body.Bytes(), &qvRes)
	if !qvRes.TechnicalRuntimeVerified || qvRes.VisualQualityVerified || qvRes.VerificationState != "runtime_verified_pending_visual" || qvRes.SelectedRevisionID != "rev-000" {
		t.Fatalf("expected technical runtime pass WITHOUT premature visual promotion, got %+v", qvRes)
	}

	// Visual re-critique confirms improvement -> NOW promotes to rRes.RevisionID!
	c2Body, _ := json.Marshal(map[string]any{"revisionId": rRes.RevisionID, "htmlSha256": rRes.HTMLSHA256, "capture": capPayload})
	c2Rec := httptest.NewRecorder()
	c2Req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/critique", bytes.NewReader(c2Body))
	c2Req.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(c2Rec, c2Req)
	var c2Res struct {
		Promoted           bool   `json:"promoted"`
		SelectedRevisionID string `json:"selectedRevisionId"`
	}
	_ = json.Unmarshal(c2Rec.Body.Bytes(), &c2Res)
	if !c2Res.Promoted || c2Res.SelectedRevisionID != rRes.RevisionID {
		t.Fatalf("expected visual re-critique to promote %s, got %+v", rRes.RevisionID, c2Res)
	}
}

func TestQ6Round1NarrativeDirectorPreflightMockHTTP(t *testing.T) {
	v1SpecJSON := `{"schemaVersion":"1.0","title":"Test","canvas":{"width":1920,"height":1080,"fps":60,"duration":8},"scenes":[{"id":"s01","start":0,"end":8,"visual":"test","engine":"gsap-svg"}]}`
	htmlDoc := `<!doctype html><html><head><meta charset="utf-8"></head><body><div id="stage"></div><script>const tl=gsap.timeline({paused:true});window.CanvloomMotion.registerTimeline(tl,8);</script></body></html>`

	routerEngine, provID, _, capturedReqs, mu := setupQ3CapturingEnv(t, func(callIdx int, req capturedUpstreamReq) mockChatResp {
		if strings.Contains(req.SystemPrompt, "Stage 1: Planning") {
			return mockChatResp{text: v1SpecJSON, finishReason: "stop"}
		}
		return mockChatResp{text: htmlDoc, finishReason: "stop"}
	})

	runPair := func(prompt string, enableND bool) (string, map[string]any) {
		mu.Lock()
		*capturedReqs = nil
		mu.Unlock()
		body, _ := json.Marshal(map[string]any{
			"prompt":                  prompt,
			"mode":                    "standard",
			"durationSec":             8,
			"aspectRatio":             "16:9",
			"language":                "zh",
			"routeMode":               "manual",
			"providerId":              provID,
			"model":                   "gpt-4o",
			"disableQualityLoop":      true,
			"disableTaskRouting":      true,
			"disableVisualReferences": true,
			"disableQ5Primitives":     true,
			"enableNarrativeDirector": enableND,
			"disableMotionSpecV2":     true,
			"disableLocalPatchEdit":   true,
			"disableQualityLoopV2":    true,
		})
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("preflight generate failed: %d %s", rec.Code, rec.Body.String())
		}
		var out map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &out)
		mu.Lock()
		planSys := ""
		if len(*capturedReqs) > 0 {
			planSys = (*capturedReqs)[0].SystemPrompt
		}
		mu.Unlock()
		return planSys, out
	}

	// B02 Science Explainer: OFF vs ON
	b02OffSys, b02OffOut := runPair("制作8秒科普动画解释半导体芯片如何通过光刻和滤波处理信号", false)
	b02OnSys, b02OnOut := runPair("制作8秒科普动画解释半导体芯片如何通过光刻和滤波处理信号", true)
	if strings.Contains(b02OffSys, "Narrative Director Contract (Q6-A)") {
		t.Fatalf("B02 OFF must not inject Narrative Director Contract")
	}
	if !strings.Contains(b02OnSys, "Narrative Director Contract (Q6-A)") {
		t.Fatalf("B02 ON must inject Narrative Director Contract")
	}
	b02FlagsOff := b02OffOut["q6Flags"].(map[string]any)
	b02FlagsOn := b02OnOut["q6Flags"].(map[string]any)
	if b02FlagsOff["narrativeDirector"] != false || b02FlagsOn["narrativeDirector"] != true ||
		b02FlagsOn["motionSpecV2"] != false || b02FlagsOn["localPatchEdit"] != false || b02FlagsOn["qualityLoopV2"] != false {
		t.Fatalf("only narrativeDirector may flip between OFF and ON: off=%+v on=%+v", b02FlagsOff, b02FlagsOn)
	}

	// F01 Textless Non-Linear Abstract Freeform: OFF vs ON -> must preserve textless/non-linear freedom!
	f01Prompt := "创作一段8秒纯视觉无文字抽象动效：深蓝夜幕下，金色流体丝带与半透明几何折射光斑以非线性呼吸节奏交织扩散。严禁出现任何文字、标语、标题或数字。"
	f01OffSys, _ := runPair(f01Prompt, false)
	f01OnSys, f01OnOut := runPair(f01Prompt, true)
	if strings.Contains(f01OffSys, "Narrative Director Contract (Q6-A)") {
		t.Fatalf("F01 OFF must not inject Narrative Director Contract")
	}
	if !strings.Contains(f01OnSys, "Narrative Director Contract (Q6-A)") {
		t.Fatalf("F01 ON must inject Narrative Director Contract")
	}
	if !strings.Contains(f01OnSys, "textless") && !strings.Contains(f01OnSys, "无文字") && !strings.Contains(f01OnSys, "pure_visual") {
		t.Fatalf("F01 ON must preserve textless/pure_visual freeform contract without forcing explainer template")
	}
	f01FlagsOn := f01OnOut["q6Flags"].(map[string]any)
	if f01FlagsOn["narrativeDirector"] != true || f01FlagsOn["motionSpecV2"] != false {
		t.Fatalf("F01 ON unexpected flags: %+v", f01FlagsOn)
	}
}

func TestQ6QL2NegativeCasesAndReuseAuditConfigInheritance(t *testing.T) {
	v2SpecJSON := `{"schemaVersion":"2.0","title":"信号滤波","intent":{"type":"knowledge-explainer","objective":"解释滤波与放大"},"canvas":{"width":1920,"height":1080,"fps":60,"duration":8},"seed":2026,"artDirection":{"concept":"纸墨图解","palette":["#F4F2EB","#182A34"],"typography":"无衬线","composition":"居中","motionLanguage":"清晰"},"scenes":[{"id":"s01","start":0,"end":8,"purpose":"mechanism","visual":"滤波演示","engine":"gsap-svg","objects":[{"id":"obj-title","label":"标题","role":"headline","renderKind":"html","lifecycle":[0.1,7.8],"copyText":"先滤波再放大","editableProps":["text","position","color","visibility"]},{"id":"obj-filter","label":"滤波器","role":"hero_subject","renderKind":"svg","lifecycle":[0.2,7.8],"editableProps":["position","scale"]}]}]}`
	boundHTML := `<!doctype html><html><head><meta charset="utf-8"></head><body><div data-cv-scene="s01"><h1 data-cv-obj="obj-title" data-cv-text="obj-title">先滤波再放大</h1><svg><g data-cv-obj="obj-filter"><rect width="120" height="80"/></g></svg></div><script>const tl=gsap.timeline({paused:true});window.CanvloomMotion.registerTimeline(tl,8);</script></body></html>`

	pngA := makeSolidTestPNG(30, 40, 50)
	pngB := makeSolidTestPNG(210, 210, 200)
	capPayload := map[string]any{
		"status": "succeeded",
		"frames": []map[string]any{
			{"index": 1, "timeSec": 0.5, "event": "opening", "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + pngA},
			{"index": 2, "timeSec": 7.5, "event": "ending", "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + pngB},
		},
	}

	// Negative Case 1: Normal render succeeded WITHOUT /patch/verify MUST NEVER promote quality_loop_local!
	t.Run("NormalRenderWithoutProbeVerifyCannotPromoteQL2Local", func(t *testing.T) {
		critRound := 0
		routerEngine, provID, _, _, _ := setupQ3CapturingEnv(t, func(callIdx int, req capturedUpstreamReq) mockChatResp {
			switch {
			case strings.Contains(req.SystemPrompt, "Stage 1: Planning"):
				return mockChatResp{text: v2SpecJSON, finishReason: "stop"}
			case strings.Contains(req.SystemPrompt, "scoreScale"):
				critRound++
				if critRound == 1 {
					return mockChatResp{text: `{"scoreScale":"0-100","passed":false,"summary":"Overlap","dimensions":{"visualBeauty":72,"creativity":80,"motion":80,"visualDetail":75,"rhythm":80,"intent":82,"consistency":80},"defects":[{"severity":"major","category":"vlm_visual_defect","type":"text_overlap","description":"Overlap","elementHint":"obj-title","frameIds":[1]}],"reviewLimitations":[]}`, finishReason: "stop"}
				}
				return mockChatResp{text: `{"scoreScale":"0-100","passed":true,"summary":"Looks fine","dimensions":{"visualBeauty":90,"creativity":85,"motion":85,"visualDetail":85,"rhythm":85,"intent":88,"consistency":86},"defects":[],"reviewLimitations":[]}`, finishReason: "stop"}
			default:
				return mockChatResp{text: boundHTML, finishReason: "stop"}
			}
		})
		genBody, _ := json.Marshal(map[string]any{
			"prompt": "科普滤波", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9", "language": "zh",
			"routeMode": "manual", "providerId": provID, "model": "gpt-4o",
			"enableMotionSpecV2": true, "enableLocalPatchEdit": true, "enableQualityLoopV2": true,
		})
		gRec := httptest.NewRecorder()
		gReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genBody))
		gReq.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(gRec, gReq)
		var gRes struct {
			RunID      string `json:"runId"`
			HTMLSHA256 string `json:"htmlSha256"`
		}
		_ = json.Unmarshal(gRec.Body.Bytes(), &gRes)

		c1Body, _ := json.Marshal(map[string]any{"revisionId": "rev-000", "htmlSha256": gRes.HTMLSHA256, "capture": capPayload})
		c1Rec := httptest.NewRecorder()
		c1Req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/critique", bytes.NewReader(c1Body))
		c1Req.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(c1Rec, c1Req)

		rBody, _ := json.Marshal(map[string]any{"parentRevisionId": "rev-000"})
		rRec := httptest.NewRecorder()
		rReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/repair", bytes.NewReader(rBody))
		rReq.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(rRec, rReq)
		var rRes struct {
			RevisionID string `json:"revisionId"`
			HTMLSHA256 string `json:"htmlSha256"`
		}
		_ = json.Unmarshal(rRec.Body.Bytes(), &rRes)

		// Skip /patch/verify and call /critique directly with capture.status="succeeded"
		c2Body, _ := json.Marshal(map[string]any{"revisionId": rRes.RevisionID, "htmlSha256": rRes.HTMLSHA256, "capture": capPayload})
		c2Rec := httptest.NewRecorder()
		c2Req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/critique", bytes.NewReader(c2Body))
		c2Req.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(c2Rec, c2Req)
		var c2Res struct {
			Promoted           bool   `json:"promoted"`
			RolledBack         bool   `json:"rolledBack"`
			SelectedRevisionID string `json:"selectedRevisionId"`
		}
		_ = json.Unmarshal(c2Rec.Body.Bytes(), &c2Res)
		if c2Res.Promoted || !c2Res.RolledBack || c2Res.SelectedRevisionID != "rev-000" {
			t.Fatalf("normal render without /patch/verify MUST NOT promote quality_loop_local: %+v", c2Res)
		}
	})

	// Negative Case 2 & 3: Non-target regression rejected by /patch/verify + unresolved visual defect rejected by re-critique
	t.Run("NonTargetRegressionAndUnresolvedDefectRollBack", func(t *testing.T) {
		routerEngine, provID, _, _, _ := setupQ3CapturingEnv(t, func(callIdx int, req capturedUpstreamReq) mockChatResp {
			switch {
			case strings.Contains(req.SystemPrompt, "Stage 1: Planning"):
				return mockChatResp{text: v2SpecJSON, finishReason: "stop"}
			case strings.Contains(req.SystemPrompt, "scoreScale"):
				return mockChatResp{text: `{"scoreScale":"0-100","passed":false,"summary":"Overlap persists","dimensions":{"visualBeauty":70,"creativity":78,"motion":78,"visualDetail":72,"rhythm":78,"intent":80,"consistency":78},"defects":[{"severity":"major","category":"vlm_visual_defect","type":"text_overlap","description":"Still overlapping","elementHint":"obj-title","frameIds":[1]}],"reviewLimitations":[]}`, finishReason: "stop"}
			default:
				return mockChatResp{text: boundHTML, finishReason: "stop"}
			}
		})
		genBody, _ := json.Marshal(map[string]any{
			"prompt": "科普滤波", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9", "language": "zh",
			"routeMode": "manual", "providerId": provID, "model": "gpt-4o",
			"enableMotionSpecV2": true, "enableLocalPatchEdit": true, "enableQualityLoopV2": true,
		})
		gRec := httptest.NewRecorder()
		gReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genBody))
		gReq.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(gRec, gReq)
		var gRes struct {
			RunID      string `json:"runId"`
			HTMLSHA256 string `json:"htmlSha256"`
			SpecSHA256 string `json:"specSha256"`
		}
		_ = json.Unmarshal(gRec.Body.Bytes(), &gRes)

		// Non-target object unexpectedly jumps from x=0.4 to x=0.85 -> /patch/verify MUST roll back!
		pBody, _ := json.Marshal(map[string]any{
			"baseRevisionId": "rev-000", "baseHtmlSha256": gRes.HTMLSHA256, "baseSpecSha256": gRes.SpecSHA256,
			"source": "user_direct", "targetObjectIds": []string{"obj-title"},
			"ops": []map[string]any{{"op": "set_text", "objectId": "obj-title", "text": "偏移测试"}},
		})
		pRec := httptest.NewRecorder()
		pReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/patch", bytes.NewReader(pBody))
		pReq.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(pRec, pReq)
		var pRes struct {
			RevisionID string `json:"revisionId"`
			HTMLSHA256 string `json:"htmlSha256"`
			SpecSHA256 string `json:"specSha256"`
		}
		_ = json.Unmarshal(pRec.Body.Bytes(), &pRes)

		regVerifyBody, _ := json.Marshal(map[string]any{
			"revisionId": pRes.RevisionID, "htmlSha256": pRes.HTMLSHA256, "specSha256": pRes.SpecSHA256, "action": "verify",
			"beforeProbe": map[string]any{"timeSec": 1.0, "objects": []map[string]any{
				{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.3, "height": 0.1}},
				{"objectId": "obj-filter", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.4, "y": 0.4, "width": 0.3, "height": 0.2}},
			}},
			"afterProbe": map[string]any{"timeSec": 1.0, "objects": []map[string]any{
				{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.3, "height": 0.1}},
				{"objectId": "obj-filter", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.85, "y": 0.4, "width": 0.3, "height": 0.2}},
			}},
		})
		rvRec := httptest.NewRecorder()
		rvReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/patch/verify", bytes.NewReader(regVerifyBody))
		rvReq.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(rvRec, rvReq)
		var rvRes struct {
			Verified           bool   `json:"verified"`
			RolledBack         bool   `json:"rolledBack"`
			VerificationState  string `json:"verificationState"`
			SelectedRevisionID string `json:"selectedRevisionId"`
		}
		_ = json.Unmarshal(rvRec.Body.Bytes(), &rvRes)
		if rvRes.Verified || !rvRes.RolledBack || rvRes.VerificationState != "verification_failed_rolled_back" || rvRes.SelectedRevisionID != "rev-000" {
			t.Fatalf("expected non-target displacement regression to roll back to rev-000, got %+v", rvRes)
		}
	})

	// Negative Case 4: Fixed-draft reuse (/runs/audit) inherits current Q6 flags & full budget config!
	t.Run("ReuseAuditRunInheritsQ6FlagsAndFullBudget", func(t *testing.T) {
		routerEngine, provID, _, _, _ := setupQ3CapturingEnv(t, func(callIdx int, req capturedUpstreamReq) mockChatResp {
			return mockChatResp{text: `{}`, finishReason: "stop"}
		})
		var v2Spec map[string]any
		_ = json.Unmarshal([]byte(v2SpecJSON), &v2Spec)
		auditBody, _ := json.Marshal(map[string]any{
			"currentHtml": boundHTML, "prompt": "科普滤波", "spec": v2Spec,
			"aspectRatio": "16:9", "durationSec": 8, "language": "zh", "mode": "standard",
			"routeMode": "manual", "providerId": provID, "model": "gpt-4o",
			"enableMotionSpecV2": true, "enableLocalPatchEdit": true, "enableQualityLoopV2": true,
			"budget": map[string]any{"maxCalls": 2, "maxTotalTokens": 12000, "maxWallTimeSeconds": 90},
		})
		aRec := httptest.NewRecorder()
		aReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/audit", bytes.NewReader(auditBody))
		aReq.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(aRec, aReq)
		if aRec.Code != http.StatusOK {
			t.Fatalf("audit create failed: %d %s", aRec.Code, aRec.Body.String())
		}
		var aRes struct {
			SpecSHA256 string `json:"specSha256"`
			Q6Flags    struct {
				MotionSpecV2   bool `json:"motionSpecV2"`
				LocalPatchEdit bool `json:"localPatchEdit"`
				QualityLoopV2  bool `json:"qualityLoopV2"`
			} `json:"q6Flags"`
			ObjectBindingReport struct {
				EditableObjectCount int `json:"editableObjectCount"`
			} `json:"objectBindingReport"`
		}
		_ = json.Unmarshal(aRec.Body.Bytes(), &aRes)
		if aRes.SpecSHA256 == "" || !aRes.Q6Flags.MotionSpecV2 || !aRes.Q6Flags.LocalPatchEdit || !aRes.Q6Flags.QualityLoopV2 || aRes.ObjectBindingReport.EditableObjectCount != 2 {
			t.Fatalf("audit reuse run failed to inherit Q6 flags/bindings: %+v", aRes)
		}
	})
}

func TestQ6IntegrityHardFloorAndMultiTimestampPatchVerify(t *testing.T) {
	v2SpecJSON := `{"schemaVersion":"2.0","title":"信号滤波","intent":{"type":"knowledge-explainer","objective":"解释滤波与放大"},"canvas":{"width":1920,"height":1080,"fps":60,"duration":8},"seed":2026,"artDirection":{"concept":"纸墨图解","palette":["#F4F2EB","#182A34"],"typography":"无衬线","composition":"居中","motionLanguage":"清晰"},"scenes":[{"id":"s01","start":0,"end":8,"purpose":"mechanism","visual":"滤波演示","engine":"gsap-svg","objects":[{"id":"obj-title","label":"标题","role":"headline","renderKind":"html","lifecycle":[0.1,7.8],"copyText":"先滤波再放大","editableProps":["text","position","color","visibility"]},{"id":"obj-filter","label":"滤波器","role":"hero_subject","renderKind":"svg","lifecycle":[0.2,7.8],"editableProps":["position","scale"]}]}]}`
	boundHTML := `<!doctype html><html><head><meta charset="utf-8"></head><body><div data-cv-scene="s01"><h1 data-cv-obj="obj-title" data-cv-text="obj-title">先滤波再放大</h1><svg><g data-cv-obj="obj-filter"><rect width="120" height="80"/></g></svg></div><script>const tl=gsap.timeline({paused:true});window.CanvloomMotion.registerTimeline(tl,8);</script></body></html>`

	routerEngine, provID, _, captured, mu := setupQ3CapturingEnv(t, func(callIdx int, req capturedUpstreamReq) mockChatResp {
		switch {
		case strings.Contains(req.SystemPrompt, "Stage 1: Planning"):
			return mockChatResp{text: v2SpecJSON, finishReason: "stop"}
		case strings.Contains(req.SystemPrompt, "scoreScale"):
			// VLM erroneously says passed=true; deterministic integrity check MUST override to passed=false!
			return mockChatResp{text: `{"scoreScale":"0-100","passed":true,"summary":"Looks nice","dimensions":{"visualBeauty":88,"creativity":85,"motion":85,"visualDetail":84,"rhythm":85,"intent":88,"consistency":86},"defects":[],"reviewLimitations":[]}`, finishReason: "stop"}
		default:
			return mockChatResp{text: boundHTML, finishReason: "stop"}
		}
	})

	// Generate with Q3-Q6 ALL OFF -> integrity check MUST STILL RUN!
	genBody, _ := json.Marshal(map[string]any{
		"prompt": "科普滤波", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9", "language": "zh",
		"routeMode": "manual", "providerId": provID, "model": "gpt-4o",
	})
	gRec := httptest.NewRecorder()
	gReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genBody))
	gReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(gRec, gReq)
	var gRes struct {
		RunID      string `json:"runId"`
		HTMLSHA256 string `json:"htmlSha256"`
	}
	_ = json.Unmarshal(gRec.Body.Bytes(), &gRes)

	pngA := makeSolidTestPNG(30, 40, 50)
	pngBlank := makeSolidTestPNG(245, 242, 234)
	fFalse := false

	// 1. INVALID_RENDER (runtimeLoaded=false) -> 0 VLM calls, evaluationStatus=not_evaluated, integrityReport.status=INVALID_RENDER
	mu.Lock()
	callsBefore := len(*captured)
	mu.Unlock()
	invBody, _ := json.Marshal(map[string]any{
		"revisionId": "rev-000", "htmlSha256": gRes.HTMLSHA256,
		"runtimeLoaded": &fFalse, "gsapLoaded": &fFalse,
		"capture": map[string]any{
			"status": "succeeded",
			"frames": []map[string]any{
				{"index": 1, "timeSec": 0.4, "event": "opening", "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + pngA},
			},
		},
	})
	invRec := httptest.NewRecorder()
	invReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/critique", bytes.NewReader(invBody))
	invReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(invRec, invReq)
	mu.Lock()
	callsAfter := len(*captured)
	mu.Unlock()
	if callsAfter != callsBefore {
		t.Fatalf("INVALID_RENDER must not waste VLM calls, got +%d", callsAfter-callsBefore)
	}
	var invRes struct {
		IntegrityReport struct {
			Status        string `json:"status"`
			InvalidRender bool   `json:"invalidRender"`
		} `json:"integrityReport"`
		Critique struct {
			EvaluationStatus string `json:"evaluationStatus"`
			Passed           bool   `json:"passed"`
		} `json:"critique"`
	}
	_ = json.Unmarshal(invRec.Body.Bytes(), &invRes)
	if invRes.IntegrityReport.Status != "INVALID_RENDER" || !invRes.IntegrityReport.InvalidRender || invRes.Critique.Passed || invRes.Critique.EvaluationStatus != "not_evaluated" {
		t.Fatalf("unexpected INVALID_RENDER response: %+v", invRes)
	}

	// 2. PIECE_INTEGRITY_FAILED (B02-OFF post-transition blank) -> overrides VLM passed=true to passed=false!
	gRec2 := httptest.NewRecorder()
	gReq2 := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genBody))
	gReq2.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(gRec2, gReq2)
	var gRes2 struct {
		RunID      string `json:"runId"`
		HTMLSHA256 string `json:"htmlSha256"`
	}
	_ = json.Unmarshal(gRec2.Body.Bytes(), &gRes2)

	blankBody, _ := json.Marshal(map[string]any{
		"revisionId": "rev-000", "htmlSha256": gRes2.HTMLSHA256,
		"capture": map[string]any{
			"status": "succeeded",
			"frames": []map[string]any{
				{"index": 1, "timeSec": 0.4, "event": "opening", "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + pngA},
				{"index": 2, "timeSec": 3.2, "event": "mid", "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + pngBlank, "isBlank": true},
				{"index": 3, "timeSec": 7.6, "event": "ending", "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + pngBlank, "isBlank": true},
			},
		},
	})
	bRec := httptest.NewRecorder()
	bReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes2.RunID+"/critique", bytes.NewReader(blankBody))
	bReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(bRec, bReq)
	if bRec.Code != http.StatusOK {
		t.Fatalf("blank critique HTTP %d: %s", bRec.Code, bRec.Body.String())
	}
	var bRes struct {
		IntegrityReport struct {
			Status string `json:"status"`
		} `json:"integrityReport"`
		Critique struct {
			Passed bool `json:"passed"`
		} `json:"critique"`
	}
	_ = json.Unmarshal(bRec.Body.Bytes(), &bRes)
	if bRes.IntegrityReport.Status != "PIECE_INTEGRITY_FAILED" || bRes.Critique.Passed {
		t.Fatalf("expected PIECE_INTEGRITY_FAILED to override VLM passed=true, got %+v", bRes)
	}

	// 3. Multi-timestamp /patch/verify catches non-target regression occurring ONLY at t=4.5s (clean at t=0.5s)!
	genPatchBody, _ := json.Marshal(map[string]any{
		"prompt": "科普滤波", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9", "language": "zh",
		"routeMode": "manual", "providerId": provID, "model": "gpt-4o",
		"disableQualityLoop": true, "enableMotionSpecV2": true, "enableLocalPatchEdit": true,
	})
	gpRec := httptest.NewRecorder()
	gpReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genPatchBody))
	gpReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(gpRec, gpReq)
	var gpRes struct {
		RunID      string `json:"runId"`
		HTMLSHA256 string `json:"htmlSha256"`
		SpecSHA256 string `json:"specSha256"`
	}
	_ = json.Unmarshal(gpRec.Body.Bytes(), &gpRes)

	pBody, _ := json.Marshal(map[string]any{
		"baseRevisionId": "rev-000", "baseHtmlSha256": gpRes.HTMLSHA256, "baseSpecSha256": gpRes.SpecSHA256,
		"source": "user_direct", "targetObjectIds": []string{"obj-title"},
		"ops": []map[string]any{{"op": "set_text", "objectId": "obj-title", "text": "多时间点测试"}},
	})
	pRec := httptest.NewRecorder()
	pReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gpRes.RunID+"/patch", bytes.NewReader(pBody))
	pReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(pRec, pReq)
	var pRes struct {
		RevisionID string `json:"revisionId"`
		HTMLSHA256 string `json:"htmlSha256"`
		SpecSHA256 string `json:"specSha256"`
	}
	_ = json.Unmarshal(pRec.Body.Bytes(), &pRes)

	mtVerifyBody, _ := json.Marshal(map[string]any{
		"revisionId": pRes.RevisionID, "htmlSha256": pRes.HTMLSHA256, "specSha256": pRes.SpecSHA256, "action": "verify",
		"beforeProbes": []map[string]any{
			{"timeSec": 0.5, "objects": []map[string]any{
				{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.3, "height": 0.1}},
				{"objectId": "obj-filter", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.4, "y": 0.4, "width": 0.3, "height": 0.2}},
			}},
			{"timeSec": 4.5, "objects": []map[string]any{
				{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.3, "height": 0.1}},
				{"objectId": "obj-filter", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.4, "y": 0.4, "width": 0.3, "height": 0.2}},
			}},
		},
		"afterProbes": []map[string]any{
			// Clean at t=0.5s!
			{"timeSec": 0.5, "objects": []map[string]any{
				{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.3, "height": 0.1}},
				{"objectId": "obj-filter", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.4, "y": 0.4, "width": 0.3, "height": 0.2}},
			}},
			// Non-target obj-filter disappears ONLY at t=4.5s!
			{"timeSec": 4.5, "objects": []map[string]any{
				{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.3, "height": 0.1}},
				{"objectId": "obj-filter", "visible": false, "effectiveOpacity": 0.0, "bbox": map[string]any{"x": 0.4, "y": 0.4, "width": 0.3, "height": 0.2}},
			}},
		},
	})
	mtRec := httptest.NewRecorder()
	mtReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gpRes.RunID+"/patch/verify", bytes.NewReader(mtVerifyBody))
	mtReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(mtRec, mtReq)
	var mtRes struct {
		Verified           bool   `json:"verified"`
		RolledBack         bool   `json:"rolledBack"`
		VerificationState  string `json:"verificationState"`
		SelectedRevisionID string `json:"selectedRevisionId"`
	}
	_ = json.Unmarshal(mtRec.Body.Bytes(), &mtRes)
	if mtRes.Verified || !mtRes.RolledBack || mtRes.VerificationState != "verification_failed_rolled_back" || mtRes.SelectedRevisionID != "rev-000" {
		t.Fatalf("expected non-first-timestamp non-target regression at t=4.5s to roll back, got %+v", mtRes)
	}
}

// TestQ6DefaultPathIntegrityAndAutoRepairMultiTimestampGate verifies:
// 1. Standalone zero-paid POST /api/v1/motion/integrity-check for QualityLoop=OFF (INSUFFICIENT_EVIDENCE, INVALID_RENDER, PIECE_INTEGRITY_FAILED, PASSED).
// 2. CritiqueMotionRun preserves PIECE_INTEGRITY_FAILED even when VLM vision is unavailable (!SupportsVision).
// 3. VerifyMotionPatchRun for quality_loop_local REJECTS single-timestamp, duplicate-timestamp, out-of-bounds,
//    and no-observable-target-effect verification attempts, and ONLY passes with >= 3 distinct valid timestamps + real target effect.
func TestQ6DefaultPathIntegrityAndAutoRepairMultiTimestampGate(t *testing.T) {
	v2SpecJSON := `{"schemaVersion":"2.0","title":"信号滤波","intent":{"type":"knowledge-explainer","objective":"解释滤波与放大"},"canvas":{"width":1920,"height":1080,"fps":60,"duration":8},"seed":2026,"artDirection":{"concept":"纸墨图解","palette":["#F4F2EB","#182A34"],"typography":"无衬线","composition":"居中","motionLanguage":"清晰"},"scenes":[{"id":"s01","start":0,"end":8,"purpose":"mechanism","visual":"滤波演示","engine":"gsap-svg","objects":[{"id":"obj-title","label":"标题","role":"headline","renderKind":"html","lifecycle":[0.1,7.8],"copyText":"先滤波再放大","editableProps":["text","position","color","visibility"]},{"id":"obj-filter","label":"滤波器","role":"hero_subject","renderKind":"svg","lifecycle":[0.2,7.8],"editableProps":["position","scale"]}]}]}`
	boundHTML := `<!doctype html><html><head><meta charset="utf-8"></head><body><div data-cv-scene="s01"><h1 data-cv-obj="obj-title" data-cv-text="obj-title">先滤波再放大</h1><svg><g data-cv-obj="obj-filter"><rect width="120" height="80"/></g></svg></div><script>const tl=gsap.timeline({paused:true});window.CanvloomMotion.registerTimeline(tl,8);</script></body></html>`

	routerEngine, provID, _, captured, mu := setupQ3CapturingEnv(t, func(callIdx int, req capturedUpstreamReq) mockChatResp {
		switch {
		case strings.Contains(req.SystemPrompt, "Stage 1: Planning"):
			return mockChatResp{text: v2SpecJSON, finishReason: "stop"}
		case strings.Contains(req.SystemPrompt, "scoreScale"):
			return mockChatResp{text: `{"scoreScale":"0-100","passed":false,"summary":"Overlap","dimensions":{"visualBeauty":72,"creativity":80,"motion":80,"visualDetail":75,"rhythm":80,"intent":82,"consistency":80},"defects":[{"severity":"major","category":"vlm_visual_defect","type":"text_overlap","description":"Title overlaps filter","elementHint":"obj-title","frameIds":[1]}],"reviewLimitations":[]}`, finishReason: "stop"}
		default:
			return mockChatResp{text: boundHTML, finishReason: "stop"}
		}
	})

	// 1A. Standalone /api/v1/motion/integrity-check with empty input -> INSUFFICIENT_EVIDENCE (0 model calls)
	insuffBody, _ := json.Marshal(map[string]any{"declaredDurationSec": 8})
	insuffRec := httptest.NewRecorder()
	insuffReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/integrity-check", bytes.NewReader(insuffBody))
	insuffReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(insuffRec, insuffReq)
	if insuffRec.Code != http.StatusOK {
		t.Fatalf("expected 200 from integrity-check, got %d: %s", insuffRec.Code, insuffRec.Body.String())
	}
	var insuffRes struct {
		Status          string `json:"status"`
		FailureCategory string `json:"failureCategory"`
		Passed          bool   `json:"passed"`
		ModelCalls      int    `json:"modelCalls"`
	}
	_ = json.Unmarshal(insuffRec.Body.Bytes(), &insuffRes)
	if insuffRes.Status != "INSUFFICIENT_EVIDENCE" || insuffRes.Passed || insuffRes.FailureCategory != "insufficient_evidence" || insuffRes.ModelCalls != 0 {
		t.Fatalf("expected INSUFFICIENT_EVIDENCE with 0 model calls, got %+v", insuffRes)
	}

	// 1B. Standalone /api/v1/motion/integrity-check with B02-OFF prolonged blank -> PIECE_INTEGRITY_FAILED
	fTrue := true
	blankPNG := makeSolidTestPNG(245, 242, 234)
	contentPNG := makeSolidTestPNG(30, 40, 50)
	blankBody, _ := json.Marshal(map[string]any{
		"declaredDurationSec": 8,
		"runtimeLoaded":       fTrue,
		"gsapLoaded":          fTrue,
		"capture": map[string]any{
			"status": "succeeded",
			"frames": []map[string]any{
				{"index": 1, "timeSec": 0.5, "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + contentPNG},
				{"index": 2, "timeSec": 3.0, "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + blankPNG, "isBlank": true},
				{"index": 3, "timeSec": 5.5, "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + blankPNG, "isBlank": true},
				{"index": 4, "timeSec": 7.5, "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + blankPNG, "isBlank": true},
			},
		},
	})
	blankRec := httptest.NewRecorder()
	blankReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/integrity-check", bytes.NewReader(blankBody))
	blankReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(blankRec, blankReq)
	var blankRes struct {
		Status          string `json:"status"`
		FailureCategory string `json:"failureCategory"`
		Passed          bool   `json:"passed"`
		ModelCalls      int    `json:"modelCalls"`
	}
	_ = json.Unmarshal(blankRec.Body.Bytes(), &blankRes)
	if blankRes.Status != "PIECE_INTEGRITY_FAILED" || blankRes.Passed || blankRes.FailureCategory != "piece_code_defect" || blankRes.ModelCalls != 0 {
		t.Fatalf("expected PIECE_INTEGRITY_FAILED from standalone integrity-check, got %+v", blankRes)
	}
	mu.Lock()
	cNow := len(*captured)
	mu.Unlock()
	if cNow != 0 {
		t.Fatalf("expected 0 model calls from standalone integrity-check, got %d", cNow)
	}

	// 2. Generate a real Q6 run and verify CritiqueMotionRun preserves PIECE_INTEGRITY_FAILED when vision is disabled!
	genBody, _ := json.Marshal(map[string]any{
		"prompt": "Explain attention", "durationSec": 8, "aspectRatio": "16:9", "mode": "standard",
		"routeMode": "manual", "providerId": provID, "model": "gpt-4o",
		"enableMotionSpecV2": true, "enableLocalPatchEdit": true, "enableQualityLoopV2": true,
	})
	gRec := httptest.NewRecorder()
	gReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genBody))
	gReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(gRec, gReq)
	var gRes struct {
		RunID      string `json:"runId"`
		HTMLSHA256 string `json:"htmlSha256"`
	}
	_ = json.Unmarshal(gRec.Body.Bytes(), &gRes)

	fFalse := false
	noVisCritBody, _ := json.Marshal(map[string]any{
		"revisionId": "rev-000", "htmlSha256": gRes.HTMLSHA256,
		"runtimeLoaded": fTrue, "gsapLoaded": fTrue,
		"critiqueRoute": map[string]any{"visionEnabled": fFalse},
		"capture": map[string]any{
			"status": "succeeded",
			"frames": []map[string]any{
				{"index": 1, "timeSec": 0.5, "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + contentPNG},
				{"index": 2, "timeSec": 3.0, "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + blankPNG, "isBlank": true},
				{"index": 3, "timeSec": 5.5, "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + blankPNG, "isBlank": true},
				{"index": 4, "timeSec": 7.5, "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + blankPNG, "isBlank": true},
			},
		},
	})
	nvRec := httptest.NewRecorder()
	nvReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/critique", bytes.NewReader(noVisCritBody))
	nvReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(nvRec, nvReq)
	var nvRes struct {
		IntegrityReport *struct {
			Status string `json:"status"`
		} `json:"integrityReport"`
		RunReport struct {
			QualityLoop *struct {
				Status string `json:"status"`
			} `json:"qualityLoop"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(nvRec.Body.Bytes(), &nvRes)
	if nvRes.IntegrityReport == nil || nvRes.IntegrityReport.Status != "PIECE_INTEGRITY_FAILED" {
		t.Fatalf("expected PIECE_INTEGRITY_FAILED preserved when VLM vision unavailable, got %s", nvRec.Body.String())
	}
	if nvRes.RunReport.QualityLoop == nil || nvRes.RunReport.QualityLoop.Status != "piece_integrity_failed" {
		t.Fatalf("expected qualityLoop.status=piece_integrity_failed when VLM vision unavailable, got %+v", nvRes.RunReport.QualityLoop)
	}

	// 3. Enforce multi-timestamp gate on real quality_loop_local candidates!
	pngB := makeSolidTestPNG(210, 210, 200)
	spawnAutoRepair := func() (string, string, string, string) {
		gb, _ := json.Marshal(map[string]any{
			"prompt": "Explain attention", "durationSec": 8, "aspectRatio": "16:9", "mode": "standard",
			"routeMode": "manual", "providerId": provID, "model": "gpt-4o",
			"enableMotionSpecV2": true, "enableLocalPatchEdit": true, "enableQualityLoopV2": true,
		})
		gr := httptest.NewRecorder()
		reqG := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(gb))
		reqG.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(gr, reqG)
		var g struct {
			RunID      string `json:"runId"`
			HTMLSHA256 string `json:"htmlSha256"`
		}
		_ = json.Unmarshal(gr.Body.Bytes(), &g)
		cb, _ := json.Marshal(map[string]any{
			"revisionId": "rev-000", "htmlSha256": g.HTMLSHA256,
			"capture": map[string]any{
				"status": "succeeded",
				"frames": []map[string]any{
					{"index": 1, "timeSec": 0.5, "event": "opening", "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + contentPNG},
					{"index": 2, "timeSec": 7.5, "event": "ending", "width": 512, "height": 288, "mimeType": "image/png", "dataUrl": "data:image/png;base64," + pngB},
				},
			},
		})
		cr := httptest.NewRecorder()
		reqC := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+g.RunID+"/critique", bytes.NewReader(cb))
		reqC.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(cr, reqC)
		rb, _ := json.Marshal(map[string]any{"parentRevisionId": "rev-000"})
		rr := httptest.NewRecorder()
		reqR := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+g.RunID+"/repair", bytes.NewReader(rb))
		reqR.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(rr, reqR)
		var rep struct {
			RevisionID string `json:"revisionId"`
			HTMLSHA256 string `json:"htmlSha256"`
			SpecSHA256 string `json:"specSha256"`
		}
		_ = json.Unmarshal(rr.Body.Bytes(), &rep)
		return g.RunID, rep.RevisionID, rep.HTMLSHA256, rep.SpecSHA256
	}

	// Negative Case A: single timestamp pair on quality_loop_local -> MUST REJECT & ROLL BACK!
	runA, revA, shaA, specA := spawnAutoRepair()
	singleBody, _ := json.Marshal(map[string]any{
		"revisionId": revA, "htmlSha256": shaA, "specSha256": specA, "action": "verify",
		"beforeProbe": map[string]any{"timeSec": 1.0, "objects": []map[string]any{
			{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.3, "height": 0.1}},
		}},
		"afterProbe": map[string]any{"timeSec": 1.0, "objects": []map[string]any{
			{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.15, "width": 0.3, "height": 0.1}},
		}},
	})
	recA := httptest.NewRecorder()
	reqA := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+runA+"/patch/verify", bytes.NewReader(singleBody))
	reqA.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(recA, reqA)
	var resA struct {
		Verified   bool `json:"verified"`
		RolledBack bool `json:"rolledBack"`
	}
	_ = json.Unmarshal(recA.Body.Bytes(), &resA)
	if resA.Verified || !resA.RolledBack {
		t.Fatalf("expected single-timestamp quality_loop_local verify to be REJECTED, got %s", recA.Body.String())
	}

	// Negative Case B: 3 duplicate timestamps [1.0, 1.02, 1.05] -> MUST REJECT!
	runB, revB, shaB, specB := spawnAutoRepair()
	dupBody, _ := json.Marshal(map[string]any{
		"revisionId": revB, "htmlSha256": shaB, "specSha256": specB, "action": "verify",
		"beforeProbes": []map[string]any{
			{"timeSec": 1.0, "objects": []map[string]any{{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.3, "height": 0.1}}}},
			{"timeSec": 1.02, "objects": []map[string]any{{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.3, "height": 0.1}}}},
			{"timeSec": 1.05, "objects": []map[string]any{{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.3, "height": 0.1}}}},
		},
		"afterProbes": []map[string]any{
			{"timeSec": 1.0, "objects": []map[string]any{{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.15, "width": 0.3, "height": 0.1}}}},
			{"timeSec": 1.02, "objects": []map[string]any{{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.15, "width": 0.3, "height": 0.1}}}},
			{"timeSec": 1.05, "objects": []map[string]any{{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.15, "width": 0.3, "height": 0.1}}}},
		},
	})
	recB := httptest.NewRecorder()
	reqB := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+runB+"/patch/verify", bytes.NewReader(dupBody))
	reqB.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(recB, reqB)
	var resB struct {
		Verified   bool `json:"verified"`
		RolledBack bool `json:"rolledBack"`
	}
	_ = json.Unmarshal(recB.Body.Bytes(), &resB)
	if resB.Verified || !resB.RolledBack {
		t.Fatalf("expected duplicate-timestamp quality_loop_local verify to be REJECTED, got %s", recB.Body.String())
	}

	// Negative Case C: 3 distinct timestamps but target object had ZERO observable change -> MUST REJECT!
	runC, revC, shaC, specC := spawnAutoRepair()
	noEffBody, _ := json.Marshal(map[string]any{
		"revisionId": revC, "htmlSha256": shaC, "specSha256": specC, "action": "verify",
		"beforeProbes": []map[string]any{
			{"timeSec": 0.5, "objects": []map[string]any{{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.3, "height": 0.1}}}},
			{"timeSec": 4.0, "objects": []map[string]any{{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.3, "height": 0.1}}}},
			{"timeSec": 7.5, "objects": []map[string]any{{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.3, "height": 0.1}}}},
		},
		"afterProbes": []map[string]any{
			{"timeSec": 0.5, "objects": []map[string]any{{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.3, "height": 0.1}}}},
			{"timeSec": 4.0, "objects": []map[string]any{{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.3, "height": 0.1}}}},
			{"timeSec": 7.5, "objects": []map[string]any{{"objectId": "obj-title", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.1, "width": 0.3, "height": 0.1}}}},
		},
	})
	recC := httptest.NewRecorder()
	reqC := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+runC+"/patch/verify", bytes.NewReader(noEffBody))
	reqC.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(recC, reqC)
	var resC struct {
		Verified   bool `json:"verified"`
		RolledBack bool `json:"rolledBack"`
	}
	_ = json.Unmarshal(recC.Body.Bytes(), &resC)
	if resC.Verified || !resC.RolledBack {
		t.Fatalf("expected no-observable-effect quality_loop_local verify to be REJECTED, got %s", recC.Body.String())
	}

	// 4. Verify strictMotionSpecV2=true via real HTTP POST /api/v1/motion/generate rejects v1.0 spec BEFORE Stage 2 Implementing!
	v1OnlySpec := `{"schemaVersion":"1.0","title":"旧版","intent":{"type":"knowledge-explainer","objective":"科普"},"canvas":{"width":1920,"height":1080,"fps":60,"duration":8},"seed":2026,"artDirection":{"concept":"纸墨","palette":["#F6F2EA","#182A34"],"typography":"衬线","composition":"居中","motionLanguage":"克制"},"scenes":[{"id":"s01","start":0,"end":8,"purpose":"hook","visual":"大字标题","engine":"gsap-html"}]}`
	strictImplCalled := false
	strictEngine, strictProv, _, _, _ := setupQ3CapturingEnv(t, func(callIdx int, req capturedUpstreamReq) mockChatResp {
		if !strings.Contains(req.SystemPrompt, "Stage 1: Planning") {
			strictImplCalled = true
		}
		return mockChatResp{text: v1OnlySpec, finishReason: "STOP"}
	})
	strictReqBody, _ := json.Marshal(map[string]any{
		"prompt": "极简纸墨科普", "durationSec": 8, "aspectRatio": "16:9", "mode": "standard", "language": "zh",
		"routeMode": "manual", "providerId": strictProv, "model": "gemini-4-neon",
		"enableNarrativeDirector": true, "enableMotionSpecV2": true, "strictMotionSpecV2": true,
		"disableQualityLoop": true, "budget": map[string]any{"maxCalls": 2},
	})
	strictRec := httptest.NewRecorder()
	strictReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(strictReqBody))
	strictReq.Header.Set("Content-Type", "application/json")
	strictEngine.ServeHTTP(strictRec, strictReq)
	if strictRec.Code == http.StatusOK || strictImplCalled {
		t.Fatalf("expected HTTP strictMotionSpecV2=true to reject v1 spec before Implementing, code=%d implCalled=%v body=%s", strictRec.Code, strictImplCalled, strictRec.Body.String())
	}
}

func TestQ6LocalPatchVisualSafetyOverflowCollisionAndVisualEffect(t *testing.T) {
	v2SpecJSON := `{"schemaVersion":"2.0","title":"纸墨科普","intent":{"type":"knowledge-explainer","objective":"科普"},"canvas":{"width":1920,"height":1080,"fps":60,"duration":8},"seed":2026,"artDirection":{"concept":"纸墨","palette":["#F6F2EA","#182A34"],"typography":"衬线","composition":"居中","motionLanguage":"克制"},"scenes":[{"id":"s01","start":0,"end":8,"purpose":"hook","visual":"标题与标签","engine":"gsap-html","objects":[{"id":"obj-bg","label":"纸纹","role":"background","renderKind":"svg","lifecycle":[0,8],"editableProps":["visibility"]},{"id":"obj-kicker","label":"小标","role":"callout","renderKind":"html","lifecycle":[0.2,7.8],"copyText":"01 / 洞察","editableProps":["text","position"]},{"id":"obj-title","label":"主标题","role":"headline","renderKind":"html","lifecycle":[0.2,7.8],"copyText":"见微知著","editableProps":["text","position","scale","color","visibility"]}]}]}`
	boundHTML := `<!doctype html><html><body><div data-cv-scene="s01"><svg data-cv-obj="obj-bg"><rect width="100%" height="100%"/></svg><div data-cv-obj="obj-kicker" data-cv-text="obj-kicker">01 / 洞察</div><h1 data-cv-obj="obj-title" data-cv-text="obj-title">见微知著</h1></div><script>const tl=gsap.timeline({paused:true});window.CanvloomMotion.registerTimeline(tl,8);</script></body></html>`

	routerEngine, provID, _, _, _ := setupQ3CapturingEnv(t, func(callIdx int, req capturedUpstreamReq) mockChatResp {
		if strings.Contains(req.SystemPrompt, "Stage 1: Planning") {
			return mockChatResp{text: v2SpecJSON, finishReason: "stop"}
		}
		return mockChatResp{text: boundHTML, finishReason: "stop"}
	})

	genBody, _ := json.Marshal(map[string]any{
		"prompt": "极简纸墨科普", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9", "language": "zh",
		"routeMode": "manual", "providerId": provID, "model": "gpt-4o",
		"enableMotionSpecV2": true, "enableLocalPatchEdit": true, "disableQualityLoop": true,
	})
	gRec := httptest.NewRecorder()
	gReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genBody))
	gReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(gRec, gReq)
	var gRes struct {
		RunID      string `json:"runId"`
		HTMLSHA256 string `json:"htmlSha256"`
		SpecSHA256 string `json:"specSha256"`
	}
	_ = json.Unmarshal(gRec.Body.Bytes(), &gRes)

	curRev, curHTML, curSpec := "rev-000", gRes.HTMLSHA256, gRes.SpecSHA256
	applyPatch := func(key string, ops []map[string]any) (string, string, string) {
		pb, _ := json.Marshal(map[string]any{
			"baseRevisionId": curRev, "baseHtmlSha256": curHTML, "baseSpecSha256": curSpec,
			"idempotencyKey": key, "ops": ops,
		})
		pr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/patch", bytes.NewReader(pb))
		req.Header.Set("Content-Type", "application/json")
		routerEngine.ServeHTTP(pr, req)
		var out struct {
			RevisionID string `json:"revisionId"`
			HTMLSHA256 string `json:"htmlSha256"`
			SpecSHA256 string `json:"specSha256"`
		}
		_ = json.Unmarshal(pr.Body.Bytes(), &out)
		return out.RevisionID, out.HTMLSHA256, out.SpecSHA256
	}

	// 1. P0 Text overflow/clip -> MUST REJECT & ROLL BACK with visualSafetyPassed=false!
	rev1, sha1, spec1 := applyPatch("overflow-case", []map[string]any{{"op": "set_text", "objectId": "obj-title", "text": "洞见本质 · 纸墨新篇超长测试"}})
	ovBody, _ := json.Marshal(map[string]any{
		"revisionId": rev1, "htmlSha256": sha1, "specSha256": spec1, "action": "verify",
		"beforeProbes": []map[string]any{{"timeSec": 1.0, "objects": []map[string]any{
			{"objectId": "obj-title", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "scrollWidth": 220, "clientWidth": 240, "bbox": map[string]any{"x": 0.1, "y": 0.3, "width": 0.3, "height": 0.1}},
		}}},
		"afterProbes": []map[string]any{{"timeSec": 1.0, "objects": []map[string]any{
			{"objectId": "obj-title", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "scrollWidth": 380, "clientWidth": 240, "textOverflowClipped": true, "bbox": map[string]any{"x": 0.1, "y": 0.3, "width": 0.3, "height": 0.1}},
		}}},
	})
	ovRec := httptest.NewRecorder()
	ovReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/patch/verify", bytes.NewReader(ovBody))
	ovReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(ovRec, ovReq)
	var ovRes struct {
		Verified                 bool `json:"verified"`
		RolledBack               bool `json:"rolledBack"`
		TechnicalExecutionPassed bool `json:"technicalExecutionPassed"`
		VisualSafetyPassed       bool `json:"visualSafetyPassed"`
		ConflictDetails          []struct {
			Kind string `json:"kind"`
		} `json:"conflictDetails"`
	}
	_ = json.Unmarshal(ovRec.Body.Bytes(), &ovRes)
	if ovRes.Verified || !ovRes.RolledBack || !ovRes.TechnicalExecutionPassed || ovRes.VisualSafetyPassed || len(ovRes.ConflictDetails) == 0 || ovRes.ConflictDetails[0].Kind != "text_overflow_clip" {
		t.Fatalf("expected text_overflow_clip rollback, got %s", ovRec.Body.String())
	}

	// 2. P0 NEW harmful collision (obj-title shifted up into obj-kicker) -> MUST REJECT & ROLL BACK!
	rev2, sha2, spec2 := applyPatch("collision-case", []map[string]any{{"op": "set_transform", "objectId": "obj-title", "dy": -30}})
	colBody, _ := json.Marshal(map[string]any{
		"revisionId": rev2, "htmlSha256": sha2, "specSha256": spec2, "action": "verify",
		"beforeProbes": []map[string]any{{"timeSec": 1.0, "objects": []map[string]any{
			{"objectId": "obj-bg", "sceneId": "s01", "role": "background", "isDecorativeLayer": true, "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0, "y": 0, "width": 1.0, "height": 1.0}},
			{"objectId": "obj-kicker", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.15, "width": 0.25, "height": 0.08}},
			{"objectId": "obj-title", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.30, "width": 0.35, "height": 0.12}},
		}}},
		"afterProbes": []map[string]any{{"timeSec": 1.0, "objects": []map[string]any{
			{"objectId": "obj-bg", "sceneId": "s01", "role": "background", "isDecorativeLayer": true, "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0, "y": 0, "width": 1.0, "height": 1.0}},
			{"objectId": "obj-kicker", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.15, "width": 0.25, "height": 0.08}},
			{"objectId": "obj-title", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.18, "width": 0.35, "height": 0.12}},
		}}},
	})
	colRec := httptest.NewRecorder()
	colReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/patch/verify", bytes.NewReader(colBody))
	colReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(colRec, colReq)
	var colRes struct {
		Verified        bool `json:"verified"`
		RolledBack      bool `json:"rolledBack"`
		ConflictDetails []struct {
			Kind             string `json:"kind"`
			ConflictObjectID string `json:"conflictObjectId"`
		} `json:"conflictDetails"`
	}
	_ = json.Unmarshal(colRec.Body.Bytes(), &colRes)
	if colRes.Verified || !colRes.RolledBack || len(colRes.ConflictDetails) == 0 || colRes.ConflictDetails[0].Kind != "new_harmful_collision" || colRes.ConflictDetails[0].ConflictObjectID != "obj-kicker" {
		t.Fatalf("expected new_harmful_collision against obj-kicker rollback, got %s", colRec.Body.String())
	}

	// 3. P1 Weak decorative visibility edit (identical rendered frames) -> visualEffectObserved="weak_or_imperceptible"
	rev3, sha3, spec3 := applyPatch("weak-vis-case", []map[string]any{{"op": "set_visibility", "objectId": "obj-bg", "visible": false}})
	samePNG := "data:image/png;base64," + makeSolidTestPNG(245, 242, 234)
	wvBody, _ := json.Marshal(map[string]any{
		"revisionId": rev3, "htmlSha256": sha3, "specSha256": spec3, "action": "verify",
		"beforeProbes": []map[string]any{{"timeSec": 1.0, "objects": []map[string]any{
			{"objectId": "obj-bg", "sceneId": "s01", "role": "background", "isDecorativeLayer": true, "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0, "y": 0, "width": 1.0, "height": 1.0}},
		}}},
		"afterProbes": []map[string]any{{"timeSec": 1.0, "objects": []map[string]any{
			{"objectId": "obj-bg", "sceneId": "s01", "role": "background", "isDecorativeLayer": true, "visible": false, "effectiveOpacity": 0.0, "bbox": map[string]any{"x": 0, "y": 0, "width": 1.0, "height": 1.0}},
		}}},
		"beforeFrames": []string{samePNG},
		"afterFrames":  []string{samePNG},
	})
	wvRec := httptest.NewRecorder()
	wvReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/patch/verify", bytes.NewReader(wvBody))
	wvReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(wvRec, wvReq)
	var wvRes struct {
		Verified                 bool   `json:"verified"`
		TechnicalExecutionPassed bool   `json:"technicalExecutionPassed"`
		VisualSafetyPassed       bool   `json:"visualSafetyPassed"`
		VisualEffectObserved     string `json:"visualEffectObserved"`
	}
	_ = json.Unmarshal(wvRec.Body.Bytes(), &wvRes)
	if !wvRes.Verified || !wvRes.TechnicalExecutionPassed || !wvRes.VisualSafetyPassed || wvRes.VisualEffectObserved != "weak_or_imperceptible" {
		t.Fatalf("expected weak_or_imperceptible visualEffectObserved for decorative bg hide, got %s", wvRec.Body.String())
	}
	curRev, curHTML, curSpec = rev3, sha3, spec3

	// 4. Pre-existing legitimate layer overlap (beforeOv=0.50 -> afterOv=0.52) MUST NOT false-positive!
	rev4, sha4, spec4 := applyPatch("legit-overlap-case", []map[string]any{{"op": "set_style", "objectId": "obj-title", "color": "#B91C1C"}})
	diffPNG := "data:image/png;base64," + makeSolidTestPNG(185, 28, 28)
	loBody, _ := json.Marshal(map[string]any{
		"revisionId": rev4, "htmlSha256": sha4, "specSha256": spec4, "action": "verify",
		"beforeProbes": []map[string]any{{"timeSec": 1.0, "objects": []map[string]any{
			{"objectId": "obj-kicker", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.25, "width": 0.30, "height": 0.12}},
			{"objectId": "obj-title", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.30, "width": 0.35, "height": 0.12}},
		}}},
		"afterProbes": []map[string]any{{"timeSec": 1.0, "objects": []map[string]any{
			{"objectId": "obj-kicker", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.25, "width": 0.30, "height": 0.12}},
			{"objectId": "obj-title", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.30, "width": 0.35, "height": 0.12}},
		}}},
		"beforeFrames": []string{samePNG},
		"afterFrames":  []string{diffPNG},
	})
	loRec := httptest.NewRecorder()
	loReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/patch/verify", bytes.NewReader(loBody))
	loReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(loRec, loReq)
	var loRes struct {
		Verified             bool   `json:"verified"`
		VisualSafetyPassed   bool   `json:"visualSafetyPassed"`
		VisualEffectObserved string `json:"visualEffectObserved"`
	}
	_ = json.Unmarshal(loRec.Body.Bytes(), &loRes)
	if !loRes.Verified || !loRes.VisualSafetyPassed || loRes.VisualEffectObserved != "effective" {
		t.Fatalf("expected pre-existing legitimate overlap to pass safely with effective visual change, got %s", loRec.Body.String())
	}
	curRev, curHTML, curSpec = rev4, sha4, spec4

	// 5. NEW harmful collision against an UNREGISTERED sibling landmark (#s01-kicker) -> MUST REJECT & ROLL BACK!
	rev5, sha5, spec5 := applyPatch("unregistered-collision-case", []map[string]any{{"op": "set_transform", "objectId": "obj-title", "dy": -30}})
	ulBody, _ := json.Marshal(map[string]any{
		"revisionId": rev5, "htmlSha256": sha5, "specSha256": spec5, "action": "verify",
		"beforeProbes": []map[string]any{{
			"timeSec": 1.0,
			"objects": []map[string]any{
				{"objectId": "obj-title", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.30, "width": 0.35, "height": 0.12}},
			},
			"unregisteredLandmarks": []map[string]any{
				{"id": "#s01-kicker", "sceneId": "s01", "text": "01 / 观察", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.15, "width": 0.20, "height": 0.06}},
			},
		}},
		"afterProbes": []map[string]any{{
			"timeSec": 1.0,
			"objects": []map[string]any{
				{"objectId": "obj-title", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.16, "width": 0.35, "height": 0.12}},
			},
			"unregisteredLandmarks": []map[string]any{
				{"id": "#s01-kicker", "sceneId": "s01", "text": "01 / 观察", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.15, "width": 0.20, "height": 0.06}},
			},
		}},
	})
	ulRec := httptest.NewRecorder()
	ulReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/patch/verify", bytes.NewReader(ulBody))
	ulReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(ulRec, ulReq)
	var ulRes struct {
		Verified        bool `json:"verified"`
		RolledBack      bool `json:"rolledBack"`
		ConflictDetails []struct {
			Kind             string `json:"kind"`
			ConflictObjectID string `json:"conflictObjectId"`
		} `json:"conflictDetails"`
	}
	_ = json.Unmarshal(ulRec.Body.Bytes(), &ulRes)
	if ulRes.Verified || !ulRes.RolledBack || len(ulRes.ConflictDetails) == 0 || ulRes.ConflictDetails[0].Kind != "new_harmful_collision" || !strings.Contains(ulRes.ConflictDetails[0].ConflictObjectID, "#s01-kicker") {
		t.Fatalf("expected unregistered sibling landmark collision rollback, got %s", ulRec.Body.String())
	}

	// 6. Pre-existing minor overlap (~8%) SEVERELY WORSENED to ~50% -> MUST REJECT & ROLL BACK as worsened_collision!
	rev6, sha6, spec6 := applyPatch("worsened-overlap-case", []map[string]any{{"op": "set_transform", "objectId": "obj-title", "dy": -20}})
	woBody, _ := json.Marshal(map[string]any{
		"revisionId": rev6, "htmlSha256": sha6, "specSha256": spec6, "action": "verify",
		"beforeProbes": []map[string]any{{"timeSec": 1.0, "objects": []map[string]any{
			{"objectId": "obj-kicker", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.15, "width": 0.25, "height": 0.10}},
			{"objectId": "obj-title", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.242, "width": 0.35, "height": 0.12}}, // 0.008/0.10 = 8% minor overlap
		}}},
		"afterProbes": []map[string]any{{"timeSec": 1.0, "objects": []map[string]any{
			{"objectId": "obj-kicker", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.15, "width": 0.25, "height": 0.10}},
			{"objectId": "obj-title", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.20, "width": 0.35, "height": 0.12}}, // 0.05/0.10 = 50% severe overlap
		}}},
	})
	woRec := httptest.NewRecorder()
	woReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/patch/verify", bytes.NewReader(woBody))
	woReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(woRec, woReq)
	var woRes struct {
		Verified        bool `json:"verified"`
		RolledBack      bool `json:"rolledBack"`
		ConflictDetails []struct {
			Kind string `json:"kind"`
		} `json:"conflictDetails"`
	}
	_ = json.Unmarshal(woRec.Body.Bytes(), &woRes)
	if woRes.Verified || !woRes.RolledBack || len(woRes.ConflictDetails) == 0 || woRes.ConflictDetails[0].Kind != "worsened_collision" {
		t.Fatalf("expected worsened_collision rollback, got %s", woRec.Body.String())
	}

	// 7. Mid/late-lifecycle-only collision (clean at t=0.5s & t=1.0s, collides ONLY at t=1.6s) -> MUST CATCH & ROLL BACK!
	rev7, sha7, spec7 := applyPatch("late-timestamp-collision", []map[string]any{{"op": "set_transform", "objectId": "obj-title", "dx": 15}})
	ltBody, _ := json.Marshal(map[string]any{
		"revisionId": rev7, "htmlSha256": sha7, "specSha256": spec7, "action": "verify",
		"beforeProbes": []map[string]any{
			{"timeSec": 0.5, "objects": []map[string]any{
				{"objectId": "obj-kicker", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.10, "width": 0.20, "height": 0.06}},
				{"objectId": "obj-title", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.30, "width": 0.30, "height": 0.10}},
			}},
			{"timeSec": 1.0, "objects": []map[string]any{
				{"objectId": "obj-kicker", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.10, "width": 0.20, "height": 0.06}},
				{"objectId": "obj-title", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.30, "width": 0.30, "height": 0.10}},
			}},
			{"timeSec": 1.6, "objects": []map[string]any{
				{"objectId": "obj-kicker", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.45, "y": 0.30, "width": 0.20, "height": 0.10}},
				{"objectId": "obj-title", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.30, "width": 0.30, "height": 0.10}},
			}},
		},
		"afterProbes": []map[string]any{
			{"timeSec": 0.5, "objects": []map[string]any{
				{"objectId": "obj-kicker", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.10, "width": 0.20, "height": 0.06}},
				{"objectId": "obj-title", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.15, "y": 0.30, "width": 0.30, "height": 0.10}},
			}},
			{"timeSec": 1.0, "objects": []map[string]any{
				{"objectId": "obj-kicker", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.10, "width": 0.20, "height": 0.06}},
				{"objectId": "obj-title", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.15, "y": 0.30, "width": 0.30, "height": 0.10}},
			}},
			{"timeSec": 1.6, "objects": []map[string]any{
				{"objectId": "obj-kicker", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.45, "y": 0.30, "width": 0.20, "height": 0.10}},
				{"objectId": "obj-title", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.25, "y": 0.30, "width": 0.30, "height": 0.10}}, // collides ONLY at t=1.6s!
			}},
		},
	})
	ltRec := httptest.NewRecorder()
	ltReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/patch/verify", bytes.NewReader(ltBody))
	ltReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(ltRec, ltReq)
	var ltRes struct {
		Verified        bool `json:"verified"`
		RolledBack      bool `json:"rolledBack"`
		ConflictDetails []struct {
			TimeSec float64 `json:"timeSec"`
		} `json:"conflictDetails"`
	}
	_ = json.Unmarshal(ltRec.Body.Bytes(), &ltRes)
	if ltRes.Verified || !ltRes.RolledBack || len(ltRes.ConflictDetails) == 0 || ltRes.ConflictDetails[0].TimeSec < 1.55 || ltRes.ConflictDetails[0].TimeSec > 1.65 {
		t.Fatalf("expected late-timestamp t=1.6s collision rollback, got %s", ltRec.Body.String())
	}

	// 8. Without beforeFrames/afterFrames, visualEffectObserved MUST remain "not_evaluated" even when technical verification succeeds!
	rev8, sha8, spec8 := applyPatch("no-frames-not-evaluated", []map[string]any{{"op": "set_style", "objectId": "obj-title", "color": "#111111"}})
	nfBody, _ := json.Marshal(map[string]any{
		"revisionId": rev8, "htmlSha256": sha8, "specSha256": spec8, "action": "verify",
		"beforeProbes": []map[string]any{{"timeSec": 1.0, "objects": []map[string]any{
			{"objectId": "obj-title", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.30, "width": 0.30, "height": 0.10}},
		}}},
		"afterProbes": []map[string]any{{"timeSec": 1.0, "objects": []map[string]any{
			{"objectId": "obj-title", "sceneId": "s01", "visible": true, "effectiveOpacity": 1.0, "bbox": map[string]any{"x": 0.1, "y": 0.30, "width": 0.30, "height": 0.10}},
		}}},
	})
	nfRec := httptest.NewRecorder()
	nfReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+gRes.RunID+"/patch/verify", bytes.NewReader(nfBody))
	nfReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(nfRec, nfReq)
	var nfRes struct {
		Verified             bool   `json:"verified"`
		VisualEffectObserved string `json:"visualEffectObserved"`
	}
	_ = json.Unmarshal(nfRec.Body.Bytes(), &nfRes)
	if !nfRes.Verified || nfRes.VisualEffectObserved != "not_evaluated" {
		t.Fatalf("expected visualEffectObserved=not_evaluated when no frame pairs supplied, got %s", nfRec.Body.String())
	}
}
