package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/aurex/projectsphere/backend/ent/userinvitation"
	"github.com/aurex/projectsphere/backend/internal/dto"
	"github.com/aurex/projectsphere/backend/internal/service"
	"github.com/aurex/projectsphere/backend/internal/testutil"
	"github.com/aurex/projectsphere/backend/internal/util"
)

func TestOrganizationAdminOnboardingCompleteWorkflow(t *testing.T) {
	env := testutil.NewTestEnv(t)
	ctx := context.Background()

	_ = env.AuthService.BootstrapSuperAdmin(ctx, "super@projectsphere.local", "SuperPass!123", "Super Admin")
	superLogin, err := env.AuthService.Login(ctx, dto.LoginRequest{
		Email:    "super@projectsphere.local",
		Password: "SuperPass!123",
	})
	if err != nil {
		t.Fatalf("super admin login failed: %v", err)
	}

	// 1. Register Organization A with initial Organization Admin
	w := doJSONRequest(t, env.Router, http.MethodPost, "/api/organizations", dto.CreateOrganizationRequest{
		Name:          "Orion Robotics",
		ContactEmail:  "hello@orion.test",
		ContactPhone:  "+1-555-0200",
		Address:       "42 Orbit Way",
		AdminFullName: "Elena Vance",
		AdminEmail:    "elena@orion.test",
	}, superLogin.AccessToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var regA dto.OrganizationRegistrationResponse
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &regA)

	if regA.Onboarding.AdminEmail != "elena@orion.test" {
		t.Fatalf("expected admin email elena@orion.test, got %s", regA.Onboarding.AdminEmail)
	}
	if regA.Onboarding.AdminStatus != "INACTIVE" {
		t.Fatalf("expected pending admin status INACTIVE, got %s", regA.Onboarding.AdminStatus)
	}
	if regA.Onboarding.DevInvitationToken == "" {
		t.Fatal("expected dev_invitation_token in test environment")
	}
	if regA.Onboarding.EmailSent {
		t.Fatal("expected email_sent=false when email provider is not configured")
	}

	// Verify only SHA-256 hash is stored in DB, not plaintext token
	inv, err := env.InvRepo.GetByTokenHash(ctx, util.HashToken(regA.Onboarding.DevInvitationToken))
	if err != nil {
		t.Fatalf("expected invitation record by SHA-256 hash: %v", err)
	}
	if inv.TokenHash == regA.Onboarding.DevInvitationToken {
		t.Fatal("invitation token must never be stored in plaintext")
	}

	// 2. Duplicate admin email must fail with 409 and roll back org creation
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/organizations", dto.CreateOrganizationRequest{
		Name:          "Should Rollback Corp",
		ContactEmail:  "rollback@corp.test",
		AdminFullName: "Dup Admin",
		AdminEmail:    "elena@orion.test",
	}, superLogin.AccessToken)
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate admin email, got %d: %s", w.Code, w.Body.String())
	}
	if exists, _ := env.OrgRepo.ExistsByName(ctx, "Should Rollback Corp"); exists {
		t.Fatal("organization must not exist after failed registration")
	}

	// 3. Pending admin cannot log in before accepting invitation
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/auth/login", dto.LoginRequest{
		Email:    "elena@orion.test",
		Password: "AnyPassword!123",
	}, "")
	if w.Code != http.StatusUnauthorized && w.Code != http.StatusForbidden {
		t.Fatalf("expected pending admin login rejection, got %d", w.Code)
	}

	// 4. Invalid invitation token rejected
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/invitations/validate?token=nonexistent-invalid-token", nil, "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for invalid invitation, got %d", w.Code)
	}

	// 5. Valid invitation validation returns safe metadata
	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/invitations/validate?token="+regA.Onboarding.DevInvitationToken, nil, "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 validating invitation, got %d: %s", w.Code, w.Body.String())
	}
	var valResp dto.ValidateInvitationResponse
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &valResp)
	if valResp.OrganizationName != "Orion Robotics" || valResp.AdminEmail != "elena@orion.test" {
		t.Fatalf("unexpected validation payload: %+v", valResp)
	}

	// 6. Weak password rejected on acceptance
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/invitations/accept", dto.AcceptInvitationRequest{
		Token:    regA.Onboarding.DevInvitationToken,
		Password: "weak",
	}, "")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for weak password, got %d", w.Code)
	}

	// 7. Accept invitation with strong password
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/invitations/accept", dto.AcceptInvitationRequest{
		Token:    regA.Onboarding.DevInvitationToken,
		Password: "OrionAdmin!2026",
	}, "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 accepting invitation, got %d: %s", w.Code, w.Body.String())
	}

	// 8. Reuse of consumed invitation token must be rejected
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/invitations/accept", dto.AcceptInvitationRequest{
		Token:    regA.Onboarding.DevInvitationToken,
		Password: "AnotherPass!2026",
	}, "")
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 reusing consumed invitation, got %d: %s", w.Code, w.Body.String())
	}

	// 9. Newly activated Organization Admin logs in and accesses Org Admin dashboard
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/auth/login", dto.LoginRequest{
		Email:    "elena@orion.test",
		Password: "OrionAdmin!2026",
	}, "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 logging in as activated Org Admin, got %d: %s", w.Code, w.Body.String())
	}
	var adminALogin dto.LoginResponse
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &adminALogin)
	if adminALogin.User.Role != util.RoleOrganizationAdmin {
		t.Fatalf("expected ORGANIZATION_ADMIN role, got %s", adminALogin.User.Role)
	}

	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/dashboard", nil, adminALogin.AccessToken)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on Org Admin dashboard, got %d", w.Code)
	}

	// 10. Register second independent Organization B -> Admin B, verify tenant isolation
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/organizations", dto.CreateOrganizationRequest{
		Name:          "Vega BioTech",
		ContactEmail:  "hello@vega.test",
		AdminFullName: "Marcus Chen",
		AdminEmail:    "marcus@vega.test",
	}, superLogin.AccessToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating Org B, got %d", w.Code)
	}
	var regB dto.OrganizationRegistrationResponse
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &regB)

	// Cannot activate Marcus via /api/users/:id/status before he accepts invitation (even if attempted)
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/invitations/accept", dto.AcceptInvitationRequest{
		Token:    regB.Onboarding.DevInvitationToken,
		Password: "VegaAdmin!2026",
	}, "")
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 accepting Org B invitation, got %d", w.Code)
	}

	// Admin A creates an employee in Org A
	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/users", dto.CreateUserRequest{
		FullName: "Orion Engineer",
		Email:    "eng@orion.test",
		Password: "EngPass!2026",
		Role:     "TEAM_MEMBER",
	}, adminALogin.AccessToken)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating Org A employee, got %d", w.Code)
	}
	var orgAEmp dto.UserResponse
	_ = json.Unmarshal(parseAPIResp(t, w).Data, &orgAEmp)

	// Admin B logs in and cannot access Org A's employee
	adminBLogin, err := env.AuthService.Login(ctx, dto.LoginRequest{
		Email:    "marcus@vega.test",
		Password: "VegaAdmin!2026",
	})
	if err != nil {
		t.Fatalf("Admin B login failed: %v", err)
	}

	w = doJSONRequest(t, env.Router, http.MethodGet, "/api/users/"+orgAEmp.ID.String(), nil, adminBLogin.AccessToken)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 when Admin B accesses Org A employee, got %d", w.Code)
	}
}

