package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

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
		Q6Flags struct {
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

func TestQ6PatchMotionRunAtomicityConflictIdempotencyAndRollback(t *testing.T) {
	v2SpecJSON := `{"schemaVersion":"2.0","title":"信号滤波","intent":{"type":"knowledge-explainer","objective":"解释滤波与放大"},"canvas":{"width":1920,"height":1080,"fps":60,"duration":8},"seed":2026,"artDirection":{"concept":"纸墨图解","palette":["#F4F2EB","#182A34"],"typography":"无衬线","composition":"居中","motionLanguage":"清晰"},"scenes":[{"id":"s01","start":0,"end":8,"purpose":"mechanism","visual":"滤波演示","engine":"gsap-svg","objects":[{"id":"obj-title","label":"标题","role":"headline","renderKind":"html","lifecycle":[0.1,7.8],"copyText":"先滤波再放大","editableProps":["text","position","color","visibility"]},{"id":"obj-filter","label":"滤波器","role":"hero_subject","renderKind":"svg","lifecycle":[0.2,7.8],"editableProps":["position","scale"]}]}]}`
	boundHTML := `<!doctype html><html><head><meta charset="utf-8"></head><body><div data-cv-scene="s01"><h1 data-cv-obj="obj-title" data-cv-text="obj-title">先滤波再放大</h1><svg><g data-cv-obj="obj-filter"><rect width="120" height="80"/></g></svg></div><script>const tl=gsap.timeline({paused:true});window.CanvloomMotion.registerTimeline(tl,8);</script></body></html>`

	routerEngine, provID, _, _, _ := setupQ3CapturingEnv(t, func(callIdx int, req capturedUpstreamReq) mockChatResp {
		if strings.Contains(req.SystemPrompt, "Stage 1: Planning") {
			return mockChatResp{text: v2SpecJSON, finishReason: "stop"}
		}
		return mockChatResp{text: boundHTML, finishReason: "stop"}
	})

	// 1. Generate initial v2 work
	genBody, _ := json.Marshal(map[string]any{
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
	genRec := httptest.NewRecorder()
	genReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(genBody))
	genReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(genRec, genReq)
	if genRec.Code != http.StatusOK {
		t.Fatalf("generate failed: %d %s", genRec.Code, genRec.Body.String())
	}
	var genRes struct {
		RunID      string `json:"runId"`
		RevisionID string `json:"revisionId"`
		HTMLSHA256 string `json:"htmlSha256"`
	}
	_ = json.Unmarshal(genRec.Body.Bytes(), &genRes)

	// 2. Patch with wrong hash -> 409 Conflict
	badHashBody, _ := json.Marshal(map[string]any{
		"baseRevisionId": genRes.RevisionID,
		"baseHtmlSha256": "deadbeef",
		"ops":            []map[string]any{{"op": "set_text", "objectId": "obj-title", "text": "Bad"}},
	})
	badRec := httptest.NewRecorder()
	badReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+genRes.RunID+"/patch", bytes.NewReader(badHashBody))
	badReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 on hash mismatch, got %d", badRec.Code)
	}

	// 3. Valid direct user patch (0 LLM calls) with idempotencyKey
	patchPayload := map[string]any{
		"baseRevisionId":  genRes.RevisionID,
		"baseHtmlSha256":  genRes.HTMLSHA256,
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
		HTML                 string `json:"html"`
		NonTargetCheckPassed bool   `json:"nonTargetCheckPassed"`
		LLMCallsUsed         int    `json:"llmCallsUsed"`
	}
	_ = json.Unmarshal(pRec.Body.Bytes(), &pRes)
	if !pRes.Applied || !pRes.NonTargetCheckPassed || pRes.LLMCallsUsed != 0 || !strings.Contains(pRes.HTML, "先去噪，后放大") {
		t.Fatalf("unexpected patch result: %+v", pRes)
	}

	// 4. Replay same idempotencyKey -> returns identical 200 response without duplicating revision
	pRec2 := httptest.NewRecorder()
	pReq2 := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+genRes.RunID+"/patch", bytes.NewReader(pBytes))
	pReq2.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(pRec2, pReq2)
	if pRec2.Code != http.StatusOK || pRec2.Body.String() != pRec.Body.String() {
		t.Fatalf("expected idempotent replay match, got %d", pRec2.Code)
	}

	// 5. Undo rollback -> restores rev-000 original HTML & Spec
	rbBytes, _ := json.Marshal(map[string]any{"action": "undo"})
	rbRec := httptest.NewRecorder()
	rbReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/runs/"+genRes.RunID+"/rollback", bytes.NewReader(rbBytes))
	rbReq.Header.Set("Content-Type", "application/json")
	routerEngine.ServeHTTP(rbRec, rbReq)
	if rbRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on undo rollback, got %d: %s", rbRec.Code, rbRec.Body.String())
	}
	if !strings.Contains(rbRec.Body.String(), "先滤波再放大") {
		t.Fatalf("expected rollback to restore original text, got: %s", rbRec.Body.String())
	}
}
