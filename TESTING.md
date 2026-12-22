# ProjectSphere – Automated Testing & Verification Report

## 1. Testing Overview

- **Project Name**: ProjectSphere – Team & Resource Management Platform
- **Testing Objectives**: Verify functional correctness, multi-tenant data isolation, role-based access control (RBAC), authentication/onboarding security, dashboard analytics accuracy, and frontend form/navigation behavior.
- **Testing Scope**:
  - Go backend unit, security, API integration, and end-to-end tests (`backend/internal/...`).
  - Angular 21 / Vitest component, service, reactive form, interceptor, and router workflow tests (`frontend/src/app/...`).
  - Playwright browser end-to-end test suite (`frontend/e2e/...`).
  - Postman API test collection and local environment (`postman/...`).
- **Testing Strategy**: Layered verification combining isolated in-memory database integration tests in Go, component/service/interceptor unit and workflow tests in Vitest, real-browser E2E specs in Playwright, and API/RBAC checks in Postman.
- **Testing Tools & Technologies**: Go `testing` + `net/http/httptest` + `modernc.org/sqlite`, Angular TestBed + Vitest + `HttpTestingController`, Playwright (`@playwright/test`), Postman Collection v2.1.0.

---

## 2. Test Environment

| Component | Verified Version / Details |
|---|---|
| Operating System | Windows |
| Go | `go1.27.4` (`windows/amd64`) |
| Node.js | `v26.13.1` |
| npm | `11.20.0` |
| Angular | `21.2.0` (`@angular/cli` `21.2.33`) |
| Vitest | `4.0.8` |
| Playwright | `@playwright/test` `1.66.1` (Chromium) |
| Database (Production / Docker) | PostgreSQL `18` |
| Database (Automated Go Tests) | Isolated in-memory SQLite (`modernc.org/sqlite` `v1.64.0`) with foreign keys enabled |

---

## 3. Backend Test Cases

Executed via `go test -v -count=1 ./...` in `backend/` on `2026-12-22`.

