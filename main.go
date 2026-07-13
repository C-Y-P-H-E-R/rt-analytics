package main

import (
	"log"
	"net/http"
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
	mux.HandleFunc("/healthz", healthHandler)
	mux.Handle("/events", corsMiddleware(eventsHandler(hub, limiter)))
	mux.Handle("/ws", corsMiddleware(wsHandler(hub)))
	return mux
}

func main() {
	log.Println("rt-analytics listening on :8080")
	if err := http.ListenAndServe(":8080", newServer()); err != nil {
		log.Fatal(err)
	}
}
