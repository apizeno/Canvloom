package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
}
