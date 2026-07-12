# rt-analytics

Real-time analytics dashboard — Go backend (flagship portfolio project).

## Status

🚧 Deploy pipeline proven with a hello-world health endpoint. Real
ingest/aggregation/WebSocket work starts under its own spec + plan.

## Run locally

Note: this machine has a parent `go.work` workspace file that excludes this repo; prefix Go commands with `GOWORK=off`.

```bash
GOWORK=off go run .
curl http://localhost:8080/healthz
```

## Test

```bash
GOWORK=off go test ./...
```

## Deploy

Deployed to Render (free tier) via the `render.yaml` Blueprint, auto-deploying
on push to `main` once the Render service is connected to this GitHub repo.
Note: free-tier services sleep after 15 minutes idle and wake on the next
request, so the first hit after a while may be slow.
