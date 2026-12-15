package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	routes, err := ParseRules(strings.NewReader("[classify]\nprefix = classify:\nhandler = classify\n"))
	if err != nil {
		t.Fatalf("ParseRules: %v", err)
	}
	return newHandler(NewRouter(routes), &strings.Builder{})
}

func TestHealthz(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestHandler(t).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("code = %d, want 200", rec.Code)
	}
	if strings.TrimSpace(rec.Body.String()) != "ok" {
		t.Fatalf("body = %q, want ok", rec.Body.String())
	}
}

func TestRouteRejectsGet(t *testing.T) {
	rec := httptest.NewRecorder()
	newTestHandler(t).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/route", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("code = %d, want 405", rec.Code)
	}
}

func TestRouteUnknownPrefix(t *testing.T) {
	rec := httptest.NewRecorder()
	body := strings.NewReader(`{"prompt":"translate: hello"}`)
	newTestHandler(t).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/route", body))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("code = %d, want 404", rec.Code)
	}
}
