package main

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type eventPayload struct {
	Path      string    `json:"path"`
	Referrer  string    `json:"referrer"`
	Timestamp time.Time `json:"timestamp"`
}

const (
	rateLimitPerSecond = 10
	rateLimitBurst     = 20
	bucketTTL          = 5 * time.Minute
	cleanupInterval    = 1 * time.Minute
	maxBodyBytes       = 4 << 10
	maxPathLen         = 512
)

type bucket struct {
	tokens   float64
	lastSeen time.Time
}

type rateLimiter struct {
	mu          sync.Mutex
	buckets     map[string]*bucket
	lastCleanup time.Time
}

func newRateLimiter() *rateLimiter {
	return &rateLimiter{
		buckets:     make(map[string]*bucket),
		lastCleanup: time.Now(),
	}
}

func (rl *rateLimiter) allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()

	if now.Sub(rl.lastCleanup) > cleanupInterval {
		for k, b := range rl.buckets {
			if now.Sub(b.lastSeen) > bucketTTL {
				delete(rl.buckets, k)
			}
		}
		rl.lastCleanup = now
	}

	b, ok := rl.buckets[key]
	if !ok {
		b = &bucket{tokens: rateLimitBurst, lastSeen: now}
		rl.buckets[key] = b
	}

	elapsed := now.Sub(b.lastSeen).Seconds()
	b.tokens += elapsed * rateLimitPerSecond
	if b.tokens > rateLimitBurst {
		b.tokens = rateLimitBurst
	}
	b.lastSeen = now

	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func eventsHandler(hub *Hub, limiter *rateLimiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if !limiter.allow(clientIP(r)) {
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

		var payload eventPayload
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "invalid body", http.StatusBadRequest)
			return
		}
		if payload.Path == "" {
			http.Error(w, "path is required", http.StatusBadRequest)
			return
		}
		if len(payload.Path) > maxPathLen {
			http.Error(w, "path too long", http.StatusBadRequest)
			return
		}
		if payload.Timestamp.IsZero() {
			payload.Timestamp = time.Now()
		}

		hub.PushEvent(Event{
			Path:      payload.Path,
			Referrer:  payload.Referrer,
			Timestamp: payload.Timestamp,
		})

		w.WriteHeader(http.StatusAccepted)
	}
}

// Trusts only the last X-Forwarded-For entry, which is safe as long as this
// service is reachable only via Render's edge — Render appends the real
// client IP as the final hop and never clears a client-supplied header, so
// anything left of that entry is attacker-controlled. Re-verify this
// assumption if the service is ever exposed through a different proxy/LB.
func clientIP(r *http.Request) string {
	if fwd := r.Header.Get("X-Forwarded-For"); fwd != "" {
		parts := strings.Split(fwd, ",")
		last := strings.TrimSpace(parts[len(parts)-1])
		if last != "" {
			return last
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
