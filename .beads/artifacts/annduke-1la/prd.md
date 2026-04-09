# MVP POS (KiotViet Clone) — PRD

**Bead:** annduke-1la
**Created:** 2026-04-07
**Status:** Draft

## Bead Metadata

```yaml
depends_on: []
parallel: true
conflicts_with: []
blocks: []
estimated_hours: 160
```

---

## Problem Statement

### What problem are we solving?

Cần một MVP POS kiểu KiotViet cho bán lẻ, chạy web/PWA, **offline-first**, hỗ trợ đa chi nhánh, bán hàng + đổi trả + khuyến mãi + báo cáo cơ bản, và cơ chế **HQ master SKU** vs **branch local SKU** với xung đột dữ liệu rõ ràng. Mục tiêu là chạy ổn định tại quầy (barcode + in hóa đơn) và vẫn hoạt động khi mất mạng.

### Why now?

Cần bản MVP để đưa vào vận hành sớm, xác thực quy trình bán hàng/đổi trả và mô hình dữ liệu HQ/branch, trước khi đầu tư các tích hợp nâng cao (HĐĐT thật, WMS, phân quyền).

### Who is affected?

- **Primary users:** Nhân viên/quản lý tại chi nhánh (1 tài khoản/chi nhánh cho POS + CRUD)
- **Secondary users:** HQ (xem báo cáo toàn hệ thống, duyệt xung đột SKU, export CSV)

---

## Scope

### In-Scope

- POS web/PWA offline-first; auto-sync mỗi 10 phút
- Đăng nhập bằng **phone + password**, phiên offline cache
- Quản lý **chi nhánh**, **tồn kho theo chi nhánh**, **giá theo chi nhánh**
- **Bán hàng** (barcode search USB HID, VAT 8%/10%, khuyến mãi, thanh toán 1 phương thức, in hóa đơn qua browser)
- **Đổi trả** (partial return, recalculates promo, refund method: cash/transfer/card)
- **Khuyến mãi** (supplier vs store; không cộng dồn; ưu tiên discount cao nhất; product-level trước order-level; lịch start/end + toggle tay)
- **E-invoice preview** (mock only; draft → previewed; buyer info mock)
- **Báo cáo** theo ngày/tháng/khoảng tùy chỉnh; export CSV (HQ)
- **HQ/Branch data ownership + conflict flow** cho SKU
- **Negative stock**: cảnh báo tại POS + report riêng
- **Import tồn đầu + điều chỉnh tay** (adjust +/−)
- Branch + account tạo qua admin seed (CLI/DB)
- Cùng 1 React app, phân quyền branch/HQ theo role

### Out-of-Scope

- Tích hợp HĐĐT thật (MISA/VNPT/Viettel…)
- Staff roles/phân quyền phức tạp
- Multi-device per branch
- Split payment (nhiều phương thức/đơn)
- Module nhập/xuất kho đầy đủ (phiếu nhập, nhà cung cấp)
- Loyalty, membership, advanced analytics
- SMS/email thật (OTP & email mock)
- Self-registration / self-signup
- Template marketplace

---

## Proposed Solution

### Overview

Xây dựng một **React PWA** (POS + HQ trong cùng app, phân quyền theo role) kết nối **Go API** với **Postgres** (nguồn dữ liệu chính) và **Redis** (cache/session/queue). POS cache catalog + price + promo + stock vào IndexedDB, chạy offline và auto-sync 10 phút với LWW. HQ có màn hình duyệt xung đột SKU, xem báo cáo, và xuất CSV.

### Architecture

```
┌─────────────────────────────────┐
│  React PWA (Vite + TypeScript)  │
│  ┌──────────┐  ┌──────────────┐ │
│  │  POS UI  │  │  Admin/HQ UI │ │
│  └────┬─────┘  └──────┬───────┘ │
│       │    IndexedDB   │         │
│       │  (offline cache)         │
│       └───────┬────────┘         │
└───────────────┼──────────────────┘
                │ REST API
┌───────────────┼──────────────────┐
│         Go API Server            │
│  ┌─────┐ ┌──────┐ ┌──────────┐  │
│  │Auth │ │Domain│ │Sync/Queue│  │
│  └─────┘ └──────┘ └──────────┘  │
└───────────────┬──────────────────┘
         ┌──────┴──────┐
    ┌────┴────┐   ┌────┴────┐
    │Postgres │   │  Redis  │
    │ (data)  │   │ (cache) │
    └─────────┘   └─────────┘
```