| Test ID | Module | Test Scenario | Preconditions | Test Steps | Expected Result | Actual Result | Status |
|---|---|---|---|---|---|---|---|
| BE-01 | Utilities / Security | `TestPasswordHashingAndVerification` | `util` package | Hash password twice, verify valid/invalid passwords, test `< 8` char password | Unique bcrypt salts, valid password matches, invalid/short rejected | Passed (`0.28s`) | PASS |
| BE-02 | Utilities / JWT | `TestJWTGenerationValidationAndExpiration` | `util.JWTManager` | Generate HS256 token, validate claims, test tampered token, wrong secret, expired token | Valid claims extracted; tampered, wrong-secret, and expired tokens rejected | Passed (`0.00s`) | PASS |
| BE-03 | Utilities / Tenant | `TestTenantContextHelpers` | `TenantContext` helpers | Test unauthenticated, `SUPER_ADMIN` context, own org vs cross-tenant org | Unauthenticated and `SUPER_ADMIN` blocked; cross-tenant ownership fails | Passed (`0.00s`) | PASS |
| BE-04 | Health | `TestHealthEndpoint` | Isolated `TestEnv` | `GET /api/health` | `200 OK` with `success: true` | Passed (`0.01s`) | PASS |
| BE-05 | Auth | `TestAuthLoginMeLogoutAndUnauthorized` | Bootstrapped Super Admin | Test idempotent bootstrap, missing/invalid JWT (`401`), wrong password (`401`), login (`200`), `/auth/me`, `/auth/logout` | Auth flows succeed; `password_hash` never exposed | Passed (`0.21s`) | PASS |
| BE-06 | Organizations & RBAC | `TestOrganizationLifecycleDuplicatesAndRBAC` | Super Admin + tenant Org Admin | Create org, test duplicate name/email (`409`), tenant `403` on `/organizations`, deactivate org, verify login & token rejected (`403`), reactivate | Lifecycle enforced; inactive org blocks login and existing tokens | Passed (`0.49s`) | PASS |
| BE-07 | Tenant Isolation | `TestCrossTenantIsolationAndSuperAdminRestriction` | Two tenants (`Org A`, `Org B`) + Super Admin | Super Admin hits `/api/test-tenant/workspace`, Tenant A spoofs `?organization_id=orgB`, repo `GetByIDScoped` / `ListByOrganization` | Super Admin blocked (`403`); spoofed query ignored; cross-tenant repo access fails | Passed (`0.42s`) | PASS |
| BE-08 | Onboarding | `TestOrganizationAdminOnboardingCompleteWorkflow` | Super Admin | Register org + admin, verify SHA-256 hash stored, test duplicate rollback (`409`), pending login rejected, invalid token (`404`), weak password (`400`), accept (`200`), reuse (`409`), login + Org B isolation | Transactional provisioning, one-time consumption, cross-tenant `404` | Passed (`0.77s`) | PASS |
| BE-09 | Onboarding | `TestExpiredInvitationRejected` | Provisioned invitation | Backdate `expires_at` by 1 hour, call `/invitations/validate` and `/invitations/accept` | Both return `410 Gone` | Passed (`0.23s`) | PASS |
| BE-10 | Onboarding | `TestProductionOnboardingHidesDevToken` | `appEnv = "production"` | Call `CreateOrganization` in production mode | `dev_invitation_token` and `dev_invitation_path` are empty | Passed (`0.10s`) | PASS |
| BE-11 | Org Management | `TestOrganizationSearchFilterUpdateAndOrgAdminSelfProfile` | Two orgs + Org Admin | Search `?search=Nova`, filter `?status=INACTIVE`, `PUT /organizations/:id`, `/organizations/me` for Org Admin vs Super Admin (`403`) | Search/filter/update succeed; Super Admin blocked from `/organizations/me` | Passed (`0.42s`) | PASS |
| BE-12 | User Management | `TestUserManagementRBACPrivilegeEscalationAndCrossTenant` | Two orgs + Org Admins | Super Admin (`403`), assign `SUPER_ADMIN`/`ORGANIZATION_ADMIN` (`403`), create PM/TM (`201`), PM/TM blocked (`403`), search/filter, deactivate user, cross-tenant `404` | Escalation blocked; deactivated user login/token blocked (`403`); cross-tenant `404` | Passed (`0.76s`) | PASS |
| BE-13 | E2E Workflow | `TestEndToEndProjectTaskCollaborationDashboardsAndSecurity` | Two orgs, PM, TM, Org Admin | Create project, add member (dup `409`), create task, `My Tasks`, status update, comment, upload `.txt` (`.exe` rejected `400`), download, notifications, 4 dashboards, audit logs, cross-tenant `404` | Full workflow passes; Super Admin audit logs exclude tenant records | Passed (`0.64s`) | PASS |
| BE-14 | Member Revocation | `TestRemovedProjectMemberAccessRevoked` | PM + TM with assigned task & attachment | Remove TM from project, verify `My Tasks` (`0`), dashboard (`0`), `GET /tasks/:id`, `PATCH /status`, comments, attachment download (`403`), PM retains access | Removed member immediately loses all project task/comment/file access | Passed (`0.37s`) | PASS |
| BE-15 | Demo Seed | `TestSeedDemoDataIdempotencyAndProductionGuard` | Isolated `TestEnv` | Call `SeedDemoData` in `production` (error), call twice in `development` | Production rejected; first run creates 7 users/3 projects/12 tasks; second creates 0 | Passed (`0.15s`) | PASS |
| BE-16 | Project & Task Deletion | `TestProjectAndTaskDeletionCascadesAndRollback` | Two orgs, PMs, TM, project with members/tasks/comments/attachments | Delete empty project, project with members, full cascade project, test `403`/`404` RBAC/tenant isolation, simulate DB trigger failure for rollback, delete task with comments/attachments | Dependent DB records deleted in order inside Ent tx; physical files deleted only post-commit; rollback preserves all DB/file state | Passed (`0.50s`) | PASS |

---

## 4. Frontend Test Cases

Executed via `npm.cmd test -- --watch=false` in `frontend/` on `2026-12-22`.

