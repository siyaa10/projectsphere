package util_test

import (
	"context"
	"testing"
	"time"

	"github.com/aurex/projectsphere/backend/internal/util"
	"github.com/google/uuid"
)

func TestPasswordHashingAndVerification(t *testing.T) {
	password := "StrongPass!2026"

	hash1, err := util.HashPassword(password)
	if err != nil {
		t.Fatalf("expected no error hashing password, got: %v", err)
	}
	if hash1 == password {
		t.Fatal("password hash must not equal plaintext password")
	}

	hash2, err := util.HashPassword(password)
	if err != nil {
		t.Fatalf("expected no error hashing password second time, got: %v", err)
	}
	if hash1 == hash2 {
		t.Fatal("bcrypt hashes for the same password should use unique salts")
	}

	if err := util.VerifyPassword(hash1, password); err != nil {
		t.Fatalf("expected password verification to succeed, got: %v", err)
	}

	if err := util.VerifyPassword(hash1, "WrongPassword!"); err == nil {
		t.Fatal("expected password verification to fail for wrong password")
	}

	if _, err := util.HashPassword("short"); err == nil {
		t.Fatal("expected short password (< 8 chars) to be rejected")
	}
}

func TestJWTGenerationValidationAndExpiration(t *testing.T) {
	secret := "super-secret-test-key-at-least-32-chars"
	issuer := "projectsphere-test"
	userID := uuid.New()
	orgID := uuid.New()

	mgr := util.NewJWTManager(secret, 15*time.Minute, issuer)
	token, exp, err := mgr.GenerateToken(userID, &orgID, util.RoleOrganizationAdmin, "admin@acme.test")
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}
	if exp.Before(time.Now().UTC()) {
		t.Fatal("expected expiration to be in the future")
	}

	claims, err := mgr.ValidateToken(token)
	if err != nil {
		t.Fatalf("expected valid token, got error: %v", err)
	}
	if claims.UserID != userID {
		t.Fatalf("expected user_id %s, got %s", userID, claims.UserID)
	}
	if claims.OrganizationID == nil || *claims.OrganizationID != orgID {
		t.Fatalf("expected org_id %s, got %v", orgID, claims.OrganizationID)
	}
	if claims.Role != util.RoleOrganizationAdmin {
		t.Fatalf("expected role %s, got %s", util.RoleOrganizationAdmin, claims.Role)
	}

	// Tampered token
	if _, err := mgr.ValidateToken(token + "tamper"); err == nil {
		t.Fatal("expected tampered token to fail validation")
	}

	// Wrong secret
	otherMgr := util.NewJWTManager("different-secret-key-at-least-32-chars", 15*time.Minute, issuer)
	if _, err := otherMgr.ValidateToken(token); err == nil {
		t.Fatal("expected token signed with different secret to fail")
	}

	// Expired token
	expiredMgr := util.NewJWTManager(secret, -1*time.Minute, issuer)
	expiredToken, _, err := expiredMgr.GenerateToken(userID, &orgID, util.RoleTeamMember, "member@acme.test")
	if err != nil {
		t.Fatalf("failed to generate expired token: %v", err)
	}
	if _, err := mgr.ValidateToken(expiredToken); err == nil {
		t.Fatal("expected expired token to fail validation")
	}
}

func TestTenantContextHelpers(t *testing.T) {
	orgA := uuid.New()
	orgB := uuid.New()

	// Unauthenticated context
	if _, err := util.RequireTenantOrganizationID(context.Background()); err == nil {
		t.Fatal("expected error for unauthenticated context")
	}

	// Super Admin cannot access tenant-scoped business records unrestricted
	superCtx := util.WithTenantContext(context.Background(), util.TenantContext{
		UserID:         uuid.New(),
		OrganizationID: nil,
		Role:           util.RoleSuperAdmin,
		Email:          "super@projectsphere.local",
	})
	if _, err := util.RequireTenantOrganizationID(superCtx); err == nil {
		t.Fatal("expected Super Admin to be blocked from tenant-scoped context")
	}

	// Tenant user can access own org, blocked from other org
	tenantACtx := util.WithTenantContext(context.Background(), util.TenantContext{
		UserID:         uuid.New(),
		OrganizationID: &orgA,
		Role:           util.RoleProjectManager,
		Email:          "pm@orga.test",
	})

	resolvedOrg, err := util.RequireTenantOrganizationID(tenantACtx)
	if err != nil || resolvedOrg != orgA {
		t.Fatalf("expected orgA %s, got %s (err=%v)", orgA, resolvedOrg, err)
	}

	if err := util.VerifyTenantOwnership(tenantACtx, orgA); err != nil {
		t.Fatalf("expected ownership check to pass for own org: %v", err)
	}

	if err := util.VerifyTenantOwnership(tenantACtx, orgB); err == nil {
		t.Fatal("expected cross-tenant ownership check to fail for orgB")
	}
}
