package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// UserInvitation stores hashed, time-limited onboarding invitations for newly provisioned admins.
type UserInvitation struct {
	ent.Schema
}

func (UserInvitation) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

func (UserInvitation) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("organization_id", uuid.UUID{}),
		field.UUID("user_id", uuid.UUID{}),
		field.String("email").NotEmpty().MaxLen(255),
		field.String("token_hash").NotEmpty().MaxLen(128).Unique().Sensitive(),
		field.Time("expires_at"),
		field.Time("consumed_at").Optional().Nillable(),
		field.UUID("created_by_id", uuid.UUID{}),
	}
}

func (UserInvitation) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization", Organization.Type).
			Ref("invitations").
			Field("organization_id").
			Unique().
			Required(),
		edge.From("user", User.Type).
			Ref("invitations").
			Field("user_id").
			Unique().
			Required(),
		edge.From("created_by", User.Type).
			Ref("sent_invitations").
			Field("created_by_id").
			Unique().
			Required(),
	}
}

func (UserInvitation) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id"),
		index.Fields("organization_id"),
		index.Fields("email"),
	}
}