| Test ID | Module | Test Scenario | Preconditions | Test Steps | Expected Result | Actual Result | Status |
|---|---|---|---|---|---|---|---|
| FE-01 | Root App | `should create the root app component` | `TestBed` with `App` | Compile and instantiate `App` | Component instance is truthy | Passed | PASS |
| FE-02 | Auth Form | `should validate login form email and password requirements` | `LoginComponent` | Set invalid email/empty password, then valid credentials | Form invalid on bad input, valid on proper input | Passed | PASS |
| FE-03 | Routing | `should map all authenticated roles to /dashboard and null to /login` | `AuthService` | Call `getDefaultRouteForRole` for all 4 roles and `null` | Roles map to `/dashboard`; `null` maps to `/login` | Passed | PASS |
| FE-04 | Projects | `should validate project creation reactive form` | `ProjectListComponent` | Check initial invalid state, patch required fields | Form transitions from invalid to valid | Passed | PASS |
| FE-05 | Tasks | `should validate task creation reactive form` | `TaskListComponent` | Check initial invalid state, patch `project_id`, `title`, `priority`, `status` | Form transitions from invalid to valid | Passed | PASS |
| FE-06 | ProjectService | `should call ProjectService listProjects with pagination and filters` | `HttpTestingController` | Call `listProjects({ search, status, page, page_size })` | `GET /projects` includes expected query params | Passed | PASS |
| FE-07 | Onboarding | `should require organization and initial admin fields when registering an organization` | `OrganizationListComponent` | Call `openCreateModal()`, patch org + admin fields | Form requires all org and initial admin fields | Passed | PASS |
| FE-08 | Onboarding | `should validate invitation password strength and mismatch on AcceptInvitationComponent` | `AcceptInvitationComponent` | Test weak password, mismatched confirm, matching strong password | Weak and mismatched inputs rejected; valid input passes | Passed | PASS |
| FE-09 | InvitationService | `should call InvitationService validate and accept endpoints` | `HttpTestingController` | Call `validateInvitation` and `acceptInvitation` | `GET /invitations/validate` and `POST /invitations/accept` issued | Passed | PASS |
| FE-10 | Employees | `should reset search and filters when clearing EmployeeListComponent filters` | `EmployeeListComponent` | Populate search/role/status, call `clearFilters()` | Inputs reset to `""` and `GET /users` called with no filter params | Passed | PASS |
| FE-11 | Membership | `should require confirmation before removing a project member` | `ProjectDetailComponent` | Call `removeMember`, verify no `DELETE`, call `confirmRemoveMember()` | `DELETE /members/:userId` sent only after confirmation | Passed | PASS |
| FE-12 | Profile | `should load authenticated user profile in ProfileComponent` | `ProfileComponent` | Initialize component and flush `GET /auth/me` | Profile and organization code signals populated | Passed | PASS |
| FE-13 | Charts | `should render DonutChartComponent, BarChartComponent, and TrendChartComponent for populated and empty datasets` | Chart components | Pass populated segments and zero-value segments | Totals/arcs computed; empty state message shown when zero | Passed | PASS |
| FE-14 | Dashboard | `should compute chart segments in DashboardComponent for Super Admin data` | `DashboardComponent` | Flush `GET /dashboard` with `SUPER_ADMIN` counts | `superOrgStatusSegments` maps Active/Inactive counts | Passed | PASS |
| FE-15 | E2E Workflow | `completes PM login -> dashboard -> project creation -> task creation workflow` | `e2e-workflow.spec.ts` + `authInterceptor` | Login as PM, fetch dashboard, create project, create task, navigate to `/organizations` | Bearer token attached; project/task created; `roleGuard` redirects PM to `/dashboard` | Passed (`239ms`) | PASS |
| FE-16 | Auth Interceptor | `clears session and redirects to /login on 401 Unauthorized from API` | `e2e-workflow.spec.ts` | Login, flush `401` on `GET /dashboard` | Session cleared (`isAuthenticated() === false`) and router navigates to `/login` | Passed | PASS |

