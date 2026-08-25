package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	handleHealth(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestFitEndpoint(t *testing.T) {
	body := `[42.5, 47.0, 51.2, 55.0, 48.3, 60.1, 44.0, 53.7, 46.8, 49.5]`
	req := httptest.NewRequest(http.MethodPost, "/api/fit", strings.NewReader(body))
	w := httptest.NewRecorder()
	handleFit(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "b") {
		t.Fatalf("expected b in response, got %s", w.Body.String())
	}
}

func TestFitInvalidBody(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/fit", strings.NewReader(`{bad`))
	w := httptest.NewRecorder()
	handleFit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestFitMethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/fit", nil)
	w := httptest.NewRecorder()
	handleFit(w, req)
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", w.Code)
	}
}

func TestCompareEndpoint(t *testing.T) {
	body := `{"a":[42.5,47.0,51.2,55.0,48.3,60.1,44.0,53.7,46.8,49.5],"b":[62.5,67.0,71.2,75.0,68.3,80.1,64.0,73.7,66.8,69.5]}`
	req := httptest.NewRequest(http.MethodPost, "/api/compare", strings.NewReader(body))
	w := httptest.NewRecorder()
	handleCompare(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "direction") {
		t.Fatalf("expected direction in response, got %s", w.Body.String())
	}
}
