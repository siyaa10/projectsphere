package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// TaskComment holds the schema definition for task collaboration comments.
type TaskComment struct {
	ent.Schema
}

func (TaskComment) Mixin() []ent.Mixin {
	return []ent.Mixin{BaseMixin{}}
}

func (TaskComment) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("organization_id", uuid.UUID{}),
		field.UUID("task_id", uuid.UUID{}),
		field.UUID("author_id", uuid.UUID{}),
		field.String("content").NotEmpty().MaxLen(2000),
	}
}

func (TaskComment) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization", Organization.Type).
			Ref("task_comments").
			Field("organization_id").
			Unique().
			Required(),
		edge.From("task", Task.Type).
			Ref("comments").
			Field("task_id").
			Unique().
			Required(),
		edge.From("author", User.Type).
			Ref("task_comments").
			Field("author_id").
			Unique().
			Required(),
	}
}

func (TaskComment) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("organization_id"),
		index.Fields("task_id"),
		index.Fields("author_id"),
	}
}
