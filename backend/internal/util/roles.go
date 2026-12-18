package util

import (
	"context"

	"github.com/google/uuid"
)

// System roles (exact four roles prescribed by the specification).
const (
	RoleSuperAdmin        = "SUPER_ADMIN"
	RoleOrganizationAdmin = "ORGANIZATION_ADMIN"
	RoleProjectManager    = "PROJECT_MANAGER"
	RoleTeamMember        = "TEAM_MEMBER"
)

// ValidRoles contains all recognized system roles.
var ValidRoles = map[string]bool{
	RoleSuperAdmin:        true,
	RoleOrganizationAdmin: true,
	RoleProjectManager:    true,
	RoleTeamMember:        true,
}

// IsValidRole checks whether a role string is one of the four allowed roles.
func IsValidRole(role string) bool {
	return ValidRoles[role]
}

// TenantContext holds the authenticated user's identity and tenant scope
// resolved from trusted server-side records and JWT claims.
type TenantContext struct {
	UserID         uuid.UUID
	OrganizationID *uuid.UUID
	Role           string
	Email          string
}

type tenantContextKey struct{}

// WithTenantContext stores TenantContext in a standard context.Context.
func WithTenantContext(ctx context.Context, tc TenantContext) context.Context {
	return context.WithValue(ctx, tenantContextKey{}, tc)
}

// TenantFromContext extracts TenantContext from context.Context.
func TenantFromContext(ctx context.Context) (TenantContext, bool) {
	tc, ok := ctx.Value(tenantContextKey{}).(TenantContext)
	return tc, ok
}

// RequireTenantOrganizationID returns the authenticated user's organization ID.
// It rejects unauthenticated callers and platform-level Super Admins who have
// no tenant organization context, preventing unrestricted Super Admin access
// to tenant business records.
func RequireTenantOrganizationID(ctx context.Context) (uuid.UUID, error) {
	tc, ok := TenantFromContext(ctx)
	if !ok {
		return uuid.Nil, NewUnauthorizedError("UNAUTHORIZED", "Authentication required")
	}
	if tc.Role == RoleSuperAdmin || tc.OrganizationID == nil {
		return uuid.Nil, NewForbiddenError(
			"TENANT_SCOPE_REQUIRED",
			"Platform administrators do not have unrestricted access to tenant business records",
		)
	}
	return *tc.OrganizationID, nil
}

// VerifyTenantOwnership verifies that a tenant-owned resource's organization ID
// matches the authenticated user's server-side organization ID.
func VerifyTenantOwnership(ctx context.Context, resourceOrgID uuid.UUID) error {
	authOrgID, err := RequireTenantOrganizationID(ctx)
	if err != nil {
		return err
	}
	if resourceOrgID != authOrgID {
		return NewForbiddenError(
			"CROSS_TENANT_ACCESS_DENIED",
			"Access denied: resource belongs to a different organization",
		)
	}
	return nil
}