### User Flow

1. Người dùng đăng nhập (phone/password) → load dữ liệu branch vào IndexedDB.
2. POS bán hàng: quét barcode/tìm kiếm → áp KM/VAT → thanh toán → in hóa đơn.
3. Nếu offline: đơn được queue local → auto sync 10 phút khi có mạng.
4. Đổi trả: chọn hóa đơn → trả một phần → tính lại KM → chọn refund method.
5. HQ vào dashboard → xem báo cáo + duyệt xung đột SKU + export CSV.

---

## Requirements

### Functional Requirements

#### FR-01: Auth & Accounts

Đăng nhập phone/password; phiên offline cache; quên mật khẩu mock email.

**Scenarios:**

- **WHEN** user login bằng phone + password hợp lệ **THEN** tạo session JWT và cache offline.
- **WHEN** login offline với cached session **THEN** cho phép truy cập POS.
- **WHEN** quên mật khẩu + có email **THEN** gửi email reset (mock), link hết hạn 30 phút.
- **WHEN** user chưa có email **THEN** có thể thêm email sau OTP SMS (mock).
- **WHEN** session hết hạn online **THEN** yêu cầu đăng nhập lại.

#### FR-02: Branch/HQ Access Control

Branch chỉ thấy data mình; HQ thấy toàn hệ thống.

**Scenarios:**

- **WHEN** branch account truy cập **THEN** chỉ thấy dữ liệu branch của mình (products, orders, stock, reports).
- **WHEN** HQ account truy cập **THEN** thấy toàn hệ thống, read-only ngoại trừ: duyệt SKU conflict.
- **WHEN** HQ gọi export API **THEN** yêu cầu API key auth.
- **WHEN** HQ export CSV **THEN** có thể tải: orders+returns, inventory by branch, products+branch prices, promotions, negative stock.

#### FR-03: SKU Ownership & Conflict Policy

HQ SKU = global-only; Local SKU = branch toàn quyền.

**Scenarios:**

- **WHEN** SKU thuộc HQ master **THEN** mọi field là global-only; branch override tạo conflict record (pending).
- **WHEN** pending conflict **THEN** branch dùng local override tạm thời.
- **WHEN** HQ approve conflict **THEN** cập nhật master theo override.
- **WHEN** HQ reject conflict **THEN** branch revert về HQ data + thông báo (toast + notification).
- **WHEN** HQ force override **THEN** HQ data ghi đè branch override, bất kể conflict.
- **WHEN** HQ update master SKU trong khi branch có override **THEN** tạo conflict mới (trừ khi force).
- **WHEN** branch tạo SKU local mới **THEN** dùng ngay tại branch + auto-submit HQ để duyệt.
- **WHEN** HQ accept local SKU **THEN** SKU trở thành master với cùng SKU code.
- **WHEN** HQ reject local SKU **THEN** SKU vẫn dùng local tại branch (không lên master).
- **WHEN** SKU là local (branch tạo, chưa vào master) **THEN** branch có toàn quyền CRUD.

#### FR-04: Products, Pricing, VAT

Sản phẩm có VAT 8%/10%; giá VAT-included hoặc VAT-excluded; giá theo chi nhánh.

**Scenarios:**

- **WHEN** tạo sản phẩm **THEN** phải chọn VAT rate (8% hoặc 10%) và kiểu giá (included/excluded).
- **WHEN** giá là VAT-included **THEN** hệ thống tách VAT khi tính thuế.
- **WHEN** giá là VAT-excluded **THEN** hệ thống cộng VAT khi hiển thị tổng.
- **WHEN** chi nhánh đặt giá riêng **THEN** giá branch override giá default.

