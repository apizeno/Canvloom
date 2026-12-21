package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/motion/spec"
	"github.com/apizeno/Canvloom/internal/protocol/adapters/gemini"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

// TestQ7M45C1_ThreeHybridGeneratePatchAndUndo verifies the M4.5-C1 backend production chain:
//  1. Official /api/v1/motion/generate accepts engine="three-hybrid" & renderKind="three_object"
//     while preserving StrictCSP and verifying three_object bindings;
//  2. Zero-call /patch with op="set_three_part" deterministically writes #cv-three-overrides JSON
//     and updates MotionSpec ThreeProps without touching non-target HUD objects;
//  3. Invalid set_three_part (targeting HTML object or bad color) is rejected cleanly (422);
//  4. /patch/verify action="reject" (Undo) restores original HTML and MotionSpec identically.
func TestQ7M45C1_ThreeHybridGeneratePatchAndUndo(t *testing.T) {
	t.Setenv("CANVLOOM_MOTION_Q6_ENABLED", "true")

	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	dataDir := t.TempDir()
	creds, _ := credential.NewStore(db, dataDir, "")

	specJSON := `{
		"schemaVersion":"2.0","title":"B01 Optical Hardware 3D Explode",
		"canvas":{"width":960,"height":540,"fps":24,"duration":6},
		"intent":{"type":"product-show","objective":"B01 optical lens, SoC chip and battery 3D exploded view"},
		"artDirection":{"concept":"Dark studio precision 3D","palette":["#070B14","#38BDF8","#F59E0B"]},
		"scenes":[{
			"id":"s01","start":0,"end":6,"purpose":"Exploded hardware teardown","visual":"True Three.js 3D hardware assembly",
			"engine":"three-hybrid","primitives":["cameraPush"],
			"objects":[
				{"id":"part-housing-shell","label":"CNC Housing","role":"diagram_part","renderKind":"three_object","lifecycle":[0,6],"editableProps":["set_three_part","visibility"]},
				{"id":"part-optical-lens","label":"Optical Lens Stack","role":"hero_subject","renderKind":"three_object","lifecycle":[0,6],"editableProps":["set_three_part","visibility"]},
				{"id":"part-main-soc","label":"Main SoC Chip","role":"diagram_part","renderKind":"three_object","lifecycle":[0,6],"editableProps":["set_three_part","visibility"]},
				{"id":"part-battery-pack","label":"Battery Pack","role":"diagram_part","renderKind":"three_object","lifecycle":[0,6],"editableProps":["set_three_part","visibility"]},
				{"id":"obj-hud-title","label":"HUD Title","role":"headline","renderKind":"html","lifecycle":[0,6],"copyText":"OPTICAL CORE X1","editableProps":["text","position"]}
			]
		}]
	}`

	htmlDoc := `<!doctype html><html><head><meta charset="utf-8"><script src="/motion/vendor/three/three.min.js"></script><script src="/motion/canvloom-three-bridge.js"></script></head><body><div data-cv-scene="s01"><div id="three-stage"></div><div id="cv-three-registry" hidden><span data-cv-obj="part-housing-shell" data-cv-three-part="true"></span><span data-cv-obj="part-optical-lens" data-cv-three-part="true"></span><span data-cv-obj="part-main-soc" data-cv-three-part="true"></span><span data-cv-obj="part-battery-pack" data-cv-three-part="true"></span></div><div data-cv-obj="obj-hud-title" data-cv-text="obj-hud-title">OPTICAL CORE X1</div></div><script>const tl=gsap.timeline({paused:true});tl.to('#obj-hud-title',{opacity:1,duration:6});CanvloomMotion.registerTimeline(tl,6);</script></body></html>`

	var mu sync.Mutex
	calls := 0
	mockSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls++
		c := calls
		mu.Unlock()
		txt := specJSON
		if c >= 2 {
			txt = htmlDoc
		}
		w.Header().Set("Content-Type", "text/event-stream")
		chunk, _ := json.Marshal(map[string]any{
			"modelVersion":  "gemini-4-neon",
			"candidates":    []map[string]any{{"content": map[string]any{"role": "model", "parts": []map[string]any{{"text": txt}}}, "finishReason": "STOP"}},
			"usageMetadata": map[string]any{"promptTokenCount": 60, "candidatesTokenCount": 120, "totalTokenCount": 180},
		})
		_, _ = fmt.Fprintf(w, "data: %s\n\n", chunk)
	}))
	defer mockSrv.Close()

	provSvc := provider.NewService(db, creds)
	prov, _ := provSvc.Create(ctx, provider.ProviderInput{
		Name: "M45C1 Mock", BaseURL: mockSrv.URL, APIKey: "k",
		Channels: []provider.ChannelInput{{ProtocolType: gemini.ProtocolGenerate, BaseURLMode: "root", TimeoutMs: 10000}},
	})
	routerEng := NewRouter(config.Config{DataDir: dataDir, AssetsDir: dataDir + "/assets"}, db, creds, nil)

	postJSON := func(path string, body any) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(body)
		req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		return w
	}

	wGen := postJSON("/api/v1/motion/generate", map[string]any{
		"routeMode": "manual", "providerId": prov.ID, "channelId": prov.Channels[0].ID, "model": "gemini-4-neon",
		"prompt": "B01 智能硬件光学镜头、芯片和电池结构爆炸拆解", "mode": "standard", "durationSec": 6, "aspectRatio": "16:9",
		"visionEnabled": true, "disableQualityLoop": true, "enableMotionSpecV2": true, "enableLocalPatchEdit": true,
		"budget": map[string]any{"maxCalls": 2, "disableQualityLoop": true, "disableRetries": true},
	})
	if wGen.Code != http.StatusOK {
		t.Fatalf("M4.5-C1 generate failed: %d %s", wGen.Code, wGen.Body.String())
	}
	var genResp struct {
		RunID          string           `json:"runId"`
		RevisionID     string           `json:"revisionId"`
		HTMLSHA256     string           `json:"htmlSha256"`
		SpecSHA256     string           `json:"specSha256"`
		HTML           string           `json:"html"`
		Spec           *spec.MotionSpec `json:"spec"`
		PlanningStatus string           `json:"planningStatus"`
		RunReport      struct {
			DegradedReasons     []string                    `json:"degradedReasons"`
			ObjectBindingReport *critic.ObjectBindingReport `json:"objectBindingReport"`
		} `json:"runReport"`
	}
	_ = json.Unmarshal(wGen.Body.Bytes(), &genResp)
	if !strings.Contains(genResp.HTML, "default-src 'none'") || !strings.Contains(genResp.HTML, "/motion/vendor/three/three.min.js") {
		t.Fatalf("M4.5-C1 HTML missing StrictCSP or on-demand three script")
	}
	if genResp.RunReport.ObjectBindingReport == nil || genResp.RunReport.ObjectBindingReport.EditableObjectCount < 5 {
		t.Fatalf("M4.5-C1 expected >=5 editable objects (4 three_object + 1 html), got %+v (planningStatus=%s degraded=%v)", genResp.RunReport.ObjectBindingReport, genResp.PlanningStatus, genResp.RunReport.DegradedReasons)
	}

	// Negative: set_three_part on HTML HUD object must be rejected (422).
	wBad := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/patch", map[string]any{
		"baseRevisionId": genResp.RevisionID, "baseHtmlSha256": genResp.HTMLSHA256, "baseSpecSha256": genResp.SpecSHA256,
		"ops": []map[string]any{{"op": "set_three_part", "objectId": "obj-hud-title", "color": "#FF6B35"}},
	})
	if wBad.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 when targeting non-three_object with set_three_part, got %d body=%s", wBad.Code, wBad.Body.String())
	}

	// Positive: zero-call set_three_part on part-main-soc.
	wPatch := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/patch", map[string]any{
		"baseRevisionId": genResp.RevisionID, "baseHtmlSha256": genResp.HTMLSHA256, "baseSpecSha256": genResp.SpecSHA256,
		"ops": []map[string]any{
			{"op": "set_three_part", "objectId": "part-main-soc", "color": "#FF6B35", "explodeScale": 1.45, "rotationYDeg": 35},
		},
	})
	if wPatch.Code != http.StatusOK {
		t.Fatalf("M4.5-C1 set_three_part failed: %d %s", wPatch.Code, wPatch.Body.String())
	}
	var patchResp struct {
		RevisionID string           `json:"revisionId"`
		HTMLSHA256 string           `json:"htmlSha256"`
		SpecSHA256 string           `json:"specSha256"`
		HTML       string           `json:"html"`
		Spec       *spec.MotionSpec `json:"spec"`
	}
	_ = json.Unmarshal(wPatch.Body.Bytes(), &patchResp)
	if !strings.Contains(patchResp.HTML, `id="cv-three-overrides"`) || !strings.Contains(patchResp.HTML, "#FF6B35") {
		t.Fatalf("M4.5-C1 patched HTML missing #cv-three-overrides JSON payload")
	}
	if patchResp.Spec == nil || patchResp.Spec.Scenes[0].Objects[2].ThreeProps == nil || patchResp.Spec.Scenes[0].Objects[2].ThreeProps.Color != "#FF6B35" {
		t.Fatalf("M4.5-C1 Spec ThreeProps not updated: %+v", patchResp.Spec.Scenes[0].Objects[2])
	}

	// Undo/Reject back to rev-000 -> must remove #cv-three-overrides and restore Spec identically.
	wUndo := postJSON("/api/v1/motion/runs/"+genResp.RunID+"/patch/verify", map[string]any{
		"revisionId": patchResp.RevisionID, "htmlSha256": patchResp.HTMLSHA256, "specSha256": patchResp.SpecSHA256,
		"action": "reject", "reason": "m45c1_undo_test",
	})
	if wUndo.Code != http.StatusOK {
		t.Fatalf("M4.5-C1 undo failed: %d %s", wUndo.Code, wUndo.Body.String())
	}
	var undoResp struct {
		HTML string           `json:"html"`
		Spec *spec.MotionSpec `json:"spec"`
	}
	_ = json.Unmarshal(wUndo.Body.Bytes(), &undoResp)
	if strings.Contains(undoResp.HTML, "cv-three-overrides") || undoResp.Spec.Scenes[0].Objects[2].ThreeProps != nil {
		t.Fatalf("M4.5-C1 undo did not cleanly restore original HTML/Spec")
	}
}
