package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// ProjectMember links Users to Projects within an Organization.
type ProjectMember struct {
	ent.Schema
}

func (ProjectMember) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

func (ProjectMember) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("organization_id", uuid.UUID{}),
		field.UUID("project_id", uuid.UUID{}),
		field.UUID("user_id", uuid.UUID{}),
		field.Enum("project_role").
			Values("MANAGER", "MEMBER").
			Default("MEMBER"),
	}
}

func (ProjectMember) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization", Organization.Type).
			Ref("project_members").
			Field("organization_id").
			Unique().
			Required(),
		edge.From("project", Project.Type).
			Ref("members").
			Field("project_id").
			Unique().
			Required(),
		edge.From("user", User.Type).
			Ref("project_memberships").
			Field("user_id").
			Unique().
			Required(),
	}
}

func (ProjectMember) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("project_id", "user_id").Unique(),
		index.Fields("organization_id"),
		index.Fields("user_id"),
	}
}
