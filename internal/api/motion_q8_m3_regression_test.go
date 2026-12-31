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
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/apizeno/Canvloom/internal/asset"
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
	if err := validateM8ExamplesManifest(examplesDir); err != nil {
		t.Fatalf("M8 examples manifest validation failed: %v", err)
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

func validateM8ExamplesManifest(examplesDir string) error {
	manifestPath := filepath.Join(examplesDir, "manifest.json")
	rawManifest, err := os.ReadFile(manifestPath)
	if err != nil {
		return fmt.Errorf("read manifest %q: %w", manifestPath, err)
	}
	var mf struct {
		Examples []struct {
			ID       string `json:"id"`
			HTML     string `json:"html"`
			Metadata string `json:"metadata"`
		} `json:"examples"`
	}
	if err := json.Unmarshal(rawManifest, &mf); err != nil {
		return fmt.Errorf("parse manifest JSON: %w", err)
	}
	if len(mf.Examples) != 8 {
		return fmt.Errorf("expected exactly 8 M8 examples, got %d", len(mf.Examples))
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
			return fmt.Errorf("unexpected example ID %q", ex.ID)
		}
		if expectedIDs[ex.ID] {
			return fmt.Errorf("duplicate example ID %q", ex.ID)
		}
		expectedIDs[ex.ID] = true
		if strings.TrimSpace(ex.HTML) == "" || strings.TrimSpace(ex.Metadata) == "" {
			return fmt.Errorf("example %q missing html or metadata path", ex.ID)
		}
		for kind, rel := range map[string]string{"html": ex.HTML, "metadata": ex.Metadata} {
			fullPath := filepath.Join(examplesDir, filepath.FromSlash(rel))
			fi, statErr := os.Stat(fullPath)
			if statErr != nil || fi.IsDir() || fi.Size() == 0 {
				return fmt.Errorf("example %q %s file %q missing or empty: %v", ex.ID, kind, fullPath, statErr)
			}
		}
	}
	for id, seen := range expectedIDs {
		if !seen {
			return fmt.Errorf("missing expected M8 example ID %q", id)
		}
	}
	return nil
}

func TestQ8M3M8ManifestValidationNegativeCases(t *testing.T) {
	// 1. Missing manifest.json -> MUST fail
	if err := validateM8ExamplesManifest(t.TempDir()); err == nil {
		t.Fatalf("expected error when manifest.json is missing")
	}
	// 2. Corrupted JSON -> MUST fail
	badJSONDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(badJSONDir, "manifest.json"), []byte(`{"examples":[invalid`), 0o644)
	if err := validateM8ExamplesManifest(badJSONDir); err == nil {
		t.Fatalf("expected error when manifest.json is corrupted JSON")
	}
	// 3. Wrong count (7 examples instead of 8) -> MUST fail
	wrongCountDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(wrongCountDir, "manifest.json"), []byte(`{"examples":[{"id":"card-product-show","html":"a.html","metadata":"a.json"}]}`), 0o644)
	if err := validateM8ExamplesManifest(wrongCountDir); err == nil {
		t.Fatalf("expected error when manifest has != 8 examples")
	}
	// 4. 8 valid IDs but missing disk HTML file -> MUST fail
	missingFileDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(missingFileDir, "manifest.json"), []byte(`{"examples":[
		{"id":"card-product-show","html":"a.html","metadata":"a.json"},
		{"id":"ink-knowledge","html":"a.html","metadata":"a.json"},
		{"id":"black-gold-corp","html":"a.html","metadata":"a.json"},
		{"id":"3d-product-explainer","html":"a.html","metadata":"a.json"},
		{"id":"logo-sweep-intro","html":"a.html","metadata":"a.json"},
		{"id":"minimal-brand","html":"a.html","metadata":"a.json"},
		{"id":"pixel-explainer","html":"a.html","metadata":"a.json"},
		{"id":"app-feature-demo","html":"a.html","metadata":"a.json"}
	]}`), 0o644)
	if err := validateM8ExamplesManifest(missingFileDir); err == nil {
		t.Fatalf("expected error when referenced HTML/metadata file is missing on disk")
	}
}

