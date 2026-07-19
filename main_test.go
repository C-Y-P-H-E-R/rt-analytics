package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthHandler(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	newServer().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	want := `{"status":"ok"}`
	got := rec.Body.String()
	if got != want {
		t.Fatalf("expected body %q, got %q", want, got)
	}
}

func TestServerRoutesEventsWithCORS(t *testing.T) {
	server := newServer()

	req := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(`{"path":"/"}`))
	req.Header.Set("Origin", "https://portfolio-site-gold-alpha.vercel.app")
	rec := httptest.NewRecorder()

	server.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://portfolio-site-gold-alpha.vercel.app" {
		t.Fatalf("expected CORS header to echo allowed origin, got %q", got)
	}
}

func TestServerOmitsCORSForDisallowedOrigin(t *testing.T) {
	server := newServer()

	req := httptest.NewRequest(http.MethodPost, "/events", strings.NewReader(`{"path":"/"}`))
	req.Header.Set("Origin", "https://evil.example.com")
	rec := httptest.NewRecorder()

	server.ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected no CORS header for disallowed origin, got %q", got)
	}
}

func TestHealthzHasCORS(t *testing.T) {
	req := httptest.NewRequest("GET", "/healthz", nil)
	req.Header.Set("Origin", "https://portfolio-site-gold-alpha.vercel.app")
	rec := httptest.NewRecorder()
	newServer().ServeHTTP(rec, req)
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://portfolio-site-gold-alpha.vercel.app" {
		t.Fatalf("expected CORS header to echo allowed origin on /healthz, got %q", got)
	}
}
