package main

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"nhooyr.io/websocket"
	"nhooyr.io/websocket/wsjson"
)

func TestWSHandlerSendsInitialSnapshot(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	server := httptest.NewServer(wsHandler(hub))
	defer server.Close()

	wsURL := "ws" + server.URL[len("http"):]
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	defer conn.CloseNow()

	var snap Snapshot
	if err := wsjson.Read(ctx, conn, &snap); err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if snap.TotalToday != 0 {
		t.Fatalf("expected initial TotalToday=0, got %d", snap.TotalToday)
	}
}

func TestWSHandlerBroadcastsNewEvent(t *testing.T) {
	hub := NewHub()
	go hub.Run()

	server := httptest.NewServer(wsHandler(hub))
	defer server.Close()

	wsURL := "ws" + server.URL[len("http"):]
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	conn, _, err := websocket.Dial(ctx, wsURL, nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	defer conn.CloseNow()

	var initial Snapshot
	if err := wsjson.Read(ctx, conn, &initial); err != nil {
		t.Fatalf("initial read failed: %v", err)
	}

	hub.PushEvent(Event{Path: "/", Timestamp: time.Now()})

	var updated Snapshot
	if err := wsjson.Read(ctx, conn, &updated); err != nil {
		t.Fatalf("update read failed: %v", err)
	}
	if updated.TotalToday != 1 {
		t.Fatalf("expected TotalToday=1 after push, got %d", updated.TotalToday)
	}
}
