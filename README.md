# AisHealth Enterprise — Core Systems Architecture

[![Go Backend Verification](https://github.com/aisprtm/aishealth-core-architecture/actions/workflows/ci.yml/badge.svg)](https://github.com/aisprtm/aishealth-core-architecture/actions/workflows/ci.yml)
[![Go Version](https://img.shields.io/badge/Go-1.25-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15%2B-336791?logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![RabbitMQ](https://img.shields.io/badge/RabbitMQ-Publisher%20Confirms-FF6600?logo=rabbitmq&logoColor=white)](https://www.rabbitmq.com/)

> **Architecture Showcase & Reference Implementation** extracted from **AisHealth Enterprise** — a multi-tenant Hospital Information System (SIMRS) and pharmacy ERP. Proprietary specialty modules (surgical suite, hemodialysis, INA-CBG casemix grouper, and HRIS payroll engine) remain in a private repository; this repository exposes the core Go infrastructure, concurrency primitives, database partitioning, zero-trust PBAC middleware, and a complete vertical slice of the pharmacy dispensing engine.

- **Live System Walkthrough (5-Minute Architecture Demo):** [Watch on YouTube](https://youtu.be/iMKNz35sLt8)
- **Live Interactive Showcase:** [waqix.vercel.app](https://waqix.vercel.app)

---

## System Architecture Overview

```
+-----------------------------------------------------------------------------------+
|                        React + TypeScript Client (PBAC Guards)                    |
+-----------------------------------------+-----------------------------------------+
                                          | HTTPS / SSE / WebSocket
                                          v
+-----------------------------------------------------------------------------------+
|                         Gin HTTP Edge & Zero-Trust Middleware                     |
|  RequestID -> CORS -> XSS Sanitizer -> Client Fingerprint -> JWT Auth ->          |
|  Branch Sovereignty Lock -> Granular PBAC Guard -> Active Defense / Tarpit        |
+-----------------------------------------+-----------------------------------------+
                                          |
                 +------------------------+------------------------+
                 v                                                 v
+-----------------------------------+             +---------------------------------+
|   Domain Services & Repositories  |             |      Redis State Machine      |
|  - FEFO Inventory & Row Locking   |             |  - Session Permission Cache     |
|  - Deterministic Decimal Math     |             |  - Detached-TTL Rate Limiter    |
|  - Statutory Drug Policy Engine   |             |  - Catalog Query Cache          |
+----------------+------------------+             +---------------------------------+
                 | Single ACID Transaction
                 v
+-----------------------------------------------------------------------------------+
|                       PostgreSQL 15+ (Multi-Schema & Partitioned)                 |
|  - Range-Partitioned Tables: audit_logs & pharmacy_ledgers (BRIN + B-Tree)        |
|  - Database-Level Biological CHECK Constraints & Partial Unique Indexes           |
|  - Transactional Outbox Table (outbox_events)                                     |
+-----------------------------------------+-----------------------------------------+
                                          | FOR UPDATE SKIP LOCKED + Lease Recovery
                                          v
+-----------------------------------------------------------------------------------+
|                    Outbox Relay Worker -> RabbitMQ Broker (Confirms)              |
|  - Mandatory Routing + Basic.Return Detection + Dead-Letter Queue (DLQ) Replayer  |
+-----------------------------------------------------------------------------------+
```

---

## Key Engineering Decisions & Trade-Offs

### 1. Transactional Outbox with Lease Recovery & Publisher Confirms
- **Files:** `backend/internal/workers/outbox_relay.go`, `backend/internal/database/rabbitmq.go`, `backend/cmd/replay_dlq/main.go`
- **Design:** Domain mutations (prescription dispensing, formulary updates, clinical revisions) persist an `OutboxEvent` row within the exact same PostgreSQL transaction as the business state change.
- **Reliability:** The background relay claims batches via `FOR UPDATE SKIP LOCKED`, reclaims abandoned `processing` rows after a 5-minute lease timeout, enables AMQP publisher confirms (`ch.Confirm(false)`), and discards unhealthy channels immediately upon publish failure to prevent out-of-order confirmation reads.

### 2. Deadlock-Free FEFO Inventory Engine & Deterministic Financial Math
- **Files:** `backend/internal/modules/pharmacy/dispense_repo.go`, `backend/internal/utils/inventory.go`
- **Design:** Before acquiring pessimistic row-level locks (`FOR UPDATE`) on `medicines` and `medicine_batches`, prescription line items are deterministically sorted by `MedicineID` (`slices.SortFunc`) to eliminate circular lock wait deadlocks under concurrent dispensing.
- **Precision:** All unit prices, COGS (HPP), taxes, and double-entry accounting journal lines use `shopspring/decimal` backed by `NUMERIC(18,4)` / `NUMERIC(15,2)` columns to prevent floating-point drift.

### 3. Multi-Tenant Branch Sovereignty & Zero-Trust PBAC
- **Files:** `backend/internal/middleware/branch_middleware.go`, `backend/internal/middleware/rbac.go`, `backend/cmd/gen-ts/main.go`
- **Design:** Operational staff are cryptographically bound to the `branch_id` embedded in their JWT claims; `X-Branch-ID` header overrides are rejected on mutating requests and restricted to read-only `GET` analytics by executive roles.
- **Type Safety:** A custom Go AST parser (`cmd/gen-ts`) extracts `Perm*` constants from `internal/constants/permissions.go` and generates `rbac_generated.ts` so frontend route guards and backend Gin middleware share a single source of truth.

### 4. PostgreSQL Range Partitioning & Database-Level Guardrails
- **Files:** `backend/internal/database/database.go`, `backend/internal/models/base_model.go`
- **Design:** High-volume append-only tables (`audit_logs` and `pharmacy_ledgers`) are range-partitioned by `created_at` with BRIN indexes for time-range scans and partial unique indexes (`WHERE deleted_at IS NULL`) for soft-delete compatibility. GORM lifecycle hooks enforce UUIDv7 primary keys and block unauthenticated writes (`AUDIT_HARD_STOP`).

### 5. Active Defense & Progressive Tarpitting
- **Files:** `backend/internal/utils/security_registry.go`, `backend/internal/utils/offensive_defense.go`, `backend/internal/utils/honeypot_finansial.go`
- **Design:** Unauthorized PBAC probes and IDOR attempts increment per-actor strike counters in a thread-safe `sync.Map` registry, applying context-aware progressive delays (`TarpitActor`) and returning uniform `404` responses (or synthetic shadowban payloads) to prevent endpoint enumeration.

---

## Repository Structure

```text
.
├── .github/workflows/ci.yml              # Automated go vet, go build, and race-detector test suite
├── backend/
│   ├── go.mod
│   ├── cmd/
│   │   ├── gen-ts/main.go                # Go AST -> TypeScript PBAC permission code generator
│   │   └── replay_dlq/main.go            # RabbitMQ Dead-Letter Queue inspection & replay CLI
│   └── internal/
│       ├── broker/sse_broker.go          # Lock-free sync.Map Server-Sent Events pub/sub hub
│       ├── config/config.go              # 12-Factor environment loader with production safety checks
│       ├── constants/                    # Canonical PBAC permissions, drug classes, currency & payer types
│       ├── database/                     # Partitioned PostgreSQL DDL, Redis batch scanner, RabbitMQ client
│       ├── domain/credential/            # Staff clinical license (SIPA/STR) & scope hierarchy validator
│       ├── errors/errors.go              # Domain & active-defense sentinel errors
│       ├── middleware/                   # Auth, RBAC, anti-spoofing branch lock, rate limiter, XSS sanitizer
│       ├── models/                       # GORM entities with AES field encryption & UUIDv7 hooks
│       ├── modules/pharmacy/             # Vertical slice: Outpatient/UDD dispensing & formulary governance
│       ├── utils/                        # FEFO stock deduction, NEWS2 calculator, circuit breaker, security registry
│       └── workers/outbox_relay.go       # Transactional Outbox worker with SKIP LOCKED & lease recovery
└── frontend/src/components/
    └── ProtectedRoute.tsx                # Client-side PBAC route guard reference
```

---

## Running Verification Locally

```bash
cd backend
go mod tidy
go vet ./...
go test -race -v ./...
```
