package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/aurex/projectsphere/backend/ent/user"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/repository"
	"github.com/aurex/projectsphere/backend/internal/testutil"
	"github.com/aurex/projectsphere/backend/internal/util"
)

func TestOrganizationSearchFilterUpdateAndOrgAdminSelfProfile(t *testing.T) {
	env := testutil.NewTestEnv(t)
	ctx := context.Background()

	_ = env.AuthService.BootstrapSuperAdmin(ctx, "super@projectsphere.local", "SuperPass!123", "Super Admin")
	superLogin, _ := env.AuthService.Login(ctx, dto.LoginRequest{
		Email:    "super@projectsphere.local",
		Password: "SuperPass!123",
	})

	org1, _ := env.OrgService.CreateOrganization(ctx, dto.CreateOrganizationRequest{
		Name:          "Nova Dynamics",
		ContactEmail:  "info@novadynamics.test",
		ContactPhone:  "111-222-3333",
		Address:       "10 Tech Way",
		AdminFullName: "Nova Init Admin",
		AdminEmail:    "init@novadynamics.test",
	})
	org2, _ := env.OrgService.CreateOrganization(ctx, dto.CreateOrganizationRequest{
		Name:          "Zenith Labs",
		ContactEmail:  "hello@zenith.test",
		AdminFullName: "Zenith Init Admin",
		AdminEmail:    "init@zenith.test",
	})
	_, _ = env.OrgService.UpdateOrganizationStatus(ctx, org2.ID, "INACTIVE")

	// Search by name
	w := doJSONRequest(t, env.Router, http.MethodGet, "/api/organizations?search=Nova", nil, superLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	resp := parseAPIResp(t, w)
	var list []dto.OrganizationResponse
	_ = json.Unmarshal(resp.Data, &list)
	if len(list) != 1 || list[0].ID != org1.ID {
		t.Fatalf("expected 1 org matching Nova, got %d", len(list))
	}

	// Filter by status=INACTIVE
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/organizations?status=INACTIVE", nil, superLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	resp = parseAPIResp(t, w)
	_ = json.Unmarshal(resp.Data, &list)
	if len(list) != 1 || list[0].ID != org2.ID {
		t.Fatalf("expected 1 INACTIVE org, got %d", len(list))
	}

	// Super Admin updates org1
	w = doJSONRequest(t, env.Router, http.MethodPut, "/api/organizations/"+org1.ID.String(), dto.UpdateOrganizationRequest{
		Name:         "Nova Dynamics Inc",
		ContactEmail: "info@novadynamics.test",
		ContactPhone: "999-888-7777",
		Address:      "20 Tech Way",
	}, superLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 updating org, got %d: %s", w.Code, w.Body.String())
	}

	// Super Admin cannot access /api/organizations/me (tenant-scoped endpoint)
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/organizations/me", nil, superLogin.AccessToken)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for Super Admin on /api/organizations/me, got %d", w.Code)
	}

	// Create Organization Admin for org1
	hash, _ := util.HashPassword("AdminPass!123")
	_, err := env.UserRepo.Create(ctx, repository.CreateUserParams{
		OrganizationID: &org1.ID,
		FullName:       "Nova Admin",
		Email:          "admin@novadynamics.test",
		PasswordHash:   hash,
		Role:           user.RoleORGANIZATION_ADMIN,
		Status:         user.StatusACTIVE,
	})
	if err != nil {
		t.Fatalf("failed creating org admin: %v", err)
	}

	orgAdminLogin, _ := env.AuthService.Login(ctx, dto.LoginRequest{
		Email:    "admin@novadynamics.test",
		Password: "AdminPass!123",
	})

	// Organization Admin views own org profile
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/organizations/me", nil, orgAdminLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/organizations/me, got %d: %s", w.Code, w.Body.String())
	}

	// Organization Admin updates own org profile
	w = doJSONRequest(t, env.Router, http.MethodPut, "/api/organizations/me", dto.UpdateOrganizationRequest{
		Name:         "Nova Dynamics Global",
		ContactEmail: "contact@novadynamics.test",
		ContactPhone: "555-000-1111",
		Address:      "300 Innovation Blvd",
	}, orgAdminLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 updating own org, got %d: %s", w.Code, w.Body.String())
	}

	// Organization Admin cannot access another org via /:id
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/organizations/"+org2.ID.String(), nil, orgAdminLogin.AccessToken)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for Org Admin accessing /api/organizations/:id, got %d", w.Code)
	}
}

