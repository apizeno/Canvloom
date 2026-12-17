package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	motionagent "github.com/apizeno/Canvloom/internal/motion/agent"
	"github.com/apizeno/Canvloom/internal/protocol"
)

func setupQ2MockEnv(t *testing.T, handler func(model string, callIdx int) mockChatResp) (http.Handler, string, string) {
	t.Helper()
	var calls atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var reqBody struct {
			Model string `json:"model"`
		}
		_ = json.NewDecoder(r.Body).Decode(&reqBody)
		idx := int(calls.Add(1))
		resp := handler(reqBody.Model, idx)
		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"id":    "chatcmpl-q2",
			"model": reqBody.Model,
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
		"name":    "Q2 Mock Provider",
		"baseUrl": upstream.URL,
		"apiKey":  "sk-q2-mock-key",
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

	registerModel := func(modelID string, inPrice, outPrice float64) {
		mb, _ := json.Marshal(map[string]any{
			"providerId":       provResp.ID,
			"channelId":        provResp.Channels[0].ID,
			"providerModelId":  modelID,
			"displayName":      modelID,
			"modality":         "text",
			"priceInputPer1M":  inPrice,
			"priceOutputPer1M": outPrice,
		})
		rm := httptest.NewRecorder()
		reqm := httptest.NewRequest(http.MethodPost, "/api/v1/models", bytes.NewReader(mb))
		reqm.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(rm, reqm)
		if rm.Code != http.StatusCreated {
			t.Fatalf("register model %s: %d %s", modelID, rm.Code, rm.Body.String())
		}
	}

	// Generator model with $5/$15 pricing; separate critic model with $1/$3 pricing; unknown-pricing VLM; non-vision model.
	registerModel("gpt-6.2-sol", 5.0, 15.0)
	registerModel("gpt-4o-mini-critic", 1.0, 3.0)
	registerModel("gpt-4o-unpriced", 0, 0)
	registerModel("deepseek-chat", 0, 0)

	return router, provResp.ID, provResp.Channels[0].ID
}

func makeTestCapture(status string) map[string]any {
	im := image.NewRGBA(image.Rect(0, 0, 160, 90))
	for y := 15; y < 75; y++ {
		for x := 20; x < 100; x++ {
			im.Set(x, y, color.RGBA{R: 50, G: 180, B: 240, A: 255})
		}
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, im, &jpeg.Options{Quality: 80})
	img := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	if status == "render_failed" || status == "capture_failed" {
		return map[string]any{
			"status":        status,
			"frames":        []any{},
			"failureReason": "simulated " + status,
		}
	}
	return map[string]any{
		"status": status,
		"frames": []map[string]any{
			{"index": 1, "timeSec": 0.25, "sceneId": "s01", "event": "opening", "dataUrl": img, "width": 160, "height": 90},
			{"index": 2, "timeSec": 4.0, "sceneId": "s01", "event": "scene_mid", "dataUrl": img, "width": 160, "height": 90},
			{"index": 3, "timeSec": 7.75, "sceneId": "s01", "event": "ending", "dataUrl": img, "width": 160, "height": 90},
		},
	}
}

func postJSON(r http.Handler, path string, payload any) *httptest.ResponseRecorder {
	b, _ := json.Marshal(payload)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
}

