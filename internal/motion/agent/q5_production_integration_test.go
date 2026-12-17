package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/apizeno/Canvloom/internal/motion/resources"
	"github.com/apizeno/Canvloom/internal/motion/skills"
	"github.com/apizeno/Canvloom/internal/protocol"
	geminiadapter "github.com/apizeno/Canvloom/internal/protocol/adapters/gemini"
	openaiadapter "github.com/apizeno/Canvloom/internal/protocol/adapters/openai"
)

const validMockSpecJSON = `{
  "schemaVersion": "1.0",
  "title": "Energy Core Breakdown",
  "intent": {"type": "product-explainer", "objective": "Explain energy core layers", "audience": "engineers"},
  "canvas": {"width": 960, "height": 540, "fps": 60, "duration": 8},
  "seed": 2026,
  "artDirection": {"concept": "clean studio cutaway", "palette": ["#EDF2F5","#121E26","#0D9488"], "typography": "sans", "composition": "dual-view", "motionLanguage": "crisp"},
  "scenes": [
    {"id": "s01", "start": 0, "end": 4, "purpose": "establish", "visual": "assembled energy core", "camera": "static", "engine": "gsap-svg", "primitives": ["stagedExplode"], "transition": "continuous"},
    {"id": "s02", "start": 4, "end": 8, "purpose": "detail", "visual": "exploded core and callouts", "camera": "push", "engine": "gsap-svg", "primitives": ["calloutLeader"], "transition": "hold"}
  ]
}`

const validMockHTML = `<!DOCTYPE html>
<html lang="zh-CN"><head><meta charset="UTF-8"><title>Mock</title>
<script src="/motion/gsap.min.js"></script>
<script src="/motion/canvloom-runtime.js"></script>
<script src="/motion/canvloom-primitives.js"></script>
</head><body><svg id="stage" viewBox="0 0 960 540"><g id="shell"><rect x="100" y="100" width="200" height="100" fill="#121E26"/></g></svg>
<script>
var tl = gsap.timeline({ paused: true });
CanvloomPrimitives.stagedExplode(tl, { housingSelector: '#shell', layers: [{ selector: '#shell', dy: -20 }] }, 0.2);
CanvloomMotion.registerTimeline(tl, 8);
</script></body></html>`

type capturedHTTPReq struct {
	RawBody     string
	HasImageURL bool
	ImageCount  int
	SystemText  string
	UserText    string
}

func startMockOpenAIUpstream(t *testing.T) (*httptest.Server, *[]capturedHTTPReq, *sync.Mutex) {
	t.Helper()
	var mu sync.Mutex
	captured := make([]capturedHTTPReq, 0, 4)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var bodyMap map[string]any
		dec := json.NewDecoder(r.Body)
		if err := dec.Decode(&bodyMap); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		rawBytes, _ := json.Marshal(bodyMap)
		rawStr := string(rawBytes)

		imgCount := strings.Count(rawStr, "data:image/jpeg;base64,")
		var sysText, userText string
		if msgs, ok := bodyMap["messages"].([]any); ok {
			for _, m := range msgs {
				mm, _ := m.(map[string]any)
				role, _ := mm["role"].(string)
				switch c := mm["content"].(type) {
				case string:
					if role == "system" {
						sysText += c
					} else {
						userText += c
					}
				case []any:
					for _, part := range c {
						pm, _ := part.(map[string]any)
						if txt, ok := pm["text"].(string); ok {
							userText += txt
						}
					}
				}
			}
		}

		mu.Lock()
		callIdx := len(captured)
		captured = append(captured, capturedHTTPReq{
			RawBody:     rawStr,
			HasImageURL: imgCount > 0,
			ImageCount:  imgCount,
			SystemText:  sysText,
			UserText:    userText,
		})
		mu.Unlock()

		replyContent := validMockSpecJSON
		if callIdx%2 == 1 {
			replyContent = validMockHTML
		}
		w.Header().Set("Content-Type", "text/event-stream")
		chunk := map[string]any{
			"id":    "chatcmpl-mock-q5",
			"model": "mock-vision-model",
			"choices": []map[string]any{{
				"index":         0,
				"finish_reason": "stop",
				"delta":         map[string]any{"role": "assistant", "content": replyContent},
			}},
			"usage": map[string]any{"prompt_tokens": 500, "completion_tokens": 300, "total_tokens": 800},
		}
		b, _ := json.Marshal(chunk)
		_, _ = w.Write([]byte("data: " + string(b) + "\n\ndata: [DONE]\n\n"))
	}))
	return srv, &captured, &mu
}