#### FR-05: Promotions

Supplier vs store; không stack cùng cấp; product-level trước order-level.

**Scenarios:**

- **WHEN** supplier + store KM cùng áp 1 item/order **THEN** chọn discount cao nhất.
- **WHEN** 2 store KM cùng cấp áp 1 item **THEN** không cộng dồn; chỉ áp 1 KM (cao nhất).
- **WHEN** tính tổng đơn hàng **THEN** áp product-level promo trước, rồi order-level trên tổng còn lại.
- **WHEN** KM có lịch start/end **THEN** chỉ áp dụng trong khoảng thời gian hiệu lực.
- **WHEN** KM bị toggle tắt tay **THEN** không áp dụng dù trong lịch.
- **WHEN** KM hết hạn hoặc bật toggle tắt **THEN** đơn mới không áp dụng (đơn cũ giữ nguyên).

#### FR-06: Inventory

Tồn kho per branch; cho phép tồn âm; import tồn đầu; điều chỉnh tay.

**Scenarios:**

- **WHEN** tồn kho không đủ **THEN** POS cảnh báo + yêu cầu xác nhận vẫn bán.
- **WHEN** xác nhận bán khi tồn thiếu **THEN** tồn trở thành âm.
- **WHEN** tồn âm **THEN** xuất hiện trong negative stock report.
- **WHEN** import tồn đầu (CSV) **THEN** cập nhật tồn kho branch.
- **WHEN** điều chỉnh tay +/− **THEN** cập nhật tồn kho branch với lý do/ghi chú.

#### FR-07: Sales & Payment

Quét barcode (USB HID), cart, thanh toán 1 phương thức, in hóa đơn, numbering.

**Scenarios:**

- **WHEN** quét barcode (USB HID) **THEN** thêm sản phẩm vào cart.
- **WHEN** nhập mã/tên sản phẩm **THEN** tìm kiếm và thêm vào cart.
- **WHEN** thanh toán **THEN** chọn 1 phương thức (cash/transfer/card).
- **WHEN** hoàn tất đơn hàng **THEN** in hóa đơn qua browser print API.
- **WHEN** tạo hóa đơn/order **THEN** số theo format `BRANCH-YYYYMMDD-XXXX`, reset hàng ngày theo timezone branch.
- **WHEN** 1 POS/branch **THEN** local counter an toàn (không race condition).

#### FR-08: Returns

Partial return; tính lại KM; chọn refund method.

**Scenarios:**

- **WHEN** trả hàng một phần **THEN** tính lại khuyến mãi theo số lượng còn lại.
- **WHEN** KM ban đầu có điều kiện (min qty/amount) và partial return vi phạm **THEN** KM bị gỡ, tính lại tổng.
- **WHEN** hoàn tiền **THEN** chọn phương thức (cash/transfer/card).
- **WHEN** đơn trả hoàn tất **THEN** cập nhật tồn kho + tạo return record.

#### FR-09: E-Invoice Preview (Mock)

Preview chỉ; draft → previewed; buyer info mock.

**Scenarios:**

- **WHEN** tạo e-invoice preview **THEN** trạng thái draft → previewed.
- **WHEN** hiển thị buyer info **THEN** dùng mock data.
- **WHEN** preview **THEN** hiển thị layout hóa đơn (không gửi thật).

#### FR-10: Offline & Sync

Cache toàn bộ; auto sync 10 phút; LWW.

**Scenarios:**

- **WHEN** offline **THEN** POS hoạt động đầy đủ trên IndexedDB cache (catalog/price/promo/stock).
- **WHEN** tạo đơn hàng offline **THEN** queue local, chờ sync.
- **WHEN** có mạng trở lại **THEN** auto sync mỗi 10 phút (hoặc manual trigger).
- **WHEN** conflict giữa local và server **THEN** áp dụng LWW (last-write-wins by timestamp).
- **WHEN** sync hoàn tất **THEN** cập nhật IndexedDB với data mới nhất từ server.

#### FR-11: Reports & Export

