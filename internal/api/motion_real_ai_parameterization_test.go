package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image/color"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/apizeno/Canvloom/internal/asset"
	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/model"
	"github.com/apizeno/Canvloom/internal/motion/templates"
	"github.com/apizeno/Canvloom/internal/protocol"
	"github.com/apizeno/Canvloom/internal/provider"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
	"github.com/gin-gonic/gin"
)

type recordedMockProviderReq struct {
	Model     string `json:"model"`
	MaxTokens *int   `json:"max_tokens"`
	Stream    bool   `json:"stream"`
	Messages  []struct {
		Role    string `json:"role"`
		Content any    `json:"content"`
	} `json:"messages"`
}

func writeOpenAISSEChatResponse(w http.ResponseWriter, modelID, content, finishReason string, promptToks, compToks int) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.WriteHeader(http.StatusOK)
	chunk1, _ := json.Marshal(map[string]any{
		"id":    "chatcmpl-local-mock",
		"model": modelID,
		"choices": []map[string]any{
			{"index": 0, "delta": map[string]any{"role": "assistant", "content": content}, "finish_reason": nil},
		},
	})
	chunk2, _ := json.Marshal(map[string]any{
		"id":    "chatcmpl-local-mock",
		"model": modelID,
		"choices": []map[string]any{
			{"index": 0, "delta": map[string]any{}, "finish_reason": finishReason},
		},
		"usage": map[string]any{
			"prompt_tokens":     promptToks,
			"completion_tokens": compToks,
			"total_tokens":      promptToks + compToks,
		},
	})
	fmt.Fprintf(w, "data: %s\n\ndata: %s\n\ndata: [DONE]\n\n", chunk1, chunk2)
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

func setupRealAIParamTestEnv(t *testing.T, mockHandler http.HandlerFunc, inPrice, outPrice float64) (
	*gin.Engine, *asset.Service, string, string, string, *atomic.Int32, *recordedMockProviderReq, func(),
) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	ctx := context.Background()

	var reqCount atomic.Int32
	var lastReq recordedMockProviderReq
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqCount.Add(1)
		_ = json.NewDecoder(r.Body).Decode(&lastReq)
		mockHandler(w, r)
	}))

	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		srv.Close()
		t.Fatalf("open sqlite: %v", err)
	}
	if err := sqlite.Migrate(ctx, db); err != nil {
		db.Close()
		srv.Close()
		t.Fatalf("migrate sqlite: %v", err)
	}
	dataDir := t.TempDir()
	assetsDir := filepath.Join(dataDir, "assets")
	creds, err := credential.NewStore(db, dataDir, "")
	if err != nil {
		db.Close()
		srv.Close()
		t.Fatalf("cred store: %v", err)
	}

	provSvc := provider.NewService(db, creds)
	modelSvc := model.NewService(db)
	assetSvc := asset.NewService(db, assetsDir)

	boolTrue := true
	prov, err := provSvc.Create(ctx, provider.ProviderInput{
		Name:    "Local HTTP Mock Provider",
		BaseURL: srv.URL + "/v1",
		APIKey:  "test-local-mock-key-no-value",
		Enabled: &boolTrue,
		Channels: []provider.ChannelInput{
			{
				ProtocolType:    "openai.chat",
				BaseURLOverride: srv.URL + "/v1",
				BaseURLMode:     protocol.ModeRoot,
				APIKey:          "test-local-mock-key-no-value",
				Enabled:         &boolTrue,
				TimeoutMs:       15000,
			},
		},
	})
	if err != nil {
		db.Close()
		srv.Close()
		t.Fatalf("create provider: %v", err)
	}
	chID := prov.Channels[0].ID
	mod, err := modelSvc.Create(ctx, model.ModelInput{
		DisplayName:      "Mock Local Text Model",
		ProviderID:       prov.ID,
		ChannelID:        chID,
		ProviderModelID:  "mock-text-v1",
		Modality:         "text",
		Priority:         1,
		Enabled:          &boolTrue,
		PriceInputPer1M:  inPrice,
		PriceOutputPer1M: outPrice,
	})
	if err != nil {
		db.Close()
		srv.Close()
		t.Fatalf("create model: %v", err)
	}

	r := NewRouter(config.Config{Env: "test", DataDir: dataDir, AssetsDir: assetsDir}, db, creds, nil)
	cleanup := func() {
		db.Close()
		srv.Close()
	}
	return r, assetSvc, prov.ID, chID, mod.ProviderModelID, &reqCount, &lastReq, cleanup
}