func makeRealAdapterInvoker(baseURL string) TextInvoker {
	adapter := openaiadapter.NewChatAdapter(http.DefaultClient)
	return func(ctx context.Context, req protocol.ChatRequest) (*protocol.ChatResult, error) {
		return adapter.StreamChat(ctx, protocol.ChannelConfig{
			BaseURL: baseURL,
			APIKey:  "test-key",
		}, req, nil)
	}
}

func TestQ5_FourGroupAblationRealHTTPCaptureAndGuards(t *testing.T) {
	reg := resources.NewRegistry()
	admitted := reg.ProductionVisualReferences()
	if len(admitted) != 6 {
		t.Fatalf("expected exactly 6 formally promoted curated references, got %d", len(admitted))
	}

	orch := NewOrchestrator(skills.NewBuiltinRegistry())
	visTrue := true
	visFalse := false
	visionCaps := &ModelCapabilities{
		ContextWindow:   128000,
		MaxOutputTokens: 16384,
		SupportsVision:  true,
		VisionEnabled:   &visTrue,
	}
	pureTextCaps := &ModelCapabilities{
		ContextWindow:   128000,
		MaxOutputTokens: 16384,
		SupportsVision:  false,
		VisionEnabled:   &visFalse,
	}

	runGroup := func(name string, in GenerateInput) (*GenerateOutput, []capturedHTTPReq) {
		t.Helper()
		srv, capPtr, mu := startMockOpenAIUpstream(t)
		defer srv.Close()
		out, err := orch.Generate(context.Background(), in, makeRealAdapterInvoker(srv.URL))
		if err != nil {
			t.Fatalf("%s: Generate failed: %v", name, err)
		}
		mu.Lock()
		reqs := append([]capturedHTTPReq(nil), (*capPtr)...)
		mu.Unlock()
		if len(reqs) != 2 {
			t.Fatalf("%s: expected exact 2 LLM calls (0 extra calls), got %d", name, len(reqs))
		}
		return out, reqs
	}

	basePrompt := "用3D分层拆解动画讲清智能硬件内部光学镜头、核心芯片与电池架构原理"

	// G0: Static Compatibility Control (visualRefs=false, q5Primitives=false)
	outG0, reqsG0 := runGroup("G0", GenerateInput{
		Prompt: basePrompt, AspectRatio: "16:9", DurationSec: 8, Language: "zh", Mode: "standard",
		ModelID: "mock-vision-model", Capabilities: visionCaps,
	})
	if reqsG0[0].HasImageURL || reqsG0[1].HasImageURL {
		t.Fatalf("G0 must attach 0 visual reference images, got plan=%d impl=%d", reqsG0[0].ImageCount, reqsG0[1].ImageCount)
	}
	if strings.Contains(reqsG0[1].SystemText, "Q5 Composable Motion Primitives") || strings.Contains(reqsG0[1].SystemText, "stagedExplode") {
		t.Fatalf("G0 must NOT receive Q5 primitive contracts")
	}
	if outG0.RetrievalTrace.TaskRoutingEnabled || outG0.RetrievalTrace.VisualReferencesEnabled || outG0.RetrievalTrace.Q5PrimitivesEnabled {
		t.Fatalf("G0 must keep Q3/Q5 disabled by default: %+v", outG0.RetrievalTrace)
	}

	// G1: Visual References Only (visualRefs=true, q5Primitives=false)
	outG1, reqsG1 := runGroup("G1", GenerateInput{
		Prompt: basePrompt, AspectRatio: "16:9", DurationSec: 8, Language: "zh", Mode: "standard",
		ModelID: "mock-vision-model", Capabilities: visionCaps, EnableVisualReferences: true,
	})
	if reqsG1[0].ImageCount < 1 || reqsG1[0].ImageCount > 2 {
		t.Fatalf("G1 planning expected 1-2 verified reference images in HTTP body, got %d", reqsG1[0].ImageCount)
	}
	if reqsG1[1].ImageCount != 1 {
		t.Fatalf("G1 implementing expected 1 verified reference image in HTTP body, got %d", reqsG1[1].ImageCount)
	}
	if strings.Contains(reqsG1[1].SystemText, "Q5 Composable Motion Primitives") {
		t.Fatalf("G1 must NOT inject Q5 primitive contracts")
	}
	if outG1.RetrievalTrace.VisualReferenceMode != "vision_images" || len(outG1.RetrievalTrace.AttachedVisualReferences) == 0 {
		t.Fatalf("G1 trace missing attached visual references: %+v", outG1.RetrievalTrace)
	}
	if outG1.RetrievalTrace.TaskRoutingEnabled {
		t.Fatalf("G1 must NOT require Q3 task routing to be enabled")
	}

	// G2: Q5 Primitives Only (visualRefs=false, q5Primitives=true)
	outG2, reqsG2 := runGroup("G2", GenerateInput{
		Prompt: basePrompt, AspectRatio: "16:9", DurationSec: 8, Language: "zh", Mode: "standard",
		ModelID: "mock-vision-model", Capabilities: visionCaps, EnableQ5Primitives: true,
	})
	if reqsG2[0].HasImageURL || reqsG2[1].HasImageURL {
		t.Fatalf("G2 must attach 0 visual reference images")
	}
	if !strings.Contains(reqsG2[1].SystemText, "Q5 Composable Motion Primitives") || !strings.Contains(reqsG2[1].SystemText, "stagedExplode") {
		t.Fatalf("G2 implementing prompt missing Q5 primitive contracts")
	}
	if len(outG2.RetrievalTrace.ReferencedPrimitivesCode) == 0 || outG2.RetrievalTrace.ReferencedPrimitivesCode[0] != "stagedExplode" {
		t.Fatalf("G2 L3 static code scan failed: %+v", outG2.RetrievalTrace.ReferencedPrimitivesCode)
	}

	// G3: Both Visual References + Q5 Primitives
	outG3, reqsG3 := runGroup("G3", GenerateInput{
		Prompt: basePrompt, AspectRatio: "16:9", DurationSec: 8, Language: "zh", Mode: "standard",
		ModelID: "mock-vision-model", Capabilities: visionCaps, EnableVisualReferences: true, EnableQ5Primitives: true,
	})
	if reqsG3[0].ImageCount < 1 || !strings.Contains(reqsG3[1].SystemText, "Q5 Composable Motion Primitives") {
		t.Fatalf("G3 must include both reference images and Q5 primitive contracts")
	}
	if len(outG3.RunReport.PromptFootprints) < 2 || outG3.RunReport.PromptFootprints[0].VisualRefImagesAttached < 1 {
		t.Fatalf("G3 PromptFootprints missing visual reference metrics: %+v", outG3.RunReport.PromptFootprints)
	}

	// Pure-Text Model Fallback: ZERO images sent, structured text guidance present
	outText, reqsText := runGroup("PureText-G1", GenerateInput{
		Prompt: basePrompt, AspectRatio: "16:9", DurationSec: 8, Language: "zh", Mode: "standard",
		ModelID: "mock-text-only", Capabilities: pureTextCaps, EnableVisualReferences: true,
	})
	if reqsText[0].HasImageURL || reqsText[1].HasImageURL {
		t.Fatalf("Pure-text model must NEVER receive image payloads")
	}
	if !strings.Contains(reqsText[0].SystemText, "Curated Visual Reference Guidance") {
		t.Fatalf("Pure-text fallback missing structured text reference guidance")
	}
	if outText.RetrievalTrace.VisualReferenceMode != "text_structured_fallback" {
		t.Fatalf("expected text_structured_fallback, got %q", outText.RetrievalTrace.VisualReferenceMode)
	}

	// Explicit unreviewed referenceIds MUST NOT bypass human review gate
	outBypass, reqsBypass := runGroup("ExplicitUnreviewed", GenerateInput{
		Prompt: basePrompt, AspectRatio: "16:9", DurationSec: 8, Language: "zh", Mode: "standard",
		ModelID: "mock-vision-model", Capabilities: visionCaps, EnableVisualReferences: true,
		ReferenceIDs: []string{"ref-papercraft-diorama", "ref-b01-optical-cutaway"},
	})
	if reqsBypass[0].HasImageURL || reqsBypass[1].HasImageURL {
		t.Fatalf("Explicit unreviewed referenceIds bypassed admission gate and attached images!")
	}
	if outBypass.RetrievalTrace.VisualReferenceMode != "no_admitted_reference_fallback" || len(outBypass.RetrievalTrace.RejectedVisualReferences) != 2 {
		t.Fatalf("expected 2 rejected unreviewed references, got %+v", outBypass.RetrievalTrace)
	}

	// Unmatched workType (miniature-diorama while C06 unreviewed) must NOT force unrelated reference
	outDiorama, reqsDiorama := runGroup("UnmatchedDiorama", GenerateInput{
		Prompt: "做一个立体纸艺微缩建筑场景动画", AspectRatio: "16:9", DurationSec: 8, Language: "zh", Mode: "standard",
		ModelID: "mock-vision-model", Capabilities: visionCaps, EnableVisualReferences: true,
	})
	if reqsDiorama[0].HasImageURL || outDiorama.RetrievalTrace.VisualReferenceMode != "no_admitted_reference_fallback" {
		t.Fatalf("diorama without admitted reference must honestly fall back without forcing unrelated case: %+v", outDiorama.RetrievalTrace)
	}
}

