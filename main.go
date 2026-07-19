package main

import (
	"log"
	"net/http"
	"time"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}

func newServer() http.Handler {
	hub := NewHub()
	go hub.Run()

	limiter := newRateLimiter()

	mux := http.NewServeMux()
	mux.Handle("/healthz", corsMiddleware(http.HandlerFunc(healthHandler)))
	mux.Handle("/events", corsMiddleware(eventsHandler(hub, limiter)))
	mux.Handle("/ws", corsMiddleware(wsHandler(hub)))
	return mux
}

func main() {
	server := &http.Server{
		Addr:              ":8080",
		Handler:           newServer(),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	log.Println("rt-analytics listening on :8080")
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
