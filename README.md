# ProjectSphere – Team & Resource Management Platform

ProjectSphere is a multi-tenant Team & Resource Management Platform built for the AUREX Final Full-Stack Developer Internship Assessment. It replaces fragmented spreadsheets, emails, and chat threads with a shared SaaS workspace where each organization can manage its employees, projects, task assignments, deliverables, notifications, and audit history under strict tenant isolation.

---

## Technology Stack

- **Frontend**: Angular `21.2.0` (`@angular/cli` `21.2.33`, Standalone Components, Signals, Reactive Forms), TypeScript `5.9.2`, SCSS, Vitest `4.0.8`
- **Backend**: Go `1.27.4`, Gin Web Framework (`v1.12.0`), Ent ORM (`v0.14.6`), PostgreSQL `18`, JWT (`golang-jwt/v5`), `bcrypt`
- **Infrastructure**: Docker, Docker Compose, Nginx (`nginx:1.27-alpine`), GitHub Actions CI

---

## Roles & Permissions

| Role | Scope | Implemented Permissions |
|---|---|---|
| `SUPER_ADMIN` | Platform-level | Registers organizations (transactionally provisioning the initial `ORGANIZATION_ADMIN` + 24h invitation), lists/views/updates organizations, activates/deactivates organizations, views platform-level dashboard and platform audit logs (`organization_id IS NULL`). Blocked from tenant-scoped `/api/projects`, `/api/tasks`, `/api/users`, and `/api/organizations/me`. |
| `ORGANIZATION_ADMIN` | Single tenant | Views/updates own organization profile (`/api/organizations/me`), creates/updates/activates/deactivates employees (`PROJECT_MANAGER`, `TEAM_MEMBER`), manages organization projects, memberships, tasks, comments, attachments, organization dashboard, and organization audit logs. |
| `PROJECT_MANAGER` | Assigned/managed projects | Creates projects within own organization, updates/deletes managed projects, manages project members, creates/updates/deletes tasks in managed projects, assigns tasks to project members, posts/deletes comments, uploads/downloads attachments, and views Project Manager dashboard. |
| `TEAM_MEMBER` | Assigned work | Views projects they belong to, views assigned tasks (`My Tasks`), updates task status on assigned tasks (while active project membership is held), posts comments, deletes own comments, uploads/downloads attachments on accessible tasks, and views Team Member dashboard. |

---

## Main Modules

1. **Dashboard**: Role-specific metrics computed from live PostgreSQL records (`GET /api/dashboard`).
2. **Organization & User Management**: Platform organization registry and activation (`SUPER_ADMIN`), own-organization profile (`ORGANIZATION_ADMIN`), and employee CRUD with role/status filtering and `Clear` reset.
3. **Projects & Project Membership**: Project lifecycle management, date ranges, priorities, statuses, sorting/pagination, and member management with confirmation dialog and immediate access revocation on removal.
4. **Tasks & My Tasks**: Task CRUD, project-member assignment, overdue detection, search, filters, sorting, pagination, and `My Tasks` view.
5. **Comments & Attachments**: Task discussion threads and secure multipart file upload/download (10 MB limit, extension allowlist, UUID filenames, path-traversal protection).
6. **Notifications**: Event-driven in-app notifications for assignments, status updates, membership changes, and comments, with unread count and mark-read actions.
7. **Audit Logs**: Immutable backend-recorded activity history scoped by platform (`SUPER_ADMIN`) or organization (`ORGANIZATION_ADMIN`).
8. **User Profile**: Clickable sidebar profile view (`/profile`) backed by `GET /api/auth/me`.

---

## Architecture & Diagrams

- **Frontend (`frontend/`)**: Feature-based standalone components under `src/app/features/`, core models/services under `src/app/core/`, `authInterceptor` (Bearer JWT + 401 redirect), `authGuard`, `guestGuard`, and `roleGuard`.
- **Backend (`backend/`)**: Layered Go architecture (`cmd/server`, `cmd/seed`, `cmd/demo-seed`, `internal/handler`, `internal/service`, `internal/repository`, `internal/dto`, `internal/middleware`, `internal/database`, `internal/util`, `ent/schema`).

Diagrams:
- **System Architecture**: [docs/diagrams/architecture.md](docs/diagrams/architecture.md)
- **Entity Relationship Diagram (ERD)**: [docs/diagrams/er-diagram.md](docs/diagrams/er-diagram.md)
- **Authentication & Onboarding Flow**: [docs/diagrams/auth-flow.md](docs/diagrams/auth-flow.md)

