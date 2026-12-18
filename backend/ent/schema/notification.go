package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Notification stores in-app notifications scoped to a recipient user.
type Notification struct {
	ent.Schema
}

func (Notification) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

func (Notification) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("organization_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("user_id", uuid.UUID{}),
		field.String("type").NotEmpty().MaxLen(64),
		field.String("title").NotEmpty().MaxLen(200),
		field.String("message").NotEmpty().MaxLen(1000),
		field.String("entity_type").Optional().MaxLen(64),
		field.UUID("entity_id", uuid.UUID{}).Optional().Nillable(),
		field.Bool("is_read").Default(false),
		field.Time("read_at").Optional().Nillable(),
	}
}

func (Notification) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization", Organization.Type).
			Ref("notifications").
			Field("organization_id").
			Unique(),
		edge.From("user", User.Type).
			Ref("notifications").
			Field("user_id").
			Unique().
			Required(),
	}
}

func (Notification) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id"),
		index.Fields("user_id", "is_read"),
		index.Fields("organization_id"),
	}
}