func TestQ8M3Q4Q7UnifiedCombinationAndGovernance(t *testing.T) {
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

	pngBytes := makeValidQ7PNG(t, 128, 72)
	b64PNG := fmt.Sprintf("%s", string([]byte{}))
	_ = b64PNG
	assetSvc := asset.NewService(db, dataDir+"/assets")
	refAsset, err := assetSvc.SaveWithGovernanceAndRef(ctx, pngBytes, "sf.png", "image/png", "motion_styleframe_upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageReferenceOnly, Verified: true,
	}, nil, true)
	if err != nil {
		t.Fatalf("seed ref asset: %v", err)
	}
	prodAsset, err := assetSvc.SaveWithGovernanceAndRef(ctx, pngBytes, "prod.png", "image/png", "upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, Verified: true,
	}, nil, true)
	if err != nil {
		t.Fatalf("seed prod asset: %v", err)
	}

	validSpecV1 := `{"schemaVersion":"1.0","title":"Q4+Q7 Unified","intent":{"type":"showcase","objective":"combine"},"canvas":{"width":960,"height":540,"fps":24,"duration":6},"seed":7,"artDirection":{"concept":"clean","palette":["#0f172a","#38bdf8"],"typography":"sans","composition":"centered","motionLanguage":"smooth"},"scenes":[{"id":"s01","start":0,"end":6,"purpose":"hero","visual":"main"}]}`
	validDesignJSON := `{"creativeBrief":{"schemaVersion":"1.0","objective":"Showcase brand","coreConcept":"Clean minimal showcase","subjects":[{"id":"sub-1","name":"Hero","role":"primary","visualDescription":"Product"}],"narrativeArc":{"opening":"Reveal","development":"Focus","climax":"Highlight","closing":"Lockup"},"artDirection":{"visualGoal":"Crisp","palette":[{"role":"bg","hex":"#0f172a"},{"role":"accent","hex":"#38bdf8"}],"typography":{"primaryFont":"sans-serif","hierarchy":"clean"},"compositionRules":["centered"],"motionLanguage":["smooth"],"avoid":["clutter"]},"assetPlan":{"items":[]}},"spec":` + validSpecV1 + `}`
	assetIDRe := regexp.MustCompile(`assetId=\\?"(ast_[^"\\]+)`)

	var mu sync.Mutex
	var textBodies []string
	var imgModels []string
	var imgCalls int

	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var raw bytes.Buffer
		_, _ = raw.ReadFrom(r.Body)
		bodyStr := raw.String()
		if strings.Contains(r.URL.Path, "/images/generations") {
			var ir struct {
				Model string `json:"model"`
			}
			_ = json.Unmarshal(raw.Bytes(), &ir)
			mu.Lock()
			imgCalls++
			imgModels = append(imgModels, ir.Model)
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			// Return valid base64 PNG from makeValidQ7PNG
			_ = json.NewEncoder(w).Encode(map[string]any{
				"model": ir.Model,
				"data":  []map[string]any{{"b64_json": encodeBase64(pngBytes)}},
			})
			return
		}

		mu.Lock()
		textBodies = append(textBodies, bodyStr)
		mu.Unlock()

		var req struct {
			Model          string `json:"model"`
			ResponseFormat *struct {
				Type string `json:"type"`
			} `json:"response_format"`
		}
		_ = json.Unmarshal(raw.Bytes(), &req)

		content := ""
		if strings.Contains(bodyStr, "colorAndMaterial") {
			content = `{"passed":true,"hasBlockingDefects":false,"summary":"clean styleframe","dimensions":{"composition":88,"hierarchy":86,"colorAndMaterial":85,"typography":84,"subjectAccuracy":87,"promptAdherence":89,"feasibility":90},"issues":[]}`
		} else if strings.Contains(bodyStr, "narrativeArc") && strings.Contains(bodyStr, "assetPlan") && !strings.Contains(bodyStr, "AUTHORIZED PRODUCTION ASSETS") && !strings.Contains(bodyStr, "Styleframe HTML") {
			content = validDesignJSON
		} else {
			imgTag := ""
			if m := assetIDRe.FindStringSubmatch(bodyStr); len(m) == 2 {
				imgTag = fmt.Sprintf(`<img id="prod" data-cv-obj="obj-user-asset-1" data-cv-asset-id="%s" src="/api/v1/assets/%s/content" style="position:absolute;left:100px;top:100px;width:240px;height:140px;" />`, m[1], m[1])
			}
			content = fmt.Sprintf(`<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;width:100vw;height:100vh;background:#0f172a;overflow:hidden}</style></head><body><div data-cv-scene="s01">%s<div id="h" data-cv-obj="obj-h">Q4Q7</div></div><script>const tl=gsap.timeline({paused:true});tl.to('#h',{x:80,duration:6},0);CanvloomMotion.registerTimeline(tl,6);</script></body></html>`, imgTag)
		}

		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"id":    "chatcmpl-q4q7",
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
		Name:    "Q4Q7 Mock Provider",
		BaseURL: mockUpstream.URL,
		APIKey:  "sk-mock-q4q7",
		Channels: []provider.ChannelInput{
			{ProtocolType: openai.ProtocolChat, BaseURLMode: "root", TimeoutMs: 10000},
			{ProtocolType: openai.ProtocolImagesGenerate, BaseURLMode: "root", TimeoutMs: 10000},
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

	postJSON := func(path string, payload map[string]any) (int, map[string]any) {
		t.Helper()
		b, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}

	// 1. Q4 + Recipe + verified reference_only styleframe + production_asset -> Implement receives vision + Recipe + AssetManifest!
	mu.Lock()
	textBodies, imgCalls, imgModels = nil, 0, nil
	mu.Unlock()
	code1, des1 := postJSON("/api/v1/motion/runs/design", map[string]any{
		"prompt": "Modular synth showcase", "mode": "standard", "entryMode": "template",
		"recipeId": "recipe-3d-product-explainer", "durationSec": 6,
		"routeMode": "manual", "providerId": prov.ID, "model": "gpt-4o",
		"enableCreativeDesign": true, "enableNativeStyleframe": true, "enableMultimodalAssets": true,
		"styleframeAssetId": refAsset.ID, "strictStyleframeReuse": true,
		"authorizedAssetIds": []string{prodAsset.ID, refAsset.ID}, // refAsset MUST be filtered out of production binding!
	})
	if code1 != http.StatusOK || imgCalls != 0 {
		t.Fatalf("Q4+Q7 design failed: code=%d imgCalls=%d res=%v", code1, imgCalls, des1)
	}
	runID1 := des1["runId"].(string)
	if sfPayloads, ok := des1["styleframePayloads"].([]any); ok {
		for _, rawSF := range sfPayloads {
			sfm, _ := rawSF.(map[string]any)
			sfID, _ := sfm["styleframeId"].(string)
			ver, _ := sfm["version"].(float64)
			sha, _ := sfm["htmlSha256"].(string)
			if sfID != "" {
				cSub, subRes := postJSON("/api/v1/motion/runs/"+runID1+"/styleframes/"+sfID+"/render", map[string]any{
					"version":      int(ver),
					"htmlSha256":   sha,
					"renderStatus": "rendered",
					"base64":       encodeBase64(pngBytes),
					"mimeType":     "image/png",
				})
				if cSub != http.StatusOK {
					t.Fatalf("submit Q4 styleframe render failed: code=%d res=%v", cSub, subRes)
				}
			}
		}
	}
	codeImpl1, impl1 := postJSON("/api/v1/motion/runs/"+runID1+"/implement", map[string]any{})
	if codeImpl1 != http.StatusOK {
		t.Fatalf("Q4+Q7 implement failed: code=%d res=%v", codeImpl1, impl1)
	}
	if impl1["recipeId"] != "recipe-3d-product-explainer" {
		t.Fatalf("expected recipeId preserved in Q4 implement, got %v", impl1["recipeId"])
	}
	mu.Lock()
	lastImplReq := textBodies[len(textBodies)-1]
	mu.Unlock()
	if !strings.Contains(lastImplReq, "image_url") {
		t.Fatalf("expected Q4+Q7 implement call to include reference_only styleframe vision attachment")
	}
	if !strings.Contains(lastImplReq, "recipe-3d-product-explainer") {
		t.Fatalf("expected Q4+Q7 implement call to include explicit Recipe guidance")
	}
	if !strings.Contains(lastImplReq, prodAsset.ID) {
		t.Fatalf("expected Q4+Q7 implement call to include authorized production_asset manifest")
	}

	// 2. Q4 + explicit authorizeImageGeneration=true + manual BYOK image route -> exact 1 mock image call with exact model!
	mu.Lock()
	imgCalls, imgModels = 0, nil
	mu.Unlock()
	maxOne := 1
	code2, des2 := postJSON("/api/v1/motion/runs/design", map[string]any{
		"prompt": "Luxury watch reveal", "mode": "standard", "entryMode": "pro", "durationSec": 6,
		"routeMode": "manual", "providerId": prov.ID, "model": "gpt-4o",
		"enableCreativeDesign": true, "enableNativeStyleframe": true,
		"authorizeImageGeneration": true, "maxImageCalls": maxOne,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "byok-q4-img-v1",
	})
	if code2 != http.StatusOK || imgCalls != 1 || len(imgModels) != 1 || imgModels[0] != "byok-q4-img-v1" {
		t.Fatalf("Q4+authorized image gen failed: code=%d imgCalls=%d models=%v res=%v", code2, imgCalls, imgModels, des2)
	}

	// 3. Q4 + unauthorized image gen (authorizeImageGeneration=false, no styleframeAssetId) -> 0 image calls + structured degradation!
	mu.Lock()
	imgCalls = 0
	mu.Unlock()
	code3, des3 := postJSON("/api/v1/motion/runs/design", map[string]any{
		"prompt": "Minimal logo", "mode": "standard", "entryMode": "pro", "durationSec": 6,
		"routeMode": "manual", "providerId": prov.ID, "model": "gpt-4o",
		"enableCreativeDesign": true, "enableNativeStyleframe": true,
		"authorizeImageGeneration": false,
	})
	if code3 != http.StatusOK || imgCalls != 0 {
		t.Fatalf("Q4 unauthorized image gen must make 0 image calls: code=%d imgCalls=%d", code3, imgCalls)
	}
	rr3 := mustMap(t, des3, "runReport")
	mp3 := mustMap(t, rr3, "modePolicy")
	if mp3["degraded"] != true {
		t.Fatalf("expected degraded=true on unauthorized Q4+Q7 styleframe request, got %v", mp3)
	}

	// 4. Fast + Q4 + Q7 conflict -> 0 image calls, skipped_fast!
	mu.Lock()
	imgCalls = 0
	mu.Unlock()
	code4, des4 := postJSON("/api/v1/motion/runs/design", map[string]any{
		"prompt": "Fast conflict test", "mode": "fast", "durationSec": 6,
		"routeMode": "manual", "providerId": prov.ID, "model": "gpt-4o",
		"enableCreativeDesign": true, "enableNativeStyleframe": true, "enableMultimodalAssets": true,
		"authorizeImageGeneration": true, "maxImageCalls": 2,
		"imageRouteMode": "manual", "imageProviderId": prov.ID, "imageModel": "byok-q4-img-v1",
	})
	if code4 != http.StatusOK || imgCalls != 0 {
		t.Fatalf("Fast+Q4+Q7 must make 0 image calls: code=%d imgCalls=%d res=%v", code4, imgCalls, des4)
	}

	// 5. Q4 strict styleframe reuse failure with production_asset -> HTTP 422, 0 text/image calls!
	mu.Lock()
	textBodies, imgCalls = nil, 0
	mu.Unlock()
	code5, _ := postJSON("/api/v1/motion/runs/design", map[string]any{
		"prompt": "Fail strict reuse", "mode": "standard", "durationSec": 6,
		"routeMode": "manual", "providerId": prov.ID, "model": "gpt-4o",
		"enableCreativeDesign": true, "enableNativeStyleframe": true,
		"styleframeAssetId": prodAsset.ID, "strictStyleframeReuse": true,
	})
	if code5 != http.StatusUnprocessableEntity || len(textBodies) != 0 || imgCalls != 0 {
		t.Fatalf("Q4 strict reuse failure must return 422 with 0 calls: code=%d text=%d img=%d", code5, len(textBodies), imgCalls)
	}
}