---

## Setup & Execution

### Prerequisites

- **Go**: `1.22+` (module built with `1.27.4`)
- **Node.js & npm**: Node.js `22+` (tested locally with `v26.13.1`, CI runs Node `22`), npm `11.x` (`packageManager: npm@11.20.0`)
- **PostgreSQL**: `15+` (configured for PostgreSQL `18`)
- **Docker**: Docker Engine & Docker Compose v2+ (for containerized execution)

### Local Development Setup

1. **Configure Backend Environment**:
   ```bash
   cp backend/.env.example backend/.env
   ```
   Set `DB_PASSWORD`, `JWT_SECRET` (minimum 16 characters; 32+ recommended), and `SUPER_ADMIN_*` values in `backend/.env`. Ensure PostgreSQL has a `projectsphere` database created.

2. **Run Migrations & Bootstrap Initial Super Admin**:
   Ent executes schema migrations automatically on startup and during seeding (reference SQL DDL is in `backend/migrations/`):
   ```bash
   cd backend
   go run ./cmd/seed
   ```

3. **Start Backend API (`http://localhost:8080`)**:
   ```bash
   cd backend
   go run ./cmd/server
   ```

4. **Start Angular Frontend (`http://localhost:4200`)**:
   ```bash
   cd frontend
   npm ci
   npm start
   ```

### Optional Demo Seed (Local Development Only)

To populate a dedicated demo organization (`Meridian Cloud Solutions`, code `meridian-demo`) with 7 employees, 3 projects, and 12 tasks for local evaluation:
```bash
cd backend
go run ./cmd/demo-seed
```
- **Local-development-only**: `SeedDemoData` refuses to run when `APP_ENV=production`.
- **Password configuration**: Set `DEMO_USER_PASSWORD` in `backend/.env` before running (if unset in non-production, it uses the local development fallback in `backend/internal/seed/demo.go`). Do not use demo credentials in production.
- **Idempotency**: Checks existing records by organization code, email, project name, membership, and task title; repeated runs create zero duplicates and never modify existing organizations.

### Docker Compose Setup

1. **Create Root `.env` from Template**:
   ```bash
   cp .env.example .env
   ```
   Supply `POSTGRES_PASSWORD`, `JWT_SECRET`, `SUPER_ADMIN_EMAIL`, and `SUPER_ADMIN_PASSWORD` in `.env`. `POSTGRES_PASSWORD` and `JWT_SECRET` are required by `docker-compose.yml` (no default secrets are hardcoded), and `.env` files remain excluded by `.gitignore`.

2. **Build & Start Containers**:
   ```bash
   docker compose up -d --build
   ```

3. **Bootstrap Super Admin in Container** (uses `SUPER_ADMIN_EMAIL` and `SUPER_ADMIN_PASSWORD` from `.env`):
   ```bash
   docker compose exec backend /app/seed
   ```

4. **Access URLs & Ports** (mapped to non-conflicting host ports by default):
   - **Frontend (Nginx SPA + `/api/` proxy)**: `http://localhost:4201`
   - **Backend Health Check**: `http://localhost:8081/api/health`
   - **PostgreSQL 18**: `localhost:5433` (persistent volume `projectsphere_pg_data` mounted at `/var/lib/postgresql`)

---

## API Documentation

- **OpenAPI 3.0.3 Specification**: [backend/docs/openapi.yaml](backend/docs/openapi.yaml)
- **Endpoint Reference**: [backend/docs/API.md](backend/docs/API.md)

---

### End-to-End Testing (Playwright)

ProjectSphere includes a browser-based end-to-end test using Playwright to verify the Super Admin authentication and dashboard workflow against the running application and backend API.

**Workflow covered:**
1. Opens the ProjectSphere login page.
2. Signs in using Super Admin credentials.
3. Verifies successful authentication and redirection to the dashboard.
4. Confirms that platform dashboard metrics and activity sections are displayed.

**Prerequisites:**
- Docker Compose application running.
- Frontend accessible at `http://localhost:4201`.
- Super Admin credentials configured in the root `.env` file.

**Run the E2E test (Windows PowerShell):**

