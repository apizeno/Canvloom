package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/motion/critic"
	"github.com/apizeno/Canvloom/internal/motion/templates"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

// TestT8A02TemplateRuntimeVerificationStateTruthfulness verifies the full P1-01 / T8-A02 runtime
// verification backend contract across positive and negative cases:
//   - Instantiate starts in pending_runtime_verification / renderStatus=not_rendered / runtimeVerified=false.
//   - Empty probes, empty objects[], decorative-only placeholders, missing required MotionSpec objects,
//     missing/mismatched runSessionId, unmeaningful t=0 single probe, and JS/blank errors MUST FAIL.
//   - Lifecycle-aware valid probes (non-entered objects visible=false, active scene objects visible=true)
//     promote to runtime_verified while keeping visualQualityVerified=false.
//   - Local Patch invalidates prior evidence; stale rev-000 hashes or duplicate verify return HTTP 409.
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

	instantiateFresh := func() (runID, revID, htmlSHA, specSHA string, resp map[string]any) {
		t.Helper()
		code, res := doJSON(http.MethodPost, "/api/v1/motion/templates/instantiate", map[string]any{
			"templateId":  templates.TemplateIDNewYearCodeRainFireworks,
			"aspectRatio": "16:9",
		})
		if code != http.StatusOK {
			t.Fatalf("instantiate failed: %d %+v", code, res)
		}
		return res["runId"].(string), res["revisionId"].(string), res["htmlSha256"].(string), res["specSha256"].(string), res
	}

	// Helper: build lifecycle-aware probe objects from the template's real MotionSpec
	buildLifecycleProbeObjects := func(resp map[string]any, tSec float64) []critic.RuntimeProbeObject {
		specMap, _ := resp["spec"].(map[string]any)
		scenes, _ := specMap["scenes"].([]any)
		var objs []critic.RuntimeProbeObject
		seen := map[string]bool{}
		for _, scAny := range scenes {
			sc, _ := scAny.(map[string]any)
			scID, _ := sc["id"].(string)
			start, _ := sc["start"].(float64)
			end, _ := sc["end"].(float64)
			isActive := tSec >= start && tSec <= end
			scObjs, _ := sc["objects"].([]any)
			for _, oAny := range scObjs {
				om, _ := oAny.(map[string]any)
				oid, _ := om["id"].(string)
				if oid == "" || seen[oid] {
					continue
				}
				seen[oid] = true
				role, _ := om["role"].(string)
				isDecor := strings.EqualFold(role, "background") || strings.EqualFold(role, "decoration")
				opacity := 0.0
				if isActive {
					opacity = 1.0
				}
				objs = append(objs, critic.RuntimeProbeObject{
					ObjectID:          oid,
					SceneID:           scID,
					Role:              role,
					ExistsAtRuntime:   true,
					Visible:           isActive,
					EffectiveOpacity:  opacity,
					IsDecorativeLayer: isDecor,
					Text:              "2027",
					BBox:              critic.ProbeBBox{X: 0.1, Y: 0.2, Width: 0.4, Height: 0.12},
				})
			}
		}
		return objs
	}

	// --- NEGATIVE GATE TESTS (must ALL fail and NEVER set runtimeVerified=true) ---
	negCases := []struct {
		name    string
		build   func(resp map[string]any, revID, htmlSHA, specSHA string) map[string]any
		wantSub string
	}{
		{
			name: "empty_after_probes",
			build: func(_ map[string]any, revID, htmlSHA, specSHA string) map[string]any {
				return map[string]any{
					"revisionId": revID, "htmlSha256": htmlSHA, "specSha256": specSHA,
					"action": "verify", "runSessionId": "sess-neg-1", "afterProbes": []any{},
				}
			},
			wantSub: "missing afterProbe",
		},
		{
			name: "empty_objects_array",
			build: func(_ map[string]any, revID, htmlSHA, specSHA string) map[string]any {
				return map[string]any{
					"revisionId": revID, "htmlSha256": htmlSHA, "specSha256": specSHA,
					"action": "verify", "runSessionId": "sess-neg-2",
					"afterProbes": []critic.RuntimeProbeSnapshot{{
						RequestID: "req-empty-obj", RunSessionID: "sess-neg-2", TimeSec: 1.0,
						ViewportWidth: 960, ViewportHeight: 540, Objects: []critic.RuntimeProbeObject{},
					}},
				}
			},
			wantSub: "empty objects array",
		},
		{
			name: "decorative_placeholder_only",
			build: func(_ map[string]any, revID, htmlSHA, specSHA string) map[string]any {
				return map[string]any{
					"revisionId": revID, "htmlSha256": htmlSHA, "specSha256": specSHA,
					"action": "verify", "runSessionId": "sess-neg-3",
					"afterProbes": []critic.RuntimeProbeSnapshot{{
						RequestID: "req-decor", RunSessionID: "sess-neg-3", TimeSec: 1.0,
						ViewportWidth: 960, ViewportHeight: 540,
						Objects: []critic.RuntimeProbeObject{{
							ObjectID: "background", Role: "background", ExistsAtRuntime: true,
							Visible: true, EffectiveOpacity: 1.0, IsDecorativeLayer: true,
							BBox: critic.ProbeBBox{X: 0, Y: 0, Width: 1, Height: 1},
						}},
					}},
				}
			},
			wantSub: "zero required non-decorative",
		},
		{
			name: "forged_undeclared_objects_only",
			build: func(_ map[string]any, revID, htmlSHA, specSHA string) map[string]any {
				return map[string]any{
					"revisionId": revID, "htmlSha256": htmlSHA, "specSha256": specSHA,
					"action": "verify", "runSessionId": "sess-neg-4",
					"afterProbes": []critic.RuntimeProbeSnapshot{{
						RequestID: "req-forged", RunSessionID: "sess-neg-4", TimeSec: 1.0,
						ViewportWidth: 960, ViewportHeight: 540,
						Objects: []critic.RuntimeProbeObject{{
							ObjectID: "fake-obj-not-in-spec", Role: "headline", ExistsAtRuntime: true,
							Visible: true, EffectiveOpacity: 1.0, Text: "Fake",
							BBox: critic.ProbeBBox{X: 0.1, Y: 0.1, Width: 0.3, Height: 0.1},
						}},
					}},
				}
			},
			wantSub: "do not match any declared object",
		},
		{
			name: "missing_run_session_id",
			build: func(resp map[string]any, revID, htmlSHA, specSHA string) map[string]any {
				return map[string]any{
					"revisionId": revID, "htmlSha256": htmlSHA, "specSha256": specSHA,
					"action": "verify", "runSessionId": "",
					"afterProbes": []critic.RuntimeProbeSnapshot{{
						RequestID: "req-nosess", RunSessionID: "", TimeSec: 1.0,
						ViewportWidth: 960, ViewportHeight: 540, Objects: buildLifecycleProbeObjects(resp, 1.0),
					}},
				}
			},
			wantSub: "non-empty expectedSession",
		},
		{
			name: "mismatched_cross_session_id",
			build: func(resp map[string]any, revID, htmlSHA, specSHA string) map[string]any {
				return map[string]any{
					"revisionId": revID, "htmlSha256": htmlSHA, "specSha256": specSHA,
					"action": "verify", "runSessionId": "sess-expected-A",
					"afterProbes": []critic.RuntimeProbeSnapshot{{
						RequestID: "req-cross", RunSessionID: "sess-other-B", TimeSec: 1.0,
						ViewportWidth: 960, ViewportHeight: 540, Objects: buildLifecycleProbeObjects(resp, 1.0),
					}},
				}
			},
			wantSub: "runSessionId",
		},
		{
			name: "unmeaningful_t0_single_probe",
			build: func(resp map[string]any, revID, htmlSHA, specSHA string) map[string]any {
				return map[string]any{
					"revisionId": revID, "htmlSha256": htmlSHA, "specSha256": specSHA,
					"action": "verify", "runSessionId": "sess-t0",
					"afterProbes": []critic.RuntimeProbeSnapshot{{
						RequestID: "req-t0", RunSessionID: "sess-t0", TimeSec: 0.0,
						ViewportWidth: 960, ViewportHeight: 540, Objects: buildLifecycleProbeObjects(resp, 0.0),
					}},
				}
			},
			wantSub: "meaningful animation timestamp",
		},
	}

	for _, nc := range negCases {
		t.Run("negative_"+nc.name, func(t *testing.T) {
			runID, revID, htmlSHA, specSHA, resp := instantiateFresh()
			payload := nc.build(resp, revID, htmlSHA, specSHA)
			code, vRes := doJSON(http.MethodPost, "/api/v1/motion/runs/"+runID+"/patch/verify", payload)
			if code != http.StatusOK || vRes["runtimeVerified"] != false || vRes["verificationState"] != "runtime_verification_failed" {
				t.Fatalf("[%s] expected runtime_verification_failed with runtimeVerified=false, got %d %+v", nc.name, code, vRes)
			}
			reason, _ := vRes["reason"].(string)
			if !strings.Contains(reason, nc.wantSub) {
				t.Fatalf("[%s] expected reason containing %q, got %q", nc.name, nc.wantSub, reason)
			}
		})
	}

	// --- POSITIVE LIFECYCLE-AWARE FLOW + STALE EVIDENCE 409 + PATCH RESET ---
	runID, rev0ID, rev0HTMLSHA, rev0SpecSHA, iRes := instantiateFresh()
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

	validObjectsAt1s := buildLifecycleProbeObjects(iRes, 1.0)
	vCode, vRes := doJSON(http.MethodPost, "/api/v1/motion/runs/"+runID+"/patch/verify", map[string]any{
		"revisionId":   rev0ID,
		"htmlSha256":   rev0HTMLSHA,
		"specSha256":   rev0SpecSHA,
		"action":       "verify",
		"runSessionId": "sess-t8a02-valid",
		"afterProbes": []critic.RuntimeProbeSnapshot{{
			RequestID: "p-01", RunSessionID: "sess-t8a02-valid", TimeSec: 1.0,
			ViewportWidth: 960, ViewportHeight: 540, Objects: validObjectsAt1s,
		}},
	})
	if vCode != http.StatusOK || vRes["runtimeVerified"] != true || vRes["verificationState"] != "runtime_verified" {
		t.Fatalf("expected rev-000 runtime_verified on lifecycle-valid probe, got %d %+v", vCode, vRes)
	}
	if vRes["visualQualityVerified"] != false {
		t.Fatalf("runtime probe must NEVER auto-mark visualQualityVerified=true, got %+v", vRes["visualQualityVerified"])
	}

	// Duplicate verify against already-verified rev-000 MUST return 409 Conflict
	dupCode, _ := doJSON(http.MethodPost, "/api/v1/motion/runs/"+runID+"/patch/verify", map[string]any{
		"revisionId":   rev0ID,
		"htmlSha256":   rev0HTMLSHA,
		"specSha256":   rev0SpecSHA,
		"action":       "verify",
		"runSessionId": "sess-t8a02-valid",
		"afterProbes": []critic.RuntimeProbeSnapshot{{
			RequestID: "p-dup", RunSessionID: "sess-t8a02-valid", TimeSec: 1.0,
			ViewportWidth: 960, ViewportHeight: 540, Objects: validObjectsAt1s,
		}},
	})
	if dupCode != http.StatusConflict {
		t.Fatalf("duplicate verify on already-verified rev-000 must return 409, got %d", dupCode)
	}

	// Pick first unique_bound html_dom object ID from objectBindingReport.items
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
		t.Fatalf("expected at least one unique_bound html_dom object in objectBindingReport")
	}

	// Local Patch creates rev-001 -> resets to pending_runtime_verification; stale rev-000 hashes MUST return 409
	pCode, pRes := doJSON(http.MethodPost, "/api/v1/motion/runs/"+runID+"/patch", map[string]any{
		"baseRevisionId": rev0ID,
		"baseHtmlSha256": rev0HTMLSHA,
		"baseSpecSha256": rev0SpecSHA,
		"source":         "user_edit",
		"ops": []map[string]any{
			{"op": "set_text", "objectId": targetObjID, "text": "2028 年度数字记忆"},
		},
	})
	if pCode != http.StatusOK || pRes["applied"] != true || pRes["runtimeVerified"] != false || pRes["verificationState"] != "pending_runtime_verification" {
		t.Fatalf("local patch must reset rev-001 to pending_runtime_verification, got %d %+v", pCode, pRes)
	}
	rev1ID, _ := pRes["revisionId"].(string)
	rev1HTMLSHA, _ := pRes["htmlSha256"].(string)
	rev1SpecSHA, _ := pRes["specSha256"].(string)

	staleCode, _ := doJSON(http.MethodPost, "/api/v1/motion/runs/"+runID+"/patch/verify", map[string]any{
		"revisionId":   rev1ID,
		"htmlSha256":   rev0HTMLSHA, // stale hash from rev-000
		"specSha256":   rev0SpecSHA,
		"action":       "verify",
		"runSessionId": "sess-t8a02-valid",
		"afterProbes": []critic.RuntimeProbeSnapshot{{
			RequestID: "p-stale", RunSessionID: "sess-t8a02-valid", TimeSec: 1.0,
			ViewportWidth: 960, ViewportHeight: 540, Objects: validObjectsAt1s,
		}},
	})
	if staleCode != http.StatusConflict {
		t.Fatalf("stale rev-000 hash evidence must be rejected with 409, got %d", staleCode)
	}

	// Valid probe for rev-001 succeeds
	v1Code, v1Res := doJSON(http.MethodPost, "/api/v1/motion/runs/"+runID+"/patch/verify", map[string]any{
		"revisionId":   rev1ID,
		"htmlSha256":   rev1HTMLSHA,
		"specSha256":   rev1SpecSHA,
		"action":       "verify",
		"runSessionId": "sess-t8a02-valid",
		"beforeProbes": []critic.RuntimeProbeSnapshot{{
			RequestID: "p-b1", RunSessionID: "sess-t8a02-valid", TimeSec: 1.0,
			ViewportWidth: 960, ViewportHeight: 540, Objects: validObjectsAt1s,
		}},
		"afterProbes": []critic.RuntimeProbeSnapshot{{
			RequestID: "p-a1", RunSessionID: "sess-t8a02-valid", TimeSec: 1.0,
			ViewportWidth: 960, ViewportHeight: 540, Objects: validObjectsAt1s,
		}},
	})
	if v1Code != http.StatusOK || v1Res["runtimeVerified"] != true || v1Res["verificationState"] != "runtime_verified" {
		t.Fatalf("valid probe for rev-001 expected runtime_verified, got %d %+v", v1Code, v1Res)
	}

	// JS error + blank frame failure -> runtime_verification_failed, then explicit user accept_unverified succeeds
	run2ID, r2Rev, r2HTMLSHA, r2SpecSHA, r2Resp := instantiateFresh()
	failCode, failRes := doJSON(http.MethodPost, "/api/v1/motion/runs/"+run2ID+"/patch/verify", map[string]any{
		"revisionId":      r2Rev,
		"htmlSha256":      r2HTMLSHA,
		"specSha256":      r2SpecSHA,
		"action":          "verify",
		"jsErrors":        []string{"TypeError: synthetic runtime probe error"},
		"blankFrameCount": 1,
		"runSessionId":    "sess-t8a02-fail",
		"afterProbes": []critic.RuntimeProbeSnapshot{{
			RequestID: "p-fail", RunSessionID: "sess-t8a02-fail", TimeSec: 1.0,
			ViewportWidth: 960, ViewportHeight: 540, Objects: buildLifecycleProbeObjects(r2Resp, 1.0),
		}},
	})
	if failCode != http.StatusOK || failRes["runtimeVerified"] != false || failRes["verificationState"] != "runtime_verification_failed" || failRes["rolledBack"] != false {
		t.Fatalf("expected runtime_verification_failed on JS/blank failure, got %d %+v", failCode, failRes)
	}

	accCode, accRes := doJSON(http.MethodPost, "/api/v1/motion/runs/"+run2ID+"/patch/verify", map[string]any{
		"revisionId": r2Rev,
		"htmlSha256": r2HTMLSHA,
		"specSha256": r2SpecSHA,
		"action":     "accept_unverified",
	})
	if accCode != http.StatusOK || accRes["runtimeVerified"] != false || accRes["verificationState"] != "user_accepted_unverified" {
		t.Fatalf("expected user_accepted_unverified draft acceptance, got %d %+v", accCode, accRes)
	}
}
