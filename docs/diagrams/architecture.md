# ProjectSphere System Architecture

```mermaid
flowchart TB
    User["Browser / Client"]

    subgraph DockerNetwork["Docker / Runtime Infrastructure"]
        Nginx["Nginx Reverse Proxy & Static SPA\n(Angular 21 Standalone Bundle)"]
        subgraph GoBackend["Go 1.27.4 + Gin REST API (:8080)"]
            Middleware["Global & Security Middleware\n(Recovery, Structured Logger, CORS, AuthMiddleware, RequireRoles, RequireTenantContext)"]
            Handlers["HTTP Handlers\n(Health, Auth, Invitation, Organization, User, Project, Task, Notification, Audit, Dashboard)"]
            Services["Business Services\n(Auth, Invitation, Organization, User, Project, Task, Notification, Audit, Dashboard)"]
            Repos["Tenant-Scoped Repositories\n(Organization, User, Invitation, Project, Task, Notification, Audit)"]
            EntORM["Ent ORM Client\n(Type-safe Queries & Transactions)"]
            Storage["LocalFileStorage\n(/app/uploads, UUID Filenames, Path Traversal Guard)"]
        end
        Postgres[("PostgreSQL 18\nShared Multi-Tenant Database\n(projectsphere_pg_data)")]
    end

    User -->|"HTTPS / HTTP (:4201)"| Nginx
    Nginx -->|"Static Assets (/)"| User
    Nginx -->|"/api/* Proxy"| Middleware
    Middleware --> Handlers
    Handlers --> Services
    Services --> Repos
    Services --> Storage
    Repos --> EntORM
    EntORM -->|"TCP :5432 (pg/lib/pq)"| Postgres
```

## Layer Responsibilities

1. **Angular 21 Frontend (`frontend/`)**: Standalone components, Signals, reactive forms, `authInterceptor` (Bearer JWT injection & 401 session handling), `authGuard`, `guestGuard`, and `roleGuard`.
2. **Nginx (`frontend/nginx.conf`)**: Serves the production Angular bundle with SPA fallback (`try_files $uri $uri/ /index.html`) and proxies `/api/` to `backend:8080`.
3. **Middleware (`backend/internal/middleware/`)**: Validates HS256 JWTs, loads the user and organization from PostgreSQL on every request, enforces `ACTIVE` user & organization status, and injects `TenantContext` (`UserID`, `OrganizationID`, `Role`).
4. **Services & Repositories (`backend/internal/service/`, `backend/internal/repository/`)**: Enforce RBAC, tenant isolation (`RequireTenantOrganizationID`), project membership checks, transactional onboarding, and immutable audit/notification generation.
5. **Ent ORM & PostgreSQL 18 (`backend/ent/schema/`, `backend/migrations/`)**: Stores all platform and tenant-scoped records with foreign keys, unique constraints, and composite tenant indexes.