func TestUserManagementRBACPrivilegeEscalationAndCrossTenant(t *testing.T) {
	env := testutil.NewTestEnv(t)
	ctx := context.Background()

	_ = env.AuthService.BootstrapSuperAdmin(ctx, "super@projectsphere.local", "SuperPass!123", "Super Admin")
	superLogin, _ := env.AuthService.Login(ctx, dto.LoginRequest{
		Email:    "super@projectsphere.local",
		Password: "SuperPass!123",
	})

	orgA, _ := env.OrgService.CreateOrganization(ctx, dto.CreateOrganizationRequest{
		Name:          "Org Alpha",
		ContactEmail:  "alpha@org.test",
		AdminFullName: "Alpha Init Admin",
		AdminEmail:    "init@alpha.org.test",
	})
	orgB, _ := env.OrgService.CreateOrganization(ctx, dto.CreateOrganizationRequest{
		Name:          "Org Beta",
		ContactEmail:  "beta@org.test",
		AdminFullName: "Beta Init Admin",
		AdminEmail:    "init@beta.org.test",
	})

	hash, _ := util.HashPassword("Pass!12345")
	_, _ = env.UserRepo.Create(ctx, repository.CreateUserParams{
		OrganizationID: &orgA.ID,
		FullName:       "Alpha Admin",
		Email:          "admin@alpha.test",
		PasswordHash:   hash,
		Role:           user.RoleORGANIZATION_ADMIN,
		Status:         user.StatusACTIVE,
	})
	_, _ = env.UserRepo.Create(ctx, repository.CreateUserParams{
		OrganizationID: &orgB.ID,
		FullName:       "Beta Admin",
		Email:          "admin@beta.test",
		PasswordHash:   hash,
		Role:           user.RoleORGANIZATION_ADMIN,
		Status:         user.StatusACTIVE,
	})
	betaEmp, _ := env.UserRepo.Create(ctx, repository.CreateUserParams{
		OrganizationID: &orgB.ID,
		FullName:       "Beta Member",
		Email:          "member@beta.test",
		PasswordHash:   hash,
		Role:           user.RoleTEAM_MEMBER,
		Status:         user.StatusACTIVE,
	})

	alphaLogin, _ := env.AuthService.Login(ctx, dto.LoginRequest{
		Email:    "admin@alpha.test",
		Password: "Pass!12345",
	})

	// 1. Super Admin must be blocked from tenant employee management
	w := doJSONRequest(t, env.Router, http.MethodGet, "/api/users", nil, superLogin.AccessToken)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for Super Admin on /api/users, got %d", w.Code)
	}

	// 2. Privilege escalation: Org Admin cannot create SUPER_ADMIN or ORGANIZATION_ADMIN
	for _, forbiddenRole := range []string{"SUPER_ADMIN", "ORGANIZATION_ADMIN"} {
		w = doJSONRequest(t, env.Router, http.MethodPost, "/api/users", dto.CreateUserRequest{
			FullName: "Escalated User",
			Email:    "esc-" + forbiddenRole + "@alpha.test",
			Password: "Password!123",
			Role:     forbiddenRole,
		}, alphaLogin.AccessToken)
		if w.Code != http.StatusForbidden {
			t.Fatalf("expected 403 when assigning %s, got %d: %s", forbiddenRole, w.Code, w.Body.String())
		}
	}

	// 3. Create valid PROJECT_MANAGER and TEAM_MEMBER in Org Alpha
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/users", dto.CreateUserRequest{
		FullName: "Patty Manager",
		Email:    "patty@alpha.test",
		Password: "Password!123",
		Role:     "PROJECT_MANAGER",
	}, alphaLogin.AccessToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating PM, got %d: %s", w.Code, w.Body.String())
	}
	var pmResp dto.UserResponse
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &pmResp)

	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/users", dto.CreateUserRequest{
		FullName: "Tim Member",
		Email:    "tim@alpha.test",
		Password: "Password!123",
		Role:     "TEAM_MEMBER",
	}, alphaLogin.AccessToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating Team Member, got %d: %s", w.Code, w.Body.String())
	}
	var tmResp dto.UserResponse
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &tmResp)

	// 4. PROJECT_MANAGER and TEAM_MEMBER cannot manage users
	pmLogin, _ := env.AuthService.Login(ctx, dto.LoginRequest{Email: "patty@alpha.test", Password: "Password!123"})
	tmLogin, _ := env.AuthService.Login(ctx, dto.LoginRequest{Email: "tim@alpha.test", Password: "Password!123"})

	for _, tok := range []string{pmLogin.AccessToken, tmLogin.AccessToken} {
		w = doJSONRequest(t, env.Router, http.MethodGet, "/api/users", nil, tok)
		if w.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for non-admin on GET /api/users, got %d", w.Code)
		}
	}

	// 5. Search & filter employees in Org Alpha
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/users?search=Patty&role=PROJECT_MANAGER", nil, alphaLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 searching employees, got %d", w.Code)
	}
	var usersList []dto.UserResponse
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &usersList)
	if len(usersList) != 1 || usersList[0].ID != pmResp.ID {
		t.Fatalf("expected 1 matching PM, got %d", len(usersList))
	}

	// 6. Update employee & verify privilege escalation blocked on PUT
	w = doJSONRequest(t, env.Router, http.MethodPut, "/api/users/"+tmResp.ID.String(), dto.UpdateUserRequest{
		FullName: "Tim Senior Member",
		Email:    "tim@alpha.test",
		Role:     "SUPER_ADMIN",
	}, alphaLogin.AccessToken)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 escalating role on PUT /api/users/:id, got %d", w.Code)
	}

	w = doJSONRequest(t, env.Router, http.MethodPut, "/api/users/"+tmResp.ID.String(), dto.UpdateUserRequest{
		FullName: "Tim Senior Member",
		Email:    "tim@alpha.test",
		Role:     "PROJECT_MANAGER",
	}, alphaLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 updating employee, got %d: %s", w.Code, w.Body.String())
	}

	// 7. Deactivate employee -> cannot login & existing token rejected
	w = doJSONRequest(t, env.Router, http.MethodPatch, "/api/users/"+tmResp.ID.String()+"/status", dto.UpdateUserStatusRequest{
		Status: "INACTIVE",
	}, alphaLogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 deactivating employee, got %d", w.Code)
	}

	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/auth/login", dto.LoginRequest{
		Email:    "tim@alpha.test",
		Password: "Password!123",
	}, "")
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for deactivated user login, got %d", w.Code)
	}

	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/auth/me", nil, tmLogin.AccessToken)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for deactivated user existing token, got %d", w.Code)
	}

	// 8. Cross-tenant employee access via manipulated ID must fail with 404
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/users/"+betaEmp.ID.String(), nil, alphaLogin.AccessToken)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for cross-tenant GET /api/users/:id, got %d", w.Code)
	}
	w = doJSONRequest(t, env.Router, http.MethodPut, "/api/users/"+betaEmp.ID.String(), dto.UpdateUserRequest{
		FullName: "Hacked",
		Email:    "member@beta.test",
		Role:     "TEAM_MEMBER",
	}, alphaLogin.AccessToken)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for cross-tenant PUT /api/users/:id, got %d", w.Code)
	}
	w = doJSONRequest(t, env.Router, http.MethodPatch, "/api/users/"+betaEmp.ID.String()+"/status", dto.UpdateUserStatusRequest{
		Status: "INACTIVE",
	}, alphaLogin.AccessToken)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for cross-tenant PATCH /api/users/:id/status, got %d", w.Code)
	}
}