func TestRealAIParameterizationEndToEndLocalHTTPMockAndEquivalence(t *testing.T) {
	mockJSON := `{"templateId":"tpl-product-launch-showcase","templateVersion":"1.0.0-stage4","aspectRatio":"9:16","palette":"daylight_studio","assetMode":"single_image","productName":"NOVA X","launchHeadline":"静谧随行 轻盈登场","subtitle":"主动降噪 · 轻量化 · 长续航","ctaText":"探索 NOVA X","features":["主动降噪","轻量化设计","长续航体验"]}`

	r, assetSvc, provID, chID, modelID, reqCount, lastReq, cleanup := setupRealAIParamTestEnv(t, func(w http.ResponseWriter, req *http.Request) {
		writeOpenAISSEChatResponse(w, "mock-text-v1", mockJSON, "stop", 320, 145)
	}, 1.0, 2.0)
	defer cleanup()

	ctx := context.Background()
	// Seed two distinct governed assets with the SAME filename to verify ID-based binding precision.
	imgA := makeValidTestPNGBytes(t, 64, 64, color.NRGBA{R: 210, G: 70, B: 40, A: 255})
	metaA, err := assetSvc.SaveFromReaderWithGovernance(ctx, bytes.NewReader(imgA), "image", "image/png", "product.png", &asset.AssetGovernance{
		UsageClass: asset.UsageProductionAsset,
		OriginKind: "user_uploaded",
		License:    "user_private_use",
		Verified:   true,
	})
	if err != nil {
		t.Fatalf("save asset A: %v", err)
	}
	imgB := makeValidTestPNGBytes(t, 64, 64, color.NRGBA{R: 40, G: 110, B: 210, A: 255})
	metaB, err := assetSvc.SaveFromReaderWithGovernance(ctx, bytes.NewReader(imgB), "image", "image/png", "product.png", &asset.AssetGovernance{
		UsageClass: asset.UsageProductionAsset,
		OriginKind: "user_uploaded",
		License:    "user_private_use",
		Verified:   true,
	})
	if err != nil {
		t.Fatalf("save asset B: %v", err)
	}
	if metaA.ID == metaB.ID {
		t.Fatalf("expected distinct asset IDs for distinct pixels")
	}

	paramBody, _ := json.Marshal(templates.AIParameterizationRequest{
		RequestID:                "req-e2e-001",
		EnableAIParameterization: true,
		ConfirmModelCall:         true,
		TemplateID:               templates.TemplateIDProductLaunchShowcase,
		Prompt:                   "给 NOVA X 耳机制作一条用于抖音的 13 秒新品宣传动效，突出主动降噪、轻量化和长续航，使用我上传的产品图片。",
		Language:                 "zh",
		RouteMode:                "manual",
		ProviderID:               provID,
		ChannelID:                chID,
		Model:                    modelID,
		AuthorizedAssetBindings: map[string]string{
			"productImageUrl": fmt.Sprintf("/api/v1/assets/%s/content", metaB.ID),
		},
	})

	rec := httptest.NewRecorder()
	httpReq := httptest.NewRequest(http.MethodPost, "/api/v1/motion/templates/parameterize", bytes.NewReader(paramBody))
	httpReq.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(rec, httpReq)

	if rec.Code != http.StatusOK {
		t.Fatalf("parameterize failed (%d): %s", rec.Code, rec.Body.String())
	}
	if got := reqCount.Load(); got != 1 {
		t.Fatalf("expected EXACTLY 1 simulated provider HTTP request, got %d", got)
	}
	if lastReq.Model != modelID || lastReq.MaxTokens == nil || *lastReq.MaxTokens != templates.AIParamMaxOutputTokens {
		t.Fatalf("unexpected upstream request payload: model=%q maxTokens=%v", lastReq.Model, lastReq.MaxTokens)
	}

	var paramRes templates.AIParameterizationResult
	if err := json.Unmarshal(rec.Body.Bytes(), &paramRes); err != nil {
		t.Fatalf("decode paramRes: %v", err)
	}
	if !paramRes.Accepted || !paramRes.RequiresUserConfirmation || paramRes.RuntimeVerified {
		t.Fatalf("unexpected result flags: accepted=%t confirm=%t runtimeVerified=%t", paramRes.Accepted, paramRes.RequiresUserConfirmation, paramRes.RuntimeVerified)
	}
	if paramRes.Ledger.ExecutionMode != "local_http_mock_provider" || paramRes.Ledger.SimulatedProviderRequests != 1 || paramRes.Ledger.RealTextCalls != 0 {
		t.Fatalf("unexpected ledger: %+v", paramRes.Ledger)
	}
	if paramRes.Ledger.EstimatedCostUSD != nil || paramRes.Ledger.ActualCostUSD != nil {
		t.Fatalf("local mock provider must never pollute real billing ledger: %+v", paramRes.Ledger)
	}
	if paramRes.AssetBindings["productImageUrl"] != fmt.Sprintf("/api/v1/assets/%s/content", metaB.ID) {
		t.Fatalf("expected exact asset B binding, got %+v", paramRes.AssetBindings)
	}

	// Confirm & instantiate via authoritative /api/v1/motion/templates/instantiate (0 additional model calls).
	instPayload, _ := json.Marshal(map[string]any{
		"templateId":            paramRes.TemplateID,
		"aspectRatio":           paramRes.RenderParams.AspectRatio,
		"seed":                  paramRes.RenderParams.Seed,
		"palette":               paramRes.RenderParams.Palette,
		"textSlots":             paramRes.RenderParams.TextSlots,
		"keywords":              paramRes.RenderParams.Keywords,
		"assetSlots":            paramRes.RenderParams.AssetSlots,
		"strictAssetGovernance": true,
	})
	recInstAI := httptest.NewRecorder()
	r.ServeHTTP(recInstAI, httptest.NewRequest(http.MethodPost, "/api/v1/motion/templates/instantiate", bytes.NewReader(instPayload)))
	if recInstAI.Code != http.StatusOK {
		t.Fatalf("instantiate from AI suggestion failed (%d): %s", recInstAI.Code, recInstAI.Body.String())
	}
	if reqCount.Load() != 1 {
		t.Fatalf("instantiation must not trigger any additional model call, got %d", reqCount.Load())
	}

	// Manual instantiation with identical final parameters MUST yield identical HTML, Spec, Manifest, and ResolvedParams.
	recInstManual := httptest.NewRecorder()
	r.ServeHTTP(recInstManual, httptest.NewRequest(http.MethodPost, "/api/v1/motion/templates/instantiate", bytes.NewReader(instPayload)))
	if recInstManual.Code != http.StatusOK {
		t.Fatalf("manual instantiate failed (%d): %s", recInstManual.Code, recInstManual.Body.String())
	}
	var aiInst, manualInst map[string]any
	_ = json.Unmarshal(recInstAI.Body.Bytes(), &aiInst)
	_ = json.Unmarshal(recInstManual.Body.Bytes(), &manualInst)
	if aiInst["htmlSha256"] != manualInst["htmlSha256"] || aiInst["specSha256"] != manualInst["specSha256"] {
		t.Fatalf("AI and manual paths with identical final params diverged: html %v vs %v, spec %v vs %v",
			aiInst["htmlSha256"], manualInst["htmlSha256"], aiInst["specSha256"], manualInst["specSha256"])
	}
	if aiInst["runtimeVerified"] != false || aiInst["verificationState"] != "pending_runtime_verification" {
		t.Fatalf("instantiation must remain pending_runtime_verification until browser probes pass: %v / %v",
			aiInst["runtimeVerified"], aiInst["verificationState"])
	}
}

