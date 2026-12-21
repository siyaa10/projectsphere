# ProjectSphere Test Documentation

## Execution Commands

### Backend Tests (Go)
```bash
cd backend
gofmt -l .
go test -count=1 ./...
```
- Runs unit tests, API integration tests, onboarding tests, RBAC/multi-tenant security tests, and end-to-end backend workflows using an isolated in-memory SQLite database (`modernc.org/sqlite`), or against PostgreSQL if `TEST_DATABASE_URL` is set.

### Frontend Tests (Angular 21 / Vitest)
```bash
cd frontend
npm test -- --watch=false
```

### Docker Compose Configuration Validation
```bash
docker compose config --quiet
```

---

## Backend Test Suite Coverage

| Package | Test Function | What It Verifies |
|---|---|---|
| `internal/util` | `TestPasswordHashingAndVerification` | Bcrypt hashing, unique salts, verification, minimum length enforcement |
| `internal/util` | `TestJWTGenerationValidationAndExpiration` | HS256 JWT claims, signature tampering, wrong secret, expiration rejection |
| `internal/util` | `TestTenantContextHelpers` | `RequireTenantOrganizationID`, `VerifyTenantOwnership`, Super Admin tenant-scope block |
| `internal/handler` | `TestHealthEndpoint` | `GET /api/health` returns `200 OK` with database status |
| `internal/handler` | `TestAuthLoginMeLogoutAndUnauthorized` | Super Admin bootstrap idempotency, login, invalid credentials (`401`), `/api/auth/me`, logout |
| `internal/handler` | `TestOrganizationLifecycleDuplicatesAndRBAC` | Org registration, duplicate name/email (`409`), tenant RBAC (`403`), org deactivation blocks login & existing tokens |
| `internal/handler` | `TestCrossTenantIsolationAndSuperAdminRestriction` | Super Admin blocked from tenant routes (`403`), spoofed `organization_id` ignored, cross-tenant repo queries blocked |
| `internal/handler` | `TestOrganizationSearchFilterUpdateAndOrgAdminSelfProfile` | Org search/filter/update, `/api/organizations/me` for Org Admin, Super Admin denied (`403`) |
| `internal/handler` | `TestUserManagementRBACPrivilegeEscalationAndCrossTenant` | Employee CRUD, privilege escalation (`403`), deactivated user blocking, cross-tenant ID rejection (`404`) |
| `internal/handler` | `TestEndToEndProjectTaskCollaborationDashboardsAndSecurity` | Full E2E: Org A/B setup, Project CRUD, Membership, Task CRUD, My Tasks, Comments, Attachments (`.exe` rejected, authorized download), Notifications, 4 Role Dashboards, Audit Logs, Cross-tenant `404` |
| `internal/handler` | `TestRemovedProjectMemberAccessRevoked` | Security regression: removing a member immediately revokes My Tasks, Dashboard, `GET /api/tasks/:id`, `PATCH /status`, comments, and attachment downloads (`403`) |
| `internal/handler` | `TestOrganizationAdminOnboardingCompleteWorkflow` | Transactional org + admin creation, SHA-256 token hashing, duplicate rollback, pending login rejection, weak password rejection, one-time consumption, cross-tenant isolation |
| `internal/handler` | `TestExpiredInvitationRejected` | Expired invitations return `410 Gone` on validate and accept |
| `internal/handler` | `TestProductionOnboardingHidesDevToken` | `APP_ENV=production` never exposes `dev_invitation_token` or `dev_invitation_path` |
| `internal/seed` | `TestSeedDemoDataIdempotencyAndProductionGuard` | Demo seed creates 1 org, 7 users, 3 projects, 12 tasks; re-run creates `0` duplicates; blocked in production |

## Frontend Test Suite Coverage

| File | Test Case | What It Verifies |
|---|---|---|
| `src/app/app.spec.ts` | Root app creation | `App` component compiles and instantiates |
| `src/app/app.spec.ts` | Login form validation | Email & password required validators |
| `src/app/app.spec.ts` | Role-based default routing | All 4 roles map to `/dashboard`, unauthenticated to `/login` |
| `src/app/app.spec.ts` | Project reactive form validation | Required project fields |
| `src/app/app.spec.ts` | Task reactive form validation | Required task & project fields |
| `src/app/app.spec.ts` | `ProjectService.listProjects` | Query parameter serialization (`search`, `status`, `page`) |
| `src/app/app.spec.ts` | Organization + Admin onboarding form | Initial admin fields required on org registration |
| `src/app/app.spec.ts` | Invitation password strength & mismatch | `AcceptInvitationComponent` password rules & confirmation |
| `src/app/app.spec.ts` | `InvitationService` | `GET /invitations/validate` & `POST /invitations/accept` |
| `src/app/app.spec.ts` | `EmployeeListComponent.clearFilters()` | Resets search, role, status filters & reloads list |
| `src/app/app.spec.ts` | `ProjectDetailComponent.removeMember()` | Requires confirmation before `DELETE /members/:userId` |
| `src/app/app.spec.ts` | `ProfileComponent` | Loads `/auth/me` profile & organization context |
| `src/app/e2e-workflow.spec.ts` | Full PM E2E workflow & RBAC | Login → Bearer interceptor → Dashboard → Create Project → Create Task → `roleGuard` blocks `/organizations` |
| `src/app/e2e-workflow.spec.ts` | 401 session expiration handling | `authInterceptor` clears session and redirects to `/login` |