Filter ngày/tháng/khoảng; negative stock report; CSV export.

**Scenarios:**

- **WHEN** xem báo cáo **THEN** filter theo ngày/tháng/khoảng tùy chỉnh.
- **WHEN** branch xem báo cáo **THEN** chỉ dữ liệu branch.
- **WHEN** HQ xem báo cáo **THEN** per-branch + tổng hệ thống.
- **WHEN** HQ export CSV **THEN** gồm: orders+returns, inventory by branch, products+branch prices, promotions, negative stock.
- **WHEN** tồn âm tại bất kỳ branch **THEN** hiện cảnh báo trong POS + có negative stock report riêng.

### Non-Functional Requirements

- **Performance:** Thao tác POS offline (scan/search/add) phản hồi < 500ms. Sync không block UI.
- **Security:** Password bcrypt hash; JWT with refresh token; branch isolation enforced at API level; API key cho HQ export.
- **Accessibility:** Keyboard navigation cho POS (Tab, Enter, barcode input auto-focus).
- **Compatibility:** Chrome/Edge/Firefox hiện đại; PWA installable; responsive (tablet + desktop).
- **Reliability:** Offline queue không mất data khi đóng tab (persisted IndexedDB).

---

## Success Criteria

- [ ] POS hoạt động offline (bán hàng + in) và auto sync 10 phút
  - Verify: `Tắt mạng → bán hàng → bật mạng → kiểm tra sync log`
- [ ] HQ duyệt xung đột SKU và export CSV thành công
  - Verify: `Tạo conflict → HQ approve/reject → kiểm tra data`
- [ ] VAT tính đúng cho cả included/excluded
  - Verify: `Tạo sản phẩm VAT 8%/10% + included/excluded → kiểm tra tổng`
- [ ] Khuyến mãi áp dụng đúng rules (supplier vs store, product vs order level)
  - Verify: `Test case: 2 KM cùng cấp → chỉ 1 áp; supplier+store → cao nhất`
- [ ] Đổi trả partial recalculates KM đúng
  - Verify: `Return 1 item từ đơn có KM → kiểm tra tổng hoàn lại`
- [ ] Branch chỉ thấy data mình, HQ thấy tất cả
  - Verify: `Login branch A → không thấy branch B data`
- [ ] Numbering format đúng và reset hàng ngày
  - Verify: `Tạo đơn → kiểm tra format BRANCH-YYYYMMDD-XXXX → chờ sang ngày → reset 0001`

---

## Technical Context

### Tech Stack

| Layer    | Technology                      |
| -------- | ------------------------------- |
| Frontend | React + TypeScript + Vite (PWA) |
| Backend  | Go (Chi/Gin/Fiber — TBD)        |
| Database | PostgreSQL 16                   |
| Cache    | Redis 7                         |
| Infra    | Docker + Docker Compose         |
| Offline  | IndexedDB (via Dexie.js or idb) |
| Print    | Browser Print API               |
| Barcode  | USB HID (keyboard wedge mode)   |

### Existing Patterns

- New repo — no existing patterns.

### Key Files (proposed structure)

```
Hasu_POS/
├── backend/
│   ├── cmd/api/main.go          # Entry point
│   ├── internal/
│   │   ├── auth/                # JWT, login, password reset
│   │   ├── middleware/          # RBAC, branch isolation
│   │   ├── catalog/             # Products, SKU
│   │   ├── pricing/             # Branch prices, VAT
│   │   ├── inventory/           # Stock, adjustments
│   │   ├── promotions/          # KM engine
│   │   ├── orders/              # Sales, numbering
│   │   ├── returns/             # Partial returns
│   │   ├── reports/             # Aggregation, CSV export
│   │   ├── sync/                # Offline sync, LWW
│   │   ├── conflicts/           # SKU conflict workflow
│   │   ├── einvoice/            # E-invoice preview mock
│   │   └── db/                  # Postgres connection, queries
│   ├── migrations/              # SQL migrations
│   └── Dockerfile
├── web/
│   ├── src/
│   │   ├── app/                 # Router, layout, PWA shell
│   │   ├── auth/                # Login, session
│   │   ├── pos/                 # POS sales UI
│   │   ├── returns/             # Return UI
│   │   ├── admin/               # Branch admin UI
│   │   ├── hq/                  # HQ dashboard, approvals
│   │   ├── reports/             # Report UI
│   │   ├── promotions/          # Promo management UI
│   │   ├── inventory/           # Stock management UI
│   │   ├── einvoice/            # E-invoice preview UI
│   │   ├── offline/             # IndexedDB, sync worker
│   │   ├── printing/            # Print templates
│   │   └── shared/              # Components, hooks, utils
│   ├── public/
│   ├── vite.config.ts
│   └── Dockerfile
├── docker-compose.yml
├── .beads/
└── README.md
```

