# rt-analytics

Real-time analytics dashboard — Go backend (flagship portfolio project).

## Status

🚧 Deploy pipeline proven with a hello-world health endpoint. Real
ingest/aggregation/WebSocket work starts under its own spec + plan.

## Run locally

```bash
go run .
curl http://localhost:8080/healthz
```

## Test

```bash
go test ./...
```

## Deploy

Deployed to Fly.io on push to `main`.
