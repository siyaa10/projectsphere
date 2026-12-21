# ProjectSphere Backend (Part 1: Foundation & Security)

Clean, layered Go + Gin + Ent ORM + PostgreSQL backend foundation for ProjectSphere, featuring JWT authentication, bcrypt password hashing, RBAC, and strict multi-tenant isolation.

## Architecture

```
backend/
├── cmd/
│   ├── seed/main.go               # Idempotent initial Super Admin bootstrap CLI
│   └── server/main.go             # HTTP server entrypoint with graceful shutdown
├── ent/
│   ├── generate.go                # Ent code generation directive
│   └── schema/
│       ├── mixin.go               # BaseMixin (UUID primary key, created_at, updated_at)
│       ├── organization.go        # Organization (tenant) schema
│       └── user.go                # User schema (nullable organization_id for SUPER_ADMIN)
├── internal/
│   ├── config/config.go           # Environment configuration loader & validator
│   ├── database/database.go       # PostgreSQL connection pool & Ent migration runner
│   ├── dto/                       # Request & response DTOs
│   ├── handler/                   # Gin HTTP handlers (health, auth, organizations)
│   ├── middleware/                # JWT auth, RBAC, tenant isolation, logging, CORS
│   ├── repository/                # Data access layer with tenant-scoped queries
│   ├── routes/routes.go           # Route registration and middleware wiring
│   ├── service/                   # Business logic (auth, organizations)
│   ├── testutil/                  # Isolated test database & router helpers
│   └── util/                      # Errors, responses, JWT, bcrypt, slug, roles/tenant ctx
├── migrations/
│   └── 001_initial_schema.sql     # Reference SQL migration matching Ent schemas
├── docs/
│   └── API.md                     # REST API endpoint documentation
├── .env.example                   # Environment variable template
└── go.mod
```

## Prerequisites

- Go 1.22+ (tested with Go 1.27.4)
- PostgreSQL 15+ (tested with PostgreSQL 18)

## Environment Setup

1. Copy `.env.example` to `.env`:
   ```bash
   cp .env.example .env
   ```
2. Update `.env` with your PostgreSQL credentials, a strong `JWT_SECRET` (minimum 16 characters; 32+ recommended), and initial Super Admin credentials.

## Database & Migrations

Create the PostgreSQL database (e.g., `projectsphere`):
```sql
CREATE DATABASE projectsphere;
```

Ent automatically runs schema migrations on server startup and during `cmd/seed`. You can also inspect `migrations/001_initial_schema.sql` for the exact PostgreSQL DDL.

To regenerate Ent ORM code after schema changes:
```bash
go generate ./ent
```

## Initial Super Admin Bootstrap

The first `SUPER_ADMIN` is created safely from environment variables (`SUPER_ADMIN_EMAIL`, `SUPER_ADMIN_PASSWORD`, `SUPER_ADMIN_FULL_NAME`) using the seed command. Public self-registration as `SUPER_ADMIN` is disabled.

```bash
go run ./cmd/seed
```

The command is idempotent: if a `SUPER_ADMIN` already exists, it exits cleanly without duplicating or overwriting credentials.

## Optional Demo Seed Data (Development / Assessment)

To populate a dedicated demo organization (**Meridian Cloud Solutions**, code `meridian-demo`) with 7 employees, 3 projects, 12 tasks (across statuses, priorities, and past/future due dates), and project memberships:

```bash
go run ./cmd/demo-seed
```

- **Idempotency**: The seed command checks for existing records by organization code (`meridian-demo`), user email, project name, membership pair, and task title, so running it repeatedly creates no duplicates and never modifies or deletes existing user-created data.
- **Production Guard**: `cmd/demo-seed` refuses to run when `APP_ENV=production`.
- **Demo Password**: Set `DEMO_USER_PASSWORD` in `.env` (defaults to `DemoUser!2026` in non-production environments).

## Running the Server

```bash
go run ./cmd/server
```

The server listens on `APP_PORT` (default `8080`) and supports graceful shutdown on `SIGINT`/`SIGTERM`.

## Running Tests

Run all unit, integration, and multi-tenant security tests:

```bash
go test -v ./...
```

By default, tests run against an isolated in-memory SQLite database. To run tests against a dedicated PostgreSQL test database:

```bash
TEST_DATABASE_URL="postgres://postgres:password@localhost:5432/projectsphere_test?sslmode=disable" go test -v ./...
```