---

## 5. Playwright E2E Test Cases

Configured in `frontend/playwright.config.ts` (loads root `.env` automatically, `baseURL: http://localhost:4201` by default). Executed via `npm.cmd run test:e2e` in `frontend/` against the running Docker-based ProjectSphere application (`8 passed`, `0 failed`, `0 skipped` in `9.6s`).

| Test ID | Scenario | Preconditions | Test Steps | Expected Result | Actual Result | Status |
|---|---|---|---|---|---|---|
| PW-01 | Super Admin can sign in and view the platform dashboard | Live stack running; `SUPER_ADMIN_EMAIL` & `SUPER_ADMIN_PASSWORD` in `.env` | Open `/login`, fill credentials, submit, assert `/dashboard` and KPI cards | Redirects to `/dashboard`; `Total Organizations`, `Recent Organizations`, `Platform Activity` visible | Passed in Chromium against live Docker stack | PASS |
| PW-02 | Invalid login credentials display authentication error without redirecting | Live stack running | Open `/login`, enter invalid credentials, submit | Remains on `/login` and displays `role="alert"` error | Passed in Chromium against live Docker stack | PASS |
| PW-03 | Organization Admin can sign in and access organization-scoped navigation | Live stack + `E2E_ORG_ADMIN_EMAIL` & password env vars | Sign in as Org Admin, inspect sidebar links, navigate to `/employees` | `Employees`, `Organization Profile`, `Projects`, `Audit Logs` visible; `Organizations` hidden | Passed in Chromium against live Docker stack | PASS |
| PW-04 | Project Manager can sign in and access project and task navigation | Live stack + `E2E_PM_EMAIL` & password env vars | Sign in as PM, inspect sidebar links | `Projects`, `All Tasks`, `My Tasks` visible; `Employees` and `Organizations` hidden | Passed in Chromium against live Docker stack | PASS |
| PW-05 | Team Member can sign in and view My Tasks | Live stack + `E2E_TEAM_MEMBER_EMAIL` & password env vars | Sign in as TM, verify sidebar, navigate to `/my-tasks` | `My Tasks` visible; `All Tasks` and `Employees` hidden; `/my-tasks` loads | Passed in Chromium against live Docker stack | PASS |
| PW-06 | Project Manager can create a project and task and clean up created records | Live stack + `E2E_PM_EMAIL` & password env vars | Sign in as PM, create unique project, create unique task, delete task, delete project | Project and task created, visible in tables, and cleanly deleted | Passed in Chromium against live Docker stack | PASS |
| PW-07 | Role-based route guards block unauthorized direct URL navigation | Live stack + `E2E_TEAM_MEMBER_EMAIL` & password env vars | Sign in as TM, navigate directly to `/organizations`, `/employees`, `/audit-logs` | Redirected to `/dashboard` on all unauthorized routes | Passed in Chromium against live Docker stack | PASS |
| PW-08 | Sign Out clears session and redirects protected routes back to login | Live stack + `SUPER_ADMIN_EMAIL` & `SUPER_ADMIN_PASSWORD` | Sign in, click `Sign Out`, attempt `page.goto('/dashboard')` | Redirected to `/login` on logout and when revisiting `/dashboard` | Passed in Chromium against live Docker stack | PASS |

---

## 6. Security Test Cases