### Affected Files

```yaml
files:
  - backend/**
  - web/**
  - docker-compose.yml
  - README.md
```

---

## Risks & Mitigations

| Risk                                 | Likelihood | Impact | Mitigation                                         |
| ------------------------------------ | ---------- | ------ | -------------------------------------------------- |
| Offline sync conflict phức tạp       | Med        | High   | LWW + audit log + conflict UI + manual sync button |
| In/scan trên browser không ổn định   | Med        | Med    | Test Chrome/Edge; fallback nhập mã tay             |
| Promo/return calculation sai         | Med        | High   | Golden test fixtures + unit tests                  |
| Data lớn cache offline               | Low/Med    | Med    | IndexedDB + lazy sync + pagination                 |
| Go framework choice affects timeline | Low        | Med    | Decide early; stick with well-documented option    |
| Branch timezone misconfiguration     | Low        | Med    | Validate timezone on branch create; UTC storage    |

---

## Open Questions

| Question                                       | Owner | Due Date | Status |
| ---------------------------------------------- | ----- | -------- | ------ |
| Go web framework: Gin vs Chi vs Fiber?         | Dev   | TBD      | Open   |
| React state management: Zustand vs Redux?      | Dev   | TBD      | Open   |
| Timezone per branch: config ở đâu? (DB field?) | Dev   | TBD      | Open   |
| Định dạng hóa đơn in (layout/template mẫu)?    | PM    | TBD      | Open   |
| IndexedDB lib: Dexie.js vs idb?                | Dev   | TBD      | Open   |
| E-invoice provider list (MISA/VNPT/Viettel)?   | PM    | TBD      | Open   |

---

## Tasks

### Task 1: Scaffold repo & Docker dev stack [infra]

Repo mono có `backend/`, `web/`, `docker-compose.yml` chạy Postgres 16 + Redis 7; Go API skeleton; React Vite PWA skeleton.

**Metadata:**

```yaml
depends_on: []
parallel: true
conflicts_with: []
files:
  - docker-compose.yml
  - backend/cmd/api/main.go
  - backend/Dockerfile
  - web/vite.config.ts
  - web/Dockerfile
  - README.md
```

**Verification:**

- `docker compose up -d` → Postgres + Redis healthy
- `curl localhost:8080/health` → 200 OK
- `cd web && npm run dev` → app loads at localhost:5173

### Task 2: Database schema & migrations [data]

Schema cho: branches, accounts, products, branch_prices, inventory, inventory_adjustments, promotions, promo_rules, orders, order_items, returns, return_items, sku_conflicts, e_invoice_previews, sync_queue, notifications.

**Metadata:**

```yaml
depends_on: ["Task 1: Scaffold repo & Docker dev stack"]
parallel: false
conflicts_with: []
files:
  - backend/migrations/**
  - backend/internal/db/**
```

**Verification:**

- `migrate up` thành công; tất cả tables tồn tại
- `migrate down` clean; re-up idempotent

### Task 3: Auth module — login, JWT, password reset, session [backend]

Đăng nhập phone/password; JWT access+refresh; password reset mock email; session cache Redis.

**Metadata:**

```yaml
depends_on: ["Task 2: Database schema & migrations"]
parallel: false
conflicts_with: []
files:
  - backend/internal/auth/**
  - backend/internal/middleware/**
```

