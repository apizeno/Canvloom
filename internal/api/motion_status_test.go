package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

type mockChatResp struct {
	text         string
	finishReason string
	promptTok    int
	compTok      int
}

func TestMotionGenerateAndRefineStatusDistinction(t *testing.T) {
	var mu sync.Mutex
	var next mockChatResp

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		resp := next
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		chunk1, _ := json.Marshal(map[string]any{
			"id":    "chatcmpl-test",
			"model": "mock-motion-model",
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
		_, _ = w.Write([]byte("data: " + string(chunk1) + "\n\ndata: [DONE]\n\n"))
	}))
	defer upstream.Close()

	router := setupTestRouter(t)

	// Register local mock provider + channel + model.
	provBody, _ := json.Marshal(map[string]any{
		"name":    "Mock Motion Provider",
		"baseUrl": upstream.URL,
		"apiKey":  "sk-test-local-key",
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
		t.Fatalf("create provider failed (%d): %s", rec.Code, rec.Body.String())
	}
	var provResp struct {
		ID       string `json:"id"`
		Channels []struct {
			ID string `json:"id"`
		} `json:"channels"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &provResp); err != nil || provResp.ID == "" || len(provResp.Channels) == 0 {
		t.Fatalf("unexpected provider response: %s", rec.Body.String())
	}

	modelBody, _ := json.Marshal(map[string]any{
		"providerId":      provResp.ID,
		"channelId":       provResp.Channels[0].ID,
		"providerModelId": "mock-motion-model",
		"displayName":     "Mock Motion Model",
		"modality":        "text",
		"isDefault":       true,
	})
	recM := httptest.NewRecorder()
	reqM := httptest.NewRequest(http.MethodPost, "/api/v1/models", bytes.NewReader(modelBody))
	reqM.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(recM, reqM)
	if recM.Code != http.StatusCreated {
		t.Fatalf("create model failed (%d): %s", recM.Code, recM.Body.String())
	}

	validHTML := "<!doctype html><html><head><title>OK</title></head><body><div id=\"stage\">OK</div><script>const tl = gsap.timeline({paused:true}); window.CanvloomMotion.registerTimeline(tl, 8);</script></body></html>"

	postGenerate := func(payload map[string]any) *httptest.ResponseRecorder {
		b, _ := json.Marshal(payload)
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(b))
		r.Header.Set("Content-Type", "application/json")
		router.ServeHTTP(w, r)
		return w
	}

	// 1. Clean succeeded run
	mu.Lock()
	next = mockChatResp{text: validHTML, finishReason: "stop", promptTok: 100, compTok: 200}
	mu.Unlock()
	w1 := postGenerate(map[string]any{
		"prompt":      "Minimal logo intro",
		"mode":        "fast",
		"durationSec": 8,
		"model":       "mock-motion-model",
		"providerId":  provResp.ID,
		"channelId":   provResp.Channels[0].ID,
		"routeMode":   "manual",
	})
	if w1.Code != http.StatusOK {
		t.Fatalf("case 1 expected 200, got %d: %s", w1.Code, w1.Body.String())
	}
	var res1 map[string]any
	_ = json.Unmarshal(w1.Body.Bytes(), &res1)
	if res1["status"] != "succeeded" {
		t.Fatalf("case 1 expected status=succeeded, got %v", res1["status"])
	}

	// 2. Final-call MaxCostUSD overshoot -> HTTP 200 with status=degraded (NOT succeeded)
	mu.Lock()
	next = mockChatResp{text: validHTML, finishReason: "stop", promptTok: 1000, compTok: 1000}
	mu.Unlock()
	w2 := postGenerate(map[string]any{
		"prompt":      "Minimal logo intro",
		"mode":        "fast",
		"durationSec": 8,
		"model":       "mock-motion-model",
		"providerId":  provResp.ID,
		"channelId":   provResp.Channels[0].ID,
		"routeMode":   "manual",
		"budget": map[string]any{
			"maxCostUsd":               0.005,
			"inputPricePerMillionUsd":  5.0,
			"outputPricePerMillionUsd": 15.0,
		},
	})
	if w2.Code != http.StatusOK {
		t.Fatalf("case 2 expected 200 degraded deliverable, got %d: %s", w2.Code, w2.Body.String())
	}
	var res2 struct {
		Status    string `json:"status"`
		RunReport struct {
			Status                string   `json:"status"`
			CostEnforcementStatus string   `json:"costEnforcementStatus"`
			CostLimitExceeded     bool     `json:"costLimitExceeded"`
			CostOvershootUSD      *float64 `json:"costOvershootUsd"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(w2.Body.Bytes(), &res2)
	if res2.Status != "degraded" || res2.RunReport.Status != "degraded" || res2.RunReport.CostEnforcementStatus != "post_call_enforced" || !res2.RunReport.CostLimitExceeded || res2.RunReport.CostOvershootUSD == nil {
		t.Fatalf("case 2 expected degraded with post_call_enforced & overshoot, got %+v", res2)
	}

	// 3. Technical hard-gate failure (missing registerTimeline) -> HTTP 502 with status=failed
	mu.Lock()
	next = mockChatResp{text: "<!doctype html><html><body><div>No timeline</div></body></html>", finishReason: "stop", promptTok: 100, compTok: 50}
	mu.Unlock()
	w3 := postGenerate(map[string]any{
		"prompt":      "Minimal logo intro",
		"mode":        "fast",
		"durationSec": 8,
		"model":       "mock-motion-model",
		"providerId":  provResp.ID,
		"channelId":   provResp.Channels[0].ID,
		"routeMode":   "manual",
	})
	if w3.Code != http.StatusBadGateway {
		t.Fatalf("case 3 expected 502 on technical hard-gate failure, got %d: %s", w3.Code, w3.Body.String())
	}
	var res3 map[string]any
	_ = json.Unmarshal(w3.Body.Bytes(), &res3)
	if res3["status"] != "failed" {
		t.Fatalf("case 3 expected status=failed, got %v", res3["status"])
	}

	// 4. Truncated/incomplete output (finish_reason=length) -> HTTP 502 with status=failed
	mu.Lock()
	next = mockChatResp{text: validHTML, finishReason: "length", promptTok: 100, compTok: 8192}
	mu.Unlock()
	w4 := postGenerate(map[string]any{
		"prompt":      "Minimal logo intro",
		"mode":        "fast",
		"durationSec": 8,
		"model":       "mock-motion-model",
		"providerId":  provResp.ID,
		"channelId":   provResp.Channels[0].ID,
		"routeMode":   "manual",
	})
	if w4.Code != http.StatusBadGateway {
		t.Fatalf("case 4 expected 502 on truncated output, got %d: %s", w4.Code, w4.Body.String())
	}

	// 5. RefineMotion with truncated output -> HTTP 502 with status=failed
	refBody, _ := json.Marshal(map[string]any{
		"currentHtml": validHTML,
		"instruction": "Change headline color",
		"durationSec": 8,
		"model":       "mock-motion-model",
		"providerId":  provResp.ID,
		"channelId":   provResp.Channels[0].ID,
		"routeMode":   "manual",
	})
	w5 := httptest.NewRecorder()
	r5 := httptest.NewRequest(http.MethodPost, "/api/v1/motion/refine", bytes.NewReader(refBody))
	r5.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w5, r5)
	if w5.Code != http.StatusBadGateway {
		t.Fatalf("case 5 expected 502 on truncated refine output, got %d: %s", w5.Code, w5.Body.String())
	}

	// Verify usage logs recorded ONLY 1 succeeded, 1 degraded, and 3 failed!
	wUsage := httptest.NewRecorder()
	router.ServeHTTP(wUsage, httptest.NewRequest(http.MethodGet, "/api/v1/usage", nil))
	if wUsage.Code != http.StatusOK {
		t.Fatalf("get usage failed (%d): %s", wUsage.Code, wUsage.Body.String())
	}
	var usageResp struct {
		Summary struct {
			Succeeded int `json:"succeeded"`
			Failed    int `json:"failed"`
		} `json:"summary"`
		Records []struct {
			Status string `json:"status"`
		} `json:"records"`
	}
	if err := json.Unmarshal(wUsage.Body.Bytes(), &usageResp); err != nil {
		t.Fatalf("decode usage: %v", err)
	}
	counts := map[string]int{}
	for _, r := range usageResp.Records {
		counts[r.Status]++
	}
	if counts["succeeded"] != 1 || counts["degraded"] != 1 || counts["failed"] != 3 {
		t.Fatalf("expected usage status counts succeeded=1 degraded=1 failed=3, got %v (summary=%+v)", counts, usageResp.Summary)
	}
}