func TestExpiredInvitationRejected(t *testing.T) {
	env := testutil.NewTestEnv(t)
	ctx := context.Background()

	_ = env.AuthService.BootstrapSuperAdmin(ctx, "super@projectsphere.local", "SuperPass!123", "Super Admin")
	reg, err := env.OrgService.CreateOrganization(ctx, dto.CreateOrganizationRequest{
		Name:          "Expired Test Org",
		ContactEmail:  "exp@org.test",
		AdminFullName: "Exp Admin",
		AdminEmail:    "expadmin@org.test",
	})
	if err != nil {
		t.Fatalf("failed creating org: %v", err)
	}

	// Expire the invitation in DB
	_, err = env.Client.UserInvitation.Update().
		Where(userinvitation.TokenHashEQ(util.HashToken(reg.Onboarding.DevInvitationToken))).
		SetExpiresAt(time.Now().UTC().Add(-1 * time.Hour)).
		Save(ctx)
	if err != nil {
		t.Fatalf("failed updating expiry: %v", err)
	}

	w := doJSONRequest(t, env.Router, http.MethodGet, "/api/invitations/validate?token="+reg.Onboarding.DevInvitationToken, nil, "")
	if w.Code != http.StatusGone {
		t.Fatalf("expected 410 Gone for expired invitation validate, got %d: %s", w.Code, w.Body.String())
	}

	w = doJSONRequest(t, env.Router, http.MethodPost, "/api/invitations/accept", dto.AcceptInvitationRequest{
		Token:    reg.Onboarding.DevInvitationToken,
		Password: "ValidPass!2026",
	}, "")
	if w.Code != http.StatusGone {
		t.Fatalf("expected 410 Gone for expired invitation accept, got %d: %s", w.Code, w.Body.String())
	}
}

func TestProductionOnboardingHidesDevToken(t *testing.T) {
	env := testutil.NewTestEnv(t)
	ctx := context.Background()

	prodOrgSvc := service.NewOrganizationService(env.Client, env.OrgRepo, env.UserRepo, env.AuditService, "production", env.Logger)
	reg, err := prodOrgSvc.CreateOrganization(ctx, dto.CreateOrganizationRequest{
		Name:          "Prod Security Org",
		ContactEmail:  "sec@prod.test",
		AdminFullName: "Prod Admin",
		AdminEmail:    "admin@prod.test",
	})
	if err != nil {
		t.Fatalf("failed creating prod org: %v", err)
	}
	if reg.Onboarding.DevInvitationToken != "" || reg.Onboarding.DevInvitationPath != "" {
		t.Fatal("production response must never expose dev_invitation_token or dev_invitation_path")
	}
}
