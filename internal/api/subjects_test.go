package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSubjectsCRUDAndComposeCapabilities(t *testing.T) {
	r := setupImportTestRouter(t)

	// 1. Create subject
	body, _ := json.Marshal(map[string]string{
		"name":        "咖啡瓶",
		"kind":        "product",
		"description": "磨砂琥珀色玻璃瓶，金色瓶盖",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/subjects", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create subject expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var created struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &created)
	if created.ID == "" || created.Name != "咖啡瓶" {
		t.Fatalf("unexpected created subject: %+v", created)
	}

	// 2. List subjects
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/subjects", nil)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("list subjects expected 200, got %d", w2.Code)
	}

	// 3. Delete subject
	req3 := httptest.NewRequest(http.MethodDelete, "/api/v1/subjects/"+created.ID, nil)
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)
	if w3.Code != http.StatusNoContent {
		t.Fatalf("delete subject expected 204, got %d", w3.Code)
	}

	// 4. Compose capabilities check
	req4 := httptest.NewRequest(http.MethodGet, "/api/v1/compose/capabilities", nil)
	w4 := httptest.NewRecorder()
	r.ServeHTTP(w4, req4)
	if w4.Code != http.StatusOK {
		t.Fatalf("compose capabilities expected 200, got %d", w4.Code)
	}
}