**Verification:**

- `POST /api/auth/login` → JWT; invalid → 401
- `POST /api/auth/forgot-password` → mock email sent
- Middleware rejects expired/invalid JWT

### Task 4: RBAC middleware + branch isolation [backend]

Phân quyền branch/HQ; branch chỉ thấy data mình; HQ read-only + SKU approval; API key cho export.

**Metadata:**

```yaml
depends_on: ["Task 3: Auth module"]
parallel: false
conflicts_with: []
files:
  - backend/internal/middleware/**
  - backend/internal/auth/**
```

**Verification:**

- Branch A request data branch B → 403
- HQ request all branches → 200
- Export API without key → 401

### Task 5: Catalog + pricing + VAT APIs [backend]

CRUD sản phẩm; branch price override; VAT 8%/10% included/excluded.

**Metadata:**

```yaml
depends_on: ["Task 4: RBAC middleware + branch isolation"]
parallel: true
conflicts_with: ["Task 6: SKU conflict workflow APIs"]
files:
  - backend/internal/catalog/**
  - backend/internal/pricing/**
```

**Verification:**

- CRUD product OK; VAT calc correct
- Branch price override works

### Task 6: SKU conflict workflow APIs [backend]

Branch override HQ SKU → conflict record; HQ approve/reject/force; branch-created SKU → submit HQ.

**Metadata:**

```yaml
depends_on: ["Task 5: Catalog + pricing + VAT APIs"]
parallel: false
conflicts_with: ["Task 5: Catalog + pricing + VAT APIs"]
files:
  - backend/internal/conflicts/**
  - backend/internal/catalog/**
```

**Verification:**

- Override HQ SKU → conflict (pending); branch uses local
- HQ reject → revert + notification
- HQ force → overwrite
- Branch new SKU → submit; HQ accept → master; reject → local only

### Task 7: Inventory APIs [backend]

Tồn kho per branch; negative stock allowed; import CSV tồn đầu; adjust +/−.

**Metadata:**

```yaml
depends_on: ["Task 5: Catalog + pricing + VAT APIs"]
parallel: true
conflicts_with: []
files:
  - backend/internal/inventory/**
```

**Verification:**

- Stock decrements on sale; goes negative with warning
- CSV import sets initial stock
- Manual adjust +/− with note

### Task 8: Promotion engine APIs [backend]

Supplier vs store KM; không stack cùng cấp; product-level trước order-level; lịch start/end + toggle.

**Metadata:**

```yaml
depends_on: ["Task 5: Catalog + pricing + VAT APIs"]
parallel: true
conflicts_with: []
files:
  - backend/internal/promotions/**
```

**Verification:**

- 2 store KM cùng item → chỉ 1 áp (cao nhất)
- Supplier + store → cao nhất
- Product-level trước, order-level trên tổng còn lại
- Toggle off → KM không áp; outside schedule → không áp

### Task 9: Orders + numbering + payment APIs [backend]

Tạo đơn hàng; numbering BRANCH-YYYYMMDD-XXXX reset hàng ngày; 1 phương thức thanh toán.

**Metadata:**

```yaml
depends_on: ["Task 8: Promotion engine APIs", "Task 7: Inventory APIs"]
parallel: false
conflicts_with: []
files:
  - backend/internal/orders/**
```

**Verification:**

- Create order → correct number format
- Next day → resets to 0001
- Payment method recorded correctly
- Stock decremented after order

### Task 10: Returns APIs [backend]

Partial return; recalculate KM; refund method; update stock.

**Metadata:**

```yaml
depends_on: ["Task 9: Orders + numbering + payment APIs"]
parallel: false
conflicts_with: []
files:
  - backend/internal/returns/**
```

**Verification:**

- Partial return → KM recalculated
- Stock restored for returned items
- Refund method recorded

### Task 11: Reports + CSV export APIs [backend]

Báo cáo per branch / tổng HQ; filter ngày/tháng/khoảng; negative stock report; CSV export.

**Metadata:**

