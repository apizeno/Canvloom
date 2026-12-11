package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/apizeno/Canvloom/internal/motion/critic"
)

func TestNormalizeMotionHTML(t *testing.T) {
	raw := "Here is your animation:\n```html\n<!doctype html>\n<html><head><script src=\"https://cdnjs.cloudflare.com/ajax/libs/gsap/3.12.5/gsap.min.js\"></script></head><body><div>OK</div></body></html>\n```"
	got := normalizeMotionHTML(raw)
	if !strings.HasPrefix(got, "<!doctype html>") {
		t.Fatalf("expected doctype prefix, got %q", got)
	}
	if strings.Contains(got, "cdnjs.cloudflare.com") {
		t.Fatalf("expected CDN gsap URL to be rewritten to local runtime, got %q", got)
	}
	if !strings.Contains(got, `src="/motion/gsap.min.js"`) {
		t.Fatalf("expected local /motion/gsap.min.js script tag, got %q", got)
	}
}

func TestMotionEndpointsValidation(t *testing.T) {
	r := setupTestRouter(t)

	// Missing prompt should return 400
	req := httptest.NewRequest(http.MethodPost, "/api/v1/motion/generate", bytes.NewBufferString(`{"prompt":""}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty prompt, got %d: %s", w.Code, w.Body.String())
	}

	// Missing instruction / currentHtml on refine should return 400
	body, _ := json.Marshal(map[string]any{"currentHtml": "<html></html>", "instruction": ""})
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/motion/refine", bytes.NewReader(body))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty instruction, got %d: %s", w2.Code, w2.Body.String())
	}

	// Capabilities endpoint should return 200 with ffmpegAvailable boolean
	req3 := httptest.NewRequest(http.MethodGet, "/api/v1/motion/capabilities", nil)
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != http.StatusOK {
		t.Fatalf("expected 200 for motion capabilities, got %d: %s", w3.Code, w3.Body.String())
	}
}

func TestDecodeDataURLFrame(t *testing.T) {
	ext, b, err := decodeDataURLFrame("data:image/png;base64,aGVsbG8=")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ext != "png" || string(b) != "hello" {
		t.Fatalf("unexpected decode result: ext=%q data=%q", ext, string(b))
	}
}

func TestParseCritiqueJSON(t *testing.T) {
	raw := "```json\n{\"passed\":false,\"summary\":\"Title clipped\",\"issues\":[\"Headline overlaps badge\"],\"fixedHtml\":\"<!doctype html><html><body>Fixed</body></html>\"}\n```"
	tech := critic.TechnicalReport{Passed: true, Score: 100}
	res, err := critic.ParseAndValidateCritique(raw, tech, "en", critic.DefaultPassThreshold)
	if err != nil {
		t.Fatalf("ParseAndValidateCritique error: %v", err)
	}
	if res.Passed || len(res.Issues) != 1 || !strings.Contains(res.FixedHTML, "Fixed") {
		t.Fatalf("unexpected critique result: %+v", res)
	}
}
