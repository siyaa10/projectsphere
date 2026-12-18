package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// AuditLog records immutable activity history across platform and tenant modules.
type AuditLog struct {
	ent.Schema
}

func (AuditLog) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

func (AuditLog) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("organization_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("actor_id", uuid.UUID{}),
		field.String("action").NotEmpty().MaxLen(64),
		field.String("entity_type").NotEmpty().MaxLen(64),
		field.UUID("entity_id", uuid.UUID{}).Optional().Nillable(),
		field.String("details").Optional().MaxLen(2000),
	}
}

func (AuditLog) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization", Organization.Type).
			Ref("audit_logs").
			Field("organization_id").
			Unique(),
		edge.From("actor", User.Type).
			Ref("audit_logs").
			Field("actor_id").
			Unique().
			Required(),
	}
}

func (AuditLog) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("organization_id"),
		index.Fields("actor_id"),
		index.Fields("entity_type"),
		index.Fields("created_at"),
	}
}
