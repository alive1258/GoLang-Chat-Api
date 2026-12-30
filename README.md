# Real-Time Chat API

Production-ready Go chat backend with JWT auth, WebSocket messaging, PostgreSQL persistence, and Redis pub/sub for multi-instance scaling.

## Features

- JWT authentication (register/login)
- Rooms & membership
- Real-time WebSocket messaging
- PostgreSQL message history
- Redis cross-instance broadcasting
- Graceful shutdown
- Dockerized

## Quick start

```bash
cp .env.example .env
docker compose up -d --build
```
