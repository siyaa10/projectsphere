package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Project holds the schema definition for the Project entity.
type Project struct {
	ent.Schema
}

func (Project) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

func (Project) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("organization_id", uuid.UUID{}),
		field.String("name").NotEmpty().MaxLen(150),
		field.String("description").Optional().MaxLen(2000),
		field.Time("start_date").Optional().Nillable(),
		field.Time("end_date").Optional().Nillable(),
		field.Enum("priority").
			Values("LOW", "MEDIUM", "HIGH", "CRITICAL").
			Default("MEDIUM"),
		field.Enum("status").
			Values("PLANNING", "ACTIVE", "ON_HOLD", "COMPLETED", "ARCHIVED").
			Default("PLANNING"),
		field.UUID("manager_id", uuid.UUID{}).Optional().Nillable(),
	}
}

func (Project) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization", Organization.Type).
			Ref("projects").
			Field("organization_id").
			Unique().
			Required(),
		edge.From("manager", User.Type).
			Ref("managed_projects").
			Field("manager_id").
			Unique(),
		edge.To("members", ProjectMember.Type),
		edge.To("tasks", Task.Type),
	}
}

func (Project) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("organization_id"),
		index.Fields("organization_id", "status"),
		index.Fields("organization_id", "priority"),
		index.Fields("organization_id", "manager_id"),
	}
}