| Security Area | Scenario | Verification Mechanism | Status |
|---|---|---|---|
| RBAC (`SUPER_ADMIN`) | Super Admin blocked from `/api/users`, `/api/organizations/me`, `/api/projects`, `/api/tasks`, and tenant audit logs (`403`) | Go Integration (`BE-07`, `BE-11`, `BE-12`, `BE-13`) | PASS |
| RBAC (`PROJECT_MANAGER` / `TEAM_MEMBER`) | Non-admins blocked from `/api/users`, `/api/organizations`, `/api/audit-logs`; TM blocked from creating projects or deleting tasks (`403`); unauthorized routes redirect to `/dashboard` | Go Integration (`BE-12`, `BE-13`, `BE-16`) + Angular (`FE-15`) + Playwright (`PW-03`–`PW-07`) | PASS |
| Session & Logout | Sign Out clears client session and blocks revisiting protected `/dashboard` route (`-> /login`) | Angular (`FE-16`) + Playwright (`PW-08`) + Go Integration (`BE-05`) | PASS |
| Privilege Escalation | Organization Admin cannot create or elevate users to `SUPER_ADMIN` or `ORGANIZATION_ADMIN` (`403`) | Go Integration (`BE-12`) | PASS |
| Tenant Isolation | Spoofed `organization_id` query param ignored; cross-tenant `GET/PUT/PATCH` on users, projects, tasks, and attachments return `404` | Go Integration (`BE-07`, `BE-12`, `BE-13`) | PASS |
| Membership Revocation | Removed project member immediately loses access to `My Tasks`, Dashboard counts, task details, status updates, comments, and attachment downloads (`403`) | Go Integration (`BE-14`) | PASS |
| Onboarding & Tokens | Invitation tokens stored as SHA-256 hashes; expired (`410`) and reused (`409`) tokens rejected; production hides `dev_invitation_token` | Go Integration (`BE-08`, `BE-09`, `BE-10`) | PASS |
| Account & Org Status | Deactivated user or user in deactivated organization cannot log in or use existing JWTs (`403`) | Go Integration (`BE-06`, `BE-12`) | PASS |
| File Upload Security | Disallowed file extensions (`.exe`) rejected (`400`); server-side UUID filenames and path-traversal checks enforced | Go Integration (`BE-13`) | PASS |

---

## 7. Test Execution Results

Consolidated summary from actual executions on `2026-12-22`:

| Testing Category | Test Files | Total Tests | Passed | Failed | Skipped |
|---|---:|---:|---:|---:|---:|
| Go Backend (`go test -v -count=1 ./...`) | 6 | 16 | 16 | 0 | 0 |
| Angular / Vitest (`npm.cmd test -- --watch=false`) | 2 | 16 | 16 | 0 | 0 |
| Playwright E2E (`npm.cmd run test:e2e`) | 2 | 8 | 8 | 0 | 0 |
| **Total automated tests** | **10** | **40** | **40** | **0** | **0** |

Postman API requests were executed separately and are not included in this automated test total.

---

## 8. Defects and Observations

1. **Initial Playwright Configuration (Resolved)**:
   - **Observation**: The initial Playwright run failed when credentials were not manually exported because `frontend/playwright.config.ts` did not load the root `.env` file.
   - **Resolution**: Added a dependency-free `loadRootEnv()` helper in `frontend/playwright.config.ts` to read `../.env` automatically without modifying `.env`.

2. **Project & Task Deletion HTTP 500 (Resolved)**:
   - **Observation**: Deleting a project with dependent records returned HTTP 500 because the Ent relationships use `OnDelete: schema.NoAction`.
   - **Resolution**: Updated project and task deletion to use tenant-scoped Ent transactions, deleting dependent records in order and removing physical attachment files only after the database transaction commits. Rollback behavior is covered by `TestProjectAndTaskDeletionCascadesAndRollback` (`BE-16`).

3. **Postman API Collection**:
   - **Verification**: The final Postman collection contains 15 selected requests covering health, authentication, organization and employee management, role restrictions, projects, tasks, comments, and dashboard access. The requests were executed separately from the automated Go, Vitest, and Playwright suites.

---

## 9. Test Evidence

Evidence screenshots are stored in `screenshots(evidence)/`, including application workflows, Docker status, backend health, GitHub Actions, and Playwright results.

Selected Postman evidence includes:
- `postman-health-check.png`
- `postman-super-admin-login.png`
- `postman-invalid-login.png`
- `postman-organization-admin-login.png`
- `postman-create-project.png`
- `postman-list-projects.png`
- `postman-add-project-member.png`
- `postman-create-task.png`
- `postman-update-task-status.png`
- `postman-add-task-comment.png`

Playwright execution evidence:
- `playwright-e2e-test-results.png`

The Postman collection and environment files are located in `postman/`.