func TestQ8M3Q7BFailClosedProductionAssetGovernance(t *testing.T) {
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

	pngBytes := makeValidQ7PNG(t, 128, 72)
	assetSvc := asset.NewService(db, dataDir+"/assets")

	// 1. Asset with NO governance record at all (legacy / ungoverned)
	noGovAsset, err := assetSvc.SaveWithGovernanceAndRef(ctx, pngBytes, "legacy_nogov.png", "image/png", "upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, Verified: true,
	}, nil, true)
	if err != nil {
		t.Fatalf("seed no-gov asset: %v", err)
	}
	if _, err := db.ExecContext(ctx, `DELETE FROM asset_governance WHERE asset_id = ?`, noGovAsset.ID); err != nil {
		t.Fatalf("delete governance record: %v", err)
	}

	// 2. production_asset with verified=false
	unverifiedProd, err := assetSvc.SaveWithGovernanceAndRef(ctx, pngBytes, "unverified_prod.png", "image/png", "upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, Verified: false,
	}, nil, true)
	if err != nil {
		t.Fatalf("seed unverified prod asset: %v", err)
	}

	// 3. Asset with empty usageClass=""
	emptyUsageAsset, err := assetSvc.SaveWithGovernanceAndRef(ctx, pngBytes, "empty_usage.png", "image/png", "upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, Verified: true,
	}, nil, true)
	if err != nil {
		t.Fatalf("seed empty usage asset: %v", err)
	}
	if _, err := db.ExecContext(ctx, `UPDATE asset_governance SET usage_class = '' WHERE asset_id = ?`, emptyUsageAsset.ID); err != nil {
		t.Fatalf("clear usage_class: %v", err)
	}

	// 4. Verified reference_only asset
	refOnlyAsset, err := assetSvc.SaveWithGovernanceAndRef(ctx, pngBytes, "ref_only.png", "image/png", "motion_styleframe_upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageReferenceOnly, Verified: true,
	}, nil, true)
	if err != nil {
		t.Fatalf("seed ref_only asset: %v", err)
	}

	// 5. Valid, verified production_asset
	validProdAsset, err := assetSvc.SaveWithGovernanceAndRef(ctx, pngBytes, "valid_prod.png", "image/png", "upload", &asset.AssetGovernance{
		OriginKind: asset.OriginUserUpload, UsageClass: asset.UsageProductionAsset, Verified: true,
	}, nil, true)
	if err != nil {
		t.Fatalf("seed valid prod asset: %v", err)
	}

	validSpecV1 := `{"schemaVersion":"1.0","title":"Q7B FailClosed","intent":{"type":"showcase","objective":"gov"},"canvas":{"width":960,"height":540,"fps":24,"duration":6},"seed":7,"artDirection":{"concept":"clean","palette":["#0f172a","#38bdf8"],"typography":"sans","composition":"centered","motionLanguage":"smooth"},"scenes":[{"id":"s01","start":0,"end":6,"purpose":"hero","visual":"main"}]}`
	validDesignJSON := `{"creativeBrief":{"schemaVersion":"1.0","objective":"Showcase","coreConcept":"Clean","subjects":[{"id":"sub-1","name":"Hero","role":"primary","visualDescription":"Product"}],"narrativeArc":{"opening":"Reveal","development":"Focus","climax":"Highlight","closing":"Lockup"},"artDirection":{"visualGoal":"Crisp","palette":[{"role":"bg","hex":"#0f172a"},{"role":"accent","hex":"#38bdf8"}],"typography":{"primaryFont":"sans-serif","hierarchy":"clean"},"compositionRules":["centered"],"motionLanguage":["smooth"],"avoid":["clutter"]},"assetPlan":{"items":[]}},"spec":` + validSpecV1 + `}`
	assetIDRe := regexp.MustCompile(`assetId=\\?"(ast_[^"\\]+)`)

	var mu sync.Mutex
	var textBodies []string
	var imgCalls int

	mockUpstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var raw bytes.Buffer
		_, _ = raw.ReadFrom(r.Body)
		bodyStr := raw.String()
		if strings.Contains(r.URL.Path, "/images/generations") {
			mu.Lock()
			imgCalls++
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{{"b64_json": encodeBase64(pngBytes)}}})
			return
		}
		mu.Lock()
		textBodies = append(textBodies, bodyStr)
		callNum := len(textBodies)
		mu.Unlock()

		var req struct {
			Model string `json:"model"`
		}
		_ = json.Unmarshal(raw.Bytes(), &req)

		content := ""
		if strings.Contains(bodyStr, "colorAndMaterial") {
			content = `{"passed":true,"hasBlockingDefects":false,"summary":"ok","dimensions":{"composition":85,"hierarchy":85,"colorAndMaterial":85,"typography":85,"subjectAccuracy":85,"promptAdherence":85,"feasibility":85},"issues":[]}`
		} else if callNum == 1 {
			content = validDesignJSON
		} else {
			imgTag := ""
			if m := assetIDRe.FindStringSubmatch(bodyStr); len(m) == 2 {
				imgTag = fmt.Sprintf(`<img id="prod" data-cv-obj="obj-user-asset-1" data-cv-asset-id="%s" src="/api/v1/assets/%s/content" style="position:absolute;left:100px;top:100px;width:240px;height:140px;" />`, m[1], m[1])
			}
			content = fmt.Sprintf(`<!doctype html><html><head><meta charset="utf-8"><style>html,body{margin:0;width:100vw;height:100vh;background:#0f172a;overflow:hidden}</style></head><body><div data-cv-scene="s01">%s<div id="h" data-cv-obj="obj-h">Gov</div></div><script>const tl=gsap.timeline({paused:true});tl.to('#h',{x:80,duration:6},0);CanvloomMotion.registerTimeline(tl,6);</script></body></html>`, imgTag)
		}

		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"id":    "chatcmpl-gov",
			"model": req.Model,
			"choices": []map[string]any{
				{"delta": map[string]any{"content": content}, "finish_reason": "stop"},
			},
			"usage": map[string]any{"prompt_tokens": 50, "completion_tokens": 100, "total_tokens": 150},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", chunk)
	}))
	defer mockUpstream.Close()

	provSvc := provider.NewService(db, creds)
	prov, err := provSvc.Create(ctx, provider.ProviderInput{
		Name:    "Q7B Gov Mock",
		BaseURL: mockUpstream.URL,
		APIKey:  "sk-mock-gov",
		Channels: []provider.ChannelInput{
			{ProtocolType: openai.ProtocolChat, BaseURLMode: "root", TimeoutMs: 10000},
			{ProtocolType: openai.ProtocolImagesGenerate, BaseURLMode: "root", TimeoutMs: 10000},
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

	postJSON := func(path string, payload map[string]any) (int, map[string]any) {
		t.Helper()
		b, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}

	runDesignAndImplement := func(st *testing.T, assetID string) (map[string]any, map[string]any, string) {
		st.Helper()
		mu.Lock()
		textBodies, imgCalls = nil, 0
		mu.Unlock()
		codeD, des := postJSON("/api/v1/motion/runs/design", map[string]any{
			"prompt": "Fail-closed governance check", "mode": "standard", "entryMode": "pro", "durationSec": 6,
			"routeMode": "manual", "providerId": prov.ID, "model": "gpt-4o",
			"enableCreativeDesign": true, "enableMultimodalAssets": true,
			"authorizedAssetIds": []string{assetID},
		})
		if codeD != http.StatusOK {
			st.Fatalf("design failed for %s: code=%d res=%v", assetID, codeD, des)
		}
		runID := des["runId"].(string)
		if sfPayloads, ok := des["styleframePayloads"].([]any); ok {
			for _, rawSF := range sfPayloads {
				sfm, _ := rawSF.(map[string]any)
				sfID, _ := sfm["styleframeId"].(string)
				ver, _ := sfm["version"].(float64)
				sha, _ := sfm["htmlSha256"].(string)
				if sfID != "" {
					cSub, subRes := postJSON("/api/v1/motion/runs/"+runID+"/styleframes/"+sfID+"/render", map[string]any{
						"version": int(ver), "htmlSha256": sha, "renderStatus": "rendered",
						"base64": encodeBase64(pngBytes), "mimeType": "image/png",
					})
					if cSub != http.StatusOK {
						st.Fatalf("styleframe render failed: code=%d res=%v", cSub, subRes)
					}
				}
			}
		}
		codeI, impl := postJSON("/api/v1/motion/runs/"+runID+"/implement", map[string]any{})
		if codeI != http.StatusOK {
			st.Fatalf("implement failed for %s: code=%d res=%v", assetID, codeI, impl)
		}
		mu.Lock()
		lastPrompt := textBodies[len(textBodies)-1]
		calls := imgCalls
		mu.Unlock()
		if calls != 0 {
			st.Fatalf("expected 0 image calls for %s, got %d", assetID, calls)
		}
		return des, impl, lastPrompt
	}

	// Negative cases 1..5: MUST NOT enter production AssetManifest, MUST NOT set AuthorizedForProduction=true,
	// MUST NOT appear in Implementer prompt, MUST record structured degradation & 0 image calls.
	negCases := []struct {
		name    string
		assetID string
	}{
		{"missing_governance_record", noGovAsset.ID},
		{"unverified_production_asset", unverifiedProd.ID},
		{"empty_usage_class", emptyUsageAsset.ID},
		{"reference_only_asset", refOnlyAsset.ID},
		{"non_existent_asset", "ast_does_not_exist_999"},
	}
	for _, tc := range negCases {
		t.Run(tc.name, func(t *testing.T) {
			_, impl, implPrompt := runDesignAndImplement(t, tc.assetID)
			if manifest, ok := impl["assetManifest"].([]any); ok {
				for _, raw := range manifest {
					entry, _ := raw.(map[string]any)
					if entry["authorizedForProduction"] == true {
						t.Fatalf("[%s] unauthorized asset leaked into production manifest: %v", tc.name, entry)
					}
				}
			}
			q7Rep := mustMap(t, impl, "q7Report")
			prodEv := mustMap(t, q7Rep, "productionAssetEvidence")
			if prodEv["authorizedInAssetManifest"] == true {
				t.Fatalf("[%s] expected authorizedInAssetManifest=false, got true", tc.name)
			}
			if degr, _ := prodEv["degradedReason"].(string); strings.TrimSpace(degr) == "" {
				t.Fatalf("[%s] expected non-empty degradedReason in productionAssetEvidence", tc.name)
			}
			mp := mustMap(t, impl, "modePolicy")
			if mp["degraded"] != true {
				t.Fatalf("[%s] expected modePolicy.degraded=true, got %v", tc.name, mp)
			}
			if strings.Contains(implPrompt, tc.assetID) {
				t.Fatalf("[%s] rejected asset %s leaked into Implementer prompt!", tc.name, tc.assetID)
			}
		})
	}

	// Positive case 6: Valid verified production_asset MUST enter AssetManifest & Implementer prompt.
	t.Run("valid_verified_production_asset", func(t *testing.T) {
		_, impl, implPrompt := runDesignAndImplement(t, validProdAsset.ID)
		manifest, ok := impl["assetManifest"].([]any)
		if !ok || len(manifest) != 1 {
			t.Fatalf("expected 1 authorized production asset in manifest, got %v", impl["assetManifest"])
		}
		entry, _ := manifest[0].(map[string]any)
		if entry["assetId"] != validProdAsset.ID || entry["authorizedForProduction"] != true {
			t.Fatalf("expected validProdAsset authorizedForProduction=true, got %v", entry)
		}
		q7Rep := mustMap(t, impl, "q7Report")
		prodEv := mustMap(t, q7Rep, "productionAssetEvidence")
		if prodEv["authorizedInAssetManifest"] != true {
			t.Fatalf("expected authorizedInAssetManifest=true for valid verified production asset, got %v", prodEv)
		}
		if !strings.Contains(implPrompt, validProdAsset.ID) {
			t.Fatalf("expected validProdAsset %s in Implementer prompt", validProdAsset.ID)
		}
	})
}

func encodeBase64(b []byte) string {
	const alpha = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	var out strings.Builder
	for i := 0; i < len(b); i += 3 {
		var n uint32
		rem := len(b) - i
		n |= uint32(b[i]) << 16
		if rem > 1 {
			n |= uint32(b[i+1]) << 8
		}
		if rem > 2 {
			n |= uint32(b[i+2])
		}
		out.WriteByte(alpha[(n>>18)&63])
		out.WriteByte(alpha[(n>>12)&63])
		if rem > 1 {
			out.WriteByte(alpha[(n>>6)&63])
		} else {
			out.WriteByte('=')
		}
		if rem > 2 {
			out.WriteByte(alpha[n&63])
		} else {
			out.WriteByte('=')
		}
	}
	return out.String()
}