func TestRealAIParameterizationGatesBudgetsAndUpstreamFailures(t *testing.T) {
	t.Run("disabled_and_unconfirmed_and_missing_model_zero_calls", func(t *testing.T) {
		r, _, provID, chID, modelID, reqCount, _, cleanup := setupRealAIParamTestEnv(t, func(w http.ResponseWriter, req *http.Request) {
			writeOpenAISSEChatResponse(w, "mock-text-v1", `{"productName":"X"}`, "stop", 10, 10)
		}, 0, 0)
		defer cleanup()

		cases := []struct {
			name     string
			body     templates.AIParameterizationRequest
			wantHTTP int
			wantCode string
		}{
			{
				name:     "default_off_disabled",
				body:     templates.AIParameterizationRequest{EnableAIParameterization: false, ConfirmModelCall: true, TemplateID: templates.TemplateIDProductLaunchShowcase, Prompt: "test", ProviderID: provID, Model: modelID},
				wantHTTP: http.StatusForbidden,
				wantCode: "ai_parameterization_disabled",
			},
			{
				name:     "missing_confirmation",
				body:     templates.AIParameterizationRequest{EnableAIParameterization: true, ConfirmModelCall: false, TemplateID: templates.TemplateIDProductLaunchShowcase, Prompt: "test", ProviderID: provID, Model: modelID},
				wantHTTP: http.StatusBadRequest,
				wantCode: "ai_call_confirmation_required",
			},
			{
				name:     "missing_model_config",
				body:     templates.AIParameterizationRequest{EnableAIParameterization: true, ConfirmModelCall: true, TemplateID: templates.TemplateIDProductLaunchShowcase, Prompt: "test"},
				wantHTTP: http.StatusBadRequest,
				wantCode: "missing_model_configuration",
			},
			{
				name:     "silent_auto_route_rejected",
				body:     templates.AIParameterizationRequest{EnableAIParameterization: true, ConfirmModelCall: true, TemplateID: templates.TemplateIDProductLaunchShowcase, Prompt: "test", RouteMode: "auto", ProviderID: provID, Model: modelID},
				wantHTTP: http.StatusBadRequest,
				wantCode: "explicit_model_selection_required",
			},
			{
				name:     "unknown_pricing_rejects_max_cost_cap",
				body:     templates.AIParameterizationRequest{EnableAIParameterization: true, ConfirmModelCall: true, TemplateID: templates.TemplateIDProductLaunchShowcase, Prompt: "test", ProviderID: provID, ChannelID: chID, Model: modelID, MaxCostUSD: floatPtr(0.05)},
				wantHTTP: http.StatusUnprocessableEntity,
				wantCode: "unknown_model_pricing_cannot_enforce_cost_cap",
			},
			{
				name:     "token_budget_exceeded",
				body:     templates.AIParameterizationRequest{EnableAIParameterization: true, ConfirmModelCall: true, TemplateID: templates.TemplateIDProductLaunchShowcase, Prompt: "test", ProviderID: provID, ChannelID: chID, Model: modelID, MaxTotalTokens: 100},
				wantHTTP: http.StatusUnprocessableEntity,
				wantCode: "budget_token_limit_exceeded",
			},
		}
		for _, tc := range cases {
			b, _ := json.Marshal(tc.body)
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/motion/templates/parameterize", bytes.NewReader(b)))
			if rec.Code != tc.wantHTTP || !strings.Contains(rec.Body.String(), tc.wantCode) {
				t.Fatalf("%s: want %d/%s, got %d: %s", tc.name, tc.wantHTTP, tc.wantCode, rec.Code, rec.Body.String())
			}
		}
		if reqCount.Load() != 0 {
			t.Fatalf("all pre-call rejections must produce 0 provider requests, got %d", reqCount.Load())
		}
	})

	t.Run("upstream_401_429_500_eof_truncated_invalid_json_no_retry", func(t *testing.T) {
		scenarios := []struct {
			name     string
			handler  http.HandlerFunc
			wantHTTP int
			wantCode string
		}{
			{
				name: "http_401",
				handler: func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusUnauthorized)
					_, _ = w.Write([]byte(`{"error":{"message":"invalid api key"}}`))
				},
				wantHTTP: http.StatusBadGateway,
				wantCode: "upstream_auth_failed",
			},
			{
				name: "http_429",
				handler: func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusTooManyRequests)
					_, _ = w.Write([]byte(`{"error":{"message":"rate limited"}}`))
				},
				wantHTTP: http.StatusTooManyRequests,
				wantCode: "upstream_rate_limited",
			},
			{
				name: "http_500",
				handler: func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusInternalServerError)
					_, _ = w.Write([]byte(`{"error":{"message":"internal failure"}}`))
				},
				wantHTTP: http.StatusBadGateway,
				wantCode: "upstream_server_error",
			},
			{
				name: "eof_connection_drop",
				handler: func(w http.ResponseWriter, r *http.Request) {
					hj, ok := w.(http.Hijacker)
					if !ok {
						w.WriteHeader(http.StatusInternalServerError)
						return
					}
					conn, _, err := hj.Hijack()
					if err == nil {
						_ = conn.Close()
					}
				},
				wantHTTP: http.StatusBadGateway,
				wantCode: "upstream_model_error",
			},
			{
				name: "truncated_finish_reason",
				handler: func(w http.ResponseWriter, r *http.Request) {
					writeOpenAISSEChatResponse(w, "mock-text-v1", `{"productName":"NOVA X"`, "length", 200, 700)
				},
				wantHTTP: http.StatusUnprocessableEntity,
				wantCode: "model_output_truncated",
			},
			{
				name: "invalid_json_no_auto_repair_retry",
				handler: func(w http.ResponseWriter, r *http.Request) {
					writeOpenAISSEChatResponse(w, "mock-text-v1", `not valid json at all`, "stop", 200, 20)
				},
				wantHTTP: http.StatusUnprocessableEntity,
				wantCode: "invalid_json_envelope",
			},
			{
				name: "returned_model_mismatch_strict",
				handler: func(w http.ResponseWriter, r *http.Request) {
					writeOpenAISSEChatResponse(w, "different-model-xyz", `{"productName":"NOVA X","launchHeadline":"新品"}`, "stop", 200, 50)
				},
				wantHTTP: http.StatusUnprocessableEntity,
				wantCode: "returned_model_mismatch",
			},
		}

		for _, sc := range scenarios {
			t.Run(sc.name, func(t *testing.T) {
				r, _, provID, chID, modelID, reqCount, _, cleanup := setupRealAIParamTestEnv(t, sc.handler, 1.0, 2.0)
				defer cleanup()
				b, _ := json.Marshal(templates.AIParameterizationRequest{
					EnableAIParameterization: true,
					ConfirmModelCall:         true,
					TemplateID:               templates.TemplateIDProductLaunchShowcase,
					Prompt:                   "NOVA X 新品发布",
					ProviderID:               provID,
					ChannelID:                chID,
					Model:                    modelID,
					StrictModelMatch:         sc.name == "returned_model_mismatch_strict",
				})
				rec := httptest.NewRecorder()
				r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/motion/templates/parameterize", bytes.NewReader(b)))
				if rec.Code != sc.wantHTTP || !strings.Contains(rec.Body.String(), sc.wantCode) {
					t.Fatalf("%s: want %d/%s, got %d: %s", sc.name, sc.wantHTTP, sc.wantCode, rec.Code, rec.Body.String())
				}
				if got := reqCount.Load(); got != 1 {
					t.Fatalf("%s: expected EXACTLY 1 upstream call (0 retries), got %d", sc.name, got)
				}
			})
		}
	})

	t.Run("timeout_cancel_and_duplicate_inflight_request", func(t *testing.T) {
		release := make(chan struct{})
		entered := make(chan struct{}, 2)
		r, _, provID, chID, modelID, reqCount, _, cleanup := setupRealAIParamTestEnv(t, func(w http.ResponseWriter, r *http.Request) {
			entered <- struct{}{}
			select {
			case <-release:
				writeOpenAISSEChatResponse(w, "mock-text-v1", `{"productName":"NOVA X","launchHeadline":"新品"}`, "stop", 100, 30)
			case <-r.Context().Done():
				return
			}
		}, 1.0, 2.0)
		defer cleanup()

		// 1. In-flight duplicate requestId returns 409 without invoking provider a second time.
		bodyDup, _ := json.Marshal(templates.AIParameterizationRequest{
			RequestID:                "dup-req-001",
			EnableAIParameterization: true,
			ConfirmModelCall:         true,
			TemplateID:               templates.TemplateIDProductLaunchShowcase,
			Prompt:                   "NOVA X",
			ProviderID:               provID,
			ChannelID:                chID,
			Model:                    modelID,
		})
		doneFirst := make(chan int, 1)
		go func() {
			rec1 := httptest.NewRecorder()
			r.ServeHTTP(rec1, httptest.NewRequest(http.MethodPost, "/api/v1/motion/templates/parameterize", bytes.NewReader(bodyDup)))
			doneFirst <- rec1.Code
		}()
		<-entered
		recDup := httptest.NewRecorder()
		r.ServeHTTP(recDup, httptest.NewRequest(http.MethodPost, "/api/v1/motion/templates/parameterize", bytes.NewReader(bodyDup)))
		if recDup.Code != http.StatusConflict || !strings.Contains(recDup.Body.String(), "duplicate_in_flight_request") {
			t.Fatalf("expected 409 duplicate_in_flight_request, got %d: %s", recDup.Code, recDup.Body.String())
		}
		close(release)
		if code1 := <-doneFirst; code1 != http.StatusOK {
			t.Fatalf("first request expected 200, got %d", code1)
		}
		if reqCount.Load() != 1 {
			t.Fatalf("expected only 1 upstream call across duplicate in-flight pair, got %d", reqCount.Load())
		}
	})

	t.Run("user_context_cancel", func(t *testing.T) {
		r, _, provID, chID, modelID, _, _, cleanup := setupRealAIParamTestEnv(t, func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-time.After(5 * time.Second):
			case <-r.Context().Done():
			}
		}, 1.0, 2.0)
		defer cleanup()

		ctx, cancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
		defer cancel()
		b, _ := json.Marshal(templates.AIParameterizationRequest{
			EnableAIParameterization: true,
			ConfirmModelCall:         true,
			TemplateID:               templates.TemplateIDProductLaunchShowcase,
			Prompt:                   "NOVA X",
			ProviderID:               provID,
			ChannelID:                chID,
			Model:                    modelID,
		})
		req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/templates/parameterize", bytes.NewReader(b)).WithContext(ctx)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code == http.StatusOK {
			t.Fatalf("expected canceled/timed-out request to fail, got 200")
		}
	})
}

