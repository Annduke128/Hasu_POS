# AGENTS.md — Hasu POS

> Codebase guide for AI agents and new developers.

## Architecture

Mono-repo with two services:

```
Hasu_POS/
├── backend/              # Go REST API (Chi router)
│   ├── cmd/api/          # API server entrypoint
│   ├── cmd/seed/         # Seed data CLI
│   ├── internal/         # Domain packages (12 modules)
│   └── migrations/       # SQL migrations (8 pairs)
├── web/                  # React + TypeScript + Vite PWA
│   └── src/              # App source (17 directories, 46 files)
├── docker-compose.yml    # Postgres 16 + Redis 7 + API + Web
└── README.md
```

| Layer    | Stack                                     |
| -------- | ----------------------------------------- |
| Frontend | React 19 + TypeScript (strict) + Vite 6   |
| Backend  | Go 1.23 + Chi v5 router                   |
| Database | PostgreSQL 16                             |
| Cache    | Redis 7 (JWT blacklist, token management) |
| PWA      | vite-plugin-pwa + Workbox                 |
| Offline  | Dexie (IndexedDB wrapper)                 |

---

## Commands

### Backend

```bash
cd backend
go build ./...            # Build all
go vet ./...              # Static analysis
go run cmd/api/main.go    # Run API server
go run cmd/seed/main.go   # Seed test data
air                       # Hot-reload (dev)
```

### Frontend

```bash
cd web
npm install               # Install deps
npm run dev               # Dev server (port 5173)
npm run build             # Production build (tsc + vite)
npm run lint              # ESLint
npx tsc -b --noEmit       # Type check only
```

### Docker

```bash
docker compose up -d      # Start all services
docker compose down       # Stop
docker compose logs -f    # Follow logs
```

---

## Backend Modules (`backend/internal/`)

| Package      | Purpose                                                 | Key Files                         |
| ------------ | ------------------------------------------------------- | --------------------------------- |
| `auth`       | JWT login/refresh/logout, password hashing              | handler.go, service.go, models.go |
| `catalog`    | Products CRUD, barcode lookup, branch pricing           | handler.go, service.go, models.go |
| `conflicts`  | SKU conflict detection + resolution (HQ)                | handler.go, service.go, models.go |
| `db`         | PostgreSQL pool + migration runner                      | postgres.go, migrate.go           |
| `einvoice`   | E-invoice preview/generation                            | handler.go, service.go, models.go |
| `inventory`  | Stock levels, adjustments, bulk import, negative stock  | handler.go, service.go, models.go |
| `middleware` | JWT auth, RBAC, branch isolation, CORS, API key         | auth.go, rbac.go                  |
| `orders`     | Create/get/list orders, numbering, stock decrement      | handler.go, service.go, models.go |
| `promotions` | CRUD promotions, promo rules, calculate discounts       | handler.go, service.go, models.go |
| `redis`      | Redis client wrapper                                    | client.go                         |
| `reports`    | Sales reports, consolidated, negative stock, CSV export | handler.go, service.go, models.go |
| `returns`    | Create/get/list returns, promo recalc, stock restore    | handler.go, service.go, models.go |
| `sync`       | Push/pull sync engine, queue management, retry          | handler.go, service.go, models.go |

---

## Frontend Modules (`web/src/`)

| Directory     | Purpose                                                        |
| ------------- | -------------------------------------------------------------- |
| `app/`        | Router, Layout (sidebar), AuthGuard, entry point               |
| `auth/`       | LoginPage, ForgotPasswordPage                                  |
| `pos/`        | POS page: product search, cart, payment, receipt print         |
| `returns/`    | Returns: order lookup, item selector, history, detail dialog   |
| `inventory/`  | Stock list, adjust stock form, bulk import, adjustment history |
| `hq/`         | HQ Dashboard, Products, Conflicts, Promotions, Reports, Export |
| `sync/`       | SyncService, SyncStatusBar (online/offline indicator)          |
| `printing/`   | ReceiptTemplate (browser print)                                |
| `offline/`    | Dexie database (IndexedDB), offline order queue                |
| `shared/`     | types.ts, constants.ts, api.ts (HTTP client with JWT refresh)  |
| `admin/`      | Branch admin placeholder modules                               |
| `assets/`     | Static assets                                                  |
| `einvoice/`   | E-invoice placeholder                                          |
| `export/`     | Export placeholder                                             |
| `promotions/` | Branch promotions placeholder                                  |
| `reports/`    | Branch reports placeholder                                     |

### Key Files

| File                  | Purpose                                               |
| --------------------- | ----------------------------------------------------- |
| `app/Router.tsx`      | All routes, role-based guards                         |
| `app/AuthGuard.tsx`   | RequireAuth, RequireRole, RedirectIfAuth components   |
| `app/Layout.tsx`      | AppLayout with sidebar, SyncStatusBar                 |
| `shared/types.ts`     | All TypeScript interfaces (aligned to backend models) |
| `shared/constants.ts` | API path helpers + frontend ROUTES                    |
| `shared/api.ts`       | HTTP client with auto JWT refresh                     |
| `app/store.ts`        | Zustand auth store (login, logout, selectors)         |
| `offline/db.ts`       | Dexie IndexedDB schema (products, orders, promotions) |

