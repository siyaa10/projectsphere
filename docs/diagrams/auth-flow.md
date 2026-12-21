# ProjectSphere Authentication, Onboarding & Authorization Flow

```mermaid
sequenceDiagram
    autonumber
    actor SuperAdmin as Super Admin
    actor OrgAdmin as Invited Org Admin
    participant UI as Angular 21 UI
    participant API as Gin API + Middleware
    participant DB as PostgreSQL (Ent)

    rect rgb(238, 242, 255)
        Note over SuperAdmin,DB: 1. Transactional Organization & Admin Onboarding
        SuperAdmin->>UI: Submit Register Organization + Admin Details
        UI->>API: POST /api/organizations (Bearer JWT)
        API->>API: AuthMiddleware + RequireRoles(SUPER_ADMIN)
        API->>DB: BEGIN TX -> Create Organization (ACTIVE), User (ORGANIZATION_ADMIN, INACTIVE), UserInvitation (SHA-256 hash, 24h TTL)
        DB-->>API: COMMIT TX
        API-->>UI: 201 Created (dev_invitation_path in non-production)
    end

    rect rgb(236, 253, 245)
        Note over OrgAdmin,DB: 2. One-Time Invitation Acceptance
        OrgAdmin->>UI: Open /accept-invitation?token=...
        UI->>API: GET /api/invitations/validate?token=...
        API->>DB: Lookup SHA-256(token), check not consumed, not expired, org ACTIVE
        API-->>UI: 200 OK (Org & Admin metadata)
        OrgAdmin->>UI: Submit strong password
        UI->>API: POST /api/invitations/accept
        API->>DB: BEGIN TX -> Atomic Update consumed_at WHERE consumed_at IS NULL, set bcrypt hash & status ACTIVE
        DB-->>API: COMMIT TX + AuditLog(ADMIN_INVITATION_ACCEPTED)
        API-->>UI: 200 OK -> Redirect to /login
    end

    rect rgb(248, 250, 252)
        Note over OrgAdmin,DB: 3. Common Login & Tenant-Scoped API Enforcement
        OrgAdmin->>UI: POST /api/auth/login (email, password)
        API->>DB: Verify bcrypt hash, User ACTIVE, Organization ACTIVE
        API-->>UI: 200 OK (HS256 JWT + UserSummary)
        OrgAdmin->>UI: Request /api/projects or /api/tasks
        UI->>API: GET /api/projects (Authorization: Bearer JWT)
        API->>API: AuthMiddleware re-verifies DB User/Org status & injects TenantContext
        API->>API: RequireTenantContext() blocks SUPER_ADMIN from tenant records
        API->>DB: Query scoped by server-side TenantContext.OrganizationID
        DB-->>API: Tenant-isolated records
        API-->>UI: 200 OK
    end
```
