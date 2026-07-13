package main

import (
	"net/http"

	"nhooyr.io/websocket"
	"nhooyr.io/websocket/wsjson"
)

func wsHandler(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			OriginPatterns: []string{
				"portfolio-site-gold-alpha.vercel.app",
				"localhost:3000",
			},
		})
		if err != nil {
			return
		}
		defer conn.CloseNow()

		ctx := conn.CloseRead(r.Context())
		sub := hub.Subscribe()
		defer hub.Unsubscribe(sub)

		for {
			select {
			case snap := <-sub:
				if err := wsjson.Write(ctx, conn, snap); err != nil {
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}
}
