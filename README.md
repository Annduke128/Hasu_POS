# Hasu POS

MVP Point of Sale system (KiotViet-style) — offline-first PWA with multi-branch support.

## Features

### Branch Staff / Manager

- **POS** — product search (name/SKU/barcode scanner), cart management, single payment method (cash/transfer/card), receipt print (browser), offline order queue
- **Returns** — search order by number, select items to return with quantity validation, automatic stock restore + promotion recalculation
- **Inventory** — stock levels with search/filter, stock adjustment (add/remove with reason), bulk import, adjustment history log
- **Offline mode** — orders saved to IndexedDB when offline, auto-sync when reconnected

### HQ Admin

- **Dashboard** — revenue, order count, return count summary; alerts for conflicts and negative stock
- **Products** — cross-branch read-only product list with search
- **SKU Conflicts** — view pending conflicts, approve/reject/force-override resolution
- **Promotions** — create, lookup, edit, toggle active/inactive, delete (by ID)
- **Reports** — sales report by branch (daily/monthly), consolidated cross-branch report, negative stock report
- **Export** — CSV download for orders, returns, inventory, products, promotions, negative stock (requires API key)

---

## Tech Stack

| Layer    | Technology                           |
| -------- | ------------------------------------ |
| Frontend | React 19 + TypeScript + Vite 6 (PWA) |
| Backend  | Go 1.23 + Chi v5 router              |
| Database | PostgreSQL 16                        |
| Cache    | Redis 7                              |
| Infra    | Docker + Docker Compose              |

---

## Quick Start

```bash
# Start all services (Postgres, Redis, API, Web)
docker compose up -d

# Seed test data (requires running Postgres)
cd backend && go run cmd/seed/main.go

# Or run services individually for development:

# Backend (with hot-reload)
cd backend && air

# Frontend
cd web && npm run dev
```

### Test Accounts (after seeding)

| Phone        | Password     | Role             | Branch         |
| ------------ | ------------ | ---------------- | -------------- |
| `0999999001` | `admin123`   | `hq_admin`       | Headquarters   |
| `0999999002` | `manager123` | `branch_manager` | Hà Nội Store 1 |
| `0999999003` | `staff123`   | `branch_staff`   | Hà Nội Store 1 |

### Seed Data

- **2 branches**: HQ (Headquarters), HN01 (Hà Nội Store 1)
- **5 products**: Cà phê Latte, Cà phê Mocha, Trà xanh, Croissant, Sandwich
- **Inventory**: initial stock for all products at both branches
- **Promotions**: sample promotion rules

---

## Services

| Service  | URL                          | Description      |
| -------- | ---------------------------- | ---------------- |
| Web      | http://localhost:5173        | React PWA        |
| API      | http://localhost:8080        | Go REST API      |
| Health   | http://localhost:8080/health | API health check |
| Postgres | localhost:5432               | Database         |
| Redis    | localhost:6379               | Cache/Session    |

---

## Project Structure

```
Hasu_POS/
├── backend/
│   ├── cmd/
│   │   ├── api/           # API server entrypoint
│   │   └── seed/          # Seed data CLI
│   ├── internal/
│   │   ├── auth/          # JWT login/refresh/logout
│   │   ├── catalog/       # Products CRUD, barcode, pricing
│   │   ├── conflicts/     # SKU conflict resolution (HQ)
│   │   ├── db/            # PostgreSQL pool + migrations
│   │   ├── einvoice/      # E-invoice preview
│   │   ├── inventory/     # Stock levels, adjustments, import
│   │   ├── middleware/     # JWT auth, RBAC, branch isolation
│   │   ├── orders/        # Create/list orders, stock decrement
│   │   ├── promotions/    # CRUD promotions, discount calc
│   │   ├── redis/         # Redis client wrapper
│   │   ├── reports/       # Sales reports, CSV export
│   │   ├── returns/       # Returns with promo recalc
│   │   └── sync/          # Push/pull sync engine
│   ├── migrations/        # 8 SQL migration pairs (up/down)
│   └── Dockerfile
├── web/
│   ├── src/
│   │   ├── app/           # Router, Layout, AuthGuard, store
│   │   ├── auth/          # Login, Forgot Password
│   │   ├── pos/           # POS: search, cart, payment, receipt
│   │   ├── returns/       # Returns: lookup, selector, history
│   │   ├── inventory/     # Stock list, adjust, import, history
│   │   ├── hq/            # Dashboard, Products, Reports, Export
│   │   ├── sync/          # SyncService, SyncStatusBar
│   │   ├── printing/      # ReceiptTemplate (browser print)
│   │   ├── offline/       # Dexie (IndexedDB) + offline queue
│   │   └── shared/        # types, constants, api client
│   ├── vite.config.ts
│   └── Dockerfile
├── docker-compose.yml
├── AGENTS.md              # Codebase guide for AI agents
└── README.md
```

---

## API Endpoints

### Authentication (public)