---

## Role System

### Backend roles (JWT `role` claim)

| Role             | Scope         | Capabilities                                                |
| ---------------- | ------------- | ----------------------------------------------------------- |
| `branch_staff`   | Single branch | POS, returns, view inventory/reports                        |
| `branch_manager` | Single branch | All staff abilities + adjust stock, manage products         |
| `hq_admin`       | Cross-branch  | All branches + promotions CRUD, reports, exports, conflicts |

### Frontend mapping

Frontend `Role` type = `"branch" | "hq"`:

- Backend `branch_staff` and `branch_manager` → frontend `"branch"`
- Backend `hq_admin` → frontend `"hq"`

The `AuthGuard.tsx:RequireRole` component maps `role.startsWith("branch") → "branch"` and `role === "hq_admin" → "hq"`.

---

## API Conventions

- **Base URL:** `/api/v1`
- **Auth:** `Authorization: Bearer <access_token>` on all protected routes
- **Branch-scoped:** `/api/v1/branches/{branchID}/...` — middleware enforces JWT branch_id must match URL
- **HQ-scoped:** `/api/v1/hq/...` — requires `hq_admin` role
- **Export:** `/api/v1/export/...` — requires `hq_admin` + `X-API-Key` header
- **Error shape:** `{ "error": "message string" }` with appropriate HTTP status
- **Pagination:** Query params `page` (default 1) + `page_size` (default 20); response includes `total`, `page`, `page_size`

### Authentication Flow

1. `POST /api/v1/auth/login` with `{ phone, password }` → `{ access_token, refresh_token, expires_in, account }`
2. Access token expires in 15 min; refresh via `POST /api/v1/auth/refresh` with `{ refresh_token }`
3. Frontend `api.ts` auto-refreshes on 401 responses
4. Logout: `POST /api/v1/auth/logout` blacklists refresh token in Redis

---

## Offline / Sync Model

1. **IndexedDB (Dexie)** caches products, promotions, orders locally
2. **Offline orders** saved to IndexedDB when network unavailable
3. **Sync push:** `POST /branches/{id}/sync/push` sends offline operations (orders, returns, adjustments)
4. **Sync pull:** `GET /branches/{id}/sync/pull?since=<timestamp>` fetches updated entities
5. **Sync status:** `GET /branches/{id}/sync/status` returns pending/failed/conflict counts
6. **Auto-sync** every 10 minutes (`SYNC_INTERVAL_MS = 600000`)
7. **SyncStatusBar** shows: online/offline dot, pending count badge, last sync time, manual sync button

---

## Database Migrations

8 migration pairs in `backend/migrations/`:

| #   | Name                   | Tables                                      |
| --- | ---------------------- | ------------------------------------------- |
| 001 | branches_accounts      | branches, accounts                          |
| 002 | products_pricing       | products, branch_prices                     |
| 003 | inventory              | inventory, inventory_adjustments            |
| 004 | promotions             | promotions, promo_rules                     |
| 005 | orders                 | orders, order_items, order_sequences        |
| 006 | returns                | returns, return_items                       |
| 007 | sku_conflicts_einvoice | sku_conflicts, einvoice_records             |
| 008 | sync_notifications     | sync_queue, sync_pull_log, notification_log |

Migrations run automatically on API startup (`db.RunMigrations`).

---

## TypeScript Constraints

The project uses strict TypeScript config:

- `erasableSyntaxOnly: true` — no enums, no namespaces
- `verbatimModuleSyntax: true` — use `import type` for type-only imports
- `noUnusedLocals: true` — no unused variables
- `noUnusedParameters: true` — no unused params (prefix with `_` to allow)
- `strict: true` — all strict checks enabled

---

## UI Language

All user-facing labels are in **Vietnamese**. When adding new UI, use Vietnamese text for buttons, headings, placeholders, error messages, and table headers.

---

## Known Limitations

1. **No User/Account CRUD API** — only auth endpoints exist. No way to create/edit/delete users via API.
2. **No Branch CRUD API** — branches are only created via seed data.
3. **No `GET /hq/promotions` list endpoint** — only individual CRUD (POST/GET/PUT/DELETE by ID). Branch-scoped `GET /branches/{id}/promotions` exists.
4. **Branch-level placeholders** — Products (`/admin/products`), Promotions (`/admin/promotions`), E-invoice (`/einvoice`), Reports (`/reports`) at branch scope still use `PlaceholderPage`.
5. **Role mapping** — Frontend uses simplified `"branch" | "hq"` but backend JWT contains `"branch_staff" | "branch_manager" | "hq_admin"`.

---

## Environment Variables

| Variable         | Required | Default                         | Description             |
| ---------------- | -------- | ------------------------------- | ----------------------- |
| `DATABASE_URL`   | Yes      | —                               | PostgreSQL connection   |
| `REDIS_URL`      | No       | `redis://localhost:6379`        | Redis connection        |
| `JWT_SECRET`     | No       | `dev-secret-change-in-prod`     | JWT signing key         |
| `PORT`           | No       | `8080`                          | API listen port         |
| `MIGRATIONS_DIR` | No       | `migrations`                    | Path to migration files |
| `EXPORT_API_KEY` | No       | `dev-export-key-change-in-prod` | API key for CSV exports |
