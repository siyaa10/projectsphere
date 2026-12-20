package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aurex/projectsphere/backend/ent/user"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/testutil"
	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/google/uuid"
)

type apiResp struct {
	Success bool            `json:"success"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
	Error   *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func doJSONRequest(t *testing.T, router http.Handler, method, path string, body interface{}, token string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("failed to encode request body: %v", err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func parseAPIResp(t *testing.T, w *httptest.ResponseRecorder) apiResp {
	t.Helper()
	var resp apiResp
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to parse response JSON (%s): %v", w.Body.String(), err)
	}
	return resp
}

func TestHealthEndpoint(t *testing.T) {
	env := testutil.NewTestEnv(t)
	w := doJSONRequest(t, env.Router, http.MethodGet, "/api/health", nil, "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	resp := parseAPIResp(t, w)
	if !resp.Success {
		t.Fatal("expected success=true")
	}
}

func TestAuthLoginMeLogoutAndUnauthorized(t *testing.T) {
	env := testutil.NewTestEnv(t)
	ctx := context.Background()

	// Bootstrap Super Admin
	if err := env.AuthService.BootstrapSuperAdmin(ctx, "super@projectsphere.local", "SuperPass!123", "Super Admin"); err != nil {
		t.Fatalf("failed to bootstrap super admin: %v", err)
	}

	// Idempotent second bootstrap should succeed without error
	if err := env.AuthService.BootstrapSuperAdmin(ctx, "super@projectsphere.local", "SuperPass!123", "Super Admin"); err != nil {
		t.Fatalf("expected idempotent bootstrap to succeed: %v", err)
	}

	// Unauthenticated access to /api/auth/me must fail with 401
	w := doJSONRequest(t, env.Router, http.MethodGet, "/api/auth/me", nil, "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for missing token, got %d", w.Code)
	}

	// Invalid token must fail with 401
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/auth/me", nil, "invalid.jwt.token")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid token, got %d", w.Code)
	}

	// Invalid login credentials
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/auth/login", dto.LoginRequest{
		Email:    "super@projectsphere.local",
		Password: "WrongPassword!",
	}, "")
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong password, got %d", w.Code)
	}

	// Successful login
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/auth/login", dto.LoginRequest{
		Email:    "super@projectsphere.local",
		Password: "SuperPass!123",
	}, "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid login, got %d: %s", w.Code, w.Body.String())
	}

	resp := parseAPIResp(t, w)
	var loginData dto.LoginResponse
	if err := json.Unmarshal(resp.Data, &loginData); err != nil {
		t.Fatalf("failed to parse login data: %v", err)
	}
	if loginData.AccessToken == "" {
		t.Fatal("expected non-empty access token")
	}
	if loginData.User.Role != util.RoleSuperAdmin {
		t.Fatalf("expected role SUPER_ADMIN, got %s", loginData.User.Role)
	}

	// Ensure password hash is never exposed in JSON
	if bytes.Contains(w.Body.Bytes(), []byte("password_hash")) {
		t.Fatal("response must never contain password_hash")
	}

	// /api/auth/me with valid token
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/auth/me", nil, loginData.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/auth/me, got %d: %s", w.Code, w.Body.String())
	}

	// /api/auth/logout
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/auth/logout", nil, loginData.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/auth/logout, got %d", w.Code)
	}
}

func TestOrganizationLifecycleDuplicatesAndRBAC(t *testing.T) {
	env := testutil.NewTestEnv(t)
	ctx := context.Background()

	// Create Super Admin and login
	_ = env.AuthService.BootstrapSuperAdmin(ctx, "super@projectsphere.local", "SuperPass!123", "Super Admin")
	superLogin, err := env.AuthService.Login(ctx, dto.LoginRequest{
		Email:    "super@projectsphere.local",
		Password: "SuperPass!123",
	})
	if err != nil {
		t.Fatalf("super admin login failed: %v", err)
	}

	// Register an organization as Super Admin
	w := doJSONRequest(t, env.Router, http.MethodPost, "/api/organizations", dto.CreateOrganizationRequest{
		Name:          "Acme Corp",
		ContactEmail:  "contact@acme.test",
		ContactPhone:  "+1-555-0100",
		Address:       "100 Main St",
		AdminFullName: "Acme Initial Admin",
		AdminEmail:    "initadmin@acme.test",
	}, superLogin.AccessToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating organization, got %d: %s", w.Code, w.Body.String())
	}

	resp := parseAPIResp(t, w)
	var org dto.OrganizationRegistrationResponse
	if err := json.Unmarshal(resp.Data, &org); err != nil {
		t.Fatalf("failed to parse organization response: %v", err)
	}
	if org.Code == "" {
		t.Fatal("expected backend-generated organization code")
	}
	if org.Status != "ACTIVE" {
		t.Fatalf("expected ACTIVE status, got %s", org.Status)
	}

	// Duplicate organization name -> 409 Conflict
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/organizations", dto.CreateOrganizationRequest{
		Name:          "Acme Corp",
		ContactEmail:  "other@acme.test",
		AdminFullName: "Other Admin",
		AdminEmail:    "otheradmin@acme.test",
	}, superLogin.AccessToken)
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate org name, got %d", w.Code)
	}

	// Duplicate contact email -> 409 Conflict
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/organizations", dto.CreateOrganizationRequest{
		Name:          "Acme Two",
		ContactEmail:  "contact@acme.test",
		AdminFullName: "Two Admin",
		AdminEmail:    "twoadmin@acme.test",
	}, superLogin.AccessToken)
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate org email, got %d", w.Code)
	}

	// List organizations
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/organizations", nil, superLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 listing orgs, got %d", w.Code)
	}

	// Get organization by ID
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/organizations/"+org.ID.String(), nil, superLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 getting org by id, got %d", w.Code)
	}

	// Create a tenant user (ORGANIZATION_ADMIN) in Acme Corp
	hash, _ := util.HashPassword("TenantPass!123")
	_, err = env.UserRepo.Create(ctx, repository.CreateUserParams{
		OrganizationID: &org.ID,
		FullName:       "Alice OrgAdmin",
		Email:          "alice@acme.test",
		PasswordHash:   hash,
		Role:           user.RoleORGANIZATION_ADMIN,
		Status:         user.StatusACTIVE,
	})
	if err != nil {
		t.Fatalf("failed to create tenant user: %v", err)
	}

	// Tenant user logs in
	tenantLogin, err := env.AuthService.Login(ctx, dto.LoginRequest{
		Email:    "alice@acme.test",
		Password: "TenantPass!123",
	})
	if err != nil {
		t.Fatalf("tenant login failed: %v", err)
	}

	// RBAC: Tenant user must be forbidden from Super Admin organization endpoints
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/organizations", nil, tenantLogin.AccessToken)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for tenant user accessing /api/organizations, got %d", w.Code)
	}
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/organizations", dto.CreateOrganizationRequest{
		Name:          "Unauthorized Org",
		ContactEmail:  "unauth@org.test",
		AdminFullName: "Unauth Admin",
		AdminEmail:    "unauthadmin@org.test",
	}, tenantLogin.AccessToken)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for tenant user creating organization, got %d", w.Code)
	}

	// Deactivate organization as Super Admin
	w = doJSONRequest(t, env.Router, http.MethodPatch, "/api/organizations/"+org.ID.String()+"/status", dto.UpdateOrganizationStatusRequest{
		Status: "INACTIVE",
	}, superLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 deactivating org, got %d: %s", w.Code, w.Body.String())
	}

	// Inactive organization: tenant user login must fail with 403
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/auth/login", dto.LoginRequest{
		Email:    "alice@acme.test",
		Password: "TenantPass!123",
	}, "")
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for tenant login under inactive org, got %d: %s", w.Code, w.Body.String())
	}

	// Inactive organization: previously issued token must also be rejected on /api/auth/me
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/auth/me", nil, tenantLogin.AccessToken)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for existing token when org is deactivated, got %d", w.Code)
	}

	// Reactivate organization as Super Admin
	w = doJSONRequest(t, env.Router, http.MethodPatch, "/api/organizations/"+org.ID.String()+"/status", dto.UpdateOrganizationStatusRequest{
		Status: "ACTIVE",
	}, superLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 reactivating org, got %d", w.Code)
	}

	// Tenant user can now log in again
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/auth/login", dto.LoginRequest{
		Email:    "alice@acme.test",
		Password: "TenantPass!123",
	}, "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 after org reactivation, got %d", w.Code)
	}
}

func TestCrossTenantIsolationAndSuperAdminRestriction(t *testing.T) {
	env := testutil.NewTestEnv(t)
	ctx := context.Background()

	// Create Super Admin
	_ = env.AuthService.BootstrapSuperAdmin(ctx, "super@projectsphere.local", "SuperPass!123", "Super Admin")
	superLogin, _ := env.AuthService.Login(ctx, dto.LoginRequest{
		Email:    "super@projectsphere.local",
		Password: "SuperPass!123",
	})

	// Create Tenant A and Tenant B
	orgA, err := env.OrgService.CreateOrganization(ctx, dto.CreateOrganizationRequest{
		Name:          "Tenant Alpha",
		ContactEmail:  "alpha@test.local",
		AdminFullName: "Alpha Init Admin",
		AdminEmail:    "init@alpha.test",
	})
	if err != nil {
		t.Fatalf("failed creating orgA: %v", err)
	}
	orgB, err := env.OrgService.CreateOrganization(ctx, dto.CreateOrganizationRequest{
		Name:          "Tenant Beta",
		ContactEmail:  "beta@test.local",
		AdminFullName: "Beta Init Admin",
		AdminEmail:    "init@beta.test",
	})
	if err != nil {
		t.Fatalf("failed creating orgB: %v", err)
	}

	hash, _ := util.HashPassword("MemberPass!123")
	userA, err := env.UserRepo.Create(ctx, repository.CreateUserParams{
		OrganizationID: &orgA.ID,
		FullName:       "Alpha Manager",
		Email:          "pm@alpha.test",
		PasswordHash:   hash,
		Role:           user.RolePROJECT_MANAGER,
		Status:         user.StatusACTIVE,
	})
	if err != nil {
		t.Fatalf("failed creating userA: %v", err)
	}

	userB, err := env.UserRepo.Create(ctx, repository.CreateUserParams{
		OrganizationID: &orgB.ID,
		FullName:       "Beta Member",
		Email:          "member@beta.test",
		PasswordHash:   hash,
		Role:           user.RoleTEAM_MEMBER,
		Status:         user.StatusACTIVE,
	})
	if err != nil {
		t.Fatalf("failed creating userB: %v", err)
	}

	// 1. Super Admin must NOT have unrestricted access to tenant-scoped routes
	w := doJSONRequest(t, env.Router, http.MethodGet, "/api/test-tenant/workspace", nil, superLogin.AccessToken)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when Super Admin accesses tenant-scoped route, got %d: %s", w.Code, w.Body.String())
	}

	// 2. Tenant A user can access tenant-scoped route and receives only Org A's server-side ID,
	// even if they try to pass a spoofed organization_id query param!
	loginA, _ := env.AuthService.Login(ctx, dto.LoginRequest{
		Email:    "pm@alpha.test",
		Password: "MemberPass!123",
	})
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/test-tenant/workspace?organization_id="+orgB.ID.String(), nil, loginA.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for tenant A workspace, got %d: %s", w.Code, w.Body.String())
	}
	resp := parseAPIResp(t, w)
	var ws map[string]uuid.UUID
	_ = json.Unmarshal(resp.Data, &ws)
	if ws["organization_id"] != orgA.ID {
		t.Fatalf("expected server-resolved orgA %s, got %s (tenant spoofing must not work)", orgA.ID, ws["organization_id"])
	}

	// 3. Repository-level cross-tenant isolation: Tenant A context cannot fetch Tenant B's user
	tenantACtx := util.WithTenantContext(ctx, util.TenantContext{
		UserID:         userA.ID,
		OrganizationID: &orgA.ID,
		Role:           util.RoleProjectManager,
		Email:          userA.Email,
	})

	if _, err := env.UserRepo.GetByIDScoped(tenantACtx, userB.ID); err == nil {
		t.Fatal("expected cross-tenant GetByIDScoped to fail for Tenant B user")
	}

	// Tenant A can fetch its own user
	fetchedA, err := env.UserRepo.GetByIDScoped(tenantACtx, userA.ID)
	if err != nil || fetchedA.ID != userA.ID {
		t.Fatalf("expected Tenant A to fetch own user, got err=%v", err)
	}

	// ListByOrganization returns only Tenant A users (initial org admin + userA)
	orgAUsers, err := env.UserRepo.ListByOrganization(tenantACtx)
	if err != nil {
		t.Fatalf("ListByOrganization failed: %v", err)
	}
	if len(orgAUsers) != 2 {
		t.Fatalf("expected 2 users in Tenant A list, got %d users", len(orgAUsers))
	}
	for _, u := range orgAUsers {
		if u.OrganizationID == nil || *u.OrganizationID != orgA.ID || u.ID == userB.ID {
			t.Fatalf("unexpected cross-tenant user in Tenant A list: %+v", u)
		}
	}

	// 4. Super Admin context blocked on repository-level tenant-scoped queries
	superCtx := util.WithTenantContext(ctx, util.TenantContext{
		UserID:         superLogin.User.ID,
		OrganizationID: nil,
		Role:           util.RoleSuperAdmin,
		Email:          superLogin.User.Email,
	})
	if _, err := env.UserRepo.ListByOrganization(superCtx); err == nil {
		t.Fatal("expected Super Admin to be blocked from tenant-scoped ListByOrganization")
	}
}
