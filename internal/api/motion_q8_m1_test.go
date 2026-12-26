package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	motionagent "github.com/apizeno/Canvloom/internal/motion/agent"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/openai"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

func TestQ8M1GenerateMotionModePolicyBehavioralRegression(t *testing.T) {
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
	creds, err := credential.NewStore(db, dataDir, "")
	if err != nil {
		t.Fatalf("cred store: %v", err)
	}

	validSpecJSON := `{"schemaVersion":"1.0","title":"Q8 M1 Behavioral Test","intent":{"type":"showcase","objective":"test"},"canvas":{"width":960,"height":540,"fps":24,"duration":8},"seed":42,"artDirection":{"concept":"clean","palette":["#0b1220","#38bdf8","#f8fafc"],"typography":"sans","composition":"centered","motionLanguage":"smooth"},"scenes":[{"id":"s1","start":0,"end":8,"purpose":"Reveal","visual":"hero"}]}`
	validHTML := `<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;width:100vw;height:100vh;overflow:hidden;background:#0b1220}#hero{position:absolute;left:20%;top:25%;width:60%;height:50%;background:#38bdf8;border-radius:16px}</style></head><body><div data-cv-scene="s1"><div id="hero" data-cv-obj="obj-hero"></div></div><script>const tl = gsap.timeline({paused:true});tl.to('#hero', {x: 120, duration: 8, ease: 'none'}, 0);CanvloomMotion.registerTimeline(tl, 8);</script></body></html>`

	var mockCallCount int
	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mockCallCount++
		var req struct {
			Model          string `json:"model"`
			ResponseFormat *struct {
				Type string `json:"type"`
			} `json:"response_format"`
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		joined := ""
		for _, m := range req.Messages {
			joined += m.Content + "\n"
		}

		content := validHTML
		if (req.ResponseFormat != nil && (req.ResponseFormat.Type == "json_object" || req.ResponseFormat.Type == "json_schema")) ||
			(strings.Contains(joined, "MotionSpec") && !strings.Contains(joined, "HTML")) {
			content = validSpecJSON
		}

		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"id":    "chatcmpl-q8m1",
			"model": req.Model,
			"choices": []map[string]any{
				{"delta": map[string]any{"content": content}, "finish_reason": "stop"},
			},
			"usage": map[string]any{
				"prompt_tokens":     120,
				"completion_tokens": 300,
				"total_tokens":      420,
			},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", chunk)
	}))
	defer mockUpstream.Close()

	provSvc := provider.NewService(db, creds)
	prov, err := provSvc.Create(ctx, provider.ProviderInput{
		Name:    "Q8 Mock Provider",
		BaseURL: mockUpstream.URL,
		APIKey:  "sk-mock-q8-zero-paid",
		Channels: []provider.ChannelInput{
			{ProtocolType: openai.ProtocolChat, BaseURLMode: "root", TimeoutMs: 10000},
		},
	})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}

	routerEng := NewRouter(config.Config{
		Env:       "test",
		DataDir:   dataDir,
		AssetsDir: dataDir + "/assets",
	}, db, creds, nil)

	callGenerate := func(payload map[string]any) map[string]any {
		t.Helper()
		b, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal payload: %v", err)
		}
		req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected HTTP 200, got %d: %s", w.Code, w.Body.String())
		}
		var out map[string]any
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		return out
	}

	// 1 & 2. Omitting entryMode defaults to "free", mode="fast" skips planning (1 mock call).
	mockCallCount = 0
	fastRes := callGenerate(map[string]any{
		"prompt":      "Minimal geometric title animation",
		"mode":        "fast",
		"routeMode":   "manual",
		"providerId":  prov.ID,
		"model":       "gpt-4o-mini",
		"durationSec": 8,
	})
	if mockCallCount != 1 {
		t.Fatalf("fast mode expected 1 mock LLM call (no planning), got %d", mockCallCount)
	}
	fastPolicy := mustMap(t, fastRes, "modePolicy")
	fastBudget := mustMap(t, fastRes, "budgetPlan")
	fastQL := mustMap(t, fastRes, "qualityLoop")
	if fastPolicy["entryMode"] != motionagent.EntryModeFree {
		t.Fatalf("missing entryMode should default to free, got %v", fastPolicy["entryMode"])
	}
	if fastPolicy["planningEnabled"] != false || fastPolicy["maxArtisticRepairRounds"] != float64(0) || fastQL["maxRepairRounds"] != float64(0) {
		t.Fatalf("fast modePolicy mismatch with execution: policy=%v ql=%v", fastPolicy, fastQL)
	}
	if fastPolicy["maxCalls"] != fastBudget["maxCalls"] {
		t.Fatalf("fast maxCalls mismatch: policy=%v budget=%v", fastPolicy["maxCalls"], fastBudget["maxCalls"])
	}

	// 3, 4 & 6. Standard mode with entryMode="template": planning + implementing (2 mock calls),
	// Static Compatibility default preserved, ModePolicy aligned with BudgetPlan + QualityLoop + SamplingPlan.
	mockCallCount = 0
	stdRes := callGenerate(map[string]any{
		"prompt":      "Clean product showcase animation",
		"mode":        "standard",
		"entryMode":   "template",
		"routeMode":   "manual",
		"providerId":  prov.ID,
		"model":       "gpt-4o",
		"durationSec": 8,
	})
	if mockCallCount != 2 {
		t.Fatalf("standard mode expected 2 mock LLM calls (planning + implementing), got %d", mockCallCount)
	}
	stdPolicy := mustMap(t, stdRes, "modePolicy")
	stdBudget := mustMap(t, stdRes, "budgetPlan")
	stdQL := mustMap(t, stdRes, "qualityLoop")
	stdSampling := mustMap(t, stdRes, "samplingPlan")
	stdQ6 := mustMap(t, stdRes, "q6Flags")
	stdQ7 := mustMap(t, stdRes, "q7Flags")
	if stdPolicy["entryMode"] != motionagent.EntryModeTemplate {
		t.Fatalf("expected entryMode=template, got %v", stdPolicy["entryMode"])
	}
	if stdPolicy["defaultStrategy"] != "static_compatibility" {
		t.Fatalf("expected static_compatibility default strategy, got %v", stdPolicy["defaultStrategy"])
	}
	if stdQ6["narrativeDirector"] != false || stdQ6["motionSpecV2"] != false || stdQ7["nativeStyleframe"] != false || stdQ7["threeHybrid"] != false {
		t.Fatalf("Static Compatibility boundary violated: q6=%v q7=%v", stdQ6, stdQ7)
	}
	if stdPolicy["maxCalls"] != stdBudget["maxCalls"] {
		t.Fatalf("standard maxCalls mismatch: policy=%v budget=%v", stdPolicy["maxCalls"], stdBudget["maxCalls"])
	}
	if stdPolicy["maxArtisticRepairRounds"] != stdQL["maxRepairRounds"] {
		t.Fatalf("standard maxArtisticRepairRounds mismatch: policy=%v ql=%v", stdPolicy["maxArtisticRepairRounds"], stdQL["maxRepairRounds"])
	}
	if stdPolicy["critiqueMaxFrames"] != stdSampling["maxFrames"] {
		t.Fatalf("standard critiqueMaxFrames mismatch with samplingPlan.maxFrames: policy=%v sampling=%v", stdPolicy["critiqueMaxFrames"], stdSampling["maxFrames"])
	}
	// Vision-capable model (gpt-4o) with no constrained output -> NOT degraded.
	if stdPolicy["degraded"] != false {
		t.Fatalf("expected vision-capable gpt-4o standard run not to be degraded, got %v", stdPolicy["capabilityDegradations"])
	}

	// 4 & 5. Pro mode with entryMode="pro" on pure-text constrained model (deepseek-chat):
	// ModePolicy aligned with BudgetPlan + QualityLoop + SamplingPlan, vision & output ceiling degraded,
	// unknown cost stays nil (never 0).
	mockCallCount = 0
	proRes := callGenerate(map[string]any{
		"prompt":      "Complex multi-layer mechanical product breakdown with callouts",
		"mode":        "pro",
		"entryMode":   "pro",
		"routeMode":   "manual",
		"providerId":  prov.ID,
		"model":       "deepseek-chat",
		"durationSec": 8,
	})
	if mockCallCount != 2 {
		t.Fatalf("pro mode expected 2 mock LLM calls (planning + implementing), got %d", mockCallCount)
	}
	proPolicy := mustMap(t, proRes, "modePolicy")
	proBudget := mustMap(t, proRes, "budgetPlan")
	proQL := mustMap(t, proRes, "qualityLoop")
	proSampling := mustMap(t, proRes, "samplingPlan")
	proRunReport := mustMap(t, proRes, "runReport")
	if proPolicy["entryMode"] != motionagent.EntryModePro {
		t.Fatalf("expected entryMode=pro, got %v", proPolicy["entryMode"])
	}
	if proPolicy["maxCalls"] != proBudget["maxCalls"] {
		t.Fatalf("pro maxCalls mismatch: policy=%v budget=%v", proPolicy["maxCalls"], proBudget["maxCalls"])
	}
	if proPolicy["maxArtisticRepairRounds"] != proQL["maxRepairRounds"] {
		t.Fatalf("pro maxArtisticRepairRounds mismatch: policy=%v ql=%v", proPolicy["maxArtisticRepairRounds"], proQL["maxRepairRounds"])
	}
	if proPolicy["autoCritiqueMaxFrames"] != float64(0) {
		t.Fatalf("pure-text pro run should have autoCritiqueMaxFrames=0, got %v", proPolicy["autoCritiqueMaxFrames"])
	}
	if proPolicy["manualSamplingMaxFrames"] != proSampling["maxFrames"] {
		t.Fatalf("pro manualSamplingMaxFrames mismatch with samplingPlan.maxFrames: policy=%v sampling=%v", proPolicy["manualSamplingMaxFrames"], proSampling["maxFrames"])
	}
	if proPolicy["degraded"] != true || proPolicy["autoCritiqueEffective"] != false {
		t.Fatalf("expected pure-text deepseek-chat pro run to be degraded with autoCritiqueEffective=false, got %v", proPolicy)
	}
	// Unknown cost MUST remain absent/nil, NEVER zero-filled.
	if _, hasCost := proRunReport["estimatedCostUsd"]; hasCost && proRunReport["estimatedCostUsd"] != nil {
		t.Fatalf("unknown cost must stay null/omitted, never 0; got %v", proRunReport["estimatedCostUsd"])
	}
}

func mustMap(t *testing.T, m map[string]any, key string) map[string]any {
	t.Helper()
	v, ok := m[key]
	if !ok || v == nil {
		t.Fatalf("expected key %q in response", key)
	}
	out, ok := v.(map[string]any)
	if !ok {
		t.Fatalf("expected key %q to be object, got %T", key, v)
	}
	return out
}
