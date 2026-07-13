package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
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

func TestClientIPUsesLastForwardedForEntry(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/events", nil)
	req.Header.Set("X-Forwarded-For", "203.0.113.5, 198.51.100.9")
	req.RemoteAddr = "127.0.0.1:9999"

	got := clientIP(req)
	if got != "198.51.100.9" {
		t.Fatalf("expected last XFF entry as trusted client IP, got %q", got)
	}
}

func TestClientIPFallsBackToRemoteAddrWithoutPort(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/events", nil)
	req.RemoteAddr = "203.0.113.1:54321"

	got := clientIP(req)
	if got != "203.0.113.1" {
		t.Fatalf("expected RemoteAddr host without port, got %q", got)
	}
}

func TestRateLimiterEvictsStaleEntries(t *testing.T) {
	rl := newRateLimiter()
	rl.buckets["stale-key"] = &bucket{tokens: 5, lastSeen: time.Now().Add(-10 * time.Minute)}
	rl.lastCleanup = time.Now().Add(-2 * time.Minute)

	rl.allow("fresh-key")

	if _, exists := rl.buckets["stale-key"]; exists {
		t.Fatal("expected stale bucket to be evicted after cleanup interval elapsed")
	}
}

func TestEventsHandlerRejectsOversizedBody(t *testing.T) {
	hub := NewHub()
	go hub.Run()
	limiter := newRateLimiter()
	handler := eventsHandler(hub, limiter)

	oversized := make([]byte, maxBodyBytes+1024)
	for i := range oversized {
		oversized[i] = 'a'
	}
	req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewReader(oversized))
	rec := httptest.NewRecorder()

	handler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for oversized body, got %d", rec.Code)
	}
}

func TestEventsHandlerRejectsOverlongPath(t *testing.T) {
	hub := NewHub()
	go hub.Run()
	limiter := newRateLimiter()
	handler := eventsHandler(hub, limiter)

	longPath := make([]byte, maxPathLen+1)
	for i := range longPath {
		longPath[i] = 'a'
	}
	body, _ := json.Marshal(map[string]string{"path": string(longPath)})
	req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	handler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for overlong path, got %d", rec.Code)
	}
}