// TestQ5VisualReferenceGeminiProtocolRealAssetAttachment verifies end-to-end that:
// 1. Real curated visual references loaded from frontend/public/motion/references (and frontend/dist when present)
//    pass all 6 production admission gates including LF-normalized content SHA-256 verification.
// 2. The actual gemini.generate HTTP request payload sent to a mock Gemini upstream carries real
//    inlineData (mimeType + base64 JPEG bytes) for B02-01 (knowledge-explainer -> ref-b02-diagram-mechanism).
func TestQ5VisualReferenceGeminiProtocolRealAssetAttachment(t *testing.T) {
	roots := []struct {
		name     string
		relPath  string
		optional bool
	}{
		{name: "public", relPath: filepath.Join("..", "..", "..", "frontend", "public", "motion", "references"), optional: false},
		{name: "dist", relPath: filepath.Join("..", "..", "..", "frontend", "dist", "motion", "references"), optional: true},
	}

	b02Prompt := "做一个纸墨科普风格的知识图解动画，直观解释固态电池的工作原理和充放电过程"

	for _, rt := range roots {
		absRoot, err := filepath.Abs(rt.relPath)
		if err != nil {
			t.Fatalf("abs path %s: %v", rt.relPath, err)
		}
		if _, err := os.Stat(absRoot); err != nil {
			if rt.optional {
				t.Logf("skipping optional root %s (%s not present)", rt.name, absRoot)
				continue
			}
			t.Fatalf("required reference root missing: %s", absRoot)
		}

		t.Run(rt.name, func(t *testing.T) {
			var mu sync.Mutex
			type capturedGeminiReq struct {
				Path            string
				InlineDataCount int
				MimeTypes       []string
				MaxBase64Len    int
			}
			var captured []capturedGeminiReq

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var body struct {
					Contents []struct {
						Role  string `json:"role"`
						Parts []struct {
							Text       string `json:"text"`
							InlineData *struct {
								MimeType string `json:"mimeType"`
								Data     string `json:"data"`
							} `json:"inlineData"`
						} `json:"parts"`
					} `json:"contents"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode gemini request: %v", err)
				}
				rec := capturedGeminiReq{Path: r.URL.Path}
				for _, c := range body.Contents {
					for _, p := range c.Parts {
						if p.InlineData != nil {
							rec.InlineDataCount++
							rec.MimeTypes = append(rec.MimeTypes, p.InlineData.MimeType)
							if len(p.InlineData.Data) > rec.MaxBase64Len {
								rec.MaxBase64Len = len(p.InlineData.Data)
							}
						}
					}
				}
				mu.Lock()
				callIdx := len(captured)
				captured = append(captured, rec)
				mu.Unlock()

				reply := validMockSpecJSON
				if callIdx >= 1 {
					reply = validMockHTML
				}
				chunkPayload, _ := json.Marshal(map[string]any{
					"modelVersion": "gemini-4-neon",
					"candidates": []map[string]any{{
						"content":      map[string]any{"parts": []map[string]any{{"text": reply}}},
						"finishReason": "STOP",
					}},
					"usageMetadata": map[string]any{
						"promptTokenCount":     200,
						"candidatesTokenCount": 120,
						"totalTokenCount":      320,
					},
				})
				w.Header().Set("Content-Type", "text/event-stream")
				fmt.Fprintf(w, "data: %s\n\n", string(chunkPayload))
			}))
			defer srv.Close()

			orch := NewOrchestrator(skills.NewBuiltinRegistry())
			if err := orch.Resources().SetReferencesRoot(absRoot); err != nil {
				t.Fatalf("SetReferencesRoot(%s): %v", absRoot, err)
			}
			admitted := orch.Resources().ProductionVisualReferences()
			if len(admitted) != 6 {
				t.Fatalf("expected 6 admitted production visual references in %s, got %d", absRoot, len(admitted))
			}

			adapter := geminiadapter.NewGenerateAdapter(srv.Client())
			chCfg := protocol.ChannelConfig{
				BaseURL:     srv.URL,
				BaseURLMode: protocol.ModeRoot,
				APIKey:      "AIza-test",
			}
			callFn := func(ctx context.Context, req protocol.ChatRequest) (*protocol.ChatResult, error) {
				return adapter.StreamChat(ctx, chCfg, req, nil)
			}

			caps := ResolveModelCapabilities("gemini-4-neon", geminiadapter.ProtocolGenerate, nil)
			out, err := orch.Generate(context.Background(), GenerateInput{
				Prompt:                 b02Prompt,
				StylePreset:            "ink-knowledge",
				AspectRatio:            "16:9",
				DurationSec:            8,
				Language:               "zh",
				Mode:                   "standard",
				ModelID:                "gemini-4-neon",
				ProtocolType:           geminiadapter.ProtocolGenerate,
				Capabilities:           &caps,
				DisableTaskRouting:     true,
				EnableVisualReferences: true,
				EnableQ5Primitives:     false,
			}, callFn)
			if err != nil {
				t.Fatalf("Generate(gemini G1) error: %v", err)
			}
			if out.RetrievalTrace == nil {
				t.Fatalf("expected non-nil RetrievalTrace")
			}
			if out.RetrievalTrace.VisualReferenceMode != "vision_images" {
				t.Fatalf("expected VisualReferenceMode=vision_images, got %q", out.RetrievalTrace.VisualReferenceMode)
			}
			if len(out.RetrievalTrace.AttachedVisualReferences) < 1 {
				t.Fatalf("expected >=1 attached visual reference, got 0")
			}
			foundC02 := false
			for _, att := range out.RetrievalTrace.AttachedVisualReferences {
				if att.ReferenceID == "ref-b02-diagram-mechanism" && att.SHA256 != "" && att.Bytes > 0 {
					foundC02 = true
				}
			}
			if !foundC02 {
				t.Fatalf("expected ref-b02-diagram-mechanism with verified hashes, got %+v", out.RetrievalTrace.AttachedVisualReferences)
			}
			if len(captured) < 2 {
				t.Fatalf("expected >=2 Gemini HTTP calls (planning+implementing), got %d", len(captured))
			}
			for i, rec := range captured {
				if !strings.Contains(rec.Path, "gemini-4-neon:streamGenerateContent") {
					t.Errorf("call %d unexpected Gemini path: %s", i, rec.Path)
				}
				if rec.InlineDataCount < 1 || rec.MaxBase64Len < 1000 {
					t.Errorf("call %d missing real Gemini inlineData image payload: %+v", i, rec)
				}
			}
		})
	}
}