func TestRealAIParameterizationAssetGovernanceNegativeMatrix(t *testing.T) {
	r, assetSvc, provID, chID, modelID, reqCount, _, cleanup := setupRealAIParamTestEnv(t, func(w http.ResponseWriter, req *http.Request) {
		writeOpenAISSEChatResponse(w, "mock-text-v1", `{"productName":"NOVA X","launchHeadline":"新品"}`, "stop", 50, 20)
	}, 1.0, 2.0)
	defer cleanup()

	ctx := context.Background()
	pngBytes := makeValidTestPNGBytes(t, 48, 48, color.NRGBA{R: 120, G: 130, B: 140, A: 255})

	// 1. reference_only asset
	refMeta, _ := assetSvc.SaveFromReaderWithGovernance(ctx, bytes.NewReader(pngBytes), "image", "image/png", "ref.png", &asset.AssetGovernance{
		UsageClass: asset.UsageReferenceOnly, OriginKind: "user_uploaded", License: "MIT", Verified: true,
	})
	// 2. unauthorized license asset
	badLicMeta, _ := assetSvc.SaveFromReaderWithGovernance(ctx, bytes.NewReader(pngBytes), "image", "image/png", "unk.png", &asset.AssetGovernance{
		UsageClass: asset.UsageProductionAsset, OriginKind: "user_uploaded", License: "license_unknown", Verified: true,
	})
	// 3. synthetic_test_fixture asset
	synMeta, _ := assetSvc.SaveFromReaderWithGovernance(ctx, bytes.NewReader(pngBytes), "image", "image/png", "syn.png", &asset.AssetGovernance{
		UsageClass: asset.UsageProductionAsset, OriginKind: "synthetic_test_fixture", License: "MIT", Verified: true,
	})
	// 4. tampered SHA-256 asset on disk
	tamperBytes := makeValidTestPNGBytes(t, 48, 48, color.NRGBA{R: 10, G: 20, B: 30, A: 255})
	tamperMeta, _ := assetSvc.SaveFromReaderWithGovernance(ctx, bytes.NewReader(tamperBytes), "image", "image/png", "tamper.png", &asset.AssetGovernance{
		UsageClass: asset.UsageProductionAsset, OriginKind: "user_uploaded", License: "user_private_use", Verified: true,
	})
	tamperPath, fpErr := assetSvc.FilePath(tamperMeta)
	if fpErr != nil {
		t.Fatalf("tamper file path: %v", fpErr)
	}
	_ = os.WriteFile(tamperPath, makeValidTestPNGBytes(t, 48, 48, color.NRGBA{R: 99, G: 99, B: 99, A: 255}), 0o600)

	// 5. valid production asset (used to test layered_hardware rejection)
	goodBytes := makeValidTestPNGBytes(t, 48, 48, color.NRGBA{R: 200, G: 100, B: 50, A: 255})
	goodMeta, _ := assetSvc.SaveFromReaderWithGovernance(ctx, bytes.NewReader(goodBytes), "image", "image/png", "good.png", &asset.AssetGovernance{
		UsageClass: asset.UsageProductionAsset, OriginKind: "user_uploaded", License: "user_private_use", Verified: true,
	})

	negCases := []struct {
		name     string
		bindings map[string]string
		states   map[string]templates.FieldStateInput
		wantCode string
	}{
		{"base64_data_url", map[string]string{"productImageUrl": "data:image/png;base64,iVBORw0KGgo="}, nil, "inline_asset_forbidden"},
		{"external_url", map[string]string{"productImageUrl": "https://example.com/a.png"}, nil, "external_asset_forbidden"},
		{"unknown_slot_photoUrl", map[string]string{"photoUrl": "/api/v1/assets/" + goodMeta.ID + "/content"}, nil, "unknown_asset_slot"},
		{"nonexistent_asset", map[string]string{"productImageUrl": "/api/v1/assets/does-not-exist/content"}, nil, "asset_governance_rejected"},
		{"reference_only", map[string]string{"productImageUrl": "/api/v1/assets/" + refMeta.ID + "/content"}, nil, "asset_governance_rejected"},
		{"license_unknown", map[string]string{"productImageUrl": "/api/v1/assets/" + badLicMeta.ID + "/content"}, nil, "asset_governance_rejected"},
		{"synthetic_fixture", map[string]string{"productImageUrl": "/api/v1/assets/" + synMeta.ID + "/content"}, nil, "asset_governance_rejected"},
		{"sha256_tampered", map[string]string{"productImageUrl": "/api/v1/assets/" + tamperMeta.ID + "/content"}, nil, "asset_governance_rejected"},
		{
			"layered_hardware_rejects_single_image",
			map[string]string{"productImageUrl": "/api/v1/assets/" + goodMeta.ID + "/content"},
			map[string]templates.FieldStateInput{"assetMode": {Mode: templates.FieldModeUserInput, Value: "layered_hardware", Locked: true}},
			"layered_mode_incompatible_single_image",
		},
	}

	for _, tc := range negCases {
		t.Run(tc.name, func(t *testing.T) {
			b, _ := json.Marshal(templates.AIParameterizationRequest{
				EnableAIParameterization: true,
				ConfirmModelCall:         true,
				TemplateID:               templates.TemplateIDProductLaunchShowcase,
				Prompt:                   "NOVA X",
				ProviderID:               provID,
				ChannelID:                chID,
				Model:                    modelID,
				FieldStates:              tc.states,
				AuthorizedAssetBindings:  tc.bindings,
			})
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/v1/motion/templates/parameterize", bytes.NewReader(b)))
			if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), tc.wantCode) {
				t.Fatalf("%s: want 422/%s, got %d: %s", tc.name, tc.wantCode, rec.Code, rec.Body.String())
			}
		})
	}
	if reqCount.Load() != 0 {
		t.Fatalf("all asset governance rejections must occur BEFORE upstream model call, got %d calls", reqCount.Load())
	}
}

func floatPtr(v float64) *float64 { return &v }