| Method | Path                           | Description              |
| ------ | ------------------------------ | ------------------------ |
| POST   | `/api/v1/auth/login`           | Login (phone + password) |
| POST   | `/api/v1/auth/refresh`         | Refresh access token     |
| POST   | `/api/v1/auth/logout`          | Logout (blacklist token) |
| POST   | `/api/v1/auth/forgot-password` | Request password reset   |

### Branch-scoped (`/api/v1/branches/{branchID}/...`)

Requires `Authorization: Bearer <token>`. Branch isolation enforced.

| Method | Path                                    | Description                       |
| ------ | --------------------------------------- | --------------------------------- |
| GET    | `.../products`                          | List products (search, paginated) |
| POST   | `.../products`                          | Create product                    |
| GET    | `.../products/{id}`                     | Get product                       |
| PUT    | `.../products/{id}`                     | Update product                    |
| DELETE | `.../products/{id}`                     | Delete product                    |
| GET    | `.../products/barcode/{barcode}`        | Lookup by barcode                 |
| PUT    | `.../products/{id}/price`               | Set branch price                  |
| GET    | `.../inventory`                         | List inventory                    |
| POST   | `.../inventory/import`                  | Bulk import stock                 |
| POST   | `.../inventory/{productID}/adjust`      | Adjust stock                      |
| GET    | `.../inventory/{productID}/adjustments` | Adjustment history                |
| GET    | `.../orders`                            | List orders                       |
| POST   | `.../orders`                            | Create order                      |
| GET    | `.../orders/{id}`                       | Get order with items              |
| GET    | `.../returns`                           | List returns                      |
| POST   | `.../returns`                           | Create return                     |
| GET    | `.../returns/{id}`                      | Get return with items             |
| POST   | `.../sync/push`                         | Push offline operations           |
| GET    | `.../sync/pull`                         | Pull server changes               |
| GET    | `.../sync/status`                       | Sync status                       |

### HQ-scoped (`/api/v1/hq/...`)

Requires `hq_admin` role.

| Method | Path                         | Description                      |
| ------ | ---------------------------- | -------------------------------- |
| GET    | `/hq/products`               | Cross-branch product list        |
| GET    | `/hq/conflicts/pending`      | Pending SKU conflicts            |
| POST   | `/hq/conflicts/{id}/resolve` | Resolve conflict                 |
| POST   | `/hq/promotions`             | Create promotion                 |
| GET    | `/hq/promotions/{id}`        | Get promotion                    |
| PUT    | `/hq/promotions/{id}`        | Update promotion                 |
| DELETE | `/hq/promotions/{id}`        | Delete promotion                 |
| GET    | `/hq/reports/sales`          | HQ sales report                  |
| GET    | `/hq/reports/consolidated`   | Consolidated cross-branch report |
| GET    | `/hq/reports/negative-stock` | Negative stock report            |

### Export (`/api/v1/export/...`)

Requires `hq_admin` + `X-API-Key` header. Returns CSV.

| Method | Path                     | Description               |
| ------ | ------------------------ | ------------------------- |
| GET    | `/export/orders`         | Export orders CSV         |
| GET    | `/export/returns`        | Export returns CSV        |
| GET    | `/export/inventory`      | Export inventory CSV      |
| GET    | `/export/products`       | Export products CSV       |
| GET    | `/export/promotions`     | Export promotions CSV     |
| GET    | `/export/negative-stock` | Export negative stock CSV |

---

## Database

8 migration pairs in `backend/migrations/` — run automatically on API startup:

| #   | Name                   | Tables Created                                    |
| --- | ---------------------- | ------------------------------------------------- |
| 001 | branches_accounts      | `branches`, `accounts`                            |
| 002 | products_pricing       | `products`, `branch_prices`                       |
| 003 | inventory              | `inventory`, `inventory_adjustments`              |
| 004 | promotions             | `promotions`, `promo_rules`                       |
| 005 | orders                 | `orders`, `order_items`, `order_sequences`        |
| 006 | returns                | `returns`, `return_items`                         |
| 007 | sku_conflicts_einvoice | `sku_conflicts`, `einvoice_records`               |
| 008 | sync_notifications     | `sync_queue`, `sync_pull_log`, `notification_log` |

### Roles

| Role             | Scope         | Description                              |
| ---------------- | ------------- | ---------------------------------------- |
| `branch_staff`   | Single branch | POS operations, view-only reports        |
| `branch_manager` | Single branch | Staff + stock adjustments, products      |
| `hq_admin`       | All branches  | Full access: promotions, reports, export |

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

> **Production:** Always set `JWT_SECRET` and `EXPORT_API_KEY` to secure values.

---

## Known Limitations

1. **No User/Account CRUD API** — only authentication endpoints exist
2. **No Branch CRUD API** — branches are created via seed data only
3. **No `GET /hq/promotions` list** — HQ promotions managed individually by ID
4. **Branch placeholders** — Products, Promotions, E-invoice, Reports pages at branch level are placeholders
