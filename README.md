# ProjectSphere – Team & Resource Management Platform

ProjectSphere is a centralized, multi-tenant SaaS platform for organizations to manage their employees, projects, project memberships, tasks, deliverables, notifications, and audit history with strict tenant isolation and role-based access control.

---

## Technology Stack

- **Backend**: Go `1.27.4`, Gin Web Framework, Ent ORM (`v0.14.6`), PostgreSQL 18, JWT (`golang-jwt/v5`), `bcrypt`
- **Frontend**: Angular 21 (Standalone Components, Signals, Reactive Forms), TypeScript, SCSS
- **Infrastructure**: Docker, Docker Compose, Nginx (`nginx:1.27-alpine`), GitHub Actions CI

---

## Features & Modules

1. **Authentication & Onboarding**: Common login for all 4 roles, JWT authentication, server-side status verification, and transactional Organization + initial `ORGANIZATION_ADMIN` provisioning with 24-hour one-time SHA-256 hashed invitation links (`/accept-invitation`).
2. **Organization Management**: Platform-level registration, search, status filtering, editing, and activation/deactivation (`SUPER_ADMIN`); own-organization profile management (`ORGANIZATION_ADMIN`).
3. **Employee Management**: Tenant-scoped employee creation, editing, role assignment (`PROJECT_MANAGER`, `TEAM_MEMBER`), activation/deactivation, search, role/status filters, and `Clear` reset.
4. **Projects & Membership**: Project CRUD, dates, priorities, statuses, sorting, pagination, and project member management with confirmation dialog and immediate access revocation upon removal.
5. **Tasks, My Tasks, Comments & Attachments**: Task CRUD, assignment to project members, overdue detection, status updates, persistent comments, and secure multipart file upload/download (UUID filenames, extension & size validation, path-traversal protection).
6. **Four Role-Specific Dashboards**: Live database-calculated statistics for `SUPER_ADMIN`, `ORGANIZATION_ADMIN`, `PROJECT_MANAGER`, and `TEAM_MEMBER`.
7. **Notifications & Audit Logs**: Event-driven in-app notifications (unread count, mark read, mark all read) and immutable audit/activity logs.
8. **My Profile**: Clickable sidebar profile view (`/profile`) powered by `GET /api/auth/me`.

---

## Architecture & Diagrams

- **System Architecture**: [docs/diagrams/architecture.md](docs/diagrams/architecture.md)
- **Entity Relationship Diagram (ERD)**: [docs/diagrams/er-diagram.md](docs/diagrams/er-diagram.md)
- **Authentication & Onboarding Flow**: [docs/diagrams/auth-flow.md](docs/diagrams/auth-flow.md)

---

## Prerequisites

- **Local Development**: Go `1.22+` (built with `1.27.4`), Node.js `22+`, PostgreSQL `15+` (tested with `18`)
- **Containerized Execution**: Docker & Docker Compose v2+

---

## Local Setup & Execution

### 1. Backend (`backend/`)

1. Copy `backend/.env.example` to `backend/.env` and configure PostgreSQL credentials, `JWT_SECRET` (minimum 16 chars; 32+ recommended), and initial `SUPER_ADMIN_*` variables.
2. Create the PostgreSQL database (`projectsphere`).
3. Run Ent migrations and bootstrap the initial Super Admin:
   ```bash
   cd backend
   go run ./cmd/seed
   ```
4. *(Optional, non-production only)* Seed demo data (`Meridian Cloud Solutions`, 7 employees, 3 projects, 12 tasks):
   ```bash
   go run ./cmd/demo-seed
   ```
   - Idempotent: safe to re-run without duplicating records or modifying existing organizations.
   - Blocked automatically when `APP_ENV=production`.
   - Default demo password (if `DEMO_USER_PASSWORD` is not set): `DemoUser!2026` (development only).
5. Start the API server (`http://localhost:8080`):
   ```bash
   go run ./cmd/server
   ```

### 2. Frontend (`frontend/`)

```bash
cd frontend
npm ci
npm start
```
The Angular dev server runs at `http://localhost:4200`.

---

## Docker Setup & Execution

1. Copy root `.env.example` to `.env` and set `POSTGRES_PASSWORD`, `JWT_SECRET`, and `SUPER_ADMIN_*` values.
2. Build and start all services (`postgres`, `backend`, `frontend`):
   ```bash
   docker compose up -d --build
   ```
3. Bootstrap the initial Super Admin inside the running backend container:
   ```bash
   docker compose exec backend /app/seed
   ```
4. Default Docker host ports (non-conflicting with local `5432`, `8080`, `4200`):
   - **Frontend (Nginx SPA + `/api/` proxy)**: `http://localhost:4201`
   - **Backend Health Endpoint**: `http://localhost:8081/api/health`
   - **PostgreSQL 18**: `localhost:5433` (persistent volume `projectsphere_pg_data` mounted at `/var/lib/postgresql`)

---

## API Documentation

- **OpenAPI 3.0.3 Specification**: [backend/docs/openapi.yaml](backend/docs/openapi.yaml)
- **Endpoint Reference**: [backend/docs/API.md](backend/docs/API.md)

---

## Testing & CI/CD

### Run All Tests Locally

```bash
# Backend formatting, unit, integration, security & E2E tests
cd backend
gofmt -l .
go test -count=1 ./...
go build ./...

# Frontend unit & E2E workflow tests + production build
cd frontend
npm test -- --watch=false
npm run build
```

See [docs/TEST_DOCUMENTATION.md](docs/TEST_DOCUMENTATION.md) for the complete test case matrix.

### GitHub Actions CI ([.github/workflows/ci.yml](.github/workflows/ci.yml))
Triggers on `push` and `pull_request` to `main`:
- **backend**: `gofmt` check, `go test -count=1 ./...`, and binary builds (`server`, `seed`, `demo-seed`).
- **frontend**: `npm ci`, `npm test -- --watch=false`, and `npm run build`.
- **docker**: `docker compose config --quiet` and Docker image build validation for `backend/Dockerfile` and `frontend/Dockerfile`.

---

## Security & Multi-Tenant Isolation

- **Server-Side Tenant Context**: Every tenant-scoped handler and repository derives `OrganizationID` from the authenticated JWT + server-side PostgreSQL user/organization status check (`AuthMiddleware` + `RequireTenantContext`). Client-supplied organization IDs are never trusted.
- **Role-Based Access Control**: Enforced via `RequireRoles(...)` and service-layer ownership checks for `SUPER_ADMIN`, `ORGANIZATION_ADMIN`, `PROJECT_MANAGER`, and `TEAM_MEMBER`. `SUPER_ADMIN` has no unrestricted access to tenant business records or tenant audit logs.
- **Immediate Membership Revocation**: Removing a user from a project immediately revokes access to that project's tasks, `My Tasks`, comments, and attachment downloads.
- **Secrets Hygiene**: `.env` files are gitignored; only placeholder `.env.example` templates are committed.
