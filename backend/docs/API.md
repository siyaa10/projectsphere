# ProjectSphere REST API Documentation

Base URL: `http://localhost:8080/api`

All responses use a consistent JSON envelope (`success`, `message`, `data` or `error: { code, message, details }`).

## Health
- `GET /api/health` (Public)

## Authentication & Onboarding
- `POST /api/auth/login` (Public)
- `POST /api/auth/logout` (Authenticated)
- `GET /api/auth/me` (Authenticated)
- `GET /api/invitations/validate?token=...` (Public): Validates an onboarding invitation token and returns organization/admin metadata.
- `POST /api/invitations/accept` (Public): Consumes a one-time invitation token, sets a strong password, and activates the Organization Admin account.

## Dashboard
- `GET /api/dashboard` (Authenticated): Returns role-specific database-calculated statistics (`super_admin`, `org_admin`, `project_manager`, or `team_member`).

## Organizations
- `POST /api/organizations` (`SUPER_ADMIN`): Transactionally creates the organization, provisions its initial `ORGANIZATION_ADMIN` account, and creates a 24-hour hashed invitation.
- `GET /api/organizations?search=&status=` (`SUPER_ADMIN`)
- `GET /api/organizations/:id` (`SUPER_ADMIN`)
- `PUT /api/organizations/:id` (`SUPER_ADMIN`)
- `PATCH /api/organizations/:id/status` (`SUPER_ADMIN`)
- `GET /api/organizations/me` (`ORGANIZATION_ADMIN`)
- `PUT /api/organizations/me` (`ORGANIZATION_ADMIN`)

## Users / Employees
- `GET /api/users?search=&role=&status=` (`ORGANIZATION_ADMIN`, `PROJECT_MANAGER`)
- `GET /api/users/:id` (`ORGANIZATION_ADMIN`)
- `POST /api/users` (`ORGANIZATION_ADMIN`)
- `PUT /api/users/:id` (`ORGANIZATION_ADMIN`)
- `PATCH /api/users/:id/status` (`ORGANIZATION_ADMIN`)

## Projects & Membership (Tenant-Scoped)
- `POST /api/projects` (`ORGANIZATION_ADMIN`, `PROJECT_MANAGER`)
- `GET /api/projects?search=&status=&priority=&manager_id=&page=&page_size=&sort_by=&sort_dir=` (Tenant-scoped)
- `GET /api/projects/:id` (Authorized members/admins)
- `PUT /api/projects/:id` (`ORGANIZATION_ADMIN`, assigned `PROJECT_MANAGER`)
- `DELETE /api/projects/:id` (`ORGANIZATION_ADMIN`, assigned `PROJECT_MANAGER`)
- `GET /api/projects/:id/members` (Authorized members/admins)
- `POST /api/projects/:id/members` (`ORGANIZATION_ADMIN`, assigned `PROJECT_MANAGER`)
- `DELETE /api/projects/:id/members/:userId` (`ORGANIZATION_ADMIN`, assigned `PROJECT_MANAGER`)

## Tasks, Comments & Attachments (Tenant-Scoped)
- `POST /api/tasks` (`ORGANIZATION_ADMIN`, assigned `PROJECT_MANAGER`)
- `GET /api/tasks?search=&status=&priority=&project_id=&assignee_id=&overdue=&page=&page_size=&sort_by=&sort_dir=` (Tenant-scoped)
- `GET /api/tasks/my?search=&status=&priority=&overdue=&page=&page_size=&sort_by=&sort_dir=` (Authenticated user's assigned tasks)
- `GET /api/tasks/:id` (Authorized project members/assignee/admins)
- `PUT /api/tasks/:id` (`ORGANIZATION_ADMIN`, assigned `PROJECT_MANAGER`)
- `PATCH /api/tasks/:id/status` (`ORGANIZATION_ADMIN`, assigned `PROJECT_MANAGER`, or assigned `TEAM_MEMBER`)
- `DELETE /api/tasks/:id` (`ORGANIZATION_ADMIN`, assigned `PROJECT_MANAGER`)
- `GET /api/tasks/:id/comments`
- `POST /api/tasks/:id/comments`
- `DELETE /api/tasks/:id/comments/:commentId`
- `GET /api/tasks/:id/attachments`
- `POST /api/tasks/:id/attachments` (`multipart/form-data`, field `file`)
- `GET /api/attachments/:attachmentId/download`

## Notifications
- `GET /api/notifications?unread_only=&page=&page_size=` (Recipient-only)
- `GET /api/notifications/unread-count` (Recipient-only)
- `PATCH /api/notifications/:id/read` (Recipient-only)
- `PATCH /api/notifications/read-all` (Recipient-only)

## Audit Logs (Immutable, Read-Only)
- `GET /api/audit-logs?search=&action=&entity_type=&page=&page_size=` (`SUPER_ADMIN` sees platform logs only; `ORGANIZATION_ADMIN` sees own organization logs only)
