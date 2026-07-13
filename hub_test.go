package main

import (
	"sync"
	"testing"
	"time"
)

func TestHubTracksTotalAndByPath(t *testing.T) {
	h := NewHub()
	go h.Run()

	sub := h.Subscribe()
	<-sub // initial snapshot on subscribe

	h.PushEvent(Event{Path: "/", Timestamp: time.Now()})
	h.PushEvent(Event{Path: "/about", Timestamp: time.Now()})
	h.PushEvent(Event{Path: "/", Timestamp: time.Now()})

	var snap Snapshot
	for i := 0; i < 3; i++ {
		snap = <-sub
	}

	if snap.TotalToday != 3 {
		t.Fatalf("expected TotalToday=3, got %d", snap.TotalToday)
	}
	if snap.ByPath["/"] != 2 {
		t.Fatalf("expected ByPath[/]=2, got %d", snap.ByPath["/"])
	}
	if snap.ByPath["/about"] != 1 {
		t.Fatalf("expected ByPath[/about]=1, got %d", snap.ByPath["/about"])
	}
}

func TestHubRecentCapsAt20(t *testing.T) {
	h := NewHub()
	go h.Run()

	sub := h.Subscribe()
	<-sub

	for i := 0; i < 25; i++ {
		h.PushEvent(Event{Path: "/", Timestamp: time.Now()})
	}

	var snap Snapshot
	for i := 0; i < 25; i++ {
		snap = <-sub
	}

	if len(snap.Recent) != 20 {
		t.Fatalf("expected Recent capped at 20, got %d", len(snap.Recent))
	}
}

func TestHubConcurrentPushesDontRace(t *testing.T) {
	h := NewHub()
	go h.Run()

	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			h.PushEvent(Event{Path: "/", Timestamp: time.Now()})
		}()
	}
	wg.Wait()

	snap := h.Snapshot()
	if snap.TotalToday != 50 {
		t.Fatalf("expected TotalToday=50, got %d", snap.TotalToday)
	}
}

func TestPruneActiveDropsOldTimestamps(t *testing.T) {
	now := time.Now()
	ts := []time.Time{
		now.Add(-90 * time.Second),
		now.Add(-70 * time.Second),
		now.Add(-30 * time.Second),
		now.Add(-10 * time.Second),
	}
	got := pruneActive(ts, now)
	if len(got) != 2 {
		t.Fatalf("expected 2 timestamps within the active window, got %d", len(got))
	}
}

func TestHubBroadcastsIndependentSnapshotsToMultipleSubscribers(t *testing.T) {
	h := NewHub()
	go h.Run()

	subA := h.Subscribe()
	<-subA // initial snapshot
	subB := h.Subscribe()
	<-subB // initial snapshot

	h.PushEvent(Event{Path: "/", Timestamp: time.Now()})

	snapA := <-subA
	snapB := <-subB

	if snapA.TotalToday != 1 || snapB.TotalToday != 1 {
		t.Fatalf("expected both subscribers to see TotalToday=1, got A=%d B=%d", snapA.TotalToday, snapB.TotalToday)
	}

	// Mutating one subscriber's received map must not affect the other's.
	snapA.ByPath["/injected"] = 999
	if _, ok := snapB.ByPath["/injected"]; ok {
		t.Fatal("expected snapshots handed to different subscribers to be independent copies, but mutation leaked across subscribers")
	}
}
