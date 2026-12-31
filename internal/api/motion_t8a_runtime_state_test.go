package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/motion/templates"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

// TestT8A02TemplateRuntimeVerificationStateTruthfulness verifies the full T8-A02 runtime state contract:
//   - Instantiate sets templateSpecPassed=true, instanceGenerated=true, technicalCheckPassed=true,
//     renderStatus="not_rendered", runtimeVerified=false, verificationState="pending_runtime_verification",
//     and keeps artisticQualityStatus/commercialUsabilityStatus="not_evaluated".
//   - Real probe pass transitions rev-000 to renderStatus="succeeded", runtimeVerified=true,
//     verificationState="runtime_verified", while keeping visualQualityVerified=false.
//   - Probe failure on initial instance marks renderStatus="render_failed", runtimeVerified=false,
//     verificationState="runtime_verification_failed", while still permitting explicit accept_unverified.
//   - Modifying an already runtime_verified instance via Local Patch invalidates prior evidence:
//     new rev-001 resets to pending_runtime_verification / runtimeVerified=false, and stale rev-000
//     revisionId or hashes are rejected with HTTP 409 Conflict.
func TestT8A02TemplateRuntimeVerificationStateTruthfulness(t *testing.T) {
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()
	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate sqlite: %v", err)
	}

	dataDir := t.TempDir()
	assetsDir := dataDir + "/assets"
	creds, err := credential.NewStore(db, dataDir, "")
	if err != nil {
		t.Fatalf("cred store: %v", err)
	}
	routerEng := NewRouter(config.Config{Env: "test", DataDir: dataDir, AssetsDir: assetsDir}, db, creds, nil)

	doJSON := func(method, path string, payload any) (int, map[string]any) {
		b, _ := json.Marshal(payload)
		req := httptest.NewRequest(method, path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		routerEng.ServeHTTP(w, req)
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}

	makeProbe := func(reqID string, tSec float64, objID, text string) critic.RuntimeProbeSnapshot {
		return critic.RuntimeProbeSnapshot{
			RequestID:      reqID,
			RunSessionID:   "sess-t8a02",
			TimeSec:        tSec,
			ViewportWidth:  960,
			ViewportHeight: 540,
			Objects: []critic.RuntimeProbeObject{
				{
					ObjectID:         objID,
					SceneID:          "s01_code_rain_intro",
					Role:             "headline",
					Visible:          true,
					ExistsAtRuntime:  true,
					EffectiveOpacity: 1.0,
					Text:             text,
					BBox:             critic.ProbeBBox{X: 0.1, Y: 0.2, Width: 0.5, Height: 0.15},
				},
			},
		}
	}

	// 1. Instantiate: must NOT falsely claim runtime_verified before real browser probe evidence arrives
	iCode, iRes := doJSON(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
		"templateId":  templates.TemplateIDNewYearCodeRainFireworks,
		"aspectRatio": "16:9",
	})
	if iCode != http.StatusOK {
		t.Fatalf("instantiate failed: %d %+v", iCode, iRes)
	}
	if iRes["templateSpecPassed"] != true || iRes["instanceGenerated"] != true || iRes["technicalCheckPassed"] != true {
		t.Fatalf("expected spec/instance/technical passed, got %+v", iRes)
	}
	if iRes["renderStatus"] != "not_rendered" || iRes["runtimeVerified"] != false || iRes["verificationState"] != "pending_runtime_verification" {
		t.Fatalf("instantiate must NOT claim runtime_verified before probe; got renderStatus=%v runtimeVerified=%v state=%v",
			iRes["renderStatus"], iRes["runtimeVerified"], iRes["verificationState"])
	}
	if iRes["artisticQualityStatus"] != "not_evaluated" || iRes["commercialUsabilityStatus"] != "not_evaluated" {
		t.Fatalf("artistic/commercial status must remain not_evaluated, got %v / %v",
			iRes["artisticQualityStatus"], iRes["commercialUsabilityStatus"])
	}
	runID, _ := iRes["runId"].(string)
	rev0ID, _ := iRes["revisionId"].(string)
	rev0HTMLSHA, _ := iRes["htmlSha256"].(string)
	rev0SpecSHA, _ := iRes["specSha256"].(string)

	// Check RunReport revision summary also reflects truthful pending state
	runRep, _ := iRes["runReport"].(map[string]any)
	ql, _ := runRep["qualityLoop"].(map[string]any)
	revs, _ := ql["revisions"].([]any)
	if len(revs) != 1 {
		t.Fatalf("expected 1 revision in runReport, got %d", len(revs))
	}
	r0Map, _ := revs[0].(map[string]any)
	if r0Map["renderStatus"] != "not_rendered" || r0Map["runtimeVerified"] == true || r0Map["verificationState"] != "pending_runtime_verification" {
		t.Fatalf("runReport revision summary leaked false runtimeVerified: %+v", r0Map)
	}

	// Pick first unique_bound DOM-editable object ID from objectBindingReport.items
	var targetObjID string
	if br, ok := iRes["objectBindingReport"].(map[string]any); ok {
		if items, ok := br["items"].([]any); ok {
			for _, item := range items {
				if m, ok := item.(map[string]any); ok {
					if m["status"] == "unique_bound" && m["capabilityTier"] == "html_dom" {
						if id, _ := m["objectId"].(string); id != "" {
							targetObjID = id
							break
						}
					}
				}
			}
		}
	}
	if targetObjID == "" {
		t.Fatalf("expected at least one unique_bound html_dom object in template objectBindingReport, got %+v", iRes["objectBindingReport"])
	}

	// 2. Real browser probe passes -> rev-000 transitions to runtime_verified (visualQualityVerified remains false)
	vCode, vRes := doJSON(http.MethodPost, "/api/v1/motion/runs/"+runID+"/patch/verify", map[string]any{
		"revisionId":      rev0ID,
		"htmlSha256":      rev0HTMLSHA,
		"specSha256":      rev0SpecSHA,
		"action":          "verify",
		"expectedSession": "sess-t8a02",
		"afterProbes":     []critic.RuntimeProbeSnapshot{makeProbe("p-01", 1.0, targetObjID, "2027")},
	})
	if vCode != http.StatusOK || vRes["runtimeVerified"] != true || vRes["verificationState"] != "runtime_verified" {
		t.Fatalf("expected rev-000 runtime_verified on valid probe, got %d %+v", vCode, vRes)
	}
	if vRes["visualQualityVerified"] != false {
		t.Fatalf("runtime probe must NEVER auto-mark visualQualityVerified=true, got %+v", vRes["visualQualityVerified"])
	}

	// Duplicate/stale verify against already-verified rev-000 MUST fail with 409 Conflict
	dupCode, _ := doJSON(http.MethodPost, "/api/v1/motion/runs/"+runID+"/patch/verify", map[string]any{
		"revisionId":      rev0ID,
		"htmlSha256":      rev0HTMLSHA,
		"specSha256":      rev0SpecSHA,
		"action":          "verify",
		"expectedSession": "sess-t8a02",
		"afterProbes":     []critic.RuntimeProbeSnapshot{makeProbe("p-dup", 1.0, targetObjID, "2027")},
	})
	if dupCode != http.StatusConflict {
		t.Fatalf("duplicate verify on already-verified rev-000 must return 409, got %d", dupCode)
	}

	// 3. Local Patch creates rev-001 -> invalidates rev-000 runtime evidence; stale rev-000 hashes MUST return 409
	pCode, pRes := doJSON(http.MethodPost, "/api/v1/motion/runs/"+runID+"/patch", map[string]any{
		"baseRevisionId": rev0ID,
		"baseHtmlSha256": rev0HTMLSHA,
		"baseSpecSha256": rev0SpecSHA,
		"source":         "user_edit",
		"ops": []map[string]any{
			{"op": "set_text", "objectId": targetObjID, "text": "2028 年度数字记忆"},
		},
	})
	if pCode != http.StatusOK || pRes["applied"] != true {
		t.Fatalf("local patch failed: %d %+v", pCode, pRes)
	}
	if pRes["runtimeVerified"] != false || pRes["verificationState"] != "pending_runtime_verification" {
		t.Fatalf("patched rev-001 must reset runtimeVerified=false & pending_runtime_verification, got %+v", pRes)
	}
	rev1ID, _ := pRes["revisionId"].(string)
	rev1HTMLSHA, _ := pRes["htmlSha256"].(string)
	rev1SpecSHA, _ := pRes["specSha256"].(string)

	// Stale rev-000 hashes submitted against rev-001 MUST be rejected with 409
	staleCode, _ := doJSON(http.MethodPost, "/api/v1/motion/runs/"+runID+"/patch/verify", map[string]any{
		"revisionId":      rev1ID,
		"htmlSha256":      rev0HTMLSHA, // stale hash from rev-000!
		"specSha256":      rev0SpecSHA,
		"action":          "verify",
		"expectedSession": "sess-t8a02",
		"afterProbes":     []critic.RuntimeProbeSnapshot{makeProbe("p-stale", 1.0, targetObjID, "2027")},
	})
	if staleCode != http.StatusConflict {
		t.Fatalf("stale rev-000 hash evidence must be rejected with 409, got %d", staleCode)
	}

	// Valid probe with rev-001 hashes succeeds
	v1Code, v1Res := doJSON(http.MethodPost, "/api/v1/motion/runs/"+runID+"/patch/verify", map[string]any{
		"revisionId":      rev1ID,
		"htmlSha256":      rev1HTMLSHA,
		"specSha256":      rev1SpecSHA,
		"action":          "verify",
		"expectedSession": "sess-t8a02",
		"beforeProbes":    []critic.RuntimeProbeSnapshot{makeProbe("p-b1", 1.0, targetObjID, "2027")},
		"afterProbes":     []critic.RuntimeProbeSnapshot{makeProbe("p-a1", 1.0, targetObjID, "2027")},
	})
	if v1Code != http.StatusOK || v1Res["runtimeVerified"] != true || v1Res["verificationState"] != "runtime_verified" {
		t.Fatalf("valid probe for rev-001 expected runtime_verified, got %d %+v", v1Code, v1Res)
	}

	// 4. Separate instance: probe failure (JS error + blank frame) -> runtime_verification_failed, then user accept_unverified works
	i2Code, i2Res := doJSON(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
		"templateId":  templates.TemplateIDNewYearCodeRainFireworks,
		"aspectRatio": "16:9",
	})
	if i2Code != http.StatusOK {
		t.Fatalf("second instantiate failed: %d", i2Code)
	}
	run2ID, _ := i2Res["runId"].(string)
	r2HTMLSHA, _ := i2Res["htmlSha256"].(string)
	r2SpecSHA, _ := i2Res["specSha256"].(string)

	failCode, failRes := doJSON(http.MethodPost, "/api/v1/motion/runs/"+run2ID+"/patch/verify", map[string]any{
		"revisionId":      "rev-000",
		"htmlSha256":      r2HTMLSHA,
		"specSha256":      r2SpecSHA,
		"action":          "verify",
		"jsErrors":        []string{"TypeError: synthetic runtime probe error"},
		"blankFrameCount": 1,
		"expectedSession": "sess-t8a02",
		"afterProbes":     []critic.RuntimeProbeSnapshot{makeProbe("p-fail", 1.0, "obj-ny-year", "2027")},
	})
	if failCode != http.StatusOK || failRes["runtimeVerified"] != false || failRes["verificationState"] != "runtime_verification_failed" || failRes["rolledBack"] != false {
		t.Fatalf("expected runtime_verification_failed with rolledBack=false on initial instance failure, got %d %+v", failCode, failRes)
	}

	// User explicitly accepts unverified draft -> user_accepted_unverified, runtimeVerified remains false
	accCode, accRes := doJSON(http.MethodPost, "/api/v1/motion/runs/"+run2ID+"/patch/verify", map[string]any{
		"revisionId": "rev-000",
		"htmlSha256": r2HTMLSHA,
		"specSha256": r2SpecSHA,
		"action":     "accept_unverified",
	})
	if accCode != http.StatusOK || accRes["runtimeVerified"] != false || accRes["verificationState"] != "user_accepted_unverified" {
		t.Fatalf("expected user_accepted_unverified draft acceptance, got %d %+v", accCode, accRes)
	}
}
