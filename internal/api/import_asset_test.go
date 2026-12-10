package api

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/apizeno/Canvloom/internal/config"
	"github.com/apizeno/Canvloom/internal/credential"
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

// Minimal valid 1x1 transparent PNG
var tinyPNG = []byte{
	0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
	0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4,
	0x89, 0x00, 0x00, 0x00, 0x0A, 0x49, 0x44, 0x41,
	0x54, 0x78, 0x9C, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0D, 0x0A, 0x2D, 0xB4, 0x00,
	0x00, 0x00, 0x00, 0x49, 0x45, 0x4E, 0x44, 0xAE,
	0x42, 0x60, 0x82,
}

func setupImportTestRouter(t *testing.T) http.Handler {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	db, err := sqlite.Open(ctx, filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate db: %v", err)
	}

	creds, err := credential.NewStore(db, "", "unit-test-master-key")
	if err != nil {
		t.Fatalf("cred store: %v", err)
	}
	return NewRouter(config.Config{
		Env:       "test",
		AssetsDir: filepath.Join(dir, "assets"),
	}, db, creds, nil)
}

func TestImportAsset_DataURIAndRawBase64AndSSRF(t *testing.T) {
	r := setupImportTestRouter(t)
	b64 := base64.StdEncoding.EncodeToString(tinyPNG)

	// 1. Data URI import succeeds
	body1, _ := json.Marshal(map[string]string{
		"source":   "data:image/png;base64," + b64,
		"fileName": "pixel.png",
	})
	req1 := httptest.NewRequest(http.MethodPost, "/api/v1/assets/import", bytes.NewReader(body1))
	req1.Header.Set("Content-Type", "application/json")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)
	if w1.Code != http.StatusCreated {
		t.Fatalf("data URI import expected 201, got %d: %s", w1.Code, w1.Body.String())
	}

	// 2. Raw Base64 PNG import succeeds
	body2, _ := json.Marshal(map[string]string{
		"source": b64,
	})
	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/assets/import", bytes.NewReader(body2))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusCreated {
		t.Fatalf("raw base64 import expected 201, got %d: %s", w2.Code, w2.Body.String())
	}

	// 3. Loopback SSRF URL is blocked
	body3, _ := json.Marshal(map[string]string{
		"source": "http://127.0.0.1:8080/internal.png",
	})
	req3 := httptest.NewRequest(http.MethodPost, "/api/v1/assets/import", bytes.NewReader(body3))
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != http.StatusBadRequest {
		t.Fatalf("SSRF loopback expected 400, got %d: %s", w3.Code, w3.Body.String())
	}

	// 4. Non-image base64 is rejected
	body4, _ := json.Marshal(map[string]string{
		"source": base64.StdEncoding.EncodeToString([]byte("hello plain text")),
	})
	req4 := httptest.NewRequest(http.MethodPost, "/api/v1/assets/import", bytes.NewReader(body4))
	req4.Header.Set("Content-Type", "application/json")
	w4 := httptest.NewRecorder()
	r.ServeHTTP(w4, req4)
	if w4.Code != http.StatusBadRequest {
		t.Fatalf("non-image base64 expected 400, got %d: %s", w4.Code, w4.Body.String())
	}
}
