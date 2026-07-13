package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestEventsHandlerAcceptsValidPost(t *testing.T) {
	hub := NewHub()
	go hub.Run()
	sub := hub.Subscribe()
	<-sub // initial snapshot

	limiter := newRateLimiter()
	handler := eventsHandler(hub, limiter)

	body, _ := json.Marshal(map[string]string{
		"path":      "/about",
		"referrer":  "",
		"timestamp": "2026-07-13T12:00:00Z",
	})
	req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	handler(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d", rec.Code)
	}

	snap := <-sub
	if snap.ByPath["/about"] != 1 {
		t.Fatalf("expected ByPath[/about]=1, got %d", snap.ByPath["/about"])
	}
}

func TestEventsHandlerRejectsMissingPath(t *testing.T) {
	hub := NewHub()
	go hub.Run()
	limiter := newRateLimiter()
	handler := eventsHandler(hub, limiter)

	body, _ := json.Marshal(map[string]string{"path": ""})
	req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	handler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestEventsHandlerRejectsMalformedBody(t *testing.T) {
	hub := NewHub()
	go hub.Run()
	limiter := newRateLimiter()
	handler := eventsHandler(hub, limiter)

	req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewReader([]byte("not json")))
	rec := httptest.NewRecorder()

	handler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestEventsHandlerRateLimitsBurst(t *testing.T) {
	hub := NewHub()
	go hub.Run()
	limiter := newRateLimiter()
	handler := eventsHandler(hub, limiter)

	body, _ := json.Marshal(map[string]string{"path": "/"})
	rejected := false
	for i := 0; i < rateLimitBurst+5; i++ {
		req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewReader(body))
		req.RemoteAddr = "203.0.113.1:12345"
		rec := httptest.NewRecorder()
		handler(rec, req)
		if rec.Code == http.StatusTooManyRequests {
			rejected = true
			break
		}
	}

	if !rejected {
		t.Fatal("expected rate limit to trip within burst+5 requests")
	}
}
