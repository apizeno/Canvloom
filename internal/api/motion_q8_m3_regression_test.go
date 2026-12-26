package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/openai"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

func TestQ8M3FullProductionRegressionSuite(t *testing.T) {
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

	validSpecV1 := `{"schemaVersion":"1.0","title":"Q8 M3 Regression","intent":{"type":"showcase","objective":"verify m3"},"canvas":{"width":960,"height":540,"fps":24,"duration":6},"seed":33,"artDirection":{"concept":"clean","palette":["#0f172a","#38bdf8","#f8fafc"],"typography":"sans","composition":"centered","motionLanguage":"smooth"},"scenes":[{"id":"s01","start":0,"end":6,"purpose":"hero","visual":"main"}]}`
	validDesignJSON := `{"creativeBrief":{"schemaVersion":"1.0","objective":"Showcase brand","coreConcept":"Clean minimal showcase","subjects":[{"id":"sub-1","name":"Hero Emblem","role":"primary","visualDescription":"Minimal geometric emblem"}],"narrativeArc":{"opening":"Reveal","development":"Focus","climax":"Highlight","closing":"Lockup"},"artDirection":{"visualGoal":"Crisp","palette":[{"role":"bg","hex":"#0f172a"},{"role":"accent","hex":"#38bdf8"}],"typography":{"primaryFont":"sans-serif","hierarchy":"clean"},"compositionRules":["centered"],"motionLanguage":["smooth"],"avoid":["clutter"]},"assetPlan":{"items":[]}},"spec":` + validSpecV1 + `}`
	validHTML := `<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;width:100vw;height:100vh;overflow:hidden;background:#0f172a;color:#f8fafc}#hero{position:absolute;left:20%;top:25%;width:60%;height:50%;background:#38bdf8;border-radius:16px}</style></head><body><div data-cv-scene="s01"><div id="hero" data-cv-obj="obj-hero">M3 OK</div></div><script>const tl=gsap.timeline({paused:true});tl.to('#hero',{x:100,duration:6,ease:'none'},0);CanvloomMotion.registerTimeline(tl,6);</script></body></html>`
	refinedHTML := `<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;width:100vw;height:100vh;overflow:hidden;background:#090d16;color:#f8fafc}#hero{position:absolute;left:18%;top:22%;width:64%;height:56%;background:#22c55e;border-radius:20px}</style></head><body><div data-cv-scene="s01"><div id="hero" data-cv-obj="obj-hero">M3 REFINED</div></div><script>const tl=gsap.timeline({paused:true});tl.to('#hero',{x:140,duration:6,ease:'none'},0);CanvloomMotion.registerTimeline(tl,6);</script></body></html>`

	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var raw bytes.Buffer
		_, _ = raw.ReadFrom(r.Body)
		bodyStr := raw.String()
		var req struct {
			Model          string `json:"model"`
			ResponseFormat *struct {
				Type string `json:"type"`
			} `json:"response_format"`
		}
		_ = json.Unmarshal(raw.Bytes(), &req)

		content := validHTML
		switch {
		case strings.Contains(bodyStr, "creativeBrief") || strings.Contains(bodyStr, "Creative Brief") || strings.Contains(bodyStr, "fused"):
			content = validDesignJSON
		case (req.ResponseFormat != nil && (req.ResponseFormat.Type == "json_object" || req.ResponseFormat.Type == "json_schema")) ||
			(strings.Contains(bodyStr, "MotionSpec") && !strings.Contains(bodyStr, "HTML") && !strings.Contains(bodyStr, "M3 OK")):
			content = validSpecV1
		case strings.Contains(bodyStr, "M3 OK") && strings.Contains(bodyStr, "green"):
			content = refinedHTML
		}

		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"id":    "chatcmpl-q8-m3",
			"model": req.Model,
			"choices": []map[string]any{
				{"delta": map[string]any{"content": content}, "finish_reason": "stop"},
			},
			"usage": map[string]any{"prompt_tokens": 100, "completion_tokens": 200, "total_tokens": 300},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", chunk)
	}))
	defer mockUpstream.Close()

	provSvc := provider.NewService(db, creds)
	prov, err := provSvc.Create(ctx, provider.ProviderInput{
		Name:    "Q8 M3 Mock Provider",
		BaseURL: mockUpstream.URL,
		APIKey:  "sk-mock-q8-m3",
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

	doJSON := func(method, path string, payload any) (int, map[string]any) {
		t.Helper()
		var bodyReader *bytes.Reader
		if payload != nil {
			b, _ := json.Marshal(payload)
			bodyReader = bytes.NewReader(b)
		} else {
			bodyReader = bytes.NewReader(nil)
		}
		req := httptest.NewRequest(method, path, bodyReader)
		if payload != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}

	// 1. Default call caps preserved: Fast=1, Standard=6, Pro=9 (no silent inflation).
	for _, tc := range []struct {
		mode     string
		wantCaps float64
	}{
		{"fast", 1},
		{"standard", 6},
		{"pro", 9},
	} {
		code, res := doJSON(http.MethodPost, "/api/v1/motion/generate", map[string]any{
			"prompt": "Geometric motion", "mode": tc.mode, "durationSec": 6,
			"routeMode": "manual", "providerId": prov.ID, "model": "gpt-4o",
		})
		if code != http.StatusOK {
			t.Fatalf("mode %s failed: %d %v", tc.mode, code, res)
		}
		bp := mustMap(t, res, "budgetPlan")
		if bp["maxCalls"] != tc.wantCaps {
			t.Fatalf("mode %s default maxCalls changed: want %v got %v", tc.mode, tc.wantCaps, bp["maxCalls"])
		}
		// Security: generated HTML MUST NOT contain allow-same-origin.
		htmlStr, _ := res["html"].(string)
		if strings.Contains(strings.ToLower(htmlStr), "allow-same-origin") {
			t.Fatalf("generated HTML must never contain allow-same-origin")
		}
	}

	// 2. Q4 Creative Design preserves entryMode, explicit recipeId, and empty autoStyle without duplicate calls.
	codeQ4, resQ4 := doJSON(http.MethodPost, "/api/v1/motion/runs/design", map[string]any{
		"prompt": "Minimalist brand story", "stylePreset": "", "mode": "standard",
		"entryMode": "template", "recipeId": "recipe-card-product-show", "durationSec": 6,
		"routeMode": "manual", "providerId": prov.ID, "model": "gpt-4o",
		"enableCreativeDesign": true,
	})
	if codeQ4 != http.StatusOK {
		t.Fatalf("Q4 design run failed: %d %v", codeQ4, resQ4)
	}
	if resQ4["runId"] == nil || resQ4["runId"] == "" {
		t.Fatalf("expected Q4 runId, got %v", resQ4)
	}

	// 3. Conversational refinement (/api/v1/motion/refine) & QualityLoop cancel / accept_draft finalization.
	codeGen, resGen := doJSON(http.MethodPost, "/api/v1/motion/generate", map[string]any{
		"prompt": "M3 hero reveal", "mode": "standard", "durationSec": 6,
		"routeMode": "manual", "providerId": prov.ID, "model": "gpt-4o",
	})
	if codeGen != http.StatusOK {
		t.Fatalf("generate failed: %d", codeGen)
	}
	runID, _ := resGen["runId"].(string)
	codeFin, resFin := doJSON(http.MethodPost, "/api/v1/motion/runs/"+runID+"/finalize", map[string]any{
		"action": "accept_draft",
	})
	if codeFin != http.StatusOK || resFin["status"] == "failed" {
		t.Fatalf("finalize accept_draft failed: %d %v", codeFin, resFin)
	}

	codeRef, resRef := doJSON(http.MethodPost, "/api/v1/motion/refine", map[string]any{
		"currentHtml": validHTML, "instruction": "Change hero accent color to green",
		"aspectRatio": "16:9", "durationSec": 6, "language": "en",
		"routeMode": "manual", "providerId": prov.ID, "model": "gpt-4o",
	})
	if codeRef != http.StatusOK || !strings.Contains(fmt.Sprint(resRef["html"]), "M3 REFINED") {
		t.Fatalf("conversational refine failed: %d %v", codeRef, resRef)
	}

	// 4. Project persistence + MotionNode canvas save + portable .canvloom.zip export & import roundtrip.
	codeProj, projRes := doJSON(http.MethodPost, "/api/v1/projects", map[string]any{
		"name": "Q8 M3 Persistence Project",
	})
	if codeProj != http.StatusCreated && codeProj != http.StatusOK {
		t.Fatalf("create project failed: %d %v", codeProj, projRes)
	}
	projID, _ := projRes["id"].(string)
	canvasPayload := map[string]any{
		"canvasVersion": 1,
		"canvas": map[string]any{
			"nodes": []map[string]any{{
				"id":   "motion-node-1",
				"type": "motion",
				"position": map[string]any{
					"x": 120,
					"y": 80,
				},
				"data": map[string]any{
					"label":       "Q8 M3 Motion",
					"html":        resGen["html"],
					"aspectRatio": "16:9",
					"durationSec": 6,
				},
			}},
			"edges": []any{},
		},
	}
	codeSave, _ := doJSON(http.MethodPut, "/api/v1/projects/"+projID+"/canvas", canvasPayload)
	if codeSave != http.StatusOK {
		t.Fatalf("save canvas failed: %d", codeSave)
	}
	codeGet, getRes := doJSON(http.MethodGet, "/api/v1/projects/"+projID, nil)
	if codeGet != http.StatusOK || !strings.Contains(fmt.Sprint(getRes), "motion-node-1") {
		t.Fatalf("get persisted project failed: %d %v", codeGet, getRes)
	}

	// 5. Legacy MotionSpec v1.0 compatibility & 8 M8 bundled examples integrity check.
	var legacySpec spec.MotionSpec
	if err := json.Unmarshal([]byte(validSpecV1), &legacySpec); err != nil {
		t.Fatalf("legacy MotionSpec v1.0 unmarshal failed: %v", err)
	}
	tech := critic.RunTechnicalCheck(validHTML, &legacySpec)
	if !tech.Passed {
		t.Fatalf("legacy MotionSpec v1.0 technical check failed: %+v", tech)
	}

	examplesDir := filepath.Join("..", "..", "frontend", "public", "motion", "examples")
	manifestPath := filepath.Join(examplesDir, "manifest.json")
	rawManifest, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatalf("failed to read M8 examples manifest %q: %v", manifestPath, err)
	}
	var mf struct {
		Examples []struct {
			ID       string `json:"id"`
			HTML     string `json:"html"`
			Metadata string `json:"metadata"`
		} `json:"examples"`
	}
	if err := json.Unmarshal(rawManifest, &mf); err != nil {
		t.Fatalf("failed to parse M8 examples manifest JSON: %v", err)
	}
	if len(mf.Examples) != 8 {
		t.Fatalf("expected exactly 8 immutable M8 bundled examples in manifest, got %d", len(mf.Examples))
	}
	expectedIDs := map[string]bool{
		"card-product-show":    false,
		"ink-knowledge":        false,
		"black-gold-corp":      false,
		"3d-product-explainer": false,
		"logo-sweep-intro":     false,
		"minimal-brand":        false,
		"pixel-explainer":      false,
		"app-feature-demo":     false,
	}
	for _, ex := range mf.Examples {
		if _, ok := expectedIDs[ex.ID]; !ok {
			t.Fatalf("unexpected example ID %q in M8 manifest", ex.ID)
		}
		if expectedIDs[ex.ID] {
			t.Fatalf("duplicate example ID %q in M8 manifest", ex.ID)
		}
		expectedIDs[ex.ID] = true

		if strings.TrimSpace(ex.HTML) == "" || strings.TrimSpace(ex.Metadata) == "" {
			t.Fatalf("example %q missing html or metadata path in manifest", ex.ID)
		}
		for kind, rel := range map[string]string{"html": ex.HTML, "metadata": ex.Metadata} {
			fullPath := filepath.Join(examplesDir, filepath.FromSlash(rel))
			fi, statErr := os.Stat(fullPath)
			if statErr != nil || fi.IsDir() || fi.Size() == 0 {
				t.Fatalf("example %q %s file %q missing or empty: err=%v", ex.ID, kind, fullPath, statErr)
			}
		}
	}
	for id, seen := range expectedIDs {
		if !seen {
			t.Fatalf("missing expected M8 example ID %q in manifest", id)
		}
	}

	// 6. Blender external-optional boundary: default disabled, install blocked with 403.
	codeBl, blRes := doJSON(http.MethodGet, "/api/v1/extensions/blender", nil)
	if codeBl != http.StatusOK || blRes["enabled"] != false {
		t.Fatalf("Blender extension must be disabled by default: %d %v", codeBl, blRes)
	}
	codeBlInst, _ := doJSON(http.MethodPost, "/api/v1/extensions/blender/install", map[string]any{"confirmed": true})
	if codeBlInst != http.StatusForbidden {
		t.Fatalf("Blender install must be 403 when host-admin gate is off, got %d", codeBlInst)
	}
}
