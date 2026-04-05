# chat-redis-pubsub

A simple real time chat using WebSockets, Go, and Redis Pub/Sub.

## Architecture

```
Browser → WebSocket → Go Server → Redis Publish
                                       ↓
Browser ← WebSocket ← Go Server ← Redis Subscribe
```

Each message is published to a Redis channel. The subscriber picks it up and broadcasts to all connected WebSocket clients. This allows multiple server instances to share messages.

## Stack

- **Backend** — Go, gorilla/websocket, go-chi, go-redis
- **Frontend** — React + Vite
- **Broker** — Redis

## Run

```bash
# Redis
docker compose up -d

# Backend
go run ./cmd/server/

# Frontend
cd web && npm run dev
```

Open `http://localhost:5173`, enter a name, and open a second tab to test.
