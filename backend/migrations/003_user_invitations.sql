-- ProjectSphere Organization Admin Onboarding Invitations

CREATE TABLE IF NOT EXISTS user_invitations (
    id UUID PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    organization_id UUID NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    email VARCHAR(255) NOT NULL,
    token_hash VARCHAR(128) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    consumed_at TIMESTAMPTZ NULL,
    created_by_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT
);

CREATE UNIQUE INDEX IF NOT EXISTS user_invitations_token_hash_key ON user_invitations (token_hash);
CREATE INDEX IF NOT EXISTS user_invitations_user_id_idx ON user_invitations (user_id);
CREATE INDEX IF NOT EXISTS user_invitations_organization_id_idx ON user_invitations (organization_id);
CREATE INDEX IF NOT EXISTS user_invitations_email_idx ON user_invitations (email);