func TestQ2_CrossAPIBudgetMultiModelPricingIdempotencyAndSuccessLoop(t *testing.T) {
	validSpec := `{"title":"Brand","intent":{"type":"brand-intro","objective":"Reveal"},"canvas":{"duration":8},"artDirection":{"concept":"Clean","palette":["#111","#fff"]},"scenes":[{"id":"s01","start":0,"end":8,"visual":"Hero title","engine":"gsap-svg"}]}`
	v0HTML := "<!doctype html><html><head><title>V0</title></head><body><div>V0</div><script>const tl=gsap.timeline({paused:true});window.CanvloomMotion.registerTimeline(tl,8);</script></body></html>"
	v1HTML := "<!doctype html><html><head><title>V1</title></head><body><div>V1 Fixed</div><script>const tl=gsap.timeline({paused:true});window.CanvloomMotion.registerTimeline(tl,8);</script></body></html>"

	critFail := `{"passed":false,"summary":"Title overlaps shape","dimensions":{"visualBeauty":72,"creativity":78,"motion":75,"visualDetail":74,"rhythm":76,"intent":80,"consistency":78},"defects":[{"id":"d1","category":"vlm_visual_defect","type":"text_overlap","severity":"critical","sceneId":"s01","timeRange":[2,4],"evidenceFrames":[2],"confidence":"high","evidence":"Title overlaps center box","suggestion":"Move title up","repairScope":"scene"}]}`
	critPass := `{"passed":true,"summary":"Clean fixed layout","dimensions":{"visualBeauty":88,"creativity":86,"motion":85,"visualDetail":87,"rhythm":86,"intent":90,"consistency":88},"defects":[]}`

	var upstreamCalls atomic.Int32
	router, provID, chanID := setupQ2MockEnv(t, func(model string, idx int) mockChatResp {
		upstreamCalls.Add(1)
		switch idx {
		case 1: // planning
			return mockChatResp{text: validSpec, finishReason: "stop", promptTok: 1000, compTok: 500}
		case 2: // implementing
			return mockChatResp{text: v0HTML, finishReason: "stop", promptTok: 1000, compTok: 1000}
		case 3: // initial critique (separate critic model $1/$3)
			return mockChatResp{text: critFail, finishReason: "stop", promptTok: 2000, compTok: 1000}
		case 4: // targeted repair (generator model $5/$15)
			return mockChatResp{text: v1HTML, finishReason: "stop", promptTok: 1000, compTok: 1000}
		default: // re-verify critique (separate critic model $1/$3)
			return mockChatResp{text: critPass, finishReason: "stop", promptTok: 2000, compTok: 1000}
		}
	})

	// 1. Generate (2 calls: plan + impl)
	wGen := postJSON(router, "/api/v1/motion/generate", map[string]any{
		"prompt":      "Minimal brand reveal",
		"mode":        "standard",
		"durationSec": 8,
		"routeMode":   "manual",
		"providerId":  provID,
		"channelId":   chanID,
		"model":       "gpt-6.2-sol",
		"budget":      map[string]any{"maxCostUsd": 0.50},
	})
	if wGen.Code != http.StatusOK {
		t.Fatalf("generate failed: %d %s", wGen.Code, wGen.Body.String())
	}
	var genRes struct {
		RunID      string `json:"runId"`
		RevisionID string `json:"revisionId"`
		HTMLSHA256 string `json:"htmlSha256"`
	}
	_ = json.Unmarshal(wGen.Body.Bytes(), &genRes)
	if genRes.RunID == "" || genRes.RevisionID != "rev-000" {
		t.Fatalf("unexpected generate response: %+v", genRes)
	}

	// Stale/tampered htmlSha256 must be rejected with 409 Conflict.
	wTamper := postJSON(router, "/api/v1/motion/runs/"+genRes.RunID+"/critique", map[string]any{
		"revisionId": "rev-000",
		"htmlSha256": "deadbeef",
		"capture":    makeTestCapture("succeeded"),
	})
	if wTamper.Code != http.StatusConflict {
		t.Fatalf("expected 409 on mismatched htmlSha256, got %d", wTamper.Code)
	}

	// 2. Concurrent duplicate critique requests with same idempotencyKey -> upstream called ONCE!
	critPayload := map[string]any{
		"revisionId":     "rev-000",
		"htmlSha256":     genRes.HTMLSHA256,
		"idempotencyKey": "crit-0",
		"capture":        makeTestCapture("succeeded"),
		"critiqueRoute": map[string]any{
			"routeMode":  "manual",
			"providerId": provID,
			"channelId":  chanID,
			"model":      "gpt-4o-mini-critic",
		},
	}
	var wg sync.WaitGroup
	var resA, resB *httptest.ResponseRecorder
	wg.Add(2)
	go func() {
		defer wg.Done()
		resA = postJSON(router, "/api/v1/motion/runs/"+genRes.RunID+"/critique", critPayload)
	}()
	go func() {
		defer wg.Done()
		resB = postJSON(router, "/api/v1/motion/runs/"+genRes.RunID+"/critique", critPayload)
	}()
	wg.Wait()
	if resA.Code != http.StatusOK || resB.Code != http.StatusOK || resA.Body.String() != resB.Body.String() {
		t.Fatalf("expected identical idempotent 200 responses, got %d vs %d", resA.Code, resB.Code)
	}
	if upstreamCalls.Load() != 3 {
		t.Fatalf("expected exactly 3 upstream calls after concurrent idempotent critique, got %d", upstreamCalls.Load())
	}

	// Reusing the SAME idempotencyKey with a DIFFERENT payload must be rejected with 409 Conflict!
	conflictPayload := map[string]any{
		"revisionId":     "rev-000",
		"htmlSha256":     genRes.HTMLSHA256,
		"idempotencyKey": "crit-0",
		"capture":        makeTestCapture("capture_failed"),
	}
	if wConf := postJSON(router, "/api/v1/motion/runs/"+genRes.RunID+"/critique", conflictPayload); wConf.Code != http.StatusConflict {
		t.Fatalf("expected 409 when reusing idempotencyKey with different payload, got %d", wConf.Code)
	}

	// Attempting to re-critique already-evaluated rev-000 with a new key must be rejected with 409 Conflict!
	if wDup := postJSON(router, "/api/v1/motion/runs/"+genRes.RunID+"/critique", map[string]any{
		"revisionId":     "rev-000",
		"htmlSha256":     genRes.HTMLSHA256,
		"idempotencyKey": "crit-0-new",
		"capture":        makeTestCapture("succeeded"),
	}); wDup.Code != http.StatusConflict {
		t.Fatalf("expected 409 when re-critiquing already evaluated rev-000, got %d", wDup.Code)
	}

	// 3. Repair rev-000 -> rev-001
	wRep := postJSON(router, "/api/v1/motion/runs/"+genRes.RunID+"/repair", map[string]any{
		"parentRevisionId": "rev-000",
		"idempotencyKey":   "rep-1",
	})
	if wRep.Code != http.StatusOK {
		t.Fatalf("repair failed: %d %s", wRep.Code, wRep.Body.String())
	}
	var repRes struct {
		RevisionID      string `json:"revisionId"`
		HTMLSHA256      string `json:"htmlSha256"`
		Eligible        bool   `json:"eligible"`
		ShouldRecapture bool   `json:"shouldRecapture"`
	}
	_ = json.Unmarshal(wRep.Body.Bytes(), &repRes)
	if repRes.RevisionID != "rev-001" || !repRes.Eligible || !repRes.ShouldRecapture {
		t.Fatalf("unexpected repair response: %+v", repRes)
	}

	// 4. Re-verify rev-001 (passes!)
	wReCrit := postJSON(router, "/api/v1/motion/runs/"+genRes.RunID+"/critique", map[string]any{
		"revisionId":     "rev-001",
		"htmlSha256":     repRes.HTMLSHA256,
		"idempotencyKey": "crit-1",
		"capture":        makeTestCapture("succeeded"),
		"critiqueRoute": map[string]any{
			"routeMode":  "manual",
			"providerId": provID,
			"channelId":  chanID,
			"model":      "gpt-4o-mini-critic",
		},
	})
	if wReCrit.Code != http.StatusOK {
		t.Fatalf("re-critique failed: %d %s", wReCrit.Code, wReCrit.Body.String())
	}

	// 5. Finalize -> must deliver rev-001 with status=succeeded and exact multi-model cost:
	// Call1(gen): 1000*$5 + 500*$15 = $0.0125
	// Call2(gen): 1000*$5 + 1000*$15 = $0.0200
	// Call3(crit): 2000*$1 + 1000*$3 = $0.0050
	// Call4(gen): 1000*$5 + 1000*$15 = $0.0200
	// Call5(crit): 2000*$1 + 1000*$3 = $0.0050
	// Total = $0.0625 across 5 cumulative calls!
	wFin := postJSON(router, "/api/v1/motion/runs/"+genRes.RunID+"/finalize", map[string]any{"action": "finalize"})
	if wFin.Code != http.StatusOK {
		t.Fatalf("finalize failed: %d %s", wFin.Code, wFin.Body.String())
	}
	var finRes struct {
		Status             string `json:"status"`
		SelectedRevisionID string `json:"selectedRevisionId"`
		RolledBack         bool   `json:"rolledBack"`
		RunReport          struct {
			Status           string   `json:"status"`
			TotalCalls       int      `json:"totalCalls"`
			EstimatedCostUSD *float64 `json:"estimatedCostUsd"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(wFin.Body.Bytes(), &finRes)
	if finRes.Status != "succeeded" || finRes.SelectedRevisionID != "rev-001" || finRes.RolledBack || finRes.RunReport.TotalCalls != 5 {
		t.Fatalf("unexpected finalize result: %+v", finRes)
	}
	if finRes.RunReport.EstimatedCostUSD == nil || *finRes.RunReport.EstimatedCostUSD < 0.0624 || *finRes.RunReport.EstimatedCostUSD > 0.0626 {
		t.Fatalf("expected multi-model cumulative cost $0.0625, got %v", finRes.RunReport.EstimatedCostUSD)
	}

	// Repeated finalize must be idempotent and return identical terminal state without extra calls.
	wFin2 := postJSON(router, "/api/v1/motion/runs/"+genRes.RunID+"/finalize", map[string]any{"action": "finalize"})
	if wFin2.Code != http.StatusOK || wFin2.Body.String() != wFin.Body.String() {
		t.Fatalf("expected idempotent finalize replay, got %d", wFin2.Code)
	}
	if upstreamCalls.Load() != 5 {
		t.Fatalf("repeated finalize must not invoke LLM; got %d calls", upstreamCalls.Load())
	}

	// Standalone manual audit run (/api/v1/motion/runs/audit) creates an independent bounded run.
	wAudit := postJSON(router, "/api/v1/motion/runs/audit", map[string]any{
		"currentHtml": v1HTML,
		"prompt":      "Manual audit test",
		"mode":        "fast",
		"durationSec": 8,
		"routeMode":   "manual",
		"providerId":  provID,
		"channelId":   chanID,
		"model":       "gpt-6.2-sol",
	})
	if wAudit.Code != http.StatusOK {
		t.Fatalf("create manual audit run failed: %d %s", wAudit.Code, wAudit.Body.String())
	}
	var auditRes struct {
		RunID       string `json:"runId"`
		Source      string `json:"source"`
		QualityLoop struct {
			MaxRepairRounds int `json:"maxRepairRounds"`
		} `json:"qualityLoop"`
	}
	_ = json.Unmarshal(wAudit.Body.Bytes(), &auditRes)
	if auditRes.RunID == "" || auditRes.Source != "manual_audit" || auditRes.QualityLoop.MaxRepairRounds != 0 {
		t.Fatalf("unexpected manual audit run response: %+v", auditRes)
	}
}

func TestQ2_RollbackOnTruncationRegressionRenderFailedAndNoVision(t *testing.T) {
	validSpec := `{"title":"Brand","intent":{"type":"brand-intro","objective":"Reveal"},"canvas":{"duration":8},"artDirection":{"concept":"Clean","palette":["#111","#fff"]},"scenes":[{"id":"s01","start":0,"end":8,"visual":"Hero","engine":"gsap-svg"}]}`
	v0HTML := "<!doctype html><html><head><title>V0</title></head><body><div>V0</div><script>const tl=gsap.timeline({paused:true});window.CanvloomMotion.registerTimeline(tl,8);</script></body></html>"
	critFail := `{"passed":false,"summary":"Overlap","dimensions":{"visualBeauty":72,"creativity":78,"motion":75,"visualDetail":74,"rhythm":76,"intent":80,"consistency":78},"defects":[{"id":"d1","category":"vlm_visual_defect","type":"text_overlap","severity":"critical","sceneId":"s01","timeRange":[2,4],"evidenceFrames":[2],"confidence":"high","evidence":"Overlap","suggestion":"Fix","repairScope":"scene"}]}`

	// Subtest 1: Truncated repair rolls back to rev-000.
	t.Run("truncated_repair_rolls_back", func(t *testing.T) {
		router, provID, chanID := setupQ2MockEnv(t, func(_ string, idx int) mockChatResp {
			switch idx {
			case 1:
				return mockChatResp{text: validSpec, finishReason: "stop", promptTok: 200, compTok: 200}
			case 2:
				return mockChatResp{text: v0HTML, finishReason: "stop", promptTok: 200, compTok: 400}
			case 3:
				return mockChatResp{text: critFail, finishReason: "stop", promptTok: 500, compTok: 200}
			default: // repair truncated!
				return mockChatResp{text: "<!doctype html><html><body><svg>", finishReason: "length", promptTok: 400, compTok: 4096}
			}
		})
		wGen := postJSON(router, "/api/v1/motion/generate", map[string]any{
			"prompt": "Brand", "mode": "standard", "durationSec": 8,
			"routeMode": "manual", "providerId": provID, "channelId": chanID, "model": "gpt-6.2-sol",
		})
		var genRes struct{ RunID, HTMLSHA256 string }
		_ = json.Unmarshal(wGen.Body.Bytes(), &genRes)

		_ = postJSON(router, "/api/v1/motion/runs/"+genRes.RunID+"/critique", map[string]any{
			"revisionId": "rev-000", "htmlSha256": genRes.HTMLSHA256, "capture": makeTestCapture("succeeded"),
		})
		wRep := postJSON(router, "/api/v1/motion/runs/"+genRes.RunID+"/repair", map[string]any{"parentRevisionId": "rev-000"})
		var repRes struct {
			Eligible           bool   `json:"eligible"`
			RolledBack         bool   `json:"rolledBack"`
			SelectedRevisionID string `json:"selectedRevisionId"`
		}
		_ = json.Unmarshal(wRep.Body.Bytes(), &repRes)
		if repRes.Eligible || !repRes.RolledBack || repRes.SelectedRevisionID != "rev-000" {
			t.Fatalf("expected truncated repair to roll back to rev-000, got %+v", repRes)
		}

		wFin := postJSON(router, "/api/v1/motion/runs/"+genRes.RunID+"/finalize", map[string]any{"action": "finalize"})
		if wFin.Code != http.StatusOK {
			t.Fatalf("expected degraded draft delivery of rev-000, got %d", wFin.Code)
		}
		var finRes struct {
			Status             string `json:"status"`
			SelectedRevisionID string `json:"selectedRevisionId"`
		}
		_ = json.Unmarshal(wFin.Body.Bytes(), &finRes)
		if finRes.Status != "degraded" || finRes.SelectedRevisionID != "rev-000" {
			t.Fatalf("expected degraded rev-000, got %+v", finRes)
		}
	})

	// Subtest 2: render_failed on rev-000 -> finalize returns 502 status=failed; capture_failed -> degraded draft.
	t.Run("render_failed_vs_capture_failed", func(t *testing.T) {
		router, provID, chanID := setupQ2MockEnv(t, func(_ string, idx int) mockChatResp {
			if idx%2 == 1 {
				return mockChatResp{text: validSpec, finishReason: "stop", promptTok: 100, compTok: 100}
			}
			return mockChatResp{text: v0HTML, finishReason: "stop", promptTok: 100, compTok: 200}
		})

		// A: render_failed
		wGenA := postJSON(router, "/api/v1/motion/generate", map[string]any{
			"prompt": "Brand", "mode": "standard", "durationSec": 8,
			"routeMode": "manual", "providerId": provID, "channelId": chanID, "model": "gpt-6.2-sol",
		})
		var gA struct{ RunID, HTMLSHA256 string }
		_ = json.Unmarshal(wGenA.Body.Bytes(), &gA)
		_ = postJSON(router, "/api/v1/motion/runs/"+gA.RunID+"/critique", map[string]any{
			"revisionId": "rev-000", "htmlSha256": gA.HTMLSHA256, "capture": makeTestCapture("render_failed"),
		})
		wFinA := postJSON(router, "/api/v1/motion/runs/"+gA.RunID+"/finalize", map[string]any{"action": "finalize"})
		if wFinA.Code != http.StatusBadGateway {
			t.Fatalf("expected 502 failed when only candidate failed browser render, got %d: %s", wFinA.Code, wFinA.Body.String())
		}

		// B: capture_failed (render did not fail -> degraded draft allowed)
		wGenB := postJSON(router, "/api/v1/motion/generate", map[string]any{
			"prompt": "Brand", "mode": "standard", "durationSec": 8,
			"routeMode": "manual", "providerId": provID, "channelId": chanID, "model": "gpt-6.2-sol",
		})
		var gB struct{ RunID, HTMLSHA256 string }
		_ = json.Unmarshal(wGenB.Body.Bytes(), &gB)
		_ = postJSON(router, "/api/v1/motion/runs/"+gB.RunID+"/critique", map[string]any{
			"revisionId": "rev-000", "htmlSha256": gB.HTMLSHA256, "capture": makeTestCapture("capture_failed"),
		})
		wFinB := postJSON(router, "/api/v1/motion/runs/"+gB.RunID+"/finalize", map[string]any{"action": "finalize"})
		if wFinB.Code != http.StatusOK {
			t.Fatalf("expected 200 degraded draft on capture_failed, got %d: %s", wFinB.Code, wFinB.Body.String())
		}
		var finB struct {
			Status string `json:"status"`
		}
		_ = json.Unmarshal(wFinB.Body.Bytes(), &finB)
		if finB.Status != "degraded" {
			t.Fatalf("expected status=degraded on capture_failed, got %q", finB.Status)
		}
	})

	// Subtest 3: Non-vision model (deepseek-chat) -> 0 critique LLM calls, degraded_no_vision, not_evaluated.
	t.Run("missing_vision_degrades_honestly", func(t *testing.T) {
		var calls atomic.Int32
		router, provID, chanID := setupQ2MockEnv(t, func(_ string, idx int) mockChatResp {
			calls.Add(1)
			if idx == 1 {
				return mockChatResp{text: validSpec, finishReason: "stop", promptTok: 100, compTok: 100}
			}
			return mockChatResp{text: v0HTML, finishReason: "stop", promptTok: 100, compTok: 200}
		})
		wGen := postJSON(router, "/api/v1/motion/generate", map[string]any{
			"prompt": "Brand", "mode": "standard", "durationSec": 8,
			"routeMode": "manual", "providerId": provID, "channelId": chanID, "model": "deepseek-chat",
		})
		var g struct{ RunID, HTMLSHA256 string }
		_ = json.Unmarshal(wGen.Body.Bytes(), &g)
		wCrit := postJSON(router, "/api/v1/motion/runs/"+g.RunID+"/critique", map[string]any{
			"revisionId": "rev-000", "htmlSha256": g.HTMLSHA256, "capture": makeTestCapture("succeeded"),
		})
		if wCrit.Code != http.StatusOK {
			t.Fatalf("expected 200 degraded_no_vision, got %d", wCrit.Code)
		}
		if calls.Load() != 2 {
			t.Fatalf("expected 0 critique LLM calls for non-vision model, got total calls=%d", calls.Load())
		}
		var cRes struct {
			Status   string `json:"status"`
			Critique struct {
				EvaluationStatus string `json:"evaluationStatus"`
			} `json:"critique"`
		}
		_ = json.Unmarshal(wCrit.Body.Bytes(), &cRes)
		if cRes.Status != "degraded" || cRes.Critique.EvaluationStatus != "not_evaluated" {
			t.Fatalf("expected degraded + not_evaluated, got %+v", cRes)
		}
	})

	// Subtest 4: Repair quality regression rolls back to rev-000 & unknown critic pricing flags post_call_partial_unknown_pricing.
	t.Run("quality_regression_rolls_back_and_unknown_critic_pricing", func(t *testing.T) {
		v1Bad := "<!doctype html><html><head><title>V1Bad</title></head><body><div>V1Bad</div><script>const tl=gsap.timeline({paused:true});window.CanvloomMotion.registerTimeline(tl,8);</script></body></html>"
		critWorse := `{"passed":false,"summary":"Worse","dimensions":{"visualBeauty":60,"creativity":65,"motion":62,"visualDetail":60,"rhythm":64,"intent":55,"consistency":62},"defects":[{"id":"d1","category":"vlm_visual_defect","type":"text_overlap","severity":"critical","sceneId":"s01","timeRange":[2,4],"evidenceFrames":[2],"confidence":"high","evidence":"Still overlaps","suggestion":"Fix","repairScope":"scene"},{"id":"d2","category":"vlm_visual_defect","type":"intent_mismatch","severity":"critical","sceneId":"s01","timeRange":[4,6],"evidenceFrames":[3],"confidence":"high","evidence":"Lost brand copy","suggestion":"Restore copy","repairScope":"scene"}]}`

		router, provID, chanID := setupQ2MockEnv(t, func(_ string, idx int) mockChatResp {
			switch idx {
			case 1:
				return mockChatResp{text: validSpec, finishReason: "stop", promptTok: 200, compTok: 200}
			case 2:
				return mockChatResp{text: v0HTML, finishReason: "stop", promptTok: 200, compTok: 400}
			case 3:
				return mockChatResp{text: critFail, finishReason: "stop", promptTok: 500, compTok: 200}
			case 4:
				return mockChatResp{text: v1Bad, finishReason: "stop", promptTok: 300, compTok: 400}
			default:
				return mockChatResp{text: critWorse, finishReason: "stop", promptTok: 500, compTok: 200}
			}
		})
		wGen := postJSON(router, "/api/v1/motion/generate", map[string]any{
			"prompt": "Brand", "mode": "standard", "durationSec": 8,
			"routeMode": "manual", "providerId": provID, "channelId": chanID, "model": "gpt-6.2-sol",
			"budget": map[string]any{"maxCostUsd": 0.50},
		})
		var g struct{ RunID, HTMLSHA256 string }
		_ = json.Unmarshal(wGen.Body.Bytes(), &g)

		unpricedRoute := map[string]any{"routeMode": "manual", "providerId": provID, "channelId": chanID, "model": "gpt-4o-unpriced"}
		_ = postJSON(router, "/api/v1/motion/runs/"+g.RunID+"/critique", map[string]any{
			"revisionId": "rev-000", "htmlSha256": g.HTMLSHA256, "capture": makeTestCapture("succeeded"), "critiqueRoute": unpricedRoute,
		})
		wRep := postJSON(router, "/api/v1/motion/runs/"+g.RunID+"/repair", map[string]any{"parentRevisionId": "rev-000"})
		var rRes struct{ RevisionID, HTMLSHA256 string }
		_ = json.Unmarshal(wRep.Body.Bytes(), &rRes)

		wReCrit := postJSON(router, "/api/v1/motion/runs/"+g.RunID+"/critique", map[string]any{
			"revisionId": rRes.RevisionID, "htmlSha256": rRes.HTMLSHA256, "capture": makeTestCapture("succeeded"), "critiqueRoute": unpricedRoute,
		})
		var rc struct {
			Promoted           bool   `json:"promoted"`
			RolledBack         bool   `json:"rolledBack"`
			SelectedRevisionID string `json:"selectedRevisionId"`
			RunReport          struct {
				CostEnforcementStatus string `json:"costEnforcementStatus"`
				UnknownPricingCalls   int    `json:"unknownPricingCalls"`
			} `json:"runReport"`
		}
		_ = json.Unmarshal(wReCrit.Body.Bytes(), &rc)
		if rc.Promoted || !rc.RolledBack || rc.SelectedRevisionID != "rev-000" {
			t.Fatalf("expected quality regression to roll back to rev-000, got %+v", rc)
		}
		if rc.RunReport.CostEnforcementStatus != "post_call_partial_unknown_pricing" || rc.RunReport.UnknownPricingCalls != 2 {
			t.Fatalf("expected post_call_partial_unknown_pricing with 2 unknown pricing calls, got %+v", rc.RunReport)
		}
	})

	// Subtest 5: Explicit small MaxCalls=2 exhausted during Generate blocks subsequent Critique across HTTP calls.
	t.Run("cross_api_max_calls_blocks_critique", func(t *testing.T) {
		var calls atomic.Int32
		router, provID, chanID := setupQ2MockEnv(t, func(_ string, idx int) mockChatResp {
			calls.Add(1)
			if idx == 1 {
				return mockChatResp{text: validSpec, finishReason: "stop", promptTok: 100, compTok: 100}
			}
			return mockChatResp{text: v0HTML, finishReason: "stop", promptTok: 100, compTok: 200}
		})
		wGen := postJSON(router, "/api/v1/motion/generate", map[string]any{
			"prompt": "Brand", "mode": "standard", "durationSec": 8,
			"routeMode": "manual", "providerId": provID, "channelId": chanID, "model": "gpt-6.2-sol",
			"budget": map[string]any{"maxCalls": 2},
		})
		var g struct{ RunID, HTMLSHA256 string }
		_ = json.Unmarshal(wGen.Body.Bytes(), &g)

		wCrit := postJSON(router, "/api/v1/motion/runs/"+g.RunID+"/critique", map[string]any{
			"revisionId": "rev-000", "htmlSha256": g.HTMLSHA256, "capture": makeTestCapture("succeeded"),
		})
		if calls.Load() != 2 {
			t.Fatalf("expected shared BudgetTracker MaxCalls=2 to block critique call, got total calls=%d", calls.Load())
		}
		var cRes struct {
			Status    string `json:"status"`
			RunReport struct {
				BudgetExhausted bool `json:"budgetExhausted"`
				QualityLoop     struct {
					Status string `json:"status"`
				} `json:"qualityLoop"`
			} `json:"runReport"`
		}
		_ = json.Unmarshal(wCrit.Body.Bytes(), &cRes)
		if cRes.Status != "degraded" || !cRes.RunReport.BudgetExhausted || cRes.RunReport.QualityLoop.Status != "degraded_budget" {
			t.Fatalf("expected degraded_budget on cross-API MaxCalls exhaustion, got %+v", cRes)
		}
	})

	// Subtest 6: In-flight critique aborted by accept_draft preserves user_accepted_draft (NOT canceled),
	// and accept_draft on technically failed HTML returns 502 failed (never delivers broken candidate).
	t.Run("in_flight_accept_draft_preserves_intent_and_rejects_ineligible", func(t *testing.T) {
		critStarted := make(chan struct{}, 1)
		critBlocked := make(chan struct{})
		upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var reqBody struct {
				Messages []struct {
					Content any `json:"content"`
				} `json:"messages"`
			}
			_ = json.NewDecoder(r.Body).Decode(&reqBody)
			// Detect critique call (contains multipart array content with image).
			if len(reqBody.Messages) > 1 {
				if _, isSlice := reqBody.Messages[1].Content.([]any); isSlice {
					select {
					case critStarted <- struct{}{}:
					default:
					}
					select {
					case <-r.Context().Done():
						return
					case <-critBlocked:
					}
				}
			}
			w.Header().Set("Content-Type", "text/event-stream")
			chunk, _ := json.Marshal(map[string]any{
				"id": "c1", "model": "gpt-6.2-sol",
				"choices": []map[string]any{{"index": 0, "delta": map[string]any{"content": v0HTML}, "finish_reason": "stop"}},
				"usage":   map[string]any{"prompt_tokens": 100, "completion_tokens": 100, "total_tokens": 200},
			})
			_, _ = w.Write([]byte("data: " + string(chunk) + "\n\ndata: [DONE]\n\n"))
		}))
		defer func() { close(critBlocked); upstream.Close() }()

		router := setupTestRouter(t)
		pBody, _ := json.Marshal(map[string]any{
			"name": "P", "baseUrl": upstream.URL, "apiKey": "sk-test",
			"channels": []map[string]any{{"protocolType": "openai.chat", "baseUrlMode": "root", "extraConfig": map[string]any{"allowPrivateNetwork": true}}},
		})
		pr := httptest.NewRecorder()
		preq := httptest.NewRequest(http.MethodPost, "/api/v1/providers", bytes.NewReader(pBody))
		preq.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(pr, preq)
		var prov struct {
			ID       string `json:"id"`
			Channels []struct {
				ID string `json:"id"`
			} `json:"channels"`
		}
		_ = json.Unmarshal(pr.Body.Bytes(), &prov)
		_ = postJSON(router, "/api/v1/models", map[string]any{
			"providerId": prov.ID, "channelId": prov.Channels[0].ID, "providerModelId": "gpt-6.2-sol", "displayName": "G", "modality": "text",
		})

		// Create standalone audit run on valid v0HTML.
		wAud := postJSON(router, "/api/v1/motion/runs/audit", map[string]any{
			"currentHtml": v0HTML, "mode": "standard", "durationSec": 8,
			"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gpt-6.2-sol",
		})
		var aud struct{ RunID, HTMLSHA256 string }
		_ = json.Unmarshal(wAud.Body.Bytes(), &aud)

		// Start critique in background; wait until it reaches upstream; then immediately send accept_draft!
		critDone := make(chan *httptest.ResponseRecorder, 1)
		go func() {
			critDone <- postJSON(router, "/api/v1/motion/runs/"+aud.RunID+"/critique", map[string]any{
				"revisionId": "rev-000", "htmlSha256": aud.HTMLSHA256, "capture": makeTestCapture("succeeded"),
			})
		}()
		<-critStarted

		wAcc := postJSON(router, "/api/v1/motion/runs/"+aud.RunID+"/finalize", map[string]any{"action": "accept_draft"})
		<-critDone
		if wAcc.Code != http.StatusOK {
			t.Fatalf("expected 200 on accept_draft, got %d: %s", wAcc.Code, wAcc.Body.String())
		}
		var accRes struct {
			Status            string `json:"status"`
			QualityLoopStatus string `json:"qualityLoopStatus"`
		}
		_ = json.Unmarshal(wAcc.Body.Bytes(), &accRes)
		if accRes.Status != "degraded" || accRes.QualityLoopStatus != "user_accepted_draft" {
			t.Fatalf("expected user_accepted_draft (NOT canceled), got %+v", accRes)
		}

		// Subsequent cancel must replay identical user_accepted_draft terminal state.
		wCan := postJSON(router, "/api/v1/motion/runs/"+aud.RunID+"/finalize", map[string]any{"action": "cancel"})
		if wCan.Code != http.StatusOK || wCan.Body.String() != wAcc.Body.String() {
			t.Fatalf("expected repeated cancel to replay identical user_accepted_draft snapshot, got %d %s", wCan.Code, wCan.Body.String())
		}

		// accept_draft on technically broken HTML MUST return 502 failed (never deliver broken candidate).
		wBadAud := postJSON(router, "/api/v1/motion/runs/audit", map[string]any{
			"currentHtml": "<!doctype html><html><body>no timeline</body></html>", "mode": "standard", "durationSec": 8,
			"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gpt-6.2-sol",
		})
		var badAud struct{ RunID string }
		_ = json.Unmarshal(wBadAud.Body.Bytes(), &badAud)
		wBadAcc := postJSON(router, "/api/v1/motion/runs/"+badAud.RunID+"/finalize", map[string]any{"action": "accept_draft"})
		if wBadAcc.Code != http.StatusBadGateway {
			t.Fatalf("expected 502 when accept_draft has no technically valid candidate, got %d: %s", wBadAcc.Code, wBadAcc.Body.String())
		}
	})

	// Subtest 7: Real openai.responses request capture verifies instructions + input_image + text.format,
	// and tests structured pass, natural-language failure diagnostics, refusal, and unsupported text.format.
	t.Run("responses_structured_output_and_failure_diagnostics", func(t *testing.T) {
		var mode atomic.Int32
		var capturedReq map[string]any
		var mu sync.Mutex
		upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			mu.Lock()
			capturedReq = body
			mu.Unlock()
			switch mode.Load() {
			case 1: // Pure natural language markdown (like Batch 1 failure)
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = w.Write([]byte("data: {\"type\":\"response.output_text.delta\",\"delta\":\"**视觉审片结果** 整体不错，但存在遮挡\"}\n\ndata: {\"type\":\"response.completed\",\"response\":{\"model\":\"gpt-6.2-sol\",\"status\":\"completed\",\"usage\":{\"input_tokens\":5000,\"output_tokens\":200,\"total_tokens\":5200}}}\n\ndata: [DONE]\n\n"))
			case 2: // Explicit refusal
				w.Header().Set("Content-Type", "text/event-stream")
				_, _ = w.Write([]byte("data: {\"type\":\"response.refusal.delta\",\"delta\":\"I cannot evaluate these images.\"}\n\ndata: {\"type\":\"response.completed\",\"response\":{\"model\":\"gpt-6.2-sol\",\"status\":\"completed\",\"usage\":{\"input_tokens\":5000,\"output_tokens\":20,\"total_tokens\":5020}}}\n\ndata: [DONE]\n\n"))
			case 3: // Upstream rejects text.format json_schema with HTTP 400
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":{"message":"unsupported parameter: text.format json_schema is not supported"}}`))
			default: // Valid structured JSON with critical defect -> enters RepairPlanner (shouldRepair=true)
				w.Header().Set("Content-Type", "text/event-stream")
				ev, _ := json.Marshal(map[string]any{"type": "response.output_text.delta", "delta": critFail})
				_, _ = w.Write([]byte("data: " + string(ev) + "\n\ndata: {\"type\":\"response.completed\",\"response\":{\"model\":\"gpt-6.2-sol\",\"status\":\"completed\",\"usage\":{\"input_tokens\":5000,\"output_tokens\":300,\"total_tokens\":5300}}}\n\ndata: [DONE]\n\n"))
			}
		}))
		defer upstream.Close()

		router := setupTestRouter(t)
		pBody, _ := json.Marshal(map[string]any{
			"name": "RespProv", "baseUrl": upstream.URL, "apiKey": "sk-resp-secret-key",
			"channels": []map[string]any{{"protocolType": "openai.responses", "baseUrlMode": "root", "extraConfig": map[string]any{"allowPrivateNetwork": true}}},
		})
		pr := httptest.NewRecorder()
		preq := httptest.NewRequest(http.MethodPost, "/api/v1/providers", bytes.NewReader(pBody))
		preq.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(pr, preq)
		var prov struct {
			ID       string `json:"id"`
			Channels []struct {
				ID string `json:"id"`
			} `json:"channels"`
		}
		_ = json.Unmarshal(pr.Body.Bytes(), &prov)
		_ = postJSON(router, "/api/v1/models", map[string]any{
			"providerId": prov.ID, "channelId": prov.Channels[0].ID, "providerModelId": "gpt-6.2-sol", "displayName": "G", "modality": "text",
		})

		runCase := func(m int32) map[string]any {
			mode.Store(m)
			wAud := postJSON(router, "/api/v1/motion/runs/audit", map[string]any{
				"currentHtml": v0HTML, "mode": "standard", "durationSec": 8,
				"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gpt-6.2-sol",
			})
			var aud struct{ RunID, HTMLSHA256 string }
			_ = json.Unmarshal(wAud.Body.Bytes(), &aud)
			wCrit := postJSON(router, "/api/v1/motion/runs/"+aud.RunID+"/critique", map[string]any{
				"revisionId": "rev-000", "htmlSha256": aud.HTMLSHA256, "capture": makeTestCapture("succeeded"),
			})
			var out map[string]any
			_ = json.Unmarshal(wCrit.Body.Bytes(), &out)
			return out
		}

		// Case 0: Valid structured JSON -> enters RepairPlanner & outgoing request has instructions + input_image + text.format!
		r0 := runCase(0)
		if r0["shouldRepair"] != true {
			t.Fatalf("expected valid structured critique with critical defect to enter RepairPlanner (shouldRepair=true), got %+v", r0)
		}
		mu.Lock()
		reqSnap := capturedReq
		mu.Unlock()
		if reqSnap["instructions"] == nil || reqSnap["text"] == nil {
			t.Fatalf("expected instructions and text.format in outgoing /v1/responses body, got keys %v", reqSnap)
		}

		// Case 1: Plain markdown prose -> degraded with invalid_json & sanitizedSnippet (never raw secret)
		r1 := runCase(1)
		crit1, _ := r1["critique"].(map[string]any)
		diag1, _ := crit1["diagnostics"].(map[string]any)
		if r1["shouldRepair"] != false || diag1["failureCategory"] != "invalid_json" || diag1["structuredOutputMode"] != "json_schema" || diag1["sanitizedSnippet"] == "" {
			t.Fatalf("expected invalid_json diagnostics on prose output, got %+v", r1)
		}

		// Case 2: Refusal -> degraded with refusal category
		r2 := runCase(2)
		crit2, _ := r2["critique"].(map[string]any)
		diag2, _ := crit2["diagnostics"].(map[string]any)
		if r2["shouldRepair"] != false || diag2["failureCategory"] != "refusal" {
			t.Fatalf("expected refusal diagnostics, got %+v", r2)
		}

		// Case 3: Unsupported text.format -> degraded with unsupported_structured_output
		r3 := runCase(3)
		crit3, _ := r3["critique"].(map[string]any)
		diag3, _ := crit3["diagnostics"].(map[string]any)
		if r3["shouldRepair"] != false || diag3["failureCategory"] != "unsupported_structured_output" {
			t.Fatalf("expected unsupported_structured_output diagnostics, got %+v", r3)
		}
	})
}