```yaml
depends_on: ["Task 9: Orders + numbering + payment APIs", "Task 7: Inventory APIs"]
parallel: true
conflicts_with: []
files:
  - backend/internal/reports/**
```

**Verification:**

- Branch report → only branch data
- HQ report → all branches + total
- CSV download returns valid file
- Negative stock report lists items with qty < 0

### Task 12: E-invoice preview mock API [backend]

Draft → previewed; mock buyer info; preview layout.

**Metadata:**

```yaml
depends_on: ["Task 9: Orders + numbering + payment APIs"]
parallel: true
conflicts_with: []
files:
  - backend/internal/einvoice/**
```

**Verification:**

- Create preview → status draft → previewed
- Response contains mock buyer info + invoice data

### Task 13: Offline sync + LWW APIs [backend]

Sync endpoints; queue; LWW conflict resolution; batch sync.

**Metadata:**

```yaml
depends_on: ["Task 4: RBAC middleware + branch isolation"]
parallel: true
conflicts_with: []
files:
  - backend/internal/sync/**
```

**Verification:**

- Push offline orders → synced to DB
- Conflict resolution → LWW applied
- Sync returns updated data for IndexedDB refresh

### Task 14: Admin seed CLI [backend]

CLI/script tạo branch + account + HQ account.

**Metadata:**

```yaml
depends_on: ["Task 2: Database schema & migrations"]
parallel: true
conflicts_with: []
files:
  - backend/cmd/seed/**
```

**Verification:**

- `go run cmd/seed/main.go` → creates branch + accounts
- Can login with seeded credentials

### Task 15: React PWA shell + routing + offline cache [frontend]

Vite PWA; service worker; IndexedDB setup; role-based routing (branch/HQ).

**Metadata:**

```yaml
depends_on: ["Task 1: Scaffold repo & Docker dev stack"]
parallel: true
conflicts_with: []
files:
  - web/src/app/**
  - web/src/offline/**
  - web/src/shared/**
```

**Verification:**

- App installable as PWA
- Offline: app loads from cache
- Route guards for branch/HQ

### Task 16: Login UI + session management [frontend]

Login form; JWT storage; offline session cache; forgot password form.

**Metadata:**

```yaml
depends_on: ["Task 15: React PWA shell"]
parallel: false
conflicts_with: []
files:
  - web/src/auth/**
```

**Verification:**

- Login → redirect to POS/HQ by role
- Offline → cached session works
- Forgot password → mock email sent

### Task 17: POS sales UI (cart, barcode, search, payment, print) [frontend]

Màn hình POS: search/scan, cart, VAT display, payment, print invoice.

**Metadata:**

```yaml
depends_on: ["Task 16: Login UI", "Task 9: Orders + numbering + payment APIs"]
parallel: false
conflicts_with: []
files:
  - web/src/pos/**
  - web/src/printing/**
```

**Verification:**

- Barcode scan → adds item
- Cart shows VAT breakdown
- Checkout → print invoice
- Works offline (queues order)

### Task 18: Returns UI [frontend]

Chọn đơn hàng → partial return → recalculated total → refund method.

**Metadata:**

```yaml
depends_on: ["Task 17: POS sales UI", "Task 10: Returns APIs"]
parallel: false
conflicts_with: []
files:
  - web/src/returns/**
```

**Verification:**

- Select order → pick items to return
- Total recalculated with KM adjustment
- Refund method selectable

### Task 19: Admin UI — products, pricing, inventory, promos [frontend]

CRUD sản phẩm; giá branch; tồn kho + adjust; quản lý KM.

**Metadata:**

```yaml
depends_on:
  [
    "Task 16: Login UI",
    "Task 5: Catalog APIs",
    "Task 7: Inventory APIs",
    "Task 8: Promotion engine APIs",
  ]
parallel: true
conflicts_with: []
files:
  - web/src/admin/**
  - web/src/promotions/**
  - web/src/inventory/**
```

**Verification:**

- CRUD product with VAT + price
- Adjust stock +/−
- Create/toggle promo with schedule

### Task 20: HQ UI — dashboard, SKU conflicts, reports, export [frontend]

