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
	"github.com/apizeno/Canvloom/internal/storage/sqlite"
)

func setupTestRouter(t *testing.T) http.Handler {
	t.Helper()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	if err := sqlite.Migrate(ctx, db); err != nil {
		t.Fatalf("migrate sqlite: %v", err)
	}

	creds, err := credential.NewStore(db, "", "unit-test-master-key")
	if err != nil {
		t.Fatalf("init credential store: %v", err)
	}

	t.Setenv("CANVLOOM_DATA_DIR", t.TempDir())
	return NewRouter(config.Load(), db, creds, nil)
}

func TestHealthEndpoint(t *testing.T) {
	router := setupTestRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var payload map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload["status"] != "ok" || payload["service"] != "canvloom" {
		t.Fatalf("unexpected payload: %+v", payload)
	}
}

func TestProviderNeverLeaksPlaintextKey(t *testing.T) {
	router := setupTestRouter(t)
	secret := "sk-super-secret-value-9988"

	body := bytes.NewBufferString(`{
		"name": "Demo OpenAI",
		"baseUrl": "https://api.openai.com",
		"apiKey": "` + secret + `",
		"channels": [{"protocolType":"openai.chat","baseUrlMode":"root"}]
	}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/providers", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), secret) {
		t.Fatal("API response leaked plaintext API key!")
	}
	if !strings.Contains(rec.Body.String(), "https://api.openai.com/v1/chat/completions") {
		t.Fatalf("expected resolved finalUrl in response, got: %s", rec.Body.String())
	}
}

func TestProjectAutoSeedAndCanvasSave(t *testing.T) {
	router := setupTestRouter(t)

	// List auto-seeds default project.
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/projects", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var listResp struct {
		Projects []struct {
			ID            string `json:"id"`
			CanvasVersion int    `json:"canvasVersion"`
		} `json:"projects"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("decode projects: %v", err)
	}
	if len(listResp.Projects) != 1 {
		t.Fatalf("expected 1 seeded project, got %d", len(listResp.Projects))
	}

	proj := listResp.Projects[0]
	saveBody := bytes.NewBufferString(`{"canvasVersion":1,"canvas":{"schemaVersion":"0.1","nodes":[],"edges":[],"viewport":{"x":10,"y":20,"zoom":1}}}`)
	saveReq := httptest.NewRequest(http.MethodPut, "/api/v1/projects/"+proj.ID+"/canvas", saveBody)
	saveReq.Header.Set("Content-Type", "application/json")
	saveRec := httptest.NewRecorder()
	router.ServeHTTP(saveRec, saveReq)

	if saveRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on save, got %d: %s", saveRec.Code, saveRec.Body.String())
	}
}