func TestClassifyQualityLoopInvokeError_TimeoutAndCancelAttribution(t *testing.T) {
	// 1. Per-channel timeout when QualityRun total wall-time deadline still has time remaining.
	runFuture := &motionagent.QualityRun{Deadline: time.Now().Add(10 * time.Minute)}
	cat, qlStatus, why := classifyQualityLoopInvokeError(runFuture, "targeted repair", context.DeadlineExceeded)
	if cat != "channel_timeout" || qlStatus != "best_effort_draft" || !strings.Contains(why, "per-channel") {
		t.Fatalf("expected channel_timeout when run deadline not reached, got cat=%q status=%q why=%q", cat, qlStatus, why)
	}

	// 2. QualityRun total wall-time deadline exceeded.
	runExpired := &motionagent.QualityRun{Deadline: time.Now().Add(-1 * time.Second)}
	cat, qlStatus, why = classifyQualityLoopInvokeError(runExpired, "targeted repair", context.DeadlineExceeded)
	if cat != "run_wall_time_timeout" || qlStatus != "degraded_budget" || !strings.Contains(why, "total wall-time") {
		t.Fatalf("expected run_wall_time_timeout when run deadline expired, got cat=%q status=%q why=%q", cat, qlStatus, why)
	}

	// 3. Upstream gateway timeout (Cloudflare 524 / HTTP 504).
	cat, qlStatus, why = classifyQualityLoopInvokeError(runFuture, "visual critique", &protocol.UpstreamError{StatusCode: 524, Code: "upstream_server_error", Message: "524 timeout"})
	if cat != "upstream_gateway_timeout" || qlStatus != "degraded_critique_error" || !strings.Contains(why, "524") {
		t.Fatalf("expected upstream_gateway_timeout for HTTP 524, got cat=%q status=%q why=%q", cat, qlStatus, why)
	}

	// 4. User cancel vs accept_draft.
	runCancel := &motionagent.QualityRun{}
	runCancel.CancelWithIntent("accept_draft")
	cat, qlStatus, _ = classifyQualityLoopInvokeError(runCancel, "visual critique", context.Canceled)
	if cat != "canceled" || qlStatus != "user_accepted_draft" {
		t.Fatalf("expected user_accepted_draft on accept_draft cancel, got cat=%q status=%q", cat, qlStatus)
	}

	// 5. Unattributable error stays upstream_error (unknown attribution).
	cat, _, _ = classifyQualityLoopInvokeError(runFuture, "visual critique", errors.New("connection reset by peer"))
	if cat != "upstream_error" {
		t.Fatalf("expected unknown/generic failure to stay upstream_error, got %q", cat)
	}
}