HQ dashboard; conflict approval; reports; CSV export.

**Metadata:**

```yaml
depends_on: ["Task 19: Admin UI", "Task 6: SKU conflict workflow APIs", "Task 11: Reports APIs"]
parallel: false
conflicts_with: []
files:
  - web/src/hq/**
  - web/src/reports/**
  - web/src/export/**
```

**Verification:**

- HQ sees all branches
- Approve/reject/force conflict
- Reports filter by date range
- CSV export downloads

### Task 21: E-invoice preview UI [frontend]

Preview mock e-invoice từ order.

**Metadata:**

```yaml
depends_on: ["Task 17: POS sales UI", "Task 12: E-invoice preview mock API"]
parallel: true
conflicts_with: []
files:
  - web/src/einvoice/**
```

**Verification:**

- Generate preview from order
- Shows mock buyer info + invoice layout

### Task 22: Offline sync worker + auto sync UI [frontend]

Service worker sync; 10 phút interval; manual sync button; sync status indicator.

**Metadata:**

```yaml
depends_on: ["Task 15: React PWA shell", "Task 13: Offline sync + LWW APIs"]
parallel: true
conflicts_with: []
files:
  - web/src/offline/**
```

**Verification:**

- Auto sync fires every 10 min
- Manual sync button works
- Sync status shown in UI
- Queued orders sync correctly

---

## Task Dependencies (Wave Execution)

```
Wave 1 (parallel):
  Task 1: Scaffold repo

Wave 2 (parallel after Task 1):
  Task 2: DB schema
  Task 14: Admin seed CLI (after Task 2)
  Task 15: React PWA shell

Wave 3 (parallel after Task 2):
  Task 3: Auth module
  Task 14: Admin seed CLI

Wave 4 (after Task 3):
  Task 4: RBAC middleware

Wave 5 (parallel after Task 4):
  Task 5: Catalog + pricing
  Task 13: Offline sync APIs

Wave 6 (parallel after Task 5):
  Task 6: SKU conflict APIs
  Task 7: Inventory APIs
  Task 8: Promotion engine APIs

Wave 7 (after Task 7 + Task 8):
  Task 9: Orders APIs

Wave 8 (parallel after Task 9):
  Task 10: Returns APIs
  Task 11: Reports APIs
  Task 12: E-invoice preview API

Wave 9 (frontend, parallel after dependencies):
  Task 16: Login UI (after Task 15)
  Task 19: Admin UI (after Task 16 + backend APIs)
  Task 22: Offline sync worker (after Task 15 + Task 13)

Wave 10 (frontend, after Task 16 + backend):
  Task 17: POS sales UI
  Task 21: E-invoice preview UI

Wave 11 (frontend, after Task 17):
  Task 18: Returns UI
  Task 20: HQ UI (after Task 19)
```

---

## Dependency Legend

| Field            | Purpose                                           | Example                        |
| ---------------- | ------------------------------------------------- | ------------------------------ |
| `depends_on`     | Must complete before this task starts             | `["Task 2: Database schema"]`  |
| `parallel`       | Can run concurrently with other parallel tasks    | `true` / `false`               |
| `conflicts_with` | Cannot run in parallel (same files)               | `["Task 5: Catalog APIs"]`     |
| `files`          | Files this task modifies (for conflict detection) | `["backend/internal/auth/**"]` |

---

## Notes

- **Tech stack:** Go + React + Postgres + Redis + Docker
- **HQ UI** cùng app React (RBAC), không tách app riêng
- **POS:** 1 thiết bị/branch; numbering reset theo timezone branch
- **SKU policy:** HQ SKU = global-only, Local SKU = branch toàn quyền
- **Offline:** cache toàn bộ catalog + giá + KM + tồn vào IndexedDB
- **Sync:** LWW, auto 10 phút
- **Tạo branch/account:** admin seed (CLI/DB), không có UI đăng ký
- **E-invoice:** mock preview only, không tích hợp provider thật
- **Providers tham khảo sau:** MISA/meInvoice, VNPT, Viettel (chưa verify)
