# Hasu POS

MVP Point of Sale system (KiotViet-style) — offline-first PWA with multi-branch support.

## Tech Stack

| Layer    | Technology                      |
| -------- | ------------------------------- |
| Frontend | React + TypeScript + Vite (PWA) |
| Backend  | Go (Chi router)                 |
| Database | PostgreSQL 16                   |
| Cache    | Redis 7                         |
| Infra    | Docker + Docker Compose         |

## Quick Start

```bash
# Start all services (Postgres, Redis, API, Web)
docker compose up -d

# Or run services individually for development:

# Backend (with hot-reload)
cd backend && air

# Frontend
cd web && npm run dev
```

## Services

| Service  | URL                          | Description      |
| -------- | ---------------------------- | ---------------- |
| Web      | http://localhost:5173        | React PWA        |
| API      | http://localhost:8080        | Go REST API      |
| Health   | http://localhost:8080/health | API health check |
| Postgres | localhost:5432               | Database         |
| Redis    | localhost:6379               | Cache/Session    |

## Project Structure

```
Hasu_POS/
├── backend/           # Go API server
│   ├── cmd/api/       # Entry point
│   ├── internal/      # Domain packages
│   ├── migrations/    # SQL migrations
│   └── Dockerfile
├── web/               # React PWA
│   ├── src/           # App source
│   ├── vite.config.ts
│   └── Dockerfile
├── docker-compose.yml
└── README.md
```

## Environment Variables

| Variable     | Default                                                            | Description     |
| ------------ | ------------------------------------------------------------------ | --------------- |
| DATABASE_URL | postgres://hasu:hasu_secret@postgres:5432/hasu_pos?sslmode=disable | Postgres DSN    |
| REDIS_URL    | redis://redis:6379                                                 | Redis URL       |
| JWT_SECRET   | dev-secret-change-in-prod                                          | JWT signing key |
| PORT         | 8080                                                               | API listen port |