```powershell
cd frontend

# Install Chromium (first-time setup)
npx playwright install chromium

# Load credentials from the root .env file
$envLines = Get-Content ..\.env
$emailLine = $envLines | Where-Object { $_ -match '^SUPER_ADMIN_EMAIL=' } | Select-Object -First 1
$passwordLine = $envLines | Where-Object { $_ -match '^SUPER_ADMIN_PASSWORD=' } | Select-Object -First 1

$env:SUPER_ADMIN_EMAIL = ($emailLine -split '=', 2)[1].Trim().Trim('"').Trim("'")
$env:SUPER_ADMIN_PASSWORD = ($passwordLine -split '=', 2)[1].Trim().Trim('"').Trim("'")

# Execute Playwright tests
npm run test:e2e
```

**Verified result:** 1 Playwright E2E test passed, covering the Super Admin login-to-dashboard workflow.

## Testing & CI/CD

### Commands

```bash
# Backend formatting, unit, integration, security & API E2E tests
cd backend
gofmt -l .
go test -count=1 ./...
go build ./...

# Frontend unit & automated workflow tests (Vitest + HttpTestingController) and production build
cd frontend
npm test -- --watch=false
npm run build

# Docker Compose configuration validation
docker compose config --quiet
```

### Verified Test Scope

- **Backend (`go test -count=1 ./...`)**: Passed across `internal/handler`, `internal/seed`, and `internal/util` using an isolated in-memory SQLite database (`modernc.org/sqlite`), covering auth, JWT, RBAC, onboarding, member-removal revocation, cross-tenant isolation, dashboards, attachments, notifications, audit logs, and demo seed idempotency.
- **Frontend (`npm test -- --watch=false`)**: Passed (`14/14` tests across `src/app/app.spec.ts` and `src/app/e2e-workflow.spec.ts` using Angular TestBed, Router, `authInterceptor`, and `HttpTestingController`).
- **Live Browser E2E**: Playwright browser-based E2E tests are **not** configured or executed in this repository; end-to-end UI workflows are verified via Angular's `HttpTestingController` integration suite and Go HTTP E2E tests.

See [docs/TEST_DOCUMENTATION.md](docs/TEST_DOCUMENTATION.md) for the full test matrix.

### GitHub Actions ([.github/workflows/ci.yml](.github/workflows/ci.yml))
Runs on `push` and `pull_request` to `main`:
- `backend`: `gofmt` check, `go test -count=1 ./...`, and Go binary builds.
- `frontend`: `npm ci`, `npm test -- --watch=false`, and `npm run build`.
- `docker`: `docker compose config --quiet` and Docker image build checks.

---

## Demonstration Workflow

1. **Super Admin Login**: Sign in at `/login` as `SUPER_ADMIN` and view platform KPIs on `/dashboard`.
2. **Organization Registration**: Register a new organization with separate organization contact email and initial `ORGANIZATION_ADMIN` name/email.
3. **Admin Invitation Acceptance**: Open the generated `/accept-invitation?token=...` link, set a strong password, and activate the account.
4. **Organization Admin Login**: Sign in as the new `ORGANIZATION_ADMIN` and view the organization dashboard and `/organization-profile`.
5. **Employee Management**: Create `PROJECT_MANAGER` and `TEAM_MEMBER` accounts, and test employee search, role and status filters.
6. **Project Creation**: Create a project, set dates/priority/status, and assign a `PROJECT_MANAGER`.
7. **Member Assignment**: Open project details and add `TEAM_MEMBER` employees (and verify confirmation dialog on member removal).
8. **Task Creation**: Create tasks in the project and assign them to project members.
9. **Team Member Task Update**: Sign in as `TEAM_MEMBER`, open `My Tasks`, and update task status.
10. **Comments & Attachments**: Post task comments and upload/download deliverable files.
11. **Notifications & Audit Logs**: Verify unread notifications for assignments/updates and review organization audit logs as `ORGANIZATION_ADMIN`.

---

## Security & Multi-Tenant Isolation

- **JWT & Password Hashing**: HS256 JWTs (`golang-jwt/v5`) with issuer/expiry validation; passwords hashed with `bcrypt`; invitation tokens stored solely as SHA-256 hashes with 24-hour expiry and atomic one-time consumption.
- **Server-Resolved Tenant Context**: `AuthMiddleware` re-validates user and organization `ACTIVE` status from PostgreSQL on every request and injects `TenantContext` (`UserID`, `OrganizationID`, `Role`). Frontend-supplied organization IDs are never trusted.
- **Strict Tenant & Role Isolation**: `RequireRoles(...)`, `RequireTenantContext()`, and repository-scoped queries (`OrganizationIDEQ`) prevent cross-tenant access and block `SUPER_ADMIN` from unrestricted access to tenant business records. Removing a project member immediately revokes access to that project's tasks, `My Tasks`, comments, and attachments.
