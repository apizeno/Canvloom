package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/gemini"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

// TestQ8M4MotionSpecLifecycleProductionReplay replays the exact M4-A3 failure pattern
// plus multi-object / simultaneous scene-window boundary cases through the real
// Go HTTP router + SQLite + local mock Gemini upstream (0 real paid calls).
func TestQ8M4MotionSpecLifecycleProductionReplay(t *testing.T) {
	// Part A: Pure deterministic matrix covering all 7 lifecycle replay cases & before/after snapshots.
	t.Run("deterministic_7_case_lifecycle_matrix", func(t *testing.T) {
		baseSpec := func(objs []spec.SceneObject, sceneEnd float64) *spec.MotionSpec {
			return &spec.MotionSpec{
				SchemaVersion: spec.SchemaVersionV2,
				Title:         "M4-A3 Replay",
				Canvas:        spec.CanvasSpec{Width: 960, Height: 540, FPS: 24, Duration: 8},
				Scenes: []spec.Scene{{
					ID: "s04", Start: 6.0, End: sceneEnd, Purpose: "closing", Visual: "horizon",
					Objects: objs,
				}},
			}
		}

		// 1. Legal persistent object across scenes + 2. Legal <=0.25s tolerance
		sLegal := baseSpec([]spec.SceneObject{
			{ID: "obj-persistent", Label: "BG", Role: "background", RenderKind: "svg", Lifecycle: [2]float64{0.0, 8.0}, PersistsAcrossScenes: true},
			{ID: "obj-tol", Label: "Title", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{5.80, 8.0}, CopyText: "BRAND"},
		}, 8.0)
		repL, errL := spec.ClassifyAndRepairV2Lifecycles(sLegal)
		if len(repL) != 0 || len(errL) != 0 {
			t.Fatalf("legal cases should have 0 repairs & 0 errors, got rep=%+v err=%+v", repL, errL)
		}

		// 3. Multi-object cross-boundary: legal + M4-A3 repairable (0.50s) + structural (>1.0s)
		sMulti := baseSpec([]spec.SceneObject{
			{ID: "obj-ok", Label: "OK", Role: "headline", RenderKind: "html", Lifecycle: [2]float64{6.0, 8.0}, CopyText: "OK"},
			{ID: "obj-s04-horizon-sun", Label: "Sun", Role: "hero_subject", RenderKind: "svg", Lifecycle: [2]float64{5.50, 8.00}, CopyText: "SUN"},
			{ID: "obj-s04-structural-bad", Label: "Bad", Role: "callout", RenderKind: "html", Lifecycle: [2]float64{2.00, 8.00}},
		}, 8.0)
		beforeSnap, _ := json.Marshal(sMulti)
		repM, errM := spec.ClassifyAndRepairV2Lifecycles(sMulti)
		afterSnap, _ := json.Marshal(sMulti)
		if string(beforeSnap) == string(afterSnap) {
			t.Fatalf("expected comparable before/after snapshot diff on repairable object")
		}
		if len(repM) != 1 || repM[0].ObjectID != "obj-s04-horizon-sun" || repM[0].RepairedWindow != [2]float64{6.0, 8.0} {
			t.Fatalf("expected exact 1 repair on obj-s04-horizon-sun, got %+v", repM)
		}
		// Non-lifecycle fields must remain untouched.
		if sMulti.Scenes[0].Objects[1].CopyText != "SUN" || sMulti.Scenes[0].Objects[1].Role != "hero_subject" {
			t.Fatalf("local clamp must not alter object semantics/bindings: %+v", sMulti.Scenes[0].Objects[1])
		}
		if len(errM) != 1 || errM[0].ObjectID != "obj-s04-structural-bad" || errM[0].SceneID != "s04" || errM[0].SuggestedAction == "" {
			t.Fatalf("expected fail-closed structural error with objectId/sceneId/suggestedAction, got %+v", errM)
		}

		// 4. Simultaneous object + scene overshoot beyond canvas duration -> MUST fail closed!
		sSimul := baseSpec([]spec.SceneObject{
			{ID: "obj-over-canvas", Label: "Over", Role: "hero_subject", RenderKind: "svg", Lifecycle: [2]float64{5.50, 9.50}},
		}, 9.0)
		_, errS := spec.ClassifyAndRepairV2Lifecycles(sSimul)
		if len(errS) != 1 || errS[0].Category != "structural_error" || errS[0].ObjectID != "obj-over-canvas" {
			t.Fatalf("expected fail-closed structural error on canvas duration overshoot, got %+v", errS)
		}
	})

	// Part B: Full production HTTP /api/v1/motion/generate replay of M4-A3 (repairable) & M4-C1 (Gemini EOF).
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

	var mu sync.Mutex
	scenario := "m4_a3_repairable"
	callCount := 0

	m4A3Spec := `{"schemaVersion":"2.0","title":"M4-A3 Replay","intent":{"type":"brand","objective":"story"},"canvas":{"width":960,"height":540,"fps":24,"duration":8},"seed":7,"artDirection":{"concept":"minimal","palette":["#F5F2EB","#141413"],"typography":"sans","composition":"centered","motionLanguage":"smooth"},"scenes":[{"id":"s01","start":0,"end":6,"purpose":"intro","visual":"blocks","objects":[{"id":"obj-s01-title","label":"Title","role":"headline","renderKind":"html","lifecycle":[0.2,5.8],"copyText":"BRAND","editableProps":["text"]}]},{"id":"s04","start":6,"end":8,"purpose":"close","visual":"sun","objects":[{"id":"obj-s04-horizon-sun","label":"Sun","role":"hero_subject","renderKind":"svg","lifecycle":[5.5,8.0],"editableProps":["scale"]}]}]}`
	validHTML := `<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;width:960px;height:540px;background:#F5F2EB;overflow:hidden}</style></head><body><div data-cv-scene="s01"><div id="t" data-cv-obj="obj-s01-title" data-cv-text="obj-s01-title">BRAND</div></div><div data-cv-scene="s04"><svg width="200" height="200"><circle id="sun" data-cv-obj="obj-s04-horizon-sun" cx="100" cy="100" r="40" fill="#C83E25"/></svg></div><script>const tl=gsap.timeline({paused:true});tl.to('#sun',{scale:1.2,duration:2},6);CanvloomMotion.registerTimeline(tl,8);</script></body></html>`

	mockGemini := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		callCount++
		c := callCount
		sc := scenario
		mu.Unlock()

		w.Header().Set("Content-Type", "text/event-stream")
		if sc == "m4_c1_partial_eof" && c == 2 {
			// Simulate abrupt TCP close mid-stream (unexpected EOF during implementing)
			hj, ok := w.(http.Hijacker)
			if ok {
				conn, buf, err := hj.Hijack()
				if err == nil {
					_, _ = buf.WriteString("HTTP/1.1 200 OK\r\nContent-Type: text/event-stream\r\nTransfer-Encoding: chunked\r\n\r\n")
					chunk := "data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"<!doctype html><div>truncated\"}]}}]}\n\n"
					_, _ = buf.WriteString("5f\r\n" + chunk + "\r\n") // intentionally omit terminating 0\r\n\r\n chunk!
					_ = buf.Flush()
					_ = conn.Close()
					return
				}
			}
		}

		txt := m4A3Spec
		if c%2 == 0 {
			txt = validHTML
		}
		evt, _ := json.Marshal(map[string]any{
			"candidates": []map[string]any{
				{"content": map[string]any{"parts": []map[string]any{{"text": txt}}}, "finishReason": "STOP"},
			},
			"usageMetadata": map[string]any{"promptTokenCount": 40, "candidatesTokenCount": 80, "totalTokenCount": 120},
		})
		_, _ = w.Write([]byte("data: " + string(evt) + "\n\n"))
	}))
	defer mockGemini.Close()

	provSvc := provider.NewService(db, creds)
	prov, err := provSvc.Create(ctx, provider.ProviderInput{
		Name:    "Q8-M4 Replay Mock Gemini",
		BaseURL: mockGemini.URL,
		APIKey:  "sk-replay-only",
		Channels: []provider.ChannelInput{
			{ProtocolType: gemini.ProtocolGenerate, BaseURLMode: "root", TimeoutMs: 10000},
		},
	})
	if err != nil {
		t.Fatalf("create provider: %v", err)
	}
	routerEng := NewRouter(config.Config{Env: "test", DataDir: dataDir, AssetsDir: dataDir + "/assets"}, db, creds, nil)

	postGen := func() (int, map[string]any) {
		b, _ := json.Marshal(map[string]any{
			"prompt": "M4 replay", "mode": "standard", "durationSec": 8, "aspectRatio": "16:9", "language": "zh",
			"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
			"enableMotionSpecV2": true, "disableQualityLoop": true, "authorizeImageGeneration": false, "maxImageCalls": 0,
			"budget": map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}

	// Replay 1: M4-A3 local 0.50s pre-roll -> safely clamped, succeeds with HTTP 200, 2 calls, logged in runReport!
	mu.Lock()
	scenario, callCount = "m4_a3_repairable", 0
	mu.Unlock()
	codeA3, resA3 := postGen()
	if codeA3 != http.StatusOK {
		t.Fatalf("M4-A3 replay expected HTTP 200 after safe local clamp, got %d: %v", codeA3, resA3)
	}
	rrA3 := mustMap(t, resA3, "runReport")
	degrBytes, _ := json.Marshal(rrA3["degradedReasons"])
	if !strings.Contains(string(degrBytes), "lifecycle_clamped") || !strings.Contains(string(degrBytes), "obj-s04-horizon-sun") {
		t.Fatalf("expected traceable lifecycle_clamped reason in runReport.degradedReasons, got %s", string(degrBytes))
	}

	// Replay 2: M4-C1 partial Gemini stream EOF during Implementing -> fail-closed 502, exact 2 calls (0 duplicate retries)!
	mu.Lock()
	scenario, callCount = "m4_c1_partial_eof", 0
	mu.Unlock()
	codeC1, resC1 := postGen()
	mu.Lock()
	c1Calls := callCount
	mu.Unlock()
	if codeC1 != http.StatusBadGateway {
		t.Fatalf("M4-C1 partial EOF replay expected HTTP 502 fail-closed, got %d: %v", codeC1, resC1)
	}
	if c1Calls != 2 {
		t.Fatalf("M4-C1 partial EOF replay MUST make exact 2 calls (1 planning + 1 implementing, 0 duplicate retries), got %d", c1Calls)
	}
	errStr, _ := resC1["error"].(string)
	if !strings.Contains(errStr, "incomplete_stream") || !strings.Contains(errStr, "retryable=false") {
		t.Fatalf("expected structured incomplete_stream + retryable=false error, got %q", errStr)
	}
}
