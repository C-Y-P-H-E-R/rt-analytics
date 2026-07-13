package main

import "time"

type Event struct {
	Path      string    `json:"path"`
	Referrer  string    `json:"referrer"`
	Timestamp time.Time `json:"timestamp"`
}

type Snapshot struct {
	TotalToday int            `json:"totalToday"`
	ActiveNow  int            `json:"activeNow"`
	ByPath     map[string]int `json:"byPath"`
	Recent     []Event        `json:"recent"`
}

const (
	activeWindow = 60 * time.Second
	recentMaxLen = 20
	tickInterval = 5 * time.Second
)

type Hub struct {
	events      chan Event
	subscribe   chan chan Snapshot
	unsubscribe chan chan Snapshot
	snapshotReq chan chan Snapshot
}

func NewHub() *Hub {
	return &Hub{
		events:      make(chan Event),
		subscribe:   make(chan chan Snapshot),
		unsubscribe: make(chan chan Snapshot),
		snapshotReq: make(chan chan Snapshot),
	}
}

func (h *Hub) Run() {
	var (
		day        = today()
		totalToday int
		byPath     = make(map[string]int)
		recent     []Event
		active     []time.Time
		clients    = make(map[chan Snapshot]bool)
	)

	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()

	rollDayIfNeeded := func() {
		if today() != day {
			day = today()
			totalToday = 0
			byPath = make(map[string]int)
		}
	}

	broadcast := func() {
		snap := buildSnapshot(totalToday, byPath, recent, active)
		for c := range clients {
			select {
			case c <- snap:
			default:
			}
		}
	}

	for {
		select {
		case e := <-h.events:
			rollDayIfNeeded()
			totalToday++
			byPath[e.Path]++
			recent = append(recent, e)
			if len(recent) > recentMaxLen {
				recent = recent[len(recent)-recentMaxLen:]
			}
			active = append(active, time.Now())
			broadcast()

		case <-ticker.C:
			rollDayIfNeeded()
			active = pruneActive(active, time.Now())
			broadcast()

		case c := <-h.subscribe:
			clients[c] = true
			c <- buildSnapshot(totalToday, byPath, recent, active)

		case c := <-h.unsubscribe:
			delete(clients, c)

		case c := <-h.snapshotReq:
			c <- buildSnapshot(totalToday, byPath, recent, active)
		}
	}
}

func (h *Hub) PushEvent(e Event) {
	h.events <- e
}

func (h *Hub) Subscribe() chan Snapshot {
	c := make(chan Snapshot, 1)
	h.subscribe <- c
	return c
}

func (h *Hub) Unsubscribe(c chan Snapshot) {
	h.unsubscribe <- c
}

func (h *Hub) Snapshot() Snapshot {
	c := make(chan Snapshot, 1)
	h.snapshotReq <- c
	return <-c
}

func today() string {
	return time.Now().UTC().Format("2006-01-02")
}

func pruneActive(ts []time.Time, now time.Time) []time.Time {
	cutoff := now.Add(-activeWindow)
	i := 0
	for i < len(ts) && ts[i].Before(cutoff) {
		i++
	}
	return ts[i:]
}

func buildSnapshot(totalToday int, byPath map[string]int, recent []Event, active []time.Time) Snapshot {
	byPathCopy := make(map[string]int, len(byPath))
	for k, v := range byPath {
		byPathCopy[k] = v
	}
	recentCopy := make([]Event, len(recent))
	copy(recentCopy, recent)
	return Snapshot{
		TotalToday: totalToday,
		ActiveNow:  len(active),
		ByPath:     byPathCopy,
		Recent:     recentCopy,
	}
}
